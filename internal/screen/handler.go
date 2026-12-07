// Package screen accepts the WebSocket connections of the screen.
package screen

import (
	"io"
	"log"
	"net/http"

	"github.com/coder/websocket"
)

// Handler serves the WebSocket endpoint of the screen.
type Handler struct{}

// NewHandler returns a Handler.
func NewHandler() *Handler {
	return &Handler{}
}

// Register adds the screen routes to mux.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /ws", h.ws)
}

// ws upgrades the request to a WebSocket connection and holds it until the
// client closes it. It sends no message and drops each message that it reads.
func (h *Handler) ws(w http.ResponseWriter, r *http.Request) {
	// Accept rejects a cross-origin request by default, and writes the error
	// response itself.
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		log.Printf("screen: accept: %v", err)
		return
	}
	defer conn.CloseNow()
	// The loop streams each message to io.Discard, so a message of any size
	// is dropped without holding it in memory.
	conn.SetReadLimit(-1)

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
