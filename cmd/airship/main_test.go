package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/cloveclovedev/airship/internal/core/config"
)

// defaultHeartbeat holds the default settings of the heartbeat.
var defaultHeartbeat = config.Heartbeat{AliveInterval: config.DefaultAliveInterval}

// backendEnv names the environment variable that makes the test binary run
// the backend instead of the tests. Its value is the stop timeout.
const backendEnv = "AIRSHIP_TEST_RUN_BACKEND"

func TestMain(m *testing.M) {
	if value, ok := os.LookupEnv(backendEnv); ok {
		timeout, err := time.ParseDuration(value)
		if err != nil {
			log.Fatalf("parse %s: %v", backendEnv, err)
		}
		os.Exit(run(os.Args[1:], noEnv, timeout))
	}
	os.Exit(m.Run())
}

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

// maxPortAttempts is the number of ports that retryPortInUse tries.
const maxPortAttempts = 5

// retryPortInUse calls try with a port that pick returns. While try fails
// because the port is in use, it calls try again with a new port from pick, up
// to maxPortAttempts calls in all. It returns the error of the last call.
// A port from freePort is free only when freePort returns, so another process
// can take it before try binds it.
func retryPortInUse(t *testing.T, pick func(*testing.T) int, try func(port int) error) error {
	t.Helper()
	var err error
	for range maxPortAttempts {
		if err = try(pick(t)); !errors.Is(err, syscall.EADDRINUSE) {
			return err
		}
	}
	return err
}

// listenWithSettings writes the settings that settings returns for a free
// port, and calls listen with them and lookupEnv. It tries a new port while
// the port is in use, and fails t on any other error.
func listenWithSettings(t *testing.T, settings func(port int) string, lookupEnv func(string) (string, bool)) (backend, net.Listener) {
	t.Helper()
	var b backend
	var ln net.Listener
	err := retryPortInUse(t, freePort, func(port int) error {
		path := writeSettings(t, settings(port))
		var err error
		b, ln, err = listen([]string{"-config", path}, lookupEnv)
		return err
	})
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	return b, ln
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

func TestRetryPortInUseTriesNewPortAfterTakenPort(t *testing.T) {
	taken, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatalf("listen on a free port: %v", err)
	}
	defer taken.Close()
	var picked []int
	pick := func(t *testing.T) int {
		port := listenPort(t, taken)
		if len(picked) > 0 {
			port = freePort(t)
		}
		picked = append(picked, port)
		return port
	}

	var ln net.Listener
	err = retryPortInUse(t, pick, func(port int) error {
		path := writeSettings(t, "port = "+strconv.Itoa(port)+"\n")
		var err error
		_, ln, err = listen([]string{"-config", path}, noEnv)
		return err
	})
	if err != nil {
		t.Fatalf("retryPortInUse: %v", err)
	}
	defer ln.Close()

	if len(picked) < 2 || picked[0] != listenPort(t, taken) {
		t.Fatalf("picked ports %v, want the taken port first and at least one more", picked)
	}
	if got := listenPort(t, ln); got != picked[len(picked)-1] {
		t.Fatalf("listening on port %d, want the last picked port %d", got, picked[len(picked)-1])
	}
}

func TestLogsPortInUseMatchesBindErrorOfPort(t *testing.T) {
	tests := map[string]struct {
		log  string
		want bool
	}{
		"bind error of the port":     {"2026/12/08 12:23:43 listen on :50914: listen tcp :50914: bind: address already in use\n", true},
		"bind error of another port": {"2026/12/08 12:23:43 listen on :50915: listen tcp :50915: bind: address already in use\n", false},
		"other line with the text":   {"2026/12/08 12:23:43 ping: address already in use\n", false},
		"other error of the port":    {"2026/12/08 12:23:43 listen on :50914: listen tcp :50914: bind: permission denied\n", false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if got := logsPortInUse(tt.log, 50914); got != tt.want {
				t.Fatalf("logsPortInUse(%q) = %v, want %v", tt.log, got, tt.want)
			}
		})
	}
}

func TestRetryPortInUseStopsOnOtherError(t *testing.T) {
	want := errors.New("bad settings")
	calls := 0
	err := retryPortInUse(t, freePort, func(int) error {
		calls++
		return want
	})
	if !errors.Is(err, want) || calls != 1 {
		t.Fatalf("retryPortInUse = %v after %d calls, want %v after 1 call", err, calls, want)
	}
}

func TestRetryPortInUseStopsAfterMaxAttempts(t *testing.T) {
	calls := 0
	err := retryPortInUse(t, freePort, func(int) error {
		calls++
		return fmt.Errorf("listen: %w", syscall.EADDRINUSE)
	})
	if !errors.Is(err, syscall.EADDRINUSE) || calls != maxPortAttempts {
		t.Fatalf("retryPortInUse = %v after %d calls, want address in use after %d calls", err, calls, maxPortAttempts)
	}
}

func TestListenUsesPortOfSettingsFile(t *testing.T) {
	var port int
	var ln net.Listener
	err := retryPortInUse(t, freePort, func(p int) error {
		port = p
		path := writeSettings(t, "port = "+strconv.Itoa(port)+"\n")
		var err error
		_, ln, err = listen([]string{"-config", path}, noEnv)
		return err
	})
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()

	if got := listenPort(t, ln); got != port {
		t.Fatalf("listening on port %d, want %d", got, port)
	}
}

func TestListenUsesPortOfEnvironment(t *testing.T) {
	var port int
	path := writeSettings(t, "port = 1\n")
	lookupEnv := func(key string) (string, bool) {
		if key == "AIRSHIP_PORT" {
			return strconv.Itoa(port), true
		}
		return "", false
	}

	var ln net.Listener
	err := retryPortInUse(t, freePort, func(p int) error {
		port = p
		var err error
		_, ln, err = listen([]string{"-config", path}, lookupEnv)
		return err
	})
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()

	if got := listenPort(t, ln); got != port {
		t.Fatalf("listening on port %d, want %d", got, port)
	}
}

func TestListenIgnoresOtherEnvironmentVariables(t *testing.T) {
	// The deploy still sets the variable of the removed ping key file. Each
	// variable other than the port names a file that does not exist.
	missing := filepath.Join(t.TempDir(), "missing-file")
	lookupEnv := func(key string) (string, bool) {
		if key == config.PortEnv {
			return "", false
		}
		return missing, true
	}

	_, ln := listenWithSettings(t, func(port int) string {
		return "port = " + strconv.Itoa(port) + "\n"
	}, lookupEnv)
	ln.Close()
}

func TestListenStopsOnMissingSettingsFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.toml")

	_, ln, err := listen([]string{"-config", path}, noEnv)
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
			_, ln, err := listen(tt.args, noEnv)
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

	_, ln, err := listen([]string{"-config", path, "extra.toml"}, noEnv)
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
	go func() { done <- serve(context.Background(), ln, newBackend(defaultHeartbeat), stopTimeout) }()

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

func TestServeAnswersNotFoundForPagePaths(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen on a free port: %v", err)
	}
	t.Cleanup(func() { ln.Close() })
	go serve(context.Background(), ln, newBackend(defaultHeartbeat), stopTimeout)

	client := &http.Client{Timeout: 5 * time.Second}
	for _, path := range []string{"/", "/static/clock.js"} {
		resp, err := client.Get("http://" + ln.Addr().String() + path)
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusNotFound {
			t.Errorf("GET %s status = %d, want %d", path, resp.StatusCode, http.StatusNotFound)
		}
	}
}

func TestServeAcceptsScreenConnection(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen on a free port: %v", err)
	}
	t.Cleanup(func() { ln.Close() })
	go serve(context.Background(), ln, newBackend(defaultHeartbeat), stopTimeout)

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

func TestServeSendsBackendTimeToScreen(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen on a free port: %v", err)
	}
	t.Cleanup(func() { ln.Close() })
	done := make(chan error, 1)
	go func() { done <- serve(context.Background(), ln, newBackend(defaultHeartbeat), stopTimeout) }()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	before := time.Now()
	conn, _, err := websocket.Dial(ctx, "ws://"+ln.Addr().String()+"/ws", nil)
	if err != nil {
		t.Fatalf("dial /ws: %v", err)
	}
	defer conn.CloseNow()
	// The hello message comes first.
	if _, _, err := conn.Read(ctx); err != nil {
		t.Fatalf("read the hello message: %v", err)
	}
	typ, data, err := conn.Read(ctx)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	after := time.Now()

	var msg struct {
		Type   string `json:"type"`
		UnixMS int64  `json:"unix_ms"`
	}
	if typ != websocket.MessageText {
		t.Fatalf("message type = %v, want %v", typ, websocket.MessageText)
	}
	if err := json.Unmarshal(data, &msg); err != nil {
		t.Fatalf("decode %q: %v", data, err)
	}
	if msg.Type != "time" {
		t.Fatalf("type = %q, want %q", msg.Type, "time")
	}
	if msg.UnixMS < before.UnixMilli() || msg.UnixMS > after.UnixMilli() {
		t.Fatalf("unix_ms = %d, want between %d and %d", msg.UnixMS, before.UnixMilli(), after.UnixMilli())
	}

	// Close the connection first, so that its handler and its ticker stop
	// before the test ends.
	if err := conn.Close(websocket.StatusNormalClosure, ""); err != nil {
		t.Fatalf("close: %v", err)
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

// waitReady polls /readyz at addr until it returns 200. It fails t when
// stopped delivers the end of the backend, or after a timeout.
func waitReady(t *testing.T, addr string, stopped <-chan error) {
	t.Helper()
	if err := pollReady(addr, stopped); err != nil {
		t.Fatal(err)
	}
}

// errBackendStopped marks the error of pollReady when the backend stopped
// before it was ready.
var errBackendStopped = errors.New("the backend stopped")

// pollReady polls /readyz at addr until it returns 200. It returns an error
// when stopped delivers the end of the backend, or after a timeout.
func pollReady(addr string, stopped <-chan error) error {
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
				return nil
			}
			last = "status " + strconv.Itoa(resp.StatusCode)
		}
		select {
		case err := <-stopped:
			return fmt.Errorf("%w with %v before GET /readyz returned %d; last %s", errBackendStopped, err, http.StatusOK, last)
		default:
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("GET /readyz did not return %d before the timeout; last %s", http.StatusOK, last)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestBackendAcceptsScreenConnectionOnceReady(t *testing.T) {
	_, ln := listenWithSettings(t, func(port int) string {
		return "port = " + strconv.Itoa(port) + "\n"
	}, noEnv)
	t.Cleanup(func() { ln.Close() })
	serveDone := make(chan error, 1)
	go func() { serveDone <- serve(context.Background(), ln, newBackend(defaultHeartbeat), stopTimeout) }()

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

func TestBackendSendsHelloWithAliveIntervalOfSettings(t *testing.T) {
	b, ln := listenWithSettings(t, func(port int) string {
		return "port = " + strconv.Itoa(port) + "\n[heartbeat]\nalive_interval = \"7s\"\n"
	}, noEnv)
	t.Cleanup(func() { ln.Close() })
	serveDone := make(chan error, 1)
	go func() { serveDone <- serve(context.Background(), ln, b, stopTimeout) }()

	addr := net.JoinHostPort("127.0.0.1", strconv.Itoa(listenPort(t, ln)))
	waitReady(t, addr, serveDone)
	conn := dialScreen(t, addr)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	typ, data, err := conn.Read(ctx)
	if err != nil {
		t.Fatalf("read the first message: %v", err)
	}
	const want = `{"type":"hello","alive_interval_ms":7000}`
	if typ != websocket.MessageText || string(data) != want {
		t.Fatalf("first message = %v %s, want text %s", typ, data, want)
	}

	// Close the connection first, so that its handler and its ticker stop
	// before the test ends.
	if err := conn.Close(websocket.StatusNormalClosure, ""); err != nil {
		t.Fatalf("close: %v", err)
	}
	ln.Close()
	select {
	case err := <-serveDone:
		if err != nil && !errors.Is(err, net.ErrClosed) {
			t.Fatalf("serve returned %v, want a closed listener error", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("serve did not return after the listener was closed")
	}
}

func TestListenStopsOnBadHeartbeatSetting(t *testing.T) {
	tests := map[string]struct {
		heartbeat string
		key       string
	}{
		"interval": {`alive_interval = "0s"`, "heartbeat.alive_interval"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			path := writeSettings(t, "port = "+strconv.Itoa(freePort(t))+"\n[heartbeat]\n"+tt.heartbeat+"\n")

			_, ln, err := listen([]string{"-config", path}, noEnv)
			if err == nil {
				ln.Close()
				t.Fatal("listen returned no error")
			}
			for _, name := range []string{path, tt.key} {
				if !strings.Contains(err.Error(), name) {
					t.Fatalf("listen error %q does not name %s", err, name)
				}
			}
		})
	}
}

// startBackend runs the backend as a process of the test binary, with the
// stop timeout stopTimeout, and waits until it is ready. It returns the
// address of the backend, the process, and a channel that receives the
// result of the process.
func startBackend(t *testing.T, stopTimeout time.Duration) (string, *os.Process, <-chan error) {
	t.Helper()
	return startBackendWithSettings(t, stopTimeout, "")
}

// startBackendWithSettings is startBackend with the settings after the port
// in settings.
func startBackendWithSettings(t *testing.T, stopTimeout time.Duration, settings string) (string, *os.Process, <-chan error) {
	t.Helper()
	var addr string
	var process *os.Process
	var exited chan error
	err := retryPortInUse(t, freePort, func(port int) error {
		path := writeSettings(t, "port = "+strconv.Itoa(port)+"\n"+settings)

		cmd := exec.Command(os.Args[0], "-config", path)
		cmd.Env = append(os.Environ(), backendEnv+"="+stopTimeout.String())
		// Keep a copy of the log until the backend is ready, to see why
		// the backend stopped.
		stderr := &startLog{}
		cmd.Stderr = io.MultiWriter(os.Stderr, stderr)
		if err := cmd.Start(); err != nil {
			t.Fatalf("start the backend: %v", err)
		}
		exited = make(chan error, 1)
		go func() { exited <- cmd.Wait() }()
		t.Cleanup(func() { cmd.Process.Kill() })

		addr = net.JoinHostPort("127.0.0.1", strconv.Itoa(port))
		process = cmd.Process
		err := pollReady(addr, exited)
		if err == nil {
			stderr.stop()
			return nil
		}
		if errors.Is(err, errBackendStopped) && logsPortInUse(stderr.String(), port) {
			return fmt.Errorf("%v: %w", err, syscall.EADDRINUSE)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return addr, process, exited
}

// logsPortInUse reports whether log holds the error of listen for port with
// the cause "address already in use".
func logsPortInUse(log string, port int) bool {
	prefix := "listen on :" + strconv.Itoa(port) + ": "
	for _, line := range strings.Split(log, "\n") {
		if strings.Contains(line, prefix) && strings.HasSuffix(line, syscall.EADDRINUSE.Error()) {
			return true
		}
	}
	return false
}

// startLog keeps the log lines that it receives until stop is called.
type startLog struct {
	mu      sync.Mutex
	buf     bytes.Buffer
	stopped bool
}

func (l *startLog) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.stopped {
		l.buf.Write(p)
	}
	return len(p), nil
}

// stop drops the kept log, and keeps no more lines.
func (l *startLog) stop() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.stopped = true
	l.buf = bytes.Buffer{}
}

func (l *startLog) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.buf.String()
}

// dialScreen opens a screen connection to the backend at addr.
func dialScreen(t *testing.T, addr string) *websocket.Conn {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conn, _, err := websocket.Dial(ctx, "ws://"+addr+"/ws", nil)
	if err != nil {
		t.Fatalf("dial /ws: %v", err)
	}
	t.Cleanup(func() { conn.CloseNow() })
	return conn
}

// readScreenClose reads from conn in the background, drops each message,
// and sends the error of the first failed read, which a close of the
// backend ends.
func readScreenClose(conn *websocket.Conn) <-chan error {
	read := make(chan error, 1)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		for {
			if _, _, err := conn.Read(ctx); err != nil {
				read <- err
				return
			}
		}
	}()
	return read
}

// expectGoingAway fails when read does not deliver a WebSocket close with
// the status going away within wait.
func expectGoingAway(t *testing.T, read <-chan error, wait time.Duration) {
	t.Helper()
	select {
	case err := <-read:
		if got := websocket.CloseStatus(err); got != websocket.StatusGoingAway {
			t.Fatalf("read error = %v, want a close with status %v", err, websocket.StatusGoingAway)
		}
	case <-time.After(wait):
		t.Fatalf("the client read no close within %v", wait)
	}
}

// signalBackend sends sig to the backend process.
func signalBackend(t *testing.T, process *os.Process, sig os.Signal) {
	t.Helper()
	if err := process.Signal(sig); err != nil {
		t.Fatalf("send %v: %v", sig, err)
	}
}

// expectExitZero fails when the backend does not end with status 0 within
// wait.
func expectExitZero(t *testing.T, exited <-chan error, wait time.Duration) {
	t.Helper()
	select {
	case err := <-exited:
		if err != nil {
			t.Fatalf("the backend ended with %v, want status 0", err)
		}
	case <-time.After(wait):
		t.Fatalf("the backend did not end within %v", wait)
	}
}

func TestBackendClosesScreenConnectionOnSignal(t *testing.T) {
	for _, sig := range []os.Signal{syscall.SIGTERM, syscall.SIGINT} {
		t.Run(sig.String(), func(t *testing.T) {
			addr, process, exited := startBackend(t, stopTimeout)
			read := readScreenClose(dialScreen(t, addr))

			signalBackend(t, process, sig)

			expectGoingAway(t, read, 10*time.Second)
			expectExitZero(t, exited, 10*time.Second)
		})
	}
}

func TestBackendStopsOnSignalWithNoScreenConnection(t *testing.T) {
	_, process, exited := startBackend(t, stopTimeout)

	signalBackend(t, process, syscall.SIGTERM)

	expectExitZero(t, exited, 10*time.Second)
}

func TestBackendStopsWhenScreenDoesNotAnswerClose(t *testing.T) {
	const limit = 300 * time.Millisecond
	addr, process, exited := startBackend(t, limit)
	// The client never reads, so it never answers the close.
	dialScreen(t, addr)

	signalBackend(t, process, syscall.SIGTERM)

	// The library waits up to 5 seconds for an answer, so an end well before
	// that comes from the stop timeout.
	expectExitZero(t, exited, 3*time.Second)
}

func TestBackendClosesScreenConnectionBesideSlowPlainConnection(t *testing.T) {
	const limit = 2 * time.Second
	addr, process, exited := startBackend(t, limit)
	// A plain connection that sends no request. Shutdown waits for it until
	// the limit.
	plain, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatalf("dial a plain connection: %v", err)
	}
	t.Cleanup(func() { plain.Close() })
	read := readScreenClose(dialScreen(t, addr))

	signalBackend(t, process, syscall.SIGTERM)

	// The close comes before the limit, while Shutdown still waits.
	expectGoingAway(t, read, limit/2)
	expectExitZero(t, exited, 10*time.Second)
}

func TestBackendEndsAtOnceOnSecondSignal(t *testing.T) {
	addr, process, exited := startBackend(t, stopTimeout)
	// The client never reads, so the stop waits for the limit.
	dialScreen(t, addr)

	signalBackend(t, process, syscall.SIGTERM)
	time.Sleep(500 * time.Millisecond)
	signalBackend(t, process, syscall.SIGINT)

	select {
	case err := <-exited:
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) {
			t.Fatalf("the backend ended with %v, want an end by the second signal", err)
		}
		status, ok := exitErr.Sys().(syscall.WaitStatus)
		if !ok || !status.Signaled() || status.Signal() != syscall.SIGINT {
			t.Fatalf("the backend ended with %v, want an end by %v", err, syscall.SIGINT)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the backend did not end at once on the second signal")
	}
}
