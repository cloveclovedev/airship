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

// backend holds the dependencies of serve.
type backend struct {
	// heartbeat holds the settings of the heartbeat of the screen.
	heartbeat config.Heartbeat
	// newTicker returns a ticker that ticks at each interval d.
	newTicker func(d time.Duration) screen.Ticker
}

// newBackend returns the dependencies of serve for the settings hb, with
// the tickers of the system.
func newBackend(hb config.Heartbeat) backend {
	return backend{
		heartbeat: hb,
		newTicker: newTicker,
	}
}

func main() {
	os.Exit(run(os.Args[1:], os.LookupEnv, stopTimeout))
}

// run runs the backend until SIGTERM or SIGINT, and returns the exit status.
// After the signal, the stop takes at most stopTimeout.
func run(args []string, lookupEnv func(string) (string, bool), stopTimeout time.Duration) int {
	b, ln, err := listen(args, lookupEnv)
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
	if err := serve(ctx, ln, b, stopTimeout); err != nil {
		log.Print(err)
		return 1
	}
	return 0
}

// listen reads the settings that the flags in args name, then listens on the
// port of the settings. It returns the dependencies of serve
// and the listener.
func listen(args []string, lookupEnv func(string) (string, bool)) (backend, net.Listener, error) {
	fs := flag.NewFlagSet("airship", flag.ContinueOnError)
	configPath := fs.String("config", "config/airship.toml", "path of the settings file")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return backend{}, nil, err
		}
		return backend{}, nil, errBadFlags
	}
	if fs.NArg() > 0 {
		return backend{}, nil, fmt.Errorf("unexpected arguments %q: name the settings file with -config", fs.Args())
	}

	cfg, err := config.Load(*configPath, lookupEnv)
	if err != nil {
		return backend{}, nil, err
	}

	addr := net.JoinHostPort("", strconv.Itoa(cfg.Port))
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return backend{}, nil, fmt.Errorf("listen on %s: %w", addr, err)
	}
	return newBackend(cfg.Heartbeat), ln, nil
}

// serve wires the handlers and serves HTTP on ln until ctx ends or ln is
// closed. The caller has built the dependencies b and opened ln.
//
// When ctx ends, serve stops the HTTP server, closes every screen
// connection, and returns nil. The stop takes at most
// stopTimeout.
func serve(ctx context.Context, ln net.Listener, b backend, stopTimeout time.Duration) error {
	mux := http.NewServeMux()
	healthHandler := health.NewHandler()
	healthHandler.Register(mux)
	screenHandler := screen.NewHandler(time.Now, b.newTicker, b.heartbeat.AliveInterval)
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
