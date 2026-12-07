// Package heartbeat decides whether a screen is alive from the alive reports
// of the screens, and pings while a screen is alive. It knows no WebSocket
// type.
package heartbeat

import (
	"sync"
	"time"
)

// Tracker records the time of the newest alive report of any screen. It is
// safe for use by several goroutines at once.
type Tracker struct {
	// now returns the current time. The time keeps the reading of the
	// monotonic clock, so that a jump of the wall clock does not change the
	// age of a report.
	now func() time.Time
	// maxAge is the greatest age of the newest report while a screen counts
	// as alive.
	maxAge time.Duration

	mu sync.Mutex
	// last is the time of the newest report. It is the zero time before the
	// first report.
	last time.Time
	// reported is true once a screen has reported.
	reported bool
}

// NewTracker returns a Tracker that reads the time from now and counts a
// screen as alive while the newest report is at most maxAge old. Pass
// time.Now, or a clock of a test.
func NewTracker(now func() time.Time, maxAge time.Duration) *Tracker {
	return &Tracker{now: now, maxAge: maxAge}
}

// RecordAlive records that a screen reported that it is alive now.
func (t *Tracker) RecordAlive() {
	t.mu.Lock()
	defer t.mu.Unlock()
	// The time is kept as now returns it. UTC would remove the reading of
	// the monotonic clock.
	t.last = t.now()
	t.reported = true
}

// Alive reports whether the newest report of any screen is at most maxAge
// old. It is false before the first report.
func (t *Tracker) Alive() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.reported && t.now().Sub(t.last) <= t.maxAge
}
