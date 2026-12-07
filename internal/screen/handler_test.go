package screen

import (
	"context"
	"errors"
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
	url, returned, _ := newServerWithHandler(t)
	return url, returned
}

// newServerWithHandler is newServer that also returns the Handler.
func newServerWithHandler(t *testing.T) (string, <-chan struct{}, *Handler) {
	t.Helper()
	h := NewHandler()
	mux := http.NewServeMux()
	h.Register(mux)

	returned := make(chan struct{}, 8)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mux.ServeHTTP(w, r)
		returned <- struct{}{}
	}))
	t.Cleanup(srv.Close)
	return "ws" + strings.TrimPrefix(srv.URL, "http") + "/ws", returned, h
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

// readClose reads from conn in the background and sends the error of the
// first read, which a close of the server ends.
func readClose(conn *websocket.Conn) <-chan error {
	read := make(chan error, 1)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, _, err := conn.Read(ctx)
		read <- err
	}()
	return read
}

// expectGoingAway fails when read does not deliver a WebSocket close with
// the status going away within 5 seconds.
func expectGoingAway(t *testing.T, read <-chan error) {
	t.Helper()
	select {
	case err := <-read:
		if got := websocket.CloseStatus(err); got != websocket.StatusGoingAway {
			t.Fatalf("read error = %v, want a close with status %v", err, websocket.StatusGoingAway)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the client read no close")
	}
}

func TestCloseSendsGoingAwayToEachConnection(t *testing.T) {
	url, returned, h := newServerWithHandler(t)
	first := readClose(dial(t, url))
	second := readClose(dial(t, url))
	expectNoReturn(t, returned)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := h.Close(ctx); err != nil {
		t.Fatalf("Close: %v", err)
	}

	expectGoingAway(t, first)
	expectGoingAway(t, second)
	expectReturn(t, returned)
	expectReturn(t, returned)
}

func TestCloseReturnsWithNoConnection(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := NewHandler().Close(ctx); err != nil {
		t.Fatalf("Close: %v", err)
	}
}

func TestCloseDropsConnectionThatDoesNotAnswer(t *testing.T) {
	url, returned, h := newServerWithHandler(t)
	// The client never reads, so it never answers the close.
	dial(t, url)
	expectNoReturn(t, returned)

	// The library waits up to 5 seconds for an answer, so a return well
	// before that comes from the limit of ctx.
	const limit = 200 * time.Millisecond
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	start := time.Now()
	err := h.Close(ctx)
	elapsed := time.Since(start)

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Close error = %v, want %v", err, context.DeadlineExceeded)
	}
	if elapsed > 2*time.Second {
		t.Fatalf("Close returned after %v, want about %v", elapsed, limit)
	}
	// Close dropped the connection, so the handler returns without the wait
	// of the library.
	select {
	case <-returned:
	case <-time.After(2 * time.Second):
		t.Fatal("the handler did not return after Close dropped the connection")
	}
}

func TestWSClosesNewConnectionAfterClose(t *testing.T) {
	url, returned, h := newServerWithHandler(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := h.Close(ctx); err != nil {
		t.Fatalf("Close: %v", err)
	}

	read := readClose(dial(t, url))

	expectGoingAway(t, read)
	expectReturn(t, returned)
}

func TestCloseAgainWaitsForConnectionAcceptedAfterClose(t *testing.T) {
	url, returned, h := newServerWithHandler(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := h.Close(ctx); err != nil {
		t.Fatalf("first Close: %v", err)
	}
	// The client never reads, so it never answers the close of its handler.
	dial(t, url)

	const limit = 200 * time.Millisecond
	ctx2, cancel2 := context.WithTimeout(context.Background(), limit)
	defer cancel2()
	start := time.Now()
	err := h.Close(ctx2)
	elapsed := time.Since(start)

	// The handler of the new connection still waits for the answer, so
	// Close waits for it until the limit.
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("second Close error = %v, want %v", err, context.DeadlineExceeded)
	}
	if elapsed > 2*time.Second {
		t.Fatalf("second Close returned after %v, want about %v", elapsed, limit)
	}
	select {
	case <-returned:
	case <-time.After(2 * time.Second):
		t.Fatal("the handler did not return after Close dropped the connection")
	}
}
