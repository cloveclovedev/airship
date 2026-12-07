// Command airship runs the airship backend.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/cloveclovedev/airship/internal/core/config"
	"github.com/cloveclovedev/airship/internal/health"
	"github.com/cloveclovedev/airship/internal/heartbeat"
	"github.com/cloveclovedev/airship/internal/kiosk"
	"github.com/cloveclovedev/airship/internal/platform/healthchecks"
	"github.com/cloveclovedev/airship/internal/screen"
)

// errBadFlags reports flags that the flag package has already printed, with the usage.
var errBadFlags = errors.New("bad flags")

// stopTimeout limits the stop after a termination signal, so that the
// process always ends.
const stopTimeout = 5 * time.Second

// ticker is a time.Ticker as a screen.Ticker.
type ticker struct {
	t *time.Ticker
}

// newTicker returns a ticker that ticks at each interval d.
func newTicker(d time.Duration) screen.Ticker {
	return ticker{t: time.NewTicker(d)}
}

// Chan returns the channel of the ticks.
func (t ticker) Chan() <-chan time.Time {
	return t.t.C
}

// Stop stops the ticks.
func (t ticker) Stop() {
	t.t.Stop()
}

func main() {
	os.Exit(run(os.Args[1:], os.LookupEnv, stopTimeout))
}

// run runs the backend until SIGTERM or SIGINT, and returns the exit status.
// After the signal, the stop takes at most stopTimeout.
func run(args []string, lookupEnv func(string) (string, bool), stopTimeout time.Duration) int {
	cfg, ln, err := listen(args, lookupEnv)
	switch {
	case errors.Is(err, flag.ErrHelp):
		return 0
	case errors.Is(err, errBadFlags):
		return 2
	case err != nil:
		log.Print(err)
		return 1
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()
	// After the first signal, a second signal ends the process at once.
	context.AfterFunc(ctx, stop)
	log.Printf("listening on %s", ln.Addr())
	if err := serve(ctx, ln, cfg.Heartbeat, stopTimeout); err != nil {
		log.Print(err)
		return 1
	}
	return 0
}

// listen reads the settings that the flags in args name, builds the client of
// Healthchecks.io when the settings name a ping key file, then listens on the
// port of the settings. It returns the settings and the listener.
func listen(args []string, lookupEnv func(string) (string, bool)) (config.Config, net.Listener, error) {
	fs := flag.NewFlagSet("airship", flag.ContinueOnError)
	configPath := fs.String("config", "config/airship.toml", "path of the settings file")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return config.Config{}, nil, err
		}
		return config.Config{}, nil, errBadFlags
	}
	if fs.NArg() > 0 {
		return config.Config{}, nil, fmt.Errorf("unexpected arguments %q: name the settings file with -config", fs.Args())
	}

	cfg, err := config.Load(*configPath, lookupEnv)
	if err != nil {
		return config.Config{}, nil, err
	}
	// The ping loop of the screen heartbeat will use the client. Until then,
	// the start builds it only to check the ping key file.
	if _, err := newPinger(cfg.Healthchecks, log.Printf); err != nil {
		return config.Config{}, nil, err
	}

	addr := net.JoinHostPort("", strconv.Itoa(cfg.Port))
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return config.Config{}, nil, fmt.Errorf("listen on %s: %w", addr, err)
	}
	return cfg, ln, nil
}

// newPinger returns the client of Healthchecks.io for the settings hc, or nil
// when hc names no ping key file. It logs with logf whether pings are on,
// with the slug only. The error never holds the ping key.
func newPinger(hc config.Healthchecks, logf func(format string, args ...any)) (*healthchecks.Client, error) {
	if hc.PingKeyFile == "" {
		logf("healthchecks pings are off: no ping key file")
		return nil, nil
	}
	key, err := healthchecks.ReadPingKey(hc.PingKeyFile)
	if err != nil {
		return nil, err
	}
	client, err := healthchecks.New(hc.PingURL, key, hc.Slug)
	if err != nil {
		return nil, err
	}
	logf("healthchecks pings are on for the check %q", hc.Slug)
	return client, nil
}

// serve wires the handlers and serves HTTP on ln until ctx ends or ln is
// closed. The caller has read the settings hb and opened ln.
//
// When ctx ends, serve stops the HTTP server, closes every screen
// connection, and returns nil. The stop takes at most stopTimeout.
func serve(ctx context.Context, ln net.Listener, hb config.Heartbeat, stopTimeout time.Duration) error {
	mux := http.NewServeMux()
	healthHandler := health.NewHandler()
	healthHandler.Register(mux)
	kiosk.NewHandler().Register(mux)
	tracker := heartbeat.NewTracker(time.Now, hb.MaxAliveAge)
	screenHandler := screen.NewHandler(time.Now, newTicker, hb.AliveInterval, tracker)
	screenHandler.Register(mux)

	srv := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}
	// The settings are read, ln is open, and every route is on mux. The
	// server answers /readyz only once Serve runs, so a 200 from /readyz
	// means that /ws accepts connections too.
	healthHandler.SetReady()
	served := make(chan error, 1)
	go func() { served <- srv.Serve(ln) }()

	select {
	case err := <-served:
		return err
	case <-ctx.Done():
	}

	log.Print("stopping")
	stopCtx, cancel := context.WithTimeout(context.Background(), stopTimeout)
	defer cancel()
	// Shutdown closes ln first, then runs this function, and then waits for
	// the plain HTTP requests. So a slow plain request takes no time from
	// the close of the screen connections.
	screenClosed := make(chan struct{})
	srv.RegisterOnShutdown(func() {
		defer close(screenClosed)
		_ = screenHandler.Close(stopCtx)
	})
	if err := srv.Shutdown(stopCtx); err != nil {
		log.Printf("stop the HTTP server: %v", err)
		srv.Close()
	}
	<-screenClosed
	// Shutdown has returned, so each connection that a screen opened during
	// the stop is hijacked now. This Close also waits for those connections.
	if err := screenHandler.Close(stopCtx); err != nil {
		log.Printf("close the screen connections: %v", err)
	}
	log.Print("stopped")
	return nil
}
