// Package screen accepts the WebSocket connections of the screen.
package screen

import (
	"bufio"
	"context"
	"io"
	"maps"
	"net"
	"net/http"
	"sync"

	"github.com/coder/websocket"
)

// closeReason is the reason that Close sends in each WebSocket close.
const closeReason = "the backend stops"

// Handler serves the WebSocket endpoint of the screen.
type Handler struct {
	mu sync.Mutex
	// conns holds each open connection, with its hijacked transport.
	conns map[*websocket.Conn]net.Conn
	// active counts the running request handlers of /ws.
	active int
	// idle is closed while active is 0. A new open channel replaces it when
	// a request handler starts.
	idle chan struct{}
	// closing is true once Close has started.
	closing bool
}

// NewHandler returns a Handler.
func NewHandler() *Handler {
	idle := make(chan struct{})
	close(idle)
	return &Handler{conns: make(map[*websocket.Conn]net.Conn), idle: idle}
}

// Register adds the screen routes to mux.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /ws", h.ws)
}

// Close sends a WebSocket close with the status going away on every open
// connection, and waits until every request handler of /ws has returned.
// When ctx ends first, Close closes the transport of each remaining
// connection without a handshake, and returns the error of ctx. After Close
// starts, the handler closes each new connection at once.
//
// http.Server.Shutdown does not close hijacked connections. Call Close from
// http.Server.RegisterOnShutdown, so that it runs while Shutdown waits for
// the plain requests. Call Close again after Shutdown returns: then it also
// waits for the handlers that hijacked a connection during the stop.
func (h *Handler) Close(ctx context.Context) error {
	h.mu.Lock()
	h.closing = true
	conns := maps.Clone(h.conns)
	idle := h.idle
	h.mu.Unlock()

	for conn := range conns {
		go func() {
			// The error only says how the handshake ended. The handler
			// returns once the connection is closed either way.
			_ = conn.Close(websocket.StatusGoingAway, closeReason)
		}()
	}

	select {
	case <-idle:
		return nil
	case <-ctx.Done():
		h.mu.Lock()
		defer h.mu.Unlock()
		// Closing the transport ends every read and write at once, also in
		// the middle of a message or a handshake.
		for _, transport := range h.conns {
			transport.Close()
		}
		return ctx.Err()
	}
}

// start counts a running request handler.
func (h *Handler) start() {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.active == 0 {
		h.idle = make(chan struct{})
	}
	h.active++
}

// finish ends the count of a request handler that start counted.
func (h *Handler) finish() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.active--
	if h.active == 0 {
		close(h.idle)
	}
}

// add records conn and its transport as open. It returns false when Close
// has started. Close still closes the transport of such a connection after
// the time limit.
func (h *Handler) add(conn *websocket.Conn, transport net.Conn) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.conns[conn] = transport
	return !h.closing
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
	h.start()
	defer h.finish()

	// Accept rejects a cross-origin request by default, and writes the error
	// response itself.
	hw := &hijackWriter{ResponseWriter: w}
	conn, err := websocket.Accept(hw, r, nil)
	if err != nil {
		return
	}
	defer conn.CloseNow()
	// The loop streams each message to io.Discard, so a message of any size
	// is dropped without holding it in memory.
	conn.SetReadLimit(-1)

	open := h.add(conn, hw.transport)
	defer h.remove(conn)
	if !open {
		_ = conn.Close(websocket.StatusGoingAway, closeReason)
		return
	}

	ctx := r.Context()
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

// hijackWriter keeps the transport that the hijack of the request returns,
// so that Close can close it after the time limit.
type hijackWriter struct {
	http.ResponseWriter
	transport net.Conn
}

// Hijack hijacks the connection of the wrapped ResponseWriter and keeps it.
func (w *hijackWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	transport, brw, err := http.NewResponseController(w.ResponseWriter).Hijack()
	if err != nil {
		return nil, nil, err
	}
	w.transport = transport
	return transport, brw, nil
}

// Unwrap returns the wrapped ResponseWriter, for http.ResponseController.
func (w *hijackWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}
