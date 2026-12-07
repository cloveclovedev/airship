// Package screen accepts the WebSocket connections of the screen.
package screen

import (
	"context"
	"io"
	"maps"
	"net/http"
	"sync"

	"github.com/coder/websocket"
)

// closeReason is the reason that Close sends in each WebSocket close.
const closeReason = "the backend stops"

// Handler serves the WebSocket endpoint of the screen.
type Handler struct {
	mu sync.Mutex
	// conns holds each open connection, with the function that cancels the
	// read of its handler.
	conns map[*websocket.Conn]context.CancelFunc
	// closing is true once Close has started.
	closing bool
}

// NewHandler returns a Handler.
func NewHandler() *Handler {
	return &Handler{conns: make(map[*websocket.Conn]context.CancelFunc)}
}

// Register adds the screen routes to mux.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /ws", h.ws)
}

// Close sends a WebSocket close with the status going away on every open
// connection, and waits for the close handshakes until ctx ends. When ctx
// ends first, Close drops the remaining connections without a handshake and
// returns the error of ctx. After Close starts, the handler closes each new
// connection at once.
//
// http.Server.Shutdown does not close hijacked connections, so the caller
// calls Close after Shutdown.
func (h *Handler) Close(ctx context.Context) error {
	h.mu.Lock()
	h.closing = true
	conns := maps.Clone(h.conns)
	h.mu.Unlock()

	var wg sync.WaitGroup
	for conn := range conns {
		wg.Go(func() {
			// The error only says how the handshake ended. The connection is
			// closed either way.
			_ = conn.Close(websocket.StatusGoingAway, closeReason)
		})
	}
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		return nil
	case <-ctx.Done():
		// The library closes a connection when the context of its read ends.
		// This also ends a handshake that waits for the peer.
		for _, cancel := range conns {
			cancel()
		}
		return ctx.Err()
	}
}

// add records conn as open. It returns false when Close has started.
func (h *Handler) add(conn *websocket.Conn, cancel context.CancelFunc) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closing {
		return false
	}
	h.conns[conn] = cancel
	return true
}

// remove forgets conn.
func (h *Handler) remove(conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.conns, conn)
}

// ws upgrades the request to a WebSocket connection and holds it until the
// client closes it or Close closes it. It sends no message and drops each
// message that it reads.
func (h *Handler) ws(w http.ResponseWriter, r *http.Request) {
	// Accept rejects a cross-origin request by default, and writes the error
	// response itself.
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer conn.CloseNow()
	// The loop streams each message to io.Discard, so a message of any size
	// is dropped without holding it in memory.
	conn.SetReadLimit(-1)

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	if !h.add(conn, cancel) {
		_ = conn.Close(websocket.StatusGoingAway, closeReason)
		return
	}
	defer h.remove(conn)

	for {
		_, msg, err := conn.Reader(ctx)
		if err != nil {
			return
		}
		if _, err := io.Copy(io.Discard, msg); err != nil {
			return
		}
	}
}
