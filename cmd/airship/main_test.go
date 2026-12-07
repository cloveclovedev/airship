package main

import (
	"errors"
	"net"
	"net/http"
	"testing"
	"time"
)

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
