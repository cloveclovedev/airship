// Package screen accepts the WebSocket connections of the screen.
package screen

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"maps"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"
)

// closeReason is the reason that Close sends in each WebSocket close.
const closeReason = "the backend stops"

// maxMessageSize is the greatest size in bytes of a text message that the
// handler decodes. The handler drops a bigger message.
const maxMessageSize = 4 << 10

// AliveRecorder records that a screen reported that it is alive.
type AliveRecorder interface {
	RecordAlive()
}

// helloMessage is the message that the handler sends when a connection
// opens.
type helloMessage struct {
	Type            string `json:"type"`
	AliveIntervalMS int64  `json:"alive_interval_ms"`
}

// screenMessage holds the field of a message from the screen that names its
// kind.
type screenMessage struct {
	Type string `json:"type"`
}

// Handler serves the WebSocket endpoint of the screen.
type Handler struct {
	// hello is the encoded hello message.
	hello []byte
	// recorder records each alive report.
	recorder AliveRecorder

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

// NewHandler returns a Handler that tells each screen to report at
// aliveInterval, and passes each alive report to recorder. aliveInterval
// is a whole number of milliseconds.
func NewHandler(aliveInterval time.Duration, recorder AliveRecorder) *Handler {
	hello, err := json.Marshal(helloMessage{Type: "hello", AliveIntervalMS: aliveInterval.Milliseconds()})
	if err != nil {
		// A struct of a string and an integer always encodes.
		panic(err)
	}
	idle := make(chan struct{})
	close(idle)
	return &Handler{
		hello:    hello,
		recorder: recorder,
		conns:    make(map[*websocket.Conn]net.Conn),
		idle:     idle,
	}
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
// client closes it or Close closes it. It sends the hello message first.
// It passes each alive message to the recorder, and drops every other
// message.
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
	// The loop holds at most maxMessageSize bytes of a message, and streams
	// the rest of a bigger message to io.Discard. So a message of any size
	// is dropped without closing the connection.
	conn.SetReadLimit(-1)

	open := h.add(conn, hw.transport)
	defer h.remove(conn)
	if !open {
		_ = conn.Close(websocket.StatusGoingAway, closeReason)
		return
	}

	ctx := r.Context()
	if err := conn.Write(ctx, websocket.MessageText, h.hello); err != nil {
		return
	}
	for {
		typ, msg, err := conn.Reader(ctx)
		if err != nil {
			return
		}
		var data []byte
		if typ == websocket.MessageText {
			data, err = io.ReadAll(io.LimitReader(msg, maxMessageSize+1))
			if err != nil {
				return
			}
		}
		// The library needs each message read to the end.
		if _, err := io.Copy(io.Discard, msg); err != nil {
			return
		}
		if typ == websocket.MessageText && len(data) <= maxMessageSize {
			h.handleMessage(data)
		}
	}
}

// handleMessage passes an alive message to the recorder, and drops every
// other message.
func (h *Handler) handleMessage(data []byte) {
	var m screenMessage
	if err := json.Unmarshal(data, &m); err != nil {
		return
	}
	if m.Type == "alive" {
		h.recorder.RecordAlive()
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
