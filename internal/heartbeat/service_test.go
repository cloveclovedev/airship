package heartbeat

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

// fakePinger records each ping on a channel and returns err.
type fakePinger struct {
	pings chan context.Context
	err   error
}

// newFakePinger returns a fakePinger that returns err from each ping.
func newFakePinger(err error) *fakePinger {
	return &fakePinger{pings: make(chan context.Context, 10), err: err}
}

// Ping records the ping.
func (p *fakePinger) Ping(ctx context.Context) error {
	p.pings <- ctx
	return p.err
}

// startLoop runs a PingLoop with tracker and pinger until the test ends. It
// returns the channel of the ticks, the channel of the log lines, and a
// function that ends the loop and waits for Run to return.
func startLoop(t *testing.T, tracker *Tracker, pinger Pinger) (chan<- time.Time, <-chan string, func()) {
	t.Helper()
	ticks := make(chan time.Time)
	lines := make(chan string, 10)
	logf := func(format string, args ...any) { lines <- fmt.Sprintf(format, args...) }
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		NewPingLoop(tracker, pinger, logf).Run(ctx, ticks)
	}()
	stop := func() {
		cancel()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Fatal("Run did not return after the context ended")
		}
	}
	t.Cleanup(stop)
	return ticks, lines, stop
}

// expectPing fails when pinger records no ping within a timeout.
func expectPing(t *testing.T, pinger *fakePinger) context.Context {
	t.Helper()
	select {
	case ctx := <-pinger.pings:
		return ctx
	case <-time.After(5 * time.Second):
		t.Fatal("no ping")
		return nil
	}
}

// expectNoPing fails when pinger has recorded a ping.
func expectNoPing(t *testing.T, pinger *fakePinger) {
	t.Helper()
	select {
	case <-pinger.pings:
		t.Fatal("got a ping, want none")
	default:
	}
}

func TestPingLoopPingsAtEachTickWhileAlive(t *testing.T) {
	clock := newFakeClock()
	tracker := NewTracker(clock.Now, maxAge)
	pinger := newFakePinger(nil)
	ticks, _, stop := startLoop(t, tracker, pinger)

	for range 3 {
		clock.Advance(time.Minute)
		tracker.RecordAlive()
		ticks <- clock.Now()
		expectPing(t, pinger)
	}
	stop()
	expectNoPing(t, pinger)
}

func TestPingLoopSendsNothingBeforeFirstReport(t *testing.T) {
	clock := newFakeClock()
	tracker := NewTracker(clock.Now, maxAge)
	pinger := newFakePinger(nil)
	ticks, _, stop := startLoop(t, tracker, pinger)

	ticks <- clock.Now()
	ticks <- clock.Now()
	stop()
	expectNoPing(t, pinger)
}

func TestPingLoopSendsNothingAfterMaxAgePasses(t *testing.T) {
	clock := newFakeClock()
	tracker := NewTracker(clock.Now, maxAge)
	pinger := newFakePinger(nil)
	tracker.RecordAlive()
	clock.Advance(maxAge + time.Nanosecond)
	ticks, _, stop := startLoop(t, tracker, pinger)

	ticks <- clock.Now()
	ticks <- clock.Now()
	stop()
	expectNoPing(t, pinger)
}

func TestPingLoopLogsFailedPingAndContinues(t *testing.T) {
	clock := newFakeClock()
	tracker := NewTracker(clock.Now, maxAge)
	pinger := newFakePinger(errors.New(`ping the check "airship": status 500`))
	ticks, lines, stop := startLoop(t, tracker, pinger)

	tracker.RecordAlive()
	// Wait for the log line of each failed ping before the next tick and
	// before stop, so that the end of the context cannot drop a line.
	for range 2 {
		ticks <- clock.Now()
		expectPing(t, pinger)
		select {
		case line := <-lines:
			if want := `ping failed: ping the check "airship": status 500`; line != want {
				t.Fatalf("log line = %q, want %q", line, want)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("no log line for the failed ping")
		}
	}
	stop()
}

func TestPingLoopEndsPingWithContext(t *testing.T) {
	clock := newFakeClock()
	tracker := NewTracker(clock.Now, maxAge)
	pinger := newFakePinger(nil)
	ticks, lines, stop := startLoop(t, tracker, pinger)

	tracker.RecordAlive()
	ticks <- clock.Now()
	ctx := expectPing(t, pinger)
	stop()

	if ctx.Err() == nil {
		t.Fatal("the context of the ping did not end with the context of Run")
	}
	select {
	case line := <-lines:
		t.Fatalf("log line %q after the end, want none", line)
	default:
	}
}
