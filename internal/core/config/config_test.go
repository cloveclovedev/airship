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
	want := Heartbeat{AliveInterval: 10 * time.Second, MaxAliveAge: 30 * time.Second, PingInterval: 60 * time.Second}
	if cfg.Heartbeat != want {
		t.Fatalf("Heartbeat = %+v, want %+v", cfg.Heartbeat, want)
	}
	wantHC := Healthchecks{PingURL: "https://hc-ping.com", Slug: "airship"}
	if cfg.Healthchecks != wantHC {
		t.Fatalf("Healthchecks = %+v, want %+v", cfg.Healthchecks, wantHC)
	}
}

func TestLoadReadsHeartbeatFromFile(t *testing.T) {
	path := writeFile(t, "port = 9000\n[heartbeat]\nalive_interval = \"1500ms\"\nmax_alive_age = \"1m\"\nping_interval = \"2m\"\n")

	cfg, err := Load(path, env(nil))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	want := Heartbeat{AliveInterval: 1500 * time.Millisecond, MaxAliveAge: time.Minute, PingInterval: 2 * time.Minute}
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
			want := Heartbeat{AliveInterval: DefaultAliveInterval, MaxAliveAge: DefaultMaxAliveAge, PingInterval: DefaultPingInterval}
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
		"ping interval is not a duration":  {`ping_interval = "abc"`, "ping_interval"},
		"ping interval is an integer":      {`ping_interval = 60000000000`, "ping_interval"},
		"ping interval is zero":            {`ping_interval = "0s"`, "ping_interval"},
		"ping interval is negative":        {`ping_interval = "-60s"`, "ping_interval"},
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

func TestLoadUsesHealthchecksDefaults(t *testing.T) {
	tests := map[string]string{
		"no table":    "port = 9000\n",
		"empty table": "port = 9000\n[healthchecks]\n",
	}
	for name, content := range tests {
		t.Run(name, func(t *testing.T) {
			path := writeFile(t, content)

			cfg, err := Load(path, env(nil))
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			want := Healthchecks{PingURL: DefaultPingURL, Slug: DefaultSlug}
			if cfg.Healthchecks != want {
				t.Fatalf("Healthchecks = %+v, want %+v", cfg.Healthchecks, want)
			}
		})
	}
}

func TestLoadReadsHealthchecksFromFile(t *testing.T) {
	path := writeFile(t, "port = 9000\n[healthchecks]\nping_url = \"http://127.0.0.1:9999/base\"\nslug = \"airship-test\"\nping_key_file = \"/run/secrets/ping-key\"\n")

	cfg, err := Load(path, env(nil))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	want := Healthchecks{PingURL: "http://127.0.0.1:9999/base", Slug: "airship-test", PingKeyFile: "/run/secrets/ping-key"}
	if cfg.Healthchecks != want {
		t.Fatalf("Healthchecks = %+v, want %+v", cfg.Healthchecks, want)
	}
}

func TestLoadEnvironmentOverridesPingKeyFile(t *testing.T) {
	tests := map[string]string{
		"path in file":    "port = 9000\n[healthchecks]\nping_key_file = \"/from/file\"\n",
		"no path in file": "port = 9000\n",
	}
	for name, content := range tests {
		t.Run(name, func(t *testing.T) {
			path := writeFile(t, content)

			cfg, err := Load(path, env(map[string]string{PingKeyFileEnv: "/from/env"}))
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			if cfg.Healthchecks.PingKeyFile != "/from/env" {
				t.Fatalf("PingKeyFile = %q, want %q", cfg.Healthchecks.PingKeyFile, "/from/env")
			}
		})
	}
}

func TestLoadIgnoresEmptyEnvironmentPingKeyFile(t *testing.T) {
	path := writeFile(t, "port = 9000\n[healthchecks]\nping_key_file = \"/from/file\"\n")

	cfg, err := Load(path, env(map[string]string{PingKeyFileEnv: ""}))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Healthchecks.PingKeyFile != "/from/file" {
		t.Fatalf("PingKeyFile = %q, want %q", cfg.Healthchecks.PingKeyFile, "/from/file")
	}
}

func TestLoadAcceptsEmptySlugWithNoPingKeyFile(t *testing.T) {
	path := writeFile(t, "port = 9000\n[healthchecks]\nslug = \"\"\n")

	if _, err := Load(path, env(nil)); err != nil {
		t.Fatalf("Load: %v", err)
	}
}

func TestLoadRejectsBadHealthchecks(t *testing.T) {
	tests := map[string]struct {
		table string
		vars  map[string]string
		key   string
	}{
		"ping URL is empty":                 {table: `ping_url = ""`, key: "ping_url"},
		"ping URL has no scheme":            {table: `ping_url = "hc-ping.com"`, key: "ping_url"},
		"ping URL is not http":              {table: `ping_url = "ftp://hc-ping.com"`, key: "ping_url"},
		"ping URL has no host":              {table: `ping_url = "https://"`, key: "ping_url"},
		"ping URL has a query":              {table: `ping_url = "https://hc-ping.com?create=1"`, key: "ping_url"},
		"ping URL has a fragment":           {table: `ping_url = "https://hc-ping.com#top"`, key: "ping_url"},
		"ping URL has a user":               {table: `ping_url = "https://user@hc-ping.com"`, key: "ping_url"},
		"ping URL does not parse":           {table: `ping_url = "https://hc-ping.com/%zz"`, key: "ping_url"},
		"ping URL is not a string":          {table: `ping_url = 1`, key: "ping_url"},
		"slug is empty with a key file":     {table: "slug = \"\"\nping_key_file = \"/from/file\"", key: "slug"},
		"slug is empty with a key from env": {table: `slug = ""`, vars: map[string]string{PingKeyFileEnv: "/from/env"}, key: "slug"},
		"slug has a slash":                  {table: `slug = "a/b"`, key: "slug"},
		"slug is a dot path":                {table: `slug = ".."`, key: "slug"},
		"slug has a percent sign":           {table: `slug = "a%zz"`, key: "slug"},
		"slug has upper case":               {table: `slug = "Airship"`, key: "slug"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			path := writeFile(t, "port = 9000\n[healthchecks]\n"+tt.table+"\n")

			_, err := Load(path, env(tt.vars))
			if err == nil {
				t.Fatal("Load returned no error")
			}
			if !strings.Contains(err.Error(), path) {
				t.Fatalf("error %q does not name the file %s", err, path)
			}
			if key := "healthchecks." + tt.key; !strings.Contains(err.Error(), key) {
				t.Fatalf("error %q does not name the key %s", err, key)
			}
		})
	}
}

func TestLoadRejectsBadHealthchecksWithEnvironmentPort(t *testing.T) {
	path := writeFile(t, "[healthchecks]\nping_url = \"hc-ping.com\"\n")

	_, err := Load(path, env(map[string]string{PortEnv: "9100"}))
	if err == nil {
		t.Fatal("Load returned no error")
	}
	if !strings.Contains(err.Error(), "healthchecks.ping_url") {
		t.Fatalf("error %q does not name the key healthchecks.ping_url", err)
	}
}
