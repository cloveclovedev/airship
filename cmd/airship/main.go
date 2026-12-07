// Command airship runs the airship backend.
package main

import (
	"log"
	"net"
	"net/http"
	"time"

	"github.com/cloveclovedev/airship/internal/health"
)

// addr is the address that the backend listens on. The container uses port 8080.
const addr = ":8080"

func main() {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("listen on %s: %v", addr, err)
	}
	log.Printf("listening on %s", ln.Addr())
	if err := serve(ln); err != nil {
		log.Fatal(err)
	}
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
