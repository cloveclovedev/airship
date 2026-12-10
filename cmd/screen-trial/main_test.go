package main

import (
	"context"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
)

// dir is the directory screen-trial/ seen from this package.
const dir = "../../screen-trial"

func TestServeAnswersThePageTheSceneAndATexture(t *testing.T) {
	ln, served, err := listen([]string{"-dir", dir})
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- serve(ctx, ln, served) }()
	defer func() {
		cancel()
		if err := <-done; err != nil {
			t.Errorf("serve: %v", err)
		}
	}()

	page := pageURL(ln.Addr())
	base := strings.TrimSuffix(page, pagePath)
	for _, c := range []struct {
		url  string
		want string
	}{
		{page, "<canvas"},
		{base + "/art/scene.json", `"camera"`},
		{base + "/art/textures/floor_wood.png", "\x89PNG"},
		{base + "/browser/scene.js", "export function project"},
	} {
		res, err := http.Get(c.url)
		if err != nil {
			t.Fatalf("GET %s: %v", c.url, err)
		}
		body, err := io.ReadAll(res.Body)
		res.Body.Close()
		if err != nil {
			t.Fatalf("read %s: %v", c.url, err)
		}
		if res.StatusCode != http.StatusOK {
			t.Errorf("GET %s: status %d, want 200", c.url, res.StatusCode)
		}
		if !strings.Contains(string(body), c.want) {
			t.Errorf("GET %s: the body has no %q", c.url, c.want)
		}
	}
}

func TestListenUsesALoopbackAddressByDefault(t *testing.T) {
	ln, _, err := listen([]string{"-dir", dir})
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()
	addr := ln.Addr().(*net.TCPAddr)
	if !addr.IP.IsLoopback() {
		t.Errorf("the listener address %s is not a loopback address", addr)
	}
	if addr.Port == 0 {
		t.Errorf("the listener has no port")
	}
	if got, want := pageURL(addr), "http://"+addr.String()+"/browser/"; got != want {
		t.Errorf("pageURL = %q, want %q", got, want)
	}
}

func TestListenAcceptsALoopbackAddress(t *testing.T) {
	for _, addr := range []string{"127.0.0.1:0", "[::1]:0"} {
		ln, _, err := listen([]string{"-dir", dir, "-addr", addr})
		if err != nil {
			if addr == "[::1]:0" && strings.Contains(err.Error(), "listen on") {
				t.Logf("IPv6 is not available: %v", err)
				continue
			}
			t.Errorf("listen with -addr %s: %v", addr, err)
			continue
		}
		ln.Close()
	}
}

func TestListenRefusesAnAddressThatIsNotLoopback(t *testing.T) {
	for _, addr := range []string{":0", "0.0.0.0:0", "[::]:0", "192.0.2.10:0", "localhost:0", "example.com:0", "127.0.0.1"} {
		ln, _, err := listen([]string{"-dir", dir, "-addr", addr})
		if err == nil {
			ln.Close()
			t.Errorf("listen with -addr %q: no error", addr)
		}
	}
}

func TestListenRefusesAnAbsentDirectory(t *testing.T) {
	ln, _, err := listen([]string{"-dir", t.TempDir() + "/absent"})
	if err == nil {
		ln.Close()
		t.Fatal("listen with an absent directory: no error")
	}
}

func TestRunEndsWithStatus2OnBadFlags(t *testing.T) {
	if got := run([]string{"-unknown"}, io.Discard); got != 2 {
		t.Errorf("run = %d, want 2", got)
	}
	if got := run([]string{"extra"}, io.Discard); got != 2 {
		t.Errorf("run with an argument = %d, want 2", got)
	}
}
