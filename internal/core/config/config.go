// Package config reads the settings of the backend from a TOML file.
package config

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/BurntSushi/toml"
)

// PortEnv is the environment variable that overrides the port of the settings file.
const PortEnv = "AIRSHIP_PORT"

// Config holds the settings of the backend.
type Config struct {
	// Port is the TCP port that the backend listens on.
	Port int `toml:"port"`
}

// Load reads the settings file at path. A non-empty PortEnv, as lookupEnv
// returns it, overrides the value of the file.
// The error names the file or the variable that holds the wrong value.
func Load(path string, lookupEnv func(string) (string, bool)) (Config, error) {
	var cfg Config
	md, err := toml.DecodeFile(path, &cfg)
	if err != nil {
		return Config{}, fmt.Errorf("read settings file %s: %w", path, err)
	}
	if undecoded := md.Undecoded(); len(undecoded) > 0 {
		keys := make([]string, len(undecoded))
		for i, k := range undecoded {
			keys[i] = k.String()
		}
		return Config{}, fmt.Errorf("settings file %s: unknown keys: %s", path, strings.Join(keys, ", "))
	}

	if value, ok := lookupEnv(PortEnv); ok && value != "" {
		port, err := strconv.Atoi(value)
		if err != nil || !validPort(port) {
			return Config{}, fmt.Errorf("environment variable %s=%q: want a port from 1 to 65535", PortEnv, value)
		}
		cfg.Port = port
		return cfg, nil
	}

	if !validPort(cfg.Port) {
		return Config{}, fmt.Errorf("settings file %s: port = %d: want a port from 1 to 65535", path, cfg.Port)
	}
	return cfg, nil
}

// validPort reports whether port is a TCP port that a listener can name.
func validPort(port int) bool {
	return port >= 1 && port <= 65535
}
