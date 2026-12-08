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

// backend holds the dependencies of serve.
type backend struct {
	// heartbeat holds the settings of the alive reports and the pings.
	heartbeat config.Heartbeat
	// tracker records the alive reports of the screens.
	tracker *heartbeat.Tracker
	// recorder receives the alive reports of the screen handler. It must
	// pass each report to tracker, so that the ping loop sees it.
	// newBackend sets it to tracker.
	recorder screen.AliveRecorder
	// newTicker returns a ticker that ticks at each interval d.
	newTicker func(d time.Duration) screen.Ticker
	// pinger pings Healthchecks.io. It is nil when the settings name no
	// ping key file or the file holds no key, and then serve sends no ping.
	pinger heartbeat.Pinger
	// logf logs each failed ping.
	logf func(format string, args ...any)
}

// newBackend returns the dependencies of serve for the settings hb, with
// the clock and the tickers of the system. pinger is nil for no pings.
func newBackend(hb config.Heartbeat, pinger heartbeat.Pinger) backend {
	tracker := heartbeat.NewTracker(time.Now, hb.MaxAliveAge)
	return backend{
		heartbeat: hb,
		tracker:   tracker,
		recorder:  tracker,
		newTicker: newTicker,
		pinger:    pinger,
		logf:      log.Printf,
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

// listen reads the settings that the flags in args name, builds the client of
// Healthchecks.io when the settings name a ping key file with a key, then
// listens on the port of the settings. It returns the dependencies of serve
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
	client, err := newPinger(cfg.Healthchecks, log.Printf)
	if err != nil {
		return backend{}, nil, err
	}
	// A nil *healthchecks.Client in the interface would not be nil.
	var pinger heartbeat.Pinger
	if client != nil {
		pinger = client
	}

	addr := net.JoinHostPort("", strconv.Itoa(cfg.Port))
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return backend{}, nil, fmt.Errorf("listen on %s: %w", addr, err)
	}
	return newBackend(cfg.Heartbeat, pinger), ln, nil
}

// newPinger returns the client of Healthchecks.io for the settings hc, or nil
// when hc names no ping key file or the file holds no key. It logs with logf
// whether pings are on, with the slug only, or why they are off. Neither the
// log nor the error ever holds the ping key.
func newPinger(hc config.Healthchecks, logf func(format string, args ...any)) (*healthchecks.Client, error) {
	if hc.PingKeyFile == "" {
		logf("healthchecks pings are off: no ping key file")
		return nil, nil
	}
	key, err := healthchecks.ReadPingKey(hc.PingKeyFile)
	if errors.Is(err, healthchecks.ErrNoPingKey) {
		logf("healthchecks pings are off: %v", err)
		return nil, nil
	}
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
// closed. The caller has built the dependencies b and opened ln. When
// b.pinger is set, serve also runs the ping loop of the screen heartbeat.
//
// When ctx ends, serve ends the ping loop, stops the HTTP server, closes
// every screen connection, and returns nil. The stop takes at most
// stopTimeout.
func serve(ctx context.Context, ln net.Listener, b backend, stopTimeout time.Duration) error {
	mux := http.NewServeMux()
	healthHandler := health.NewHandler()
	healthHandler.Register(mux)
	kiosk.NewHandler().Register(mux)
	screenHandler := screen.NewHandler(time.Now, b.newTicker, b.heartbeat.AliveInterval, b.recorder)
	screenHandler.Register(mux)

	loopCtx, stopLoop := context.WithCancel(ctx)
	defer stopLoop()
	loopDone := make(chan struct{})
	if b.pinger == nil {
		close(loopDone)
	} else {
		pingTicker := b.newTicker(b.heartbeat.PingInterval)
		go func() {
			defer close(loopDone)
			defer pingTicker.Stop()
			heartbeat.NewPingLoop(b.tracker, b.pinger, b.logf).Run(loopCtx, pingTicker.Chan())
		}()
	}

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
		stopLoop()
		<-loopDone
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
	// The end of ctx has ended the ping loop and the context of its ping.
	// Check loopDone first: when stopCtx has also ended, a select of both
	// would pick one at random and could log a false failure.
	select {
	case <-loopDone:
	default:
		select {
		case <-loopDone:
		case <-stopCtx.Done():
			log.Printf("end the ping loop: %v", stopCtx.Err())
		}
	}
	log.Print("stopped")
	return nil
}
