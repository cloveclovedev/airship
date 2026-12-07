package heartbeat

import (
	"context"
	"time"
)

// Pinger sends one ping to the service that alerts when the pings stop. The
// error must hold no secret, because the ping loop logs it.
type Pinger interface {
	Ping(ctx context.Context) error
}

// PingLoop pings while a screen is alive.
type PingLoop struct {
	tracker *Tracker
	pinger  Pinger
	// logf logs a failed ping.
	logf func(format string, args ...any)
}

// NewPingLoop returns a PingLoop that asks tracker whether a screen is
// alive, pings with pinger, and logs each failed ping with logf.
func NewPingLoop(tracker *Tracker, pinger Pinger, logf func(format string, args ...any)) *PingLoop {
	return &PingLoop{tracker: tracker, pinger: pinger, logf: logf}
}

// Run waits for each value on ticks, and then pings once when the tracker
// answers alive. A failed ping is logged, and Run waits for the next value.
// Run returns when ctx ends. The context of each ping ends with ctx.
func (l *PingLoop) Run(ctx context.Context, ticks <-chan time.Time) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticks:
		}
		if !l.tracker.Alive() {
			continue
		}
		// The error of the pinger holds no ping key and no URL.
		if err := l.pinger.Ping(ctx); err != nil && ctx.Err() == nil {
			l.logf("ping failed: %v", err)
		}
	}
}
