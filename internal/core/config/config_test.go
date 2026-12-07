package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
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
	want := Heartbeat{AliveInterval: 10 * time.Second, MaxAliveAge: 30 * time.Second}
	if cfg.Heartbeat != want {
		t.Fatalf("Heartbeat = %+v, want %+v", cfg.Heartbeat, want)
	}
}

func TestLoadReadsHeartbeatFromFile(t *testing.T) {
	path := writeFile(t, "port = 9000\n[heartbeat]\nalive_interval = \"1500ms\"\nmax_alive_age = \"1m\"\n")

	cfg, err := Load(path, env(nil))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	want := Heartbeat{AliveInterval: 1500 * time.Millisecond, MaxAliveAge: time.Minute}
	if cfg.Heartbeat != want {
		t.Fatalf("Heartbeat = %+v, want %+v", cfg.Heartbeat, want)
	}
}

func TestLoadUsesHeartbeatDefaults(t *testing.T) {
	tests := map[string]string{
		"no table":         "port = 9000\n",
		"empty table":      "port = 9000\n[heartbeat]\n",
		"only an interval": "port = 9000\n[heartbeat]\nalive_interval = \"10s\"\n",
	}
	for name, content := range tests {
		t.Run(name, func(t *testing.T) {
			path := writeFile(t, content)

			cfg, err := Load(path, env(nil))
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			want := Heartbeat{AliveInterval: DefaultAliveInterval, MaxAliveAge: DefaultMaxAliveAge}
			if cfg.Heartbeat != want {
				t.Fatalf("Heartbeat = %+v, want %+v", cfg.Heartbeat, want)
			}
		})
	}
}

func TestLoadRejectsBadHeartbeat(t *testing.T) {
	tests := map[string]struct {
		heartbeat string
		key       string
	}{
		"interval is not a duration":       {`alive_interval = "abc"`, "alive_interval"},
		"interval has no unit":             {`alive_interval = "10"`, "alive_interval"},
		"interval is an integer":           {`alive_interval = 10000000000`, "alive_interval"},
		"interval is zero":                 {`alive_interval = "0s"`, "alive_interval"},
		"interval is negative":             {`alive_interval = "-10s"`, "alive_interval"},
		"interval is not whole ms":         {`alive_interval = "1500us"`, "alive_interval"},
		"age is not a duration":            {`max_alive_age = "abc"`, "max_alive_age"},
		"age is an integer":                {`max_alive_age = 30000000000`, "max_alive_age"},
		"age is zero":                      {`max_alive_age = "0s"`, "max_alive_age"},
		"age is negative":                  {`max_alive_age = "-30s"`, "max_alive_age"},
		"age equals the interval":          {"alive_interval = \"10s\"\nmax_alive_age = \"10s\"", "max_alive_age"},
		"age is below the interval":        {"alive_interval = \"10s\"\nmax_alive_age = \"5s\"", "max_alive_age"},
		"default age is below an interval": {`alive_interval = "1m"`, "max_alive_age"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			path := writeFile(t, "port = 9000\n[heartbeat]\n"+tt.heartbeat+"\n")

			_, err := Load(path, env(nil))
			if err == nil {
				t.Fatal("Load returned no error")
			}
			if !strings.Contains(err.Error(), path) {
				t.Fatalf("error %q does not name the file %s", err, path)
			}
			if key := "heartbeat." + tt.key; !strings.Contains(err.Error(), key) {
				t.Fatalf("error %q does not name the key %s", err, key)
			}
		})
	}
}

func TestLoadRejectsBadHeartbeatWithEnvironmentPort(t *testing.T) {
	path := writeFile(t, "[heartbeat]\nalive_interval = \"0s\"\n")

	_, err := Load(path, env(map[string]string{PortEnv: "9100"}))
	if err == nil {
		t.Fatal("Load returned no error")
	}
	if !strings.Contains(err.Error(), "heartbeat.alive_interval") {
		t.Fatalf("error %q does not name the key heartbeat.alive_interval", err)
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
