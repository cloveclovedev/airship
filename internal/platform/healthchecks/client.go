// Package healthchecks sends pings to Healthchecks.io.
//
// The ping key is a secret. No error of this package holds the ping key or
// the ping URL.
package healthchecks

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"syscall"
	"time"
	"unicode"
)

// Timeout limits one ping request.
const Timeout = 10 * time.Second

// Client sends pings to one check of Healthchecks.io, which a ping key and a
// slug name.
type Client struct {
	http *http.Client
	// url is <ping URL>/<ping key>/<slug>. It holds the ping key.
	url  string
	slug string
}

// New returns a client that pings <pingURL>/<pingKey>/<slug>. The caller has
// checked pingURL and slug, and has read pingKey with ReadPingKey, so that
// neither part changes the path. The error holds only pingURL, never pingKey.
func New(pingURL, pingKey, slug string) (*Client, error) {
	base, err := url.Parse(pingURL)
	if err != nil {
		return nil, fmt.Errorf("ping URL %q: %w", pingURL, errors.Unwrap(err))
	}
	return &Client{
		http: &http.Client{Timeout: Timeout},
		url:  base.JoinPath(pingKey, slug).String(),
		slug: slug,
	}, nil
}

// Slug returns the slug of the check.
func (c *Client) Slug() string {
	return c.slug
}

// Ping sends one GET request for the check. A status outside 2xx is an
// error. The error names the slug, and the status or the kind of the
// failure.
func (c *Client) Ping(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.url, nil)
	if err != nil {
		// The error of NewRequest holds the URL, so drop it.
		return fmt.Errorf("ping the check %q: build the request", c.slug)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("ping the check %q: %w", c.slug, failureKind(err))
	}
	defer resp.Body.Close()
	// Read a little of the body, so that the connection can serve the next ping.
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4<<10))
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("ping the check %q: status %d", c.slug, resp.StatusCode)
	}
	return nil
}

// failureKind returns an error that tells the kind of the failure of a
// request. The error of net/http (*url.Error) holds the URL, and a network
// error holds the address, so failureKind keeps neither of them.
func failureKind(err error) error {
	switch {
	case errors.Is(err, context.Canceled):
		return context.Canceled
	case errors.Is(err, context.DeadlineExceeded):
		return context.DeadlineExceeded
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return context.DeadlineExceeded
	}
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		return errors.New("look up the host: failed")
	}
	var opErr *net.OpError
	if errors.As(err, &opErr) {
		var errno syscall.Errno
		if errors.As(err, &errno) {
			return fmt.Errorf("%s: %w", opErr.Op, errno)
		}
		return fmt.Errorf("%s: failed", opErr.Op)
	}
	return errors.New("request failed")
}

// MaxPingKeyFileSize is the greatest size of a ping key file, in bytes.
const MaxPingKeyFileSize = 1 << 10

// ErrNoPingKey reports a ping key file that is empty or holds only white
// space.
var ErrNoPingKey = errors.New("the file holds no key")

// ReadPingKey returns the ping key in the file at path: the content of the
// file, without the white space around it. A file above MaxPingKeyFileSize
// is an error. A key that is empty is an error that wraps ErrNoPingKey. A
// key that holds white space, holds a character outside A-Z, a-z, 0-9, and
// "-._~", or is "." or ".." is an error too: such a key would change the
// path of the ping URL. The error names path, never the key.
func ReadPingKey(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("read ping key file: %w", err)
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, MaxPingKeyFileSize+1))
	if err != nil {
		return "", fmt.Errorf("read ping key file: %w", err)
	}
	if len(data) > MaxPingKeyFileSize {
		return "", fmt.Errorf("ping key file %s: the file is larger than %d bytes", path, MaxPingKeyFileSize)
	}
	key := strings.TrimSpace(string(data))
	switch {
	case key == "":
		return "", fmt.Errorf("ping key file %s: %w", path, ErrNoPingKey)
	case strings.IndexFunc(key, unicode.IsSpace) >= 0:
		return "", fmt.Errorf("ping key file %s: the key holds white space", path)
	case strings.IndexFunc(key, notUnreserved) >= 0 || key == "." || key == "..":
		return "", fmt.Errorf("ping key file %s: the key holds a character outside A-Z, a-z, 0-9, and \"-._~\", or is a dot path", path)
	}
	return key, nil
}

// notUnreserved reports whether r is outside the unreserved characters of a
// URL (RFC 3986), which a path segment holds as they are.
func notUnreserved(r rune) bool {
	switch {
	case 'A' <= r && r <= 'Z', 'a' <= r && r <= 'z', '0' <= r && r <= '9':
		return false
	case r == '-', r == '.', r == '_', r == '~':
		return false
	}
	return true
}
