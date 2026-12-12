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
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/cloveclovedev/airship/internal/core/config"
	"github.com/cloveclovedev/airship/internal/heartbeat"
	"github.com/cloveclovedev/airship/internal/screen"
)

// defaultHeartbeat holds the default settings of the alive reports.
var defaultHeartbeat = config.Heartbeat{
	AliveInterval: config.DefaultAliveInterval,
	MaxAliveAge:   config.DefaultMaxAliveAge,
	PingInterval:  config.DefaultPingInterval,
}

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
	go func() { done <- serve(context.Background(), ln, newBackend(defaultHeartbeat, nil), stopTimeout) }()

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
	go serve(context.Background(), ln, newBackend(defaultHeartbeat, nil), stopTimeout)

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
	go serve(context.Background(), ln, newBackend(defaultHeartbeat, nil), stopTimeout)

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
	go func() { done <- serve(context.Background(), ln, newBackend(defaultHeartbeat, nil), stopTimeout) }()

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
	go func() { serveDone <- serve(context.Background(), ln, newBackend(defaultHeartbeat, nil), stopTimeout) }()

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
		return "port = " + strconv.Itoa(port) + "\n[heartbeat]\nalive_interval = \"7s\"\nmax_alive_age = \"21s\"\n"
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
		"interval":    {`alive_interval = "0s"`, "heartbeat.alive_interval"},
		"maximum age": {`max_alive_age = "5s"`, "heartbeat.max_alive_age"},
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

// testPingKey is a made-up ping key. No test sends a request to Healthchecks.io.
const testPingKey = "example-ping-key"

// writePingKey writes content to a ping key file and returns its path.
func writePingKey(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "healthchecks-key")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write ping key file: %v", err)
	}
	return path
}

// logLines returns a log function that keeps each line in lines.
func logLines(lines *[]string) func(string, ...any) {
	return func(format string, args ...any) {
		*lines = append(*lines, fmt.Sprintf(format, args...))
	}
}

func TestNewPingerWithNoPingKeyFileBuildsNoClient(t *testing.T) {
	var lines []string
	hc := config.Healthchecks{PingURL: config.DefaultPingURL, Slug: config.DefaultSlug}

	client, err := newPinger(hc, logLines(&lines))
	if err != nil {
		t.Fatalf("newPinger: %v", err)
	}
	if client != nil {
		t.Fatal("newPinger built a client with no ping key file")
	}
	if len(lines) != 1 || !strings.Contains(lines[0], "off") {
		t.Fatalf("log lines = %q, want one line that says pings are off", lines)
	}
}

func TestNewPingerWithEmptyPingKeyFileBuildsNoClient(t *testing.T) {
	for name, content := range map[string]string{
		"empty":            "",
		"only white space": " \n\t\r\n",
	} {
		t.Run(name, func(t *testing.T) {
			var lines []string
			hc := config.Healthchecks{PingURL: config.DefaultPingURL, Slug: config.DefaultSlug, PingKeyFile: writePingKey(t, content)}

			client, err := newPinger(hc, logLines(&lines))
			if err != nil {
				t.Fatalf("newPinger: %v", err)
			}
			if client != nil {
				t.Fatal("newPinger built a client with an empty ping key file")
			}
			if len(lines) != 1 || !strings.Contains(lines[0], "off") || !strings.Contains(lines[0], "no key") {
				t.Fatalf("log lines = %q, want one line that says pings are off because the file holds no key", lines)
			}
		})
	}
}

func TestNewPingerWithPingKeyFileBuildsClient(t *testing.T) {
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
	}))
	defer srv.Close()
	var lines []string
	hc := config.Healthchecks{PingURL: srv.URL, Slug: "airship", PingKeyFile: writePingKey(t, testPingKey+"\n")}

	client, err := newPinger(hc, logLines(&lines))
	if err != nil {
		t.Fatalf("newPinger: %v", err)
	}
	if client == nil {
		t.Fatal("newPinger built no client")
	}
	if len(lines) != 1 || !strings.Contains(lines[0], "on") || !strings.Contains(lines[0], `"airship"`) {
		t.Fatalf("log lines = %q, want one line that says pings are on for the slug", lines)
	}
	for _, secret := range []string{testPingKey, srv.URL, hc.PingKeyFile} {
		if strings.Contains(lines[0], secret) {
			t.Fatalf("log line %q holds %q", lines[0], secret)
		}
	}
	if err := client.Ping(context.Background()); err != nil {
		t.Fatalf("Ping: %v", err)
	}
	if want := "/" + testPingKey + "/airship"; len(paths) != 1 || paths[0] != want {
		t.Fatalf("paths = %q, want [%q]", paths, want)
	}
}

func TestListenStopsOnBadPingKeyFile(t *testing.T) {
	tests := map[string]struct {
		path func(t *testing.T) string
		key  string
	}{
		"missing": {path: func(t *testing.T) string { return filepath.Join(t.TempDir(), "missing") }},
		"space inside": {
			path: func(t *testing.T) string { return writePingKey(t, "made-up-alpha made-up-beta\n") },
			key:  "made-up-alpha",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			keyPath := tt.path(t)
			path := writeSettings(t, "port = "+strconv.Itoa(freePort(t))+"\n")
			lookupEnv := func(key string) (string, bool) {
				if key == config.PingKeyFileEnv {
					return keyPath, true
				}
				return "", false
			}

			_, ln, err := listen([]string{"-config", path}, lookupEnv)
			if err == nil {
				ln.Close()
				t.Fatal("listen returned no error")
			}
			if !strings.Contains(err.Error(), keyPath) {
				t.Fatalf("listen error %q does not name the path %s", err, keyPath)
			}
			if tt.key != "" && strings.Contains(err.Error(), tt.key) {
				t.Fatalf("listen error %q holds the key", err)
			}
		})
	}
}

func TestListenStopsOnBadHealthchecksSetting(t *testing.T) {
	tests := map[string]struct {
		table string
		key   string
	}{
		"ping URL":                   {`ping_url = "hc-ping.com"`, "healthchecks.ping_url"},
		"empty slug with a key file": {"slug = \"\"\nping_key_file = \"/from/file\"", "healthchecks.slug"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			path := writeSettings(t, "port = "+strconv.Itoa(freePort(t))+"\n[healthchecks]\n"+tt.table+"\n")

			_, ln, err := listen([]string{"-config", path}, noEnv)
			if err == nil {
				ln.Close()
				t.Fatal("listen returned no error")
			}
			if !strings.Contains(err.Error(), tt.key) {
				t.Fatalf("listen error %q does not name %s", err, tt.key)
			}
		})
	}
}

// fakeClock is a clock that moves only when a test advances it.
type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

// newFakeClock returns a fakeClock at a fixed time.
func newFakeClock() *fakeClock {
	return &fakeClock{now: time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)}
}

// Now returns the time of the clock.
func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

// Advance moves the clock forward by d.
func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

// fakeTicker ticks only when a test sends on c.
type fakeTicker struct {
	c chan time.Time
}

// Chan returns the channel of the ticks.
func (t fakeTicker) Chan() <-chan time.Time { return t.c }

// Stop does nothing.
func (t fakeTicker) Stop() {}

// fakeHealthchecks is a fake Healthchecks.io. It sends the path of each
// request to pings, and answers with status.
type fakeHealthchecks struct {
	srv    *httptest.Server
	pings  chan string
	status atomic.Int32
}

// newFakeHealthchecks starts a fakeHealthchecks that answers 200 OK.
func newFakeHealthchecks(t *testing.T) *fakeHealthchecks {
	t.Helper()
	f := &fakeHealthchecks{pings: make(chan string, 100)}
	f.status.Store(http.StatusOK)
	f.srv = httptest.NewServer(http.HandlerFunc(f.serveHTTP))
	t.Cleanup(func() { f.srv.Close() })
	return f
}

// serveHTTP records the request and answers with the status of f.
func (f *fakeHealthchecks) serveHTTP(w http.ResponseWriter, r *http.Request) {
	f.pings <- r.URL.Path
	w.WriteHeader(int(f.status.Load()))
	_, _ = w.Write([]byte("OK"))
}

// restart starts the closed server of f again, on the same address.
func (f *fakeHealthchecks) restart(t *testing.T) {
	t.Helper()
	ln, err := net.Listen("tcp", f.srv.Listener.Addr().String())
	if err != nil {
		t.Fatalf("listen on the address of the fake again: %v", err)
	}
	srv := httptest.NewUnstartedServer(http.HandlerFunc(f.serveHTTP))
	srv.Listener.Close()
	srv.Listener = ln
	srv.Start()
	f.srv = srv
}

// expectPing fails when the fake receives no ping of the made-up key and
// the slug "airship" within a timeout.
func (f *fakeHealthchecks) expectPing(t *testing.T) {
	t.Helper()
	select {
	case path := <-f.pings:
		if want := "/" + testPingKey + "/airship"; path != want {
			t.Fatalf("ping path = %q, want %q", path, want)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the fake Healthchecks.io received no ping")
	}
}

// expectNoPing fails when the fake has received a request.
func (f *fakeHealthchecks) expectNoPing(t *testing.T) {
	t.Helper()
	select {
	case path := <-f.pings:
		t.Fatalf("the fake Healthchecks.io received %q, want no request", path)
	default:
	}
}

// pingBackend is a backend that serve runs in the test, with a fake clock
// and a fake ticker of the pings.
type pingBackend struct {
	addr    string
	clock   *fakeClock
	tracker *heartbeat.Tracker
	// recorded receives a value after the tracker records each alive report.
	recorded chan struct{}
	// pingTickers receives the ticker of the pings when serve creates it.
	pingTickers chan fakeTicker
	pingTicker  *fakeTicker

	mu    sync.Mutex
	lines []string
	// failed receives each log line of the ping loop.
	failed chan string

	cancel func()
	done   chan error
}

// startPingBackend reads settings that point the pings to fake, with a ping
// key file of the made-up key when withKey is true, and runs serve until the
// test calls stop.
func startPingBackend(t *testing.T, fake *fakeHealthchecks, withKey bool) *pingBackend {
	t.Helper()
	if !withKey {
		return startPingBackendWithEnv(t, fake, noEnv)
	}
	return startPingBackendWithKeyFile(t, fake, testPingKey+"\n")
}

// startPingBackendWithKeyFile is startPingBackend with a ping key file that
// holds content.
func startPingBackendWithKeyFile(t *testing.T, fake *fakeHealthchecks, content string) *pingBackend {
	t.Helper()
	keyPath := writePingKey(t, content)
	return startPingBackendWithEnv(t, fake, func(key string) (string, bool) {
		if key == config.PingKeyFileEnv {
			return keyPath, true
		}
		return "", false
	})
}

// startPingBackendWithEnv is startPingBackend with the environment that
// lookupEnv sees.
func startPingBackendWithEnv(t *testing.T, fake *fakeHealthchecks, lookupEnv func(string) (string, bool)) *pingBackend {
	t.Helper()
	b, ln := listenWithSettings(t, func(port int) string {
		return fmt.Sprintf("port = %d\n[healthchecks]\nping_url = %q\n", port, fake.srv.URL)
	}, lookupEnv)
	t.Cleanup(func() { ln.Close() })

	p := &pingBackend{
		addr:        net.JoinHostPort("127.0.0.1", strconv.Itoa(listenPort(t, ln))),
		clock:       newFakeClock(),
		recorded:    make(chan struct{}, 16),
		pingTickers: make(chan fakeTicker, 1),
		failed:      make(chan string, 100),
		done:        make(chan error, 1),
	}
	p.tracker = heartbeat.NewTracker(p.clock.Now, b.heartbeat.MaxAliveAge)
	b.tracker = p.tracker
	b.recorder = signalingTracker{Tracker: p.tracker, recorded: p.recorded}
	b.newTicker = func(d time.Duration) screen.Ticker {
		ft := fakeTicker{c: make(chan time.Time)}
		if d == b.heartbeat.PingInterval {
			p.pingTickers <- ft
		}
		return ft
	}
	b.logf = func(format string, args ...any) {
		line := fmt.Sprintf(format, args...)
		p.mu.Lock()
		p.lines = append(p.lines, line)
		p.mu.Unlock()
		p.failed <- line
	}
	ctx, cancel := context.WithCancel(context.Background())
	p.cancel = cancel
	go func() { p.done <- serve(ctx, ln, b, stopTimeout) }()
	t.Cleanup(cancel)
	return p
}

// tick passes one ping interval: the ping loop receives one tick.
func (p *pingBackend) tick(t *testing.T) {
	t.Helper()
	if p.pingTicker == nil {
		select {
		case ft := <-p.pingTickers:
			p.pingTicker = &ft
		case <-time.After(5 * time.Second):
			t.Fatal("serve created no ticker of the pings")
		}
	}
	select {
	case p.pingTicker.c <- p.clock.Now():
	case <-time.After(5 * time.Second):
		t.Fatal("the ping loop did not take the tick")
	}
}

// stop ends serve as a termination signal does, and waits until it returns
// nil. Then the ping loop has ended.
func (p *pingBackend) stop(t *testing.T) {
	t.Helper()
	p.cancel()
	select {
	case err := <-p.done:
		if err != nil {
			t.Fatalf("serve returned %v, want nil", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("serve did not return after the context ended")
	}
}

// logLinesHold fails when a log line of the ping loop holds a secret.
func (p *pingBackend) logLinesHold(t *testing.T, secrets ...string) {
	t.Helper()
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, line := range p.lines {
		for _, secret := range secrets {
			if strings.Contains(line, secret) {
				t.Fatalf("log line %q holds %q", line, secret)
			}
		}
	}
}

// signalingTracker passes each alive report to a heartbeat.Tracker, then
// sends a value on recorded.
type signalingTracker struct {
	*heartbeat.Tracker
	recorded chan<- struct{}
}

// RecordAlive records the report in the Tracker, then sends a value on
// recorded.
func (s signalingTracker) RecordAlive() {
	s.Tracker.RecordAlive()
	s.recorded <- struct{}{}
}

// sendAlive sends the alive report on conn, and waits until the tracker has
// recorded it. The clock stands still, so the tracker answers alive until
// the test advances the clock.
func (p *pingBackend) sendAlive(t *testing.T, conn *websocket.Conn) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := conn.Write(ctx, websocket.MessageText, []byte(`{"type":"alive"}`)); err != nil {
		t.Fatalf("send alive: %v", err)
	}
	select {
	case <-p.recorded:
		if !p.tracker.Alive() {
			t.Fatal("the tracker does not answer alive after the alive report")
		}
	case <-ctx.Done():
		t.Fatal("the backend did not record the alive report")
	}
}

// expectOpen fails when the reader read has seen the end of its connection.
func expectOpen(t *testing.T, read <-chan error) {
	t.Helper()
	select {
	case err := <-read:
		t.Fatalf("the screen connection ended with %v, want it open", err)
	default:
	}
}

func TestBackendPingsEachIntervalWhileScreenReportsAlive(t *testing.T) {
	fake := newFakeHealthchecks(t)
	p := startPingBackend(t, fake, true)
	conn := dialScreen(t, p.addr)
	read := readScreenClose(conn)

	for range 3 {
		p.clock.Advance(config.DefaultPingInterval)
		for range config.DefaultPingInterval / config.DefaultAliveInterval {
			p.sendAlive(t, conn)
		}
		p.tick(t)
		fake.expectPing(t)
	}

	expectOpen(t, read)
	p.stop(t)
	fake.expectNoPing(t)
}

func TestBackendStopsPingsWhenReportsStop(t *testing.T) {
	fake := newFakeHealthchecks(t)
	p := startPingBackend(t, fake, true)
	conn := dialScreen(t, p.addr)
	read := readScreenClose(conn)
	p.sendAlive(t, conn)
	p.tick(t)
	fake.expectPing(t)

	// The reports stop, and the connection stays open.
	p.clock.Advance(config.DefaultMaxAliveAge + time.Second)
	for range 3 {
		p.tick(t)
	}

	expectOpen(t, read)
	p.stop(t)
	fake.expectNoPing(t)
}

func TestBackendSendsNoPingWithNoPingKeyFile(t *testing.T) {
	fake := newFakeHealthchecks(t)
	p := startPingBackend(t, fake, false)
	conn := dialScreen(t, p.addr)
	read := readScreenClose(conn)

	for range 3 {
		p.sendAlive(t, conn)
	}

	expectOpen(t, read)
	p.stop(t)
	select {
	case <-p.pingTickers:
		t.Fatal("serve started the ping loop with no ping key file")
	default:
	}
	fake.expectNoPing(t)
}

func TestBackendSendsNoPingWithEmptyPingKeyFile(t *testing.T) {
	for name, content := range map[string]string{
		"empty":            "",
		"only white space": " \n\t\r\n",
	} {
		t.Run(name, func(t *testing.T) {
			fake := newFakeHealthchecks(t)
			p := startPingBackendWithKeyFile(t, fake, content)
			waitReady(t, p.addr, p.done)
			conn := dialScreen(t, p.addr)
			read := readScreenClose(conn)

			for range 3 {
				p.sendAlive(t, conn)
			}

			expectOpen(t, read)
			p.stop(t)
			select {
			case <-p.pingTickers:
				t.Fatal("serve started the ping loop with an empty ping key file")
			default:
			}
			fake.expectNoPing(t)
		})
	}
}

func TestBackendSendsNoPingBeforeFirstAliveReport(t *testing.T) {
	fake := newFakeHealthchecks(t)
	p := startPingBackend(t, fake, true)
	read := readScreenClose(dialScreen(t, p.addr))

	for range 3 {
		p.tick(t)
	}

	expectOpen(t, read)
	p.stop(t)
	fake.expectNoPing(t)
}

func TestBackendPingsWhileOneOfTwoScreensReports(t *testing.T) {
	fake := newFakeHealthchecks(t)
	p := startPingBackend(t, fake, true)
	first := dialScreen(t, p.addr)
	second := dialScreen(t, p.addr)
	readFirst := readScreenClose(first)
	readSecond := readScreenClose(second)

	// Only the first screen reports.
	p.sendAlive(t, first)
	p.tick(t)
	fake.expectPing(t)
	// Only the second screen reports.
	p.clock.Advance(config.DefaultPingInterval)
	p.sendAlive(t, second)
	p.tick(t)
	fake.expectPing(t)

	expectOpen(t, readFirst)
	expectOpen(t, readSecond)
	p.stop(t)
	fake.expectNoPing(t)
}

func TestBackendContinuesAfterFailedPing(t *testing.T) {
	tests := map[string]struct {
		fail    func(t *testing.T, fake *fakeHealthchecks)
		recover func(t *testing.T, fake *fakeHealthchecks)
		reached bool
	}{
		"status 500": {
			fail:    func(t *testing.T, fake *fakeHealthchecks) { fake.status.Store(http.StatusInternalServerError) },
			recover: func(t *testing.T, fake *fakeHealthchecks) { fake.status.Store(http.StatusOK) },
			reached: true,
		},
		"closed": {
			fail:    func(t *testing.T, fake *fakeHealthchecks) { fake.srv.Close() },
			recover: func(t *testing.T, fake *fakeHealthchecks) { fake.restart(t) },
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			fake := newFakeHealthchecks(t)
			addr := fake.srv.Listener.Addr().String()
			url := fake.srv.URL
			p := startPingBackend(t, fake, true)
			conn := dialScreen(t, p.addr)
			read := readScreenClose(conn)
			p.sendAlive(t, conn)

			tt.fail(t, fake)
			p.tick(t)
			if tt.reached {
				fake.expectPing(t)
			}
			select {
			case <-p.failed:
			case <-time.After(5 * time.Second):
				t.Fatal("the backend logged no failed ping")
			}
			tt.recover(t, fake)
			p.tick(t)
			fake.expectPing(t)

			expectOpen(t, read)
			p.logLinesHold(t, testPingKey, url, addr)
			p.stop(t)
		})
	}
}

func TestBackendEndsPingLoopOnSignal(t *testing.T) {
	started := make(chan struct{}, 10)
	release := make(chan struct{})
	// The fake answers no ping, so a ping is in flight at the signal.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started <- struct{}{}
		select {
		case <-r.Context().Done():
		case <-release:
		}
	}))
	t.Cleanup(srv.Close)
	t.Cleanup(func() { close(release) })
	settings := fmt.Sprintf("[heartbeat]\nping_interval = \"10ms\"\n[healthchecks]\nping_url = %q\nping_key_file = %q\n",
		srv.URL, writePingKey(t, testPingKey+"\n"))
	addr, process, exited := startBackendWithSettings(t, stopTimeout, settings)
	conn := dialScreen(t, addr)
	read := readScreenClose(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := conn.Write(ctx, websocket.MessageText, []byte(`{"type":"alive"}`)); err != nil {
		t.Fatalf("send alive: %v", err)
	}
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("the fake Healthchecks.io received no ping")
	}

	signalBackend(t, process, syscall.SIGTERM)

	expectGoingAway(t, read, 10*time.Second)
	// A ping loop that did not end would hold the stop until stopTimeout.
	expectExitZero(t, exited, stopTimeout/2)
}
