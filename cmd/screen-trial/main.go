// Command screen-trial serves the room scene of the expression trial on a
// loopback address, so that a browser opens the page of candidate A. It
// serves the files of the directory screen-trial/ and prints the address of
// the page. It is apart from the backend binary.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// errBadFlags reports flags that the flag package has already printed, with the usage.
var errBadFlags = errors.New("bad flags")

// pagePath is the path of the page of candidate A under the served directory.
const pagePath = "/browser/"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout))
}

// run serves until SIGTERM or SIGINT, and returns the exit status. It prints
// the address of the page on out.
func run(args []string, out io.Writer) int {
	ln, dir, err := listen(args)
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
	fmt.Fprintln(out, pageURL(ln.Addr()))
	if err := serve(ctx, ln, dir); err != nil {
		log.Print(err)
		return 1
	}
	return 0
}

// listen reads the flags in args and listens on the address of -addr. It
// fails when that address is not a loopback address. It returns the listener
// and the directory to serve.
func listen(args []string) (net.Listener, string, error) {
	fs := flag.NewFlagSet("screen-trial", flag.ContinueOnError)
	addr := fs.String("addr", "127.0.0.1:0", "loopback address to listen on; port 0 lets the system choose the port")
	dir := fs.String("dir", "screen-trial", "directory to serve")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil, "", err
		}
		return nil, "", errBadFlags
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(fs.Output(), "unexpected arguments %q: name the address with -addr\n", fs.Args())
		fs.Usage()
		return nil, "", errBadFlags
	}
	if err := checkLoopback(*addr); err != nil {
		return nil, "", err
	}
	if info, err := os.Stat(*dir); err != nil || !info.IsDir() {
		return nil, "", fmt.Errorf("the directory %s is absent: run the command from the top of the repository or name the directory with -dir", *dir)
	}
	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		return nil, "", fmt.Errorf("listen on %s: %w", *addr, err)
	}
	return ln, *dir, nil
}

// checkLoopback fails when addr does not name a loopback IP address. An
// empty host and a host name fail too, because they can name every
// interface or a public address.
func checkLoopback(addr string) error {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("the address %q: %w", addr, err)
	}
	ip := net.ParseIP(host)
	if ip == nil || !ip.IsLoopback() {
		return fmt.Errorf("the address %q is not a loopback IP address such as 127.0.0.1:0", addr)
	}
	return nil
}

// pageURL returns the address of the page for the listener address a.
func pageURL(a net.Addr) string {
	return "http://" + a.String() + pagePath
}

// serve serves the files of dir on ln until ctx ends, then stops the server.
// It returns an error when the stop does not end within 5 seconds.
func serve(ctx context.Context, ln net.Listener, dir string) error {
	srv := &http.Server{
		Handler:           http.FileServer(http.Dir(dir)),
		ReadHeaderTimeout: 10 * time.Second,
	}
	served := make(chan error, 1)
	go func() { served <- srv.Serve(ln) }()
	select {
	case err := <-served:
		return err
	case <-ctx.Done():
	}
	stopCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(stopCtx); err != nil {
		srv.Close()
		return fmt.Errorf("stop the HTTP server: %w", err)
	}
	return nil
}
