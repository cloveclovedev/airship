package main

import (
	"context"
	"errors"
	"flag"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/coder/websocket"
)

// freePort returns a TCP port that no listener uses at the moment.
func freePort(t *testing.T) int {
	t.Helper()
	// Probe the wildcard address, as listen binds it.
	ln, err := net.Listen("tcp", ":0")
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

func TestListenReportsFlagErrors(t *testing.T) {
	tests := map[string]struct {
		args []string
		want error
	}{
		"help":     {args: []string{"-h"}, want: flag.ErrHelp},
		"bad flag": {args: []string{"-nope"}, want: errBadFlags},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			ln, err := listen(tt.args, noEnv)
			if err == nil {
				ln.Close()
				t.Fatal("listen returned no error")
			}
			if !errors.Is(err, tt.want) {
				t.Fatalf("listen error = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestListenRejectsExtraArguments(t *testing.T) {
	path := writeSettings(t, "port = 9000\n")

	ln, err := listen([]string{"-config", path, "extra.toml"}, noEnv)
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

func TestServeAcceptsScreenConnection(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen on a free port: %v", err)
	}
	t.Cleanup(func() { ln.Close() })
	go serve(ln)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conn, resp, err := websocket.Dial(ctx, "ws://"+ln.Addr().String()+"/ws", nil)
	if err != nil {
		t.Fatalf("dial /ws: %v", err)
	}
	defer conn.CloseNow()
	if resp.StatusCode != http.StatusSwitchingProtocols {
		t.Fatalf("dial /ws status = %d, want %d", resp.StatusCode, http.StatusSwitchingProtocols)
	}
	if err := conn.Close(websocket.StatusNormalClosure, ""); err != nil {
		t.Fatalf("close: %v", err)
	}
}

// waitReady polls /readyz at addr until it returns 200. It fails t when
// serveDone delivers the result of serve, or after a timeout.
func waitReady(t *testing.T, addr string, serveDone <-chan error) {
	t.Helper()
	client := &http.Client{Timeout: time.Second}
	deadline := time.Now().Add(5 * time.Second)
	last := "no response"
	for {
		resp, err := client.Get("http://" + addr + "/readyz")
		if err != nil {
			last = "error " + err.Error()
		} else {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return
			}
			last = "status " + strconv.Itoa(resp.StatusCode)
		}
		select {
		case err := <-serveDone:
			t.Fatalf("serve returned %v before GET /readyz returned %d; last %s", err, http.StatusOK, last)
		default:
		}
		if time.Now().After(deadline) {
			t.Fatalf("GET /readyz did not return %d before the timeout; last %s", http.StatusOK, last)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestBackendAcceptsScreenConnectionOnceReady(t *testing.T) {
	path := writeSettings(t, "port = "+strconv.Itoa(freePort(t))+"\n")
	ln, err := listen([]string{"-config", path}, noEnv)
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { ln.Close() })
	serveDone := make(chan error, 1)
	go func() { serveDone <- serve(ln) }()

	addr := net.JoinHostPort("127.0.0.1", strconv.Itoa(listenPort(t, ln)))
	waitReady(t, addr, serveDone)

	// Dial once, with no retry: a ready backend accepts the first try.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conn, resp, err := websocket.Dial(ctx, "ws://"+addr+"/ws", nil)
	if err != nil {
		t.Fatalf("dial /ws after ready: %v", err)
	}
	defer conn.CloseNow()
	if resp.StatusCode != http.StatusSwitchingProtocols {
		t.Fatalf("dial /ws status = %d, want %d", resp.StatusCode, http.StatusSwitchingProtocols)
	}
	if err := conn.Close(websocket.StatusNormalClosure, ""); err != nil {
		t.Fatalf("close: %v", err)
	}
}
