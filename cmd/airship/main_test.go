package main

import (
	"errors"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

// freePort returns a TCP port that no listener uses at the moment.
func freePort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen on a free port: %v", err)
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port
}

// writeSettings writes content to a settings file and returns its path.
func writeSettings(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "airship.toml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write settings file: %v", err)
	}
	return path
}

// noEnv is a lookup function that sees no environment variable.
func noEnv(string) (string, bool) { return "", false }

// listenPort returns the TCP port that ln listens on.
func listenPort(t *testing.T, ln net.Listener) int {
	t.Helper()
	return ln.Addr().(*net.TCPAddr).Port
}

func TestListenUsesPortOfSettingsFile(t *testing.T) {
	port := freePort(t)
	path := writeSettings(t, "port = "+strconv.Itoa(port)+"\n")

	ln, err := listen([]string{"-config", path}, noEnv)
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()

	if got := listenPort(t, ln); got != port {
		t.Fatalf("listening on port %d, want %d", got, port)
	}
}

func TestListenUsesPortOfEnvironment(t *testing.T) {
	port := freePort(t)
	path := writeSettings(t, "port = 1\n")
	lookupEnv := func(key string) (string, bool) {
		if key == "AIRSHIP_PORT" {
			return strconv.Itoa(port), true
		}
		return "", false
	}

	ln, err := listen([]string{"-config", path}, lookupEnv)
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()

	if got := listenPort(t, ln); got != port {
		t.Fatalf("listening on port %d, want %d", got, port)
	}
}

func TestListenStopsOnMissingSettingsFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.toml")

	ln, err := listen([]string{"-config", path}, noEnv)
	if err == nil {
		ln.Close()
		t.Fatal("listen returned no error")
	}
}

func TestServeAnswersLivez(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen on a free port: %v", err)
	}
	t.Cleanup(func() { ln.Close() })

	done := make(chan error, 1)
	go func() { done <- serve(ln) }()

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get("http://" + ln.Addr().String() + "/livez")
	if err != nil {
		t.Fatalf("GET /livez: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /livez status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	ln.Close()
	select {
	case err := <-done:
		if err != nil && !errors.Is(err, net.ErrClosed) {
			t.Fatalf("serve returned %v, want a closed listener error", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("serve did not return after the listener was closed")
	}
}
