// Command airship runs the airship backend.
package main

import (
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
)

func main() {
	ln, err := listen(os.Args[1:], os.LookupEnv)
	if err != nil {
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
		return nil, err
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

// serve wires the handlers and serves HTTP on ln until ln is closed.
func serve(ln net.Listener) error {
	mux := http.NewServeMux()
	health.NewHandler().Register(mux)

	srv := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}
	return srv.Serve(ln)
}
