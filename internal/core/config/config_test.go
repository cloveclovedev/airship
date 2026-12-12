package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeFile writes content to a settings file in a temporary directory and returns its path.
func writeFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "airship.toml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write settings file: %v", err)
	}
	return path
}

// env returns a lookup function that sees only vars.
func env(vars map[string]string) func(string) (string, bool) {
	return func(key string) (string, bool) {
		v, ok := vars[key]
		return v, ok
	}
}

func TestLoadReadsPortFromFile(t *testing.T) {
	path := writeFile(t, "port = 9000\n")

	cfg, err := Load(path, env(nil))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Port != 9000 {
		t.Fatalf("Port = %d, want 9000", cfg.Port)
	}
}

func TestLoadEnvironmentOverridesPort(t *testing.T) {
	tests := map[string]string{
		"valid port in file":   "port = 9000\n",
		"invalid port in file": "port = 0\n",
		"no port in file":      "",
	}
	for name, content := range tests {
		t.Run(name, func(t *testing.T) {
			path := writeFile(t, content)

			cfg, err := Load(path, env(map[string]string{PortEnv: "9100"}))
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			if cfg.Port != 9100 {
				t.Fatalf("Port = %d, want 9100", cfg.Port)
			}
		})
	}
}

func TestLoadIgnoresEmptyEnvironmentPort(t *testing.T) {
	path := writeFile(t, "port = 9000\n")

	cfg, err := Load(path, env(map[string]string{PortEnv: ""}))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Port != 9000 {
		t.Fatalf("Port = %d, want 9000", cfg.Port)
	}
}

func TestLoadReadsRepositorySettingsFile(t *testing.T) {
	cfg, err := Load(filepath.Join("..", "..", "..", "config", "airship.toml"), env(nil))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Port != 8080 {
		t.Fatalf("Port = %d, want 8080", cfg.Port)
	}
}

func TestLoadRejectsBadFile(t *testing.T) {
	tests := map[string]string{
		"invalid TOML":      "port = \n",
		"port is a string":  "port = \"9000\"\n",
		"port is zero":      "port = 0\n",
		"port is too large": "port = 65536\n",
		"port is negative":  "port = -1\n",
		"no port":           "",
		"unknown key":       "port = 9000\nprot = 9001\n",
		"unknown table":     "port = 9000\n[screen]\ninterval = \"10s\"\n",
	}
	for name, content := range tests {
		t.Run(name, func(t *testing.T) {
			path := writeFile(t, content)

			_, err := Load(path, env(nil))
			if err == nil {
				t.Fatal("Load returned no error")
			}
			if !strings.Contains(err.Error(), path) {
				t.Fatalf("error %q does not name the file %s", err, path)
			}
		})
	}
}

func TestLoadRejectsMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.toml")

	_, err := Load(path, env(map[string]string{PortEnv: "9100"}))
	if err == nil {
		t.Fatal("Load returned no error")
	}
	if !strings.Contains(err.Error(), path) {
		t.Fatalf("error %q does not name the file %s", err, path)
	}
}

func TestLoadRejectsBadEnvironmentPort(t *testing.T) {
	for _, value := range []string{"abc", "0", "65536", "-1", "9100x"} {
		t.Run(value, func(t *testing.T) {
			path := writeFile(t, "port = 9000\n")

			_, err := Load(path, env(map[string]string{PortEnv: value}))
			if err == nil {
				t.Fatal("Load returned no error")
			}
			if !strings.Contains(err.Error(), PortEnv) {
				t.Fatalf("error %q does not name the variable %s", err, PortEnv)
			}
		})
	}
}
