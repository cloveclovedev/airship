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

// timeInterval is the interval between two time messages on a connection.
const timeInterval = time.Second

// writeTimeout limits each write of a message. A write that takes longer
// closes its connection.
const writeTimeout = 5 * time.Second

// Ticker delivers a value on Chan at each tick until Stop.
type Ticker interface {
	Chan() <-chan time.Time
	Stop()
}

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

// Handler serves the WebSocket endpoint of the screen.
type Handler struct {
	// now returns the time of the backend.
	now func() time.Time
	// newTicker returns a Ticker that ticks at each interval d.
	newTicker func(d time.Duration) Ticker
	// writeTimeout limits each write of a message.
	writeTimeout time.Duration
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

// NewHandler returns a Handler. now returns the time of the backend, and
// newTicker returns a Ticker that ticks at each interval d. The Handler
// tells each screen to report at aliveInterval, a whole number of
// milliseconds, and passes each alive report to recorder.
func NewHandler(now func() time.Time, newTicker func(d time.Duration) Ticker, aliveInterval time.Duration, recorder AliveRecorder) *Handler {
	return newHandler(now, newTicker, aliveInterval, recorder, writeTimeout)
}

// newHandler is NewHandler with the limit of each write.
func newHandler(now func() time.Time, newTicker func(d time.Duration) Ticker, aliveInterval time.Duration, recorder AliveRecorder, writeTimeout time.Duration) *Handler {
	hello, err := json.Marshal(helloMessage{Type: "hello", AliveIntervalMS: aliveInterval.Milliseconds()})
	if err != nil {
		// A struct of a string and an integer always encodes.
		panic(err)
	}
	idle := make(chan struct{})
	close(idle)
	return &Handler{
		now:          now,
		newTicker:    newTicker,
		writeTimeout: writeTimeout,
		hello:        hello,
		recorder:     recorder,
		conns:        make(map[*websocket.Conn]net.Conn),
		idle:         idle,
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
// client closes it or Close closes it. It sends the hello message first,
// then a time message at once and at each tick. It passes each alive
// message to the recorder, and drops every other message.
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

	ctx, cancel := context.WithCancel(r.Context())
	// The hello message goes first, before the sender of the time messages
	// starts.
	if err := h.write(ctx, conn, h.hello); err != nil {
		cancel()
		return
	}
	sent := make(chan struct{})
	go func() {
		defer close(sent)
		h.sendTime(ctx, conn)
	}()
	// The handler returns only after the sender has stopped.
	defer func() {
		cancel()
		<-sent
	}()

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
	// A map keeps the exact keys. A struct field would also match "Type"
	// or "TYPE".
	var m map[string]json.RawMessage
	if err := json.Unmarshal(data, &m); err != nil {
		return
	}
	var typ string
	if err := json.Unmarshal(m["type"], &typ); err != nil {
		return
	}
	if typ == "alive" {
		h.recorder.RecordAlive()
	}
}

// sendTime sends a time message on conn at once and then at each tick, until
// ctx ends or a write fails. A failed write closes conn, so that the read
// loop of the handler ends too.
func (h *Handler) sendTime(ctx context.Context, conn *websocket.Conn) {
	ticker := h.newTicker(timeInterval)
	defer ticker.Stop()
	for {
		if err := h.writeTime(ctx, conn); err != nil {
			// The library closes the connection after a write that does not
			// finish in time. CloseNow makes the close explicit for every
			// other error. When a close has already started, CloseNow waits
			// for it. The timeout of the close handshake, or the transport
			// close of Close at its limit, bounds that wait.
			_ = conn.CloseNow()
			return
		}
		select {
		case <-ticker.Chan():
		case <-ctx.Done():
			return
		}
	}
}

// writeTime writes one time message with the time of now on conn, within
// the limit of each write.
func (h *Handler) writeTime(ctx context.Context, conn *websocket.Conn) error {
	msg, err := json.Marshal(newTimeMessage(h.now()))
	if err != nil {
		return err
	}
	return h.write(ctx, conn, msg)
}

// write writes msg as one text message on conn, within the limit of each
// write.
func (h *Handler) write(ctx context.Context, conn *websocket.Conn, msg []byte) error {
	ctx, cancel := context.WithTimeout(ctx, h.writeTimeout)
	defer cancel()
	return conn.Write(ctx, websocket.MessageText, msg)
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
