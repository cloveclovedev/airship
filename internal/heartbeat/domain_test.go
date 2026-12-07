package heartbeat

import (
	"sync"
	"testing"
	"time"
)

// fakeClock is a clock that moves only when a test advances it.
type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

// newFakeClock returns a fakeClock at a fixed time.
func newFakeClock() *fakeClock {
	return &fakeClock{now: time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)}
}

// Now returns the time of the clock.
func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

// Advance moves the clock forward by d.
func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

const maxAge = 30 * time.Second

func TestTrackerIsNotAliveBeforeFirstReport(t *testing.T) {
	clock := newFakeClock()
	tracker := NewTracker(clock.Now, maxAge)

	if tracker.Alive() {
		t.Fatal("Alive = true before any report, want false")
	}
}

func TestTrackerIsAliveUntilMaxAgePasses(t *testing.T) {
	clock := newFakeClock()
	tracker := NewTracker(clock.Now, maxAge)

	tracker.RecordAlive()
	if !tracker.Alive() {
		t.Fatal("Alive = false just after a report, want true")
	}

	clock.Advance(maxAge)
	if !tracker.Alive() {
		t.Fatalf("Alive = false %v after a report, want true", maxAge)
	}

	clock.Advance(time.Nanosecond)
	if tracker.Alive() {
		t.Fatalf("Alive = true more than %v after a report, want false", maxAge)
	}
}

func TestTrackerUsesNewestReport(t *testing.T) {
	clock := newFakeClock()
	tracker := NewTracker(clock.Now, maxAge)

	tracker.RecordAlive()
	clock.Advance(20 * time.Second)
	tracker.RecordAlive()
	clock.Advance(20 * time.Second)
	if !tracker.Alive() {
		t.Fatal("Alive = false 20s after the newest report, want true")
	}

	clock.Advance(11 * time.Second)
	if tracker.Alive() {
		t.Fatal("Alive = true 31s after the newest report, want false")
	}

	tracker.RecordAlive()
	if !tracker.Alive() {
		t.Fatal("Alive = false just after a report that follows a pause, want true")
	}
}
