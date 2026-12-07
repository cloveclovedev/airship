package screen

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/cloveclovedev/airship/internal/heartbeat"
)

// fakeClock is the time source and the ticker source of a Handler in the
// tests. The tests set the time and send each tick themselves.
type fakeClock struct {
	mu  sync.Mutex
	now time.Time
	// tickers receives each ticker that the Handler starts.
	tickers chan *fakeTicker
}

// newFakeClock returns a fakeClock at now.
func newFakeClock(now time.Time) *fakeClock {
	return &fakeClock{now: now, tickers: make(chan *fakeTicker, 8)}
}

// Now returns the time that set last.
func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

// set changes the time.
func (c *fakeClock) set(now time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = now
}

// NewTicker returns a new fakeTicker and sends it on tickers.
func (c *fakeClock) NewTicker(d time.Duration) Ticker {
	t := &fakeTicker{interval: d, c: make(chan time.Time), stopped: make(chan struct{})}
	c.tickers <- t
	return t
}

// ticker returns the next ticker that the Handler starts.
func (c *fakeClock) ticker(t *testing.T) *fakeTicker {
	t.Helper()
	select {
	case tk := <-c.tickers:
		return tk
	case <-time.After(5 * time.Second):
		t.Fatal("the handler started no ticker")
		return nil
	}
}

// fakeTicker ticks only when a test calls tick.
type fakeTicker struct {
	interval time.Duration
	c        chan time.Time
	stop     sync.Once
	stopped  chan struct{}
}

func (tk *fakeTicker) Chan() <-chan time.Time { return tk.c }

func (tk *fakeTicker) Stop() { tk.stop.Do(func() { close(tk.stopped) }) }

// tick fails when the sender does not take the tick within 5 seconds.
func (tk *fakeTicker) tick(t *testing.T) {
	t.Helper()
	select {
	case tk.c <- time.Time{}:
	case <-time.After(5 * time.Second):
		t.Fatal("the sender did not take the tick")
	}
}

// expectStopped fails when the ticker is not stopped.
func (tk *fakeTicker) expectStopped(t *testing.T) {
	t.Helper()
	select {
	case <-tk.stopped:
	default:
		t.Fatal("the sender did not stop its ticker")
	}
}

// testAliveInterval is the alive interval of the test servers.
const testAliveInterval = 10 * time.Second

// testHello is the hello message of the test servers.
const testHello = `{"type":"hello","alive_interval_ms":10000}`

// fakeRecorder counts the alive reports. RecordAlive never blocks, so a
// server whose recorder nothing reads keeps reading messages.
type fakeRecorder struct {
	count atomic.Int64
	// notify receives a value after a report, unless it holds one already.
	notify chan struct{}
	// checked is the count that expectRecords has checked last.
	checked int64
}

// newFakeRecorder returns a fakeRecorder.
func newFakeRecorder() *fakeRecorder {
	return &fakeRecorder{notify: make(chan struct{}, 1)}
}

// RecordAlive counts the report and wakes expectRecords.
func (r *fakeRecorder) RecordAlive() {
	r.count.Add(1)
	select {
	case r.notify <- struct{}{}:
	default:
	}
}

// expectRecords fails when the recorder does not receive exactly n alive
// reports after the last check. The caller has written a valid alive report
// last, so its record shows that the handler has read every message before
// it.
func (r *fakeRecorder) expectRecords(t *testing.T, n int) {
	t.Helper()
	want := r.checked + int64(n)
	timeout := time.After(5 * time.Second)
	for r.count.Load() < want {
		select {
		case <-r.notify:
		case <-timeout:
			t.Fatalf("the recorder received %d alive reports, want %d", r.count.Load()-r.checked, n)
		}
	}
	if got := r.count.Load(); got != want {
		t.Fatalf("the recorder received %d alive reports, want %d", got-r.checked, n)
	}
	r.checked = want
}

// startTime is the time of the fakeClock of each test server.
var startTime = time.Date(2026, 12, 7, 0, 0, 0, 123_000_000, time.UTC)

// newServer serves the screen routes and returns the WebSocket address of
// /ws, with a channel that receives a value each time a request handler
// returns.
func newServer(t *testing.T) (string, <-chan struct{}) {
	t.Helper()
	url, returned, _, _ := newServerWithHandler(t)
	return url, returned
}

// newServerWithHandler is newServer that also returns the Handler and its
// fakeClock.
func newServerWithHandler(t *testing.T) (string, <-chan struct{}, *Handler, *fakeClock) {
	t.Helper()
	clock := newFakeClock(startTime)
	h := NewHandler(clock.Now, clock.NewTicker, testAliveInterval, newFakeRecorder())
	url, returned := serveHandler(t, h, nil)
	return url, returned, h, clock
}

// newServerWithRecorder is newServer with the recorder of the alive
// reports.
func newServerWithRecorder(t *testing.T, recorder AliveRecorder) (string, <-chan struct{}) {
	t.Helper()
	clock := newFakeClock(startTime)
	return serveHandler(t, NewHandler(clock.Now, clock.NewTicker, testAliveInterval, recorder), nil)
}

// serveHandler serves the routes of h, and returns the WebSocket address of
// /ws with a channel that receives a value each time a request handler
// returns. wrap, when it is not nil, wraps the listener of the server.
func serveHandler(t *testing.T, h *Handler, wrap func(net.Listener) net.Listener) (string, <-chan struct{}) {
	t.Helper()
	mux := http.NewServeMux()
	h.Register(mux)

	returned := make(chan struct{}, 8)
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mux.ServeHTTP(w, r)
		returned <- struct{}{}
	}))
	if wrap != nil {
		srv.Listener = wrap(srv.Listener)
	}
	srv.Start()
	t.Cleanup(srv.Close)
	return "ws" + strings.TrimPrefix(srv.URL, "http") + "/ws", returned
}

// expectTime fails when the next message on conn is not a time message
// with the time want.
func expectTime(t *testing.T, conn *websocket.Conn, want time.Time) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	typ, data, err := conn.Read(ctx)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if typ != websocket.MessageText {
		t.Fatalf("message type = %v, want %v", typ, websocket.MessageText)
	}
	var got map[string]any
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("decode %q: %v", data, err)
	}
	wantMsg := map[string]any{"type": "time", "unix_ms": float64(want.UnixMilli())}
	if !maps.Equal(got, wantMsg) {
		t.Fatalf("message = %s, want %v", data, wantMsg)
	}
}

// dial opens a WebSocket connection to url.
func dial(t *testing.T, url string) *websocket.Conn {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conn, _, err := websocket.Dial(ctx, url, nil)
	if err != nil {
		t.Fatalf("dial %s: %v", url, err)
	}
	t.Cleanup(func() { conn.CloseNow() })
	return conn
}

// dialScreen opens a WebSocket connection to url, and fails when the first
// message is not the hello message.
func dialScreen(t *testing.T, url string) *websocket.Conn {
	t.Helper()
	conn := dial(t, url)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	typ, data, err := conn.Read(ctx)
	if err != nil {
		t.Fatalf("read the first message: %v", err)
	}
	if typ != websocket.MessageText || string(data) != testHello {
		t.Fatalf("first message = %v %s, want text %s", typ, data, testHello)
	}
	return conn
}

// write sends one message on conn.
func write(t *testing.T, conn *websocket.Conn, typ websocket.MessageType, data string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := conn.Write(ctx, typ, []byte(data)); err != nil {
		t.Fatalf("write: %v", err)
	}
}

// expectOpenAndSilent fails when conn receives a message or closes within
// wait, or when a request handler returns. Read the hello message and
// the time message of the open first. Afterwards conn can only write.
func expectOpenAndSilent(t *testing.T, conn *websocket.Conn, returned <-chan struct{}, wait time.Duration) {
	t.Helper()
	// CloseRead reads in the background and cancels readCtx when a message
	// arrives or the connection closes.
	readCtx := conn.CloseRead(context.Background())
	time.Sleep(wait)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := conn.Ping(ctx); err != nil {
		t.Fatalf("ping: %v", err)
	}
	if readCtx.Err() != nil {
		t.Fatal("the connection received a message or closed")
	}
	expectNoReturn(t, returned)
}

// expectReturn fails when no request handler returns within 5 seconds.
func expectReturn(t *testing.T, returned <-chan struct{}) {
	t.Helper()
	select {
	case <-returned:
	case <-time.After(5 * time.Second):
		t.Fatal("the handler did not return")
	}
}

// expectNoReturn fails when a request handler has returned.
func expectNoReturn(t *testing.T, returned <-chan struct{}) {
	t.Helper()
	select {
	case <-returned:
		t.Fatal("the handler returned while the connection was open")
	default:
	}
}

func TestWSHoldsConnectionAndSendsNothingWithoutTick(t *testing.T) {
	url, returned := newServer(t)
	conn := dialScreen(t, url)
	expectTime(t, conn, startTime)

	expectOpenAndSilent(t, conn, returned, 300*time.Millisecond)
}

func TestWSDropsReceivedMessages(t *testing.T) {
	url, returned := newServer(t)
	conn := dialScreen(t, url)
	expectTime(t, conn, startTime)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := conn.Write(ctx, websocket.MessageText, []byte("hello")); err != nil {
		t.Fatalf("write: %v", err)
	}
	if err := conn.Write(ctx, websocket.MessageBinary, []byte{1, 2, 3}); err != nil {
		t.Fatalf("write: %v", err)
	}
	// Bigger than the default read limit of the library, 32768 bytes.
	if err := conn.Write(ctx, websocket.MessageBinary, make([]byte, 40000)); err != nil {
		t.Fatalf("write: %v", err)
	}

	expectOpenAndSilent(t, conn, returned, 300*time.Millisecond)
}

func TestWSHoldsTwoConnectionsAtOnce(t *testing.T) {
	url, returned := newServer(t)
	first := dialScreen(t, url)
	second := dialScreen(t, url)
	expectTime(t, first, startTime)
	expectTime(t, second, startTime)

	expectOpenAndSilent(t, first, returned, 300*time.Millisecond)
	expectOpenAndSilent(t, second, returned, 0)
}

func TestWSSendsTimeAtOpenAndAtEachTick(t *testing.T) {
	url, _, _, clock := newServerWithHandler(t)
	conn := dialScreen(t, url)

	expectTime(t, conn, startTime)
	tk := clock.ticker(t)
	if tk.interval != time.Second {
		t.Fatalf("ticker interval = %v, want %v", tk.interval, time.Second)
	}
	for i := 1; i <= 3; i++ {
		now := startTime.Add(time.Duration(i) * time.Second)
		clock.set(now)
		tk.tick(t)
		expectTime(t, conn, now)
	}
}

func TestWSSendsTimeToTwoConnections(t *testing.T) {
	url, _, _, clock := newServerWithHandler(t)
	first := dialScreen(t, url)
	expectTime(t, first, startTime)
	firstTicker := clock.ticker(t)
	later := startTime.Add(500 * time.Millisecond)
	clock.set(later)
	second := dialScreen(t, url)
	expectTime(t, second, later)
	secondTicker := clock.ticker(t)

	now := startTime.Add(time.Second)
	clock.set(now)
	firstTicker.tick(t)
	secondTicker.tick(t)
	expectTime(t, first, now)
	expectTime(t, second, now)
}

func TestWSReturnsAndStopsSenderAfterClientCloses(t *testing.T) {
	url, returned, _, clock := newServerWithHandler(t)
	conn := dialScreen(t, url)
	expectTime(t, conn, startTime)
	tk := clock.ticker(t)

	if err := conn.Close(websocket.StatusNormalClosure, ""); err != nil {
		t.Fatalf("close: %v", err)
	}
	expectReturn(t, returned)
	// The handler returns only after the sender stops.
	tk.expectStopped(t)
}

func TestWSSendsHelloFirst(t *testing.T) {
	url, _ := newServer(t)

	dialScreen(t, url)
}

func TestWSRecordsAliveReport(t *testing.T) {
	recorder := newFakeRecorder()
	url, _ := newServerWithRecorder(t, recorder)
	conn := dialScreen(t, url)

	write(t, conn, websocket.MessageText, `{"type":"alive"}`)
	recorder.expectRecords(t, 1)
	write(t, conn, websocket.MessageText, `{"type":"alive"}`)
	recorder.expectRecords(t, 1)
}

func TestWSDropsOtherMessagesAndStaysOpen(t *testing.T) {
	// A valid alive report padded to n bytes.
	padded := func(n int) string {
		const head, tail = `{"type":"alive","pad":"`, `"}`
		return head + strings.Repeat("x", n-len(head)-len(tail)) + tail
	}
	tests := map[string]struct {
		typ  websocket.MessageType
		data string
	}{
		"malformed JSON":         {websocket.MessageText, `{"type":"alive"`},
		"not an object":          {websocket.MessageText, `"alive"`},
		"empty text":             {websocket.MessageText, ``},
		"unknown type":           {websocket.MessageText, `{"type":"alive2"}`},
		"no type":                {websocket.MessageText, `{}`},
		"hello from the screen":  {websocket.MessageText, testHello},
		"binary alive":           {websocket.MessageBinary, `{"type":"alive"}`},
		"alive over 4 KiB":       {websocket.MessageText, padded(maxMessageSize + 1)},
		"alive far over 4 KiB":   {websocket.MessageText, padded(100000)},
		"binary far over 4 KiB":  {websocket.MessageBinary, padded(100000)},
		"type with wrong letter": {websocket.MessageText, `{"type":"Alive"}`},
		"key with upper case":    {websocket.MessageText, `{"Type":"alive"}`},
		"key in upper case":      {websocket.MessageText, `{"TYPE":"alive"}`},
		"type is not a string":   {websocket.MessageText, `{"type":1}`},
		"null":                   {websocket.MessageText, `null`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			recorder := newFakeRecorder()
			url, returned := newServerWithRecorder(t, recorder)
			conn := dialScreen(t, url)

			write(t, conn, tt.typ, tt.data)
			// The handler reads the messages in order, so the record of this
			// report shows that it has read the message before it.
			write(t, conn, websocket.MessageText, `{"type":"alive"}`)

			recorder.expectRecords(t, 1)
			expectNoReturn(t, returned)
		})
	}
}

func TestWSRecordsAliveOfExactly4KiB(t *testing.T) {
	recorder := newFakeRecorder()
	url, _ := newServerWithRecorder(t, recorder)
	conn := dialScreen(t, url)

	const head, tail = `{"type":"alive","pad":"`, `"}`
	data := head + strings.Repeat("x", maxMessageSize-len(head)-len(tail)) + tail
	write(t, conn, websocket.MessageText, data)

	recorder.expectRecords(t, 1)
}

// testClock is a clock that moves only when a test advances it.
type testClock struct {
	mu  sync.Mutex
	now time.Time
}

// Now returns the time of the clock.
func (c *testClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

// Advance moves the clock forward by d.
func (c *testClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

// signalingTracker passes each alive report to a heartbeat.Tracker, then
// sends a value on recorded.
type signalingTracker struct {
	*heartbeat.Tracker
	recorded chan struct{}
}

// RecordAlive records the report in the Tracker, then sends a value on
// recorded.
func (s *signalingTracker) RecordAlive() {
	s.Tracker.RecordAlive()
	s.recorded <- struct{}{}
}

func TestWSTrackerStaysAliveWhileOneOfTwoScreensReports(t *testing.T) {
	const maxAge = 30 * time.Second
	clock := &testClock{now: time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)}
	tracker := &signalingTracker{
		Tracker:  heartbeat.NewTracker(clock.Now, maxAge),
		recorded: make(chan struct{}, 16),
	}
	url, _ := newServerWithRecorder(t, tracker)
	reporting := dialScreen(t, url)
	// The second screen is connected and never reports.
	dialScreen(t, url)

	report := func() {
		t.Helper()
		write(t, reporting, websocket.MessageText, `{"type":"alive"}`)
		select {
		case <-tracker.recorded:
		case <-time.After(5 * time.Second):
			t.Fatal("the tracker received no alive report")
		}
	}

	if tracker.Alive() {
		t.Fatal("Alive = true before any report, want false")
	}
	for range 6 {
		report()
		clock.Advance(testAliveInterval)
		if !tracker.Alive() {
			t.Fatalf("Alive = false %v after a report, want true", testAliveInterval)
		}
	}

	// The reporting screen stops.
	clock.Advance(maxAge - testAliveInterval)
	if !tracker.Alive() {
		t.Fatalf("Alive = false %v after the last report, want true", maxAge)
	}
	clock.Advance(time.Millisecond)
	if tracker.Alive() {
		t.Fatalf("Alive = true more than %v after the last report, want false", maxAge)
	}
}

func TestWSRejectsCrossOrigin(t *testing.T) {
	url, _ := newServer(t)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conn, resp, err := websocket.Dial(ctx, url, &websocket.DialOptions{
		HTTPHeader: http.Header{"Origin": []string{"http://example.com"}},
	})
	if err == nil {
		conn.CloseNow()
		t.Fatal("dial with a foreign Origin succeeded")
	}
	if resp == nil || resp.StatusCode != http.StatusForbidden {
		t.Fatalf("dial with a foreign Origin: response %v, want status %d", resp, http.StatusForbidden)
	}
}

func TestWSRejectsPlainRequest(t *testing.T) {
	clock := newFakeClock(startTime)
	mux := http.NewServeMux()
	NewHandler(clock.Now, clock.NewTicker, testAliveInterval, newFakeRecorder()).Register(mux)

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/ws", nil))

	if rec.Code < 400 {
		t.Fatalf("GET /ws without upgrade status = %d, want an error status", rec.Code)
	}
}

// readClose reads from conn in the background, drops each message, and
// sends the error of the first failed read, which a close of the server
// ends.
func readClose(conn *websocket.Conn) <-chan error {
	read := make(chan error, 1)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		for {
			if _, _, err := conn.Read(ctx); err != nil {
				read <- err
				return
			}
		}
	}()
	return read
}

// expectGoingAway fails when read does not deliver a WebSocket close with
// the status going away within 5 seconds.
func expectGoingAway(t *testing.T, read <-chan error) {
	t.Helper()
	select {
	case err := <-read:
		if got := websocket.CloseStatus(err); got != websocket.StatusGoingAway {
			t.Fatalf("read error = %v, want a close with status %v", err, websocket.StatusGoingAway)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the client read no close")
	}
}

func TestCloseSendsGoingAwayToEachConnection(t *testing.T) {
	url, returned, h, _ := newServerWithHandler(t)
	first := readClose(dial(t, url))
	second := readClose(dial(t, url))
	expectNoReturn(t, returned)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := h.Close(ctx); err != nil {
		t.Fatalf("Close: %v", err)
	}

	expectGoingAway(t, first)
	expectGoingAway(t, second)
	expectReturn(t, returned)
	expectReturn(t, returned)
}

func TestCloseReturnsWithNoConnection(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	clock := newFakeClock(startTime)
	if err := NewHandler(clock.Now, clock.NewTicker, testAliveInterval, newFakeRecorder()).Close(ctx); err != nil {
		t.Fatalf("Close: %v", err)
	}
}

func TestCloseDropsConnectionThatDoesNotAnswer(t *testing.T) {
	url, returned, h, _ := newServerWithHandler(t)
	// The client never reads, so it never answers the close.
	dial(t, url)
	expectNoReturn(t, returned)

	// The library waits up to 5 seconds for an answer, so a return well
	// before that comes from the limit of ctx.
	const limit = 200 * time.Millisecond
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	start := time.Now()
	err := h.Close(ctx)
	elapsed := time.Since(start)

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Close error = %v, want %v", err, context.DeadlineExceeded)
	}
	if elapsed > 2*time.Second {
		t.Fatalf("Close returned after %v, want about %v", elapsed, limit)
	}
	// Close dropped the connection, so the handler returns without the wait
	// of the library.
	select {
	case <-returned:
	case <-time.After(2 * time.Second):
		t.Fatal("the handler did not return after Close dropped the connection")
	}
}

func TestWSClosesNewConnectionAfterClose(t *testing.T) {
	url, returned, h, _ := newServerWithHandler(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := h.Close(ctx); err != nil {
		t.Fatalf("Close: %v", err)
	}

	read := readClose(dial(t, url))

	expectGoingAway(t, read)
	expectReturn(t, returned)
}

func TestCloseAgainWaitsForConnectionAcceptedAfterClose(t *testing.T) {
	url, returned, h, _ := newServerWithHandler(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := h.Close(ctx); err != nil {
		t.Fatalf("first Close: %v", err)
	}
	// The client never reads, so it never answers the close of its handler.
	dial(t, url)

	const limit = 200 * time.Millisecond
	ctx2, cancel2 := context.WithTimeout(context.Background(), limit)
	defer cancel2()
	start := time.Now()
	err := h.Close(ctx2)
	elapsed := time.Since(start)

	// The handler of the new connection still waits for the answer, so
	// Close waits for it until the limit.
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("second Close error = %v, want %v", err, context.DeadlineExceeded)
	}
	if elapsed > 2*time.Second {
		t.Fatalf("second Close returned after %v, want about %v", elapsed, limit)
	}
	select {
	case <-returned:
	case <-time.After(2 * time.Second):
		t.Fatal("the handler did not return after Close dropped the connection")
	}
}
