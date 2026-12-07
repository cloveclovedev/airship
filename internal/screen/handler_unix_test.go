//go:build unix

package screen

import (
	"context"
	"errors"
	"net"
	"net/http"
	"syscall"
	"testing"
	"time"

	"github.com/coder/websocket"
)

// smallBufferListener sets a small send buffer on each connection that it
// accepts, so that a few writes fill the buffer of a client that never reads.
type smallBufferListener struct {
	net.Listener
}

func (l smallBufferListener) Accept() (net.Conn, error) {
	conn, err := l.Listener.Accept()
	if err != nil {
		return nil, err
	}
	if err := conn.(*net.TCPConn).SetWriteBuffer(1024); err != nil {
		conn.Close()
		return nil, err
	}
	return conn, nil
}

// dialSmallBuffer opens a WebSocket connection to url with a small receive
// buffer.
func dialSmallBuffer(t *testing.T, url string) *websocket.Conn {
	t.Helper()
	dialer := &net.Dialer{Control: func(_, _ string, c syscall.RawConn) error {
		var sockErr error
		err := c.Control(func(fd uintptr) {
			sockErr = syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_RCVBUF, 1024)
		})
		return errors.Join(err, sockErr)
	}}
	client := &http.Client{Transport: &http.Transport{DialContext: dialer.DialContext}}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conn, _, err := websocket.Dial(ctx, url, &websocket.DialOptions{HTTPClient: client})
	if err != nil {
		t.Fatalf("dial %s: %v", url, err)
	}
	t.Cleanup(func() { conn.CloseNow() })
	return conn
}

func TestWSClosesConnectionWhoseWriteDoesNotFinish(t *testing.T) {
	clock := newFakeClock(startTime)
	h := newHandler(clock.Now, clock.NewTicker, testAliveInterval, newFakeRecorder(), 100*time.Millisecond)
	url, returned := serveHandler(t, h, func(ln net.Listener) net.Listener {
		return smallBufferListener{ln}
	})
	// The stuck client never reads, so its buffers fill.
	dialSmallBuffer(t, url)
	stuck := clock.ticker(t)
	other := dialScreen(t, url)
	expectTime(t, other, startTime)
	otherTicker := clock.ticker(t)

	// Each tick adds a message, until a write blocks for longer than the
	// limit and the handler of the stuck client returns.
	const maxTicks = 100000
	for i := 0; ; i++ {
		if i == maxTicks {
			t.Fatalf("the handler did not return after %d ticks", maxTicks)
		}
		select {
		case stuck.c <- time.Time{}:
			continue
		case <-returned:
		case <-time.After(5 * time.Second):
			t.Fatal("the handler did not return after a write blocked")
		}
		break
	}
	stuck.expectStopped(t)

	// The other connection continues.
	now := startTime.Add(time.Second)
	clock.set(now)
	otherTicker.tick(t)
	expectTime(t, other, now)
	expectNoReturn(t, returned)
}
