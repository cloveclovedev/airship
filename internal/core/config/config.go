// Package config reads the settings of the backend from a TOML file.
package config

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
)

// PortEnv is the environment variable that overrides the port of the settings file.
const PortEnv = "AIRSHIP_PORT"

// PingKeyFileEnv is the environment variable that overrides the ping key
// file of the table [healthchecks].
const PingKeyFileEnv = "AIRSHIP_HEALTHCHECKS_PING_KEY_FILE"

// The default values of the table [healthchecks].
const (
	DefaultPingURL = "https://hc-ping.com"
	DefaultSlug    = "airship"
)

// The default values of the table [heartbeat].
const (
	DefaultAliveInterval = 10 * time.Second
	DefaultMaxAliveAge   = 30 * time.Second
	DefaultPingInterval  = 60 * time.Second
)

// Config holds the settings of the backend.
type Config struct {
	// Port is the TCP port that the backend listens on.
	Port int `toml:"port"`
	// Heartbeat holds the settings of the alive reports of the screen.
	Heartbeat Heartbeat `toml:"heartbeat"`
	// Healthchecks holds the settings of the pings to Healthchecks.io.
	Healthchecks Healthchecks `toml:"healthchecks"`
}

// Healthchecks holds the settings of the table [healthchecks]. The file
// holds no secret: the ping key is in the file that PingKeyFile names.
type Healthchecks struct {
	// PingURL is the address of the ping endpoint, with no ping key.
	PingURL string `toml:"ping_url"`
	// Slug names the check in the project of the ping key.
	Slug string `toml:"slug"`
	// PingKeyFile is the path of the file that holds the ping key. When it
	// is empty, the backend sends no ping.
	PingKeyFile string `toml:"ping_key_file"`
}

// Heartbeat holds the settings of the table [heartbeat]. The file writes
// each value as a string that time.ParseDuration reads, such as "10s".
type Heartbeat struct {
	// AliveInterval is the interval at which a screen reports that it is
	// alive. The backend tells it to each screen in milliseconds.
	AliveInterval time.Duration `toml:"alive_interval"`
	// MaxAliveAge is the greatest age of the newest alive report while a
	// screen counts as alive.
	MaxAliveAge time.Duration `toml:"max_alive_age"`
	// PingInterval is the interval at which the backend decides whether to
	// ping Healthchecks.io.
	PingInterval time.Duration `toml:"ping_interval"`
}

// Load reads the settings file at path. A non-empty PortEnv or
// PingKeyFileEnv, as lookupEnv returns it, overrides the value of the file.
// The error names the file or the variable that holds the wrong value.
func Load(path string, lookupEnv func(string) (string, bool)) (Config, error) {
	cfg := Config{
		Heartbeat: Heartbeat{
			AliveInterval: DefaultAliveInterval,
			MaxAliveAge:   DefaultMaxAliveAge,
			PingInterval:  DefaultPingInterval,
		},
		Healthchecks: Healthchecks{
			PingURL: DefaultPingURL,
			Slug:    DefaultSlug,
		},
	}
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
	if err := checkHeartbeat(md, cfg.Heartbeat); err != nil {
		return Config{}, fmt.Errorf("settings file %s: %w", path, err)
	}
	if value, ok := lookupEnv(PingKeyFileEnv); ok && value != "" {
		cfg.Healthchecks.PingKeyFile = value
	}
	if err := checkHealthchecks(cfg.Healthchecks); err != nil {
		return Config{}, fmt.Errorf("settings file %s: %w", path, err)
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

// checkHeartbeat returns an error that names the key of the table
// [heartbeat] that holds a wrong value.
func checkHeartbeat(md toml.MetaData, hb Heartbeat) error {
	// A TOML integer decodes to a time.Duration in nanoseconds. Only a
	// string says its unit, so the file must use one.
	for _, key := range []string{"alive_interval", "max_alive_age", "ping_interval"} {
		if md.IsDefined("heartbeat", key) && md.Type("heartbeat", key) != "String" {
			return fmt.Errorf("heartbeat.%s: want a string such as \"10s\"", key)
		}
	}
	if hb.AliveInterval <= 0 {
		return fmt.Errorf("heartbeat.alive_interval = %q: want a duration above zero", hb.AliveInterval)
	}
	// The hello message tells the interval in whole milliseconds.
	if hb.AliveInterval%time.Millisecond != 0 {
		return fmt.Errorf("heartbeat.alive_interval = %q: want whole milliseconds", hb.AliveInterval)
	}
	if hb.MaxAliveAge <= hb.AliveInterval {
		return fmt.Errorf("heartbeat.max_alive_age = %q: want a duration above heartbeat.alive_interval (%q)", hb.MaxAliveAge, hb.AliveInterval)
	}
	if hb.PingInterval <= 0 {
		return fmt.Errorf("heartbeat.ping_interval = %q: want a duration above zero", hb.PingInterval)
	}
	return nil
}

// checkHealthchecks returns an error that names the key of the table
// [healthchecks] that holds a wrong value.
func checkHealthchecks(hc Healthchecks) error {
	u, err := url.Parse(hc.PingURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" ||
		u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return fmt.Errorf("healthchecks.ping_url = %q: want an http or https URL with a host, and no user, query, or fragment", hc.PingURL)
	}
	if hc.PingKeyFile != "" && hc.Slug == "" {
		return fmt.Errorf("healthchecks.slug is empty: want the slug of the check when a ping key file is set")
	}
	if strings.IndexFunc(hc.Slug, notSlugChar) >= 0 {
		return fmt.Errorf("healthchecks.slug = %q: want only a-z, 0-9, \"-\", and \"_\"", hc.Slug)
	}
	return nil
}

// notSlugChar reports whether r is outside the characters of a slug of
// Healthchecks.io.
func notSlugChar(r rune) bool {
	return (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '-' && r != '_'
}
