package screen

import "time"

// timeMessage tells a screen the time of the backend. The backend sends it
// as one JSON object in a WebSocket text message.
type timeMessage struct {
	// Type is always "time".
	Type string `json:"type"`
	// UnixMS is the time in milliseconds since the Unix epoch.
	UnixMS int64 `json:"unix_ms"`
}

// newTimeMessage returns the time message for t.
func newTimeMessage(t time.Time) timeMessage {
	return timeMessage{Type: "time", UnixMS: t.UnixMilli()}
}
