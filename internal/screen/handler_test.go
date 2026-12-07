package screen

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

// newServer serves the screen routes and returns the WebSocket address of
// /ws, with a channel that receives a value each time a request handler
// returns.
func newServer(t *testing.T) (string, <-chan struct{}) {
	t.Helper()
	mux := http.NewServeMux()
	NewHandler().Register(mux)

	returned := make(chan struct{}, 8)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mux.ServeHTTP(w, r)
		returned <- struct{}{}
	}))
	t.Cleanup(srv.Close)
	return "ws" + strings.TrimPrefix(srv.URL, "http") + "/ws", returned
}

// dial opens a WebSocket connection to url.
func dial(t *testing.T, url string) *websocket.Conn {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conn, _, err := websocket.Dial(ctx, url, nil)
	if err != nil {
		t.Fatalf("dial %s: %v", url, err)
	}
	t.Cleanup(func() { conn.CloseNow() })
	return conn
}

// expectOpenAndSilent fails when conn receives a message or closes within
// wait, or when a request handler returns. Afterwards conn can only write.
func expectOpenAndSilent(t *testing.T, conn *websocket.Conn, returned <-chan struct{}, wait time.Duration) {
	t.Helper()
	// CloseRead reads in the background and cancels readCtx when a message
	// arrives or the connection closes.
	readCtx := conn.CloseRead(context.Background())
	time.Sleep(wait)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := conn.Ping(ctx); err != nil {
		t.Fatalf("ping: %v", err)
	}
	if readCtx.Err() != nil {
		t.Fatal("the connection received a message or closed")
	}
	expectNoReturn(t, returned)
}

// expectReturn fails when no request handler returns within 5 seconds.
func expectReturn(t *testing.T, returned <-chan struct{}) {
	t.Helper()
	select {
	case <-returned:
	case <-time.After(5 * time.Second):
		t.Fatal("the handler did not return")
	}
}

// expectNoReturn fails when a request handler has returned.
func expectNoReturn(t *testing.T, returned <-chan struct{}) {
	t.Helper()
	select {
	case <-returned:
		t.Fatal("the handler returned while the connection was open")
	default:
	}
}

func TestWSHoldsConnectionAndSendsNothing(t *testing.T) {
	url, returned := newServer(t)
	conn := dial(t, url)

	expectOpenAndSilent(t, conn, returned, 300*time.Millisecond)
}

func TestWSDropsReceivedMessages(t *testing.T) {
	url, returned := newServer(t)
	conn := dial(t, url)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := conn.Write(ctx, websocket.MessageText, []byte("hello")); err != nil {
		t.Fatalf("write: %v", err)
	}
	if err := conn.Write(ctx, websocket.MessageBinary, []byte{1, 2, 3}); err != nil {
		t.Fatalf("write: %v", err)
	}
	// Bigger than the default read limit of the library, 32768 bytes.
	if err := conn.Write(ctx, websocket.MessageBinary, make([]byte, 40000)); err != nil {
		t.Fatalf("write: %v", err)
	}

	expectOpenAndSilent(t, conn, returned, 300*time.Millisecond)
}

func TestWSHoldsTwoConnectionsAtOnce(t *testing.T) {
	url, returned := newServer(t)
	first := dial(t, url)
	second := dial(t, url)

	expectOpenAndSilent(t, first, returned, 300*time.Millisecond)
	expectOpenAndSilent(t, second, returned, 0)
}

func TestWSReturnsAfterClientCloses(t *testing.T) {
	url, returned := newServer(t)
	conn := dial(t, url)

	if err := conn.Close(websocket.StatusNormalClosure, ""); err != nil {
		t.Fatalf("close: %v", err)
	}
	expectReturn(t, returned)
}

func TestWSRejectsCrossOrigin(t *testing.T) {
	url, _ := newServer(t)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conn, resp, err := websocket.Dial(ctx, url, &websocket.DialOptions{
		HTTPHeader: http.Header{"Origin": []string{"http://example.com"}},
	})
	if err == nil {
		conn.CloseNow()
		t.Fatal("dial with a foreign Origin succeeded")
	}
	if resp == nil || resp.StatusCode != http.StatusForbidden {
		t.Fatalf("dial with a foreign Origin: response %v, want status %d", resp, http.StatusForbidden)
	}
}

func TestWSRejectsPlainRequest(t *testing.T) {
	mux := http.NewServeMux()
	NewHandler().Register(mux)

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/ws", nil))

	if rec.Code < 400 {
		t.Fatalf("GET /ws without upgrade status = %d, want an error status", rec.Code)
	}
}
