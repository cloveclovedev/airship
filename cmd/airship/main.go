// Command airship runs the airship backend.
package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/cloveclovedev/airship/internal/core/config"
	"github.com/cloveclovedev/airship/internal/health"
	"github.com/cloveclovedev/airship/internal/screen"
)

// errBadFlags reports flags that the flag package has already printed, with the usage.
var errBadFlags = errors.New("bad flags")

func main() {
	ln, err := listen(os.Args[1:], os.LookupEnv)
	switch {
	case errors.Is(err, flag.ErrHelp):
		os.Exit(0)
	case errors.Is(err, errBadFlags):
		os.Exit(2)
	case err != nil:
		log.Fatal(err)
	}
	log.Printf("listening on %s", ln.Addr())
	if err := serve(ln); err != nil {
		log.Fatal(err)
	}
}

// listen reads the settings that the flags in args name, then listens on the
// port of the settings.
func listen(args []string, lookupEnv func(string) (string, bool)) (net.Listener, error) {
	fs := flag.NewFlagSet("airship", flag.ContinueOnError)
	configPath := fs.String("config", "config/airship.toml", "path of the settings file")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil, err
		}
		return nil, errBadFlags
	}
	if fs.NArg() > 0 {
		return nil, fmt.Errorf("unexpected arguments %q: name the settings file with -config", fs.Args())
	}

	cfg, err := config.Load(*configPath, lookupEnv)
	if err != nil {
		return nil, err
	}

	addr := net.JoinHostPort("", strconv.Itoa(cfg.Port))
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("listen on %s: %w", addr, err)
	}
	return ln, nil
}

// serve wires the handlers and serves HTTP on ln until ln is closed. The
// caller has read the settings and opened ln.
func serve(ln net.Listener) error {
	mux := http.NewServeMux()
	healthHandler := health.NewHandler()
	healthHandler.Register(mux)
	screen.NewHandler().Register(mux)

	srv := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}
	// The settings are read, ln is open, and every route is on mux. The
	// server answers /readyz only once Serve runs, so a 200 from /readyz
	// means that /ws accepts connections too.
	healthHandler.SetReady()
	return srv.Serve(ln)
}
