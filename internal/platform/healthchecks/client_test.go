package healthchecks

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode"
)

// testKey is a made-up ping key. No test sends a request to Healthchecks.io.
const testKey = "example-ping-key"

// request is what the test server saw of one request.
type request struct {
	method string
	path   string
}

// recorder is a test server that records each request and answers with status.
type recorder struct {
	mu       sync.Mutex
	requests []request
	status   int
}

func (r *recorder) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.mu.Lock()
	r.requests = append(r.requests, request{method: req.Method, path: req.URL.EscapedPath()})
	r.mu.Unlock()
	w.WriteHeader(r.status)
	_, _ = w.Write([]byte("OK"))
}

func (r *recorder) seen() []request {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]request(nil), r.requests...)
}

// newServer starts a test server that answers each request with status.
func newServer(t *testing.T, status int) (*httptest.Server, *recorder) {
	t.Helper()
	rec := &recorder{status: status}
	srv := httptest.NewServer(rec)
	t.Cleanup(srv.Close)
	return srv, rec
}

// newClient returns a client for the test server at pingURL.
func newClient(t *testing.T, pingURL string) *Client {
	t.Helper()
	c, err := New(pingURL, testKey, "airship")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return c
}

// expectNoSecret fails when err holds the ping key or the ping URL.
func expectNoSecret(t *testing.T, err error, pingURL string) {
	t.Helper()
	for _, secret := range []string{testKey, pingURL, strings.TrimPrefix(pingURL, "http://")} {
		if strings.Contains(err.Error(), secret) {
			t.Fatalf("error %q holds %q", err, secret)
		}
	}
}

func TestPingSendsOneRequestToKeyAndSlug(t *testing.T) {
	for name, pingURL := range map[string]func(string) string{
		"no trailing slash": func(u string) string { return u },
		"trailing slash":    func(u string) string { return u + "/" },
	} {
		t.Run(name, func(t *testing.T) {
			srv, rec := newServer(t, http.StatusOK)

			if err := newClient(t, pingURL(srv.URL)).Ping(context.Background()); err != nil {
				t.Fatalf("Ping: %v", err)
			}

			want := []request{{method: http.MethodGet, path: "/" + testKey + "/airship"}}
			if got := rec.seen(); len(got) != 1 || got[0] != want[0] {
				t.Fatalf("requests = %+v, want %+v", got, want)
			}
		})
	}
}

func TestPingAcceptsAnyStatus2xx(t *testing.T) {
	srv, _ := newServer(t, http.StatusCreated)

	if err := newClient(t, srv.URL).Ping(context.Background()); err != nil {
		t.Fatalf("Ping: %v", err)
	}
}

func TestPingReturnsErrorOnStatusOutside2xx(t *testing.T) {
	for _, status := range []int{http.StatusInternalServerError, http.StatusNotFound, http.StatusTooManyRequests} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			srv, rec := newServer(t, status)

			err := newClient(t, srv.URL).Ping(context.Background())
			if err == nil {
				t.Fatal("Ping returned no error")
			}
			expectNoSecret(t, err, srv.URL)
			for _, want := range []string{"airship", "status " + strconv.Itoa(status)} {
				if !strings.Contains(err.Error(), want) {
					t.Fatalf("error %q does not name %q", err, want)
				}
			}
			if got := len(rec.seen()); got != 1 {
				t.Fatalf("server saw %d requests, want 1", got)
			}
		})
	}
}

func TestPingReturnsErrorOnClosedServer(t *testing.T) {
	srv, _ := newServer(t, http.StatusOK)
	c := newClient(t, srv.URL)
	srv.Close()

	err := c.Ping(context.Background())
	if err == nil {
		t.Fatal("Ping returned no error")
	}
	expectNoSecret(t, err, srv.URL)
	if !strings.Contains(err.Error(), "airship") {
		t.Fatalf("error %q does not name the slug", err)
	}
}

func TestPingReturnsErrorOnTimeout(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	t.Cleanup(srv.Close)
	t.Cleanup(func() { close(release) })
	c := newClient(t, srv.URL)
	c.http.Timeout = 50 * time.Millisecond

	err := c.Ping(context.Background())
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Ping error = %v, want %v", err, context.DeadlineExceeded)
	}
	expectNoSecret(t, err, srv.URL)
}

func TestPingReturnsErrorOnCanceledContext(t *testing.T) {
	srv, _ := newServer(t, http.StatusOK)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := newClient(t, srv.URL).Ping(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Ping error = %v, want %v", err, context.Canceled)
	}
	expectNoSecret(t, err, srv.URL)
}

func TestNewSetsTimeoutOfTenSeconds(t *testing.T) {
	c := newClient(t, "http://127.0.0.1:1")
	if c.http.Timeout != 10*time.Second {
		t.Fatalf("timeout = %v, want 10s", c.http.Timeout)
	}
}

// writeKeyFile writes content to a ping key file and returns its path.
func writeKeyFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "ping-key")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write ping key file: %v", err)
	}
	return path
}

func TestReadPingKeyRemovesWhiteSpaceAround(t *testing.T) {
	for name, content := range map[string]string{
		"bare":            testKey,
		"newline":         testKey + "\n",
		"spaces and tabs": " \t" + testKey + " \r\n",
	} {
		t.Run(name, func(t *testing.T) {
			key, err := ReadPingKey(writeKeyFile(t, content))
			if err != nil {
				t.Fatalf("ReadPingKey: %v", err)
			}
			if key != testKey {
				t.Fatalf("key = %q, want %q", key, testKey)
			}
		})
	}
}

func TestReadPingKeyRejectsBadFile(t *testing.T) {
	for name, content := range map[string]string{
		"space inside":       "made-up-alpha made-up-beta\n",
		"tab inside":         "made-up-alpha\tmade-up-beta",
		"newline inside":     "made-up-alpha\nmade-up-beta\n",
		"no-break space too": "made-up-alpha\u00a0made-up-beta",
		"slash inside":       "made-up-alpha/made-up-beta",
		"percent inside":     "made-up-alpha%zz",
		"one dot":            ".",
		"two dots":           "..",
		"too large":          "made-up-alpha" + strings.Repeat("x", MaxPingKeyFileSize),
	} {
		t.Run(name, func(t *testing.T) {
			path := writeKeyFile(t, content)

			_, err := ReadPingKey(path)
			if err == nil {
				t.Fatal("ReadPingKey returned no error")
			}
			if !strings.Contains(err.Error(), path) {
				t.Fatalf("error %q does not name the path %s", err, path)
			}
			for _, part := range strings.FieldsFunc(content, func(r rune) bool { return unicode.IsSpace(r) || r == '/' || r == '%' }) {
				if len(part) < 3 {
					continue
				}
				if strings.Contains(err.Error(), part) {
					t.Fatalf("error %q holds a part %q of the key", err, part)
				}
			}
		})
	}
}

func TestReadPingKeyReportsNoKeyForEmptyFile(t *testing.T) {
	for name, content := range map[string]string{
		"empty":            "",
		"only white space": " \n\t\r\n",
	} {
		t.Run(name, func(t *testing.T) {
			path := writeKeyFile(t, content)

			key, err := ReadPingKey(path)
			if !errors.Is(err, ErrNoPingKey) {
				t.Fatalf("ReadPingKey error = %v, want ErrNoPingKey", err)
			}
			if key != "" {
				t.Fatalf("key = %q, want empty", key)
			}
			if !strings.Contains(err.Error(), path) {
				t.Fatalf("error %q does not name the path %s", err, path)
			}
		})
	}
}

func TestReadPingKeyRejectsBadFileWithOtherError(t *testing.T) {
	for name, content := range map[string]string{
		"space inside": "made-up-alpha made-up-beta\n",
		"too large":    strings.Repeat("x", MaxPingKeyFileSize+1),
	} {
		t.Run(name, func(t *testing.T) {
			_, err := ReadPingKey(writeKeyFile(t, content))
			if err == nil || errors.Is(err, ErrNoPingKey) {
				t.Fatalf("ReadPingKey error = %v, want an error other than ErrNoPingKey", err)
			}
		})
	}
	_, err := ReadPingKey(filepath.Join(t.TempDir(), "missing"))
	if err == nil || errors.Is(err, ErrNoPingKey) {
		t.Fatalf("ReadPingKey error on a missing file = %v, want an error other than ErrNoPingKey", err)
	}
}

func TestReadPingKeyRejectsMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing")

	_, err := ReadPingKey(path)
	if err == nil {
		t.Fatal("ReadPingKey returned no error")
	}
	if !strings.Contains(err.Error(), path) {
		t.Fatalf("error %q does not name the path %s", err, path)
	}
}

func TestReadPingKeyAcceptsUnreservedCharacters(t *testing.T) {
	const key = "Made-up_key.0~9"
	got, err := ReadPingKey(writeKeyFile(t, key+"\n"))
	if err != nil {
		t.Fatalf("ReadPingKey: %v", err)
	}
	if got != key {
		t.Fatalf("key = %q, want %q", got, key)
	}
}

func TestReadPingKeyAcceptsFileOfMaximumSize(t *testing.T) {
	key := strings.Repeat("k", MaxPingKeyFileSize)
	got, err := ReadPingKey(writeKeyFile(t, key))
	if err != nil {
		t.Fatalf("ReadPingKey: %v", err)
	}
	if got != key {
		t.Fatalf("key has %d bytes, want %d", len(got), len(key))
	}
}
