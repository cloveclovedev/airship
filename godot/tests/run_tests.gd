extends SceneTree

## Runs the tests of the clock, the connection, and the pointer. Run it with:
##   scripts/test-godot.sh
## The run ends with status 0 when every test passes, and 1 otherwise.
## Godot itself ends with status 0 when this script cannot be loaded, so
## scripts/test-godot.sh also needs a line "<n> checks, 0 failures".

const Clock = preload("res://clock.gd")
const Connection = preload("res://connection.gd")
const Pointer = preload("res://pointer.gd")


## Counts the errors and the warnings that the engine logs, so that a test
## can check that a call raises none.
class ErrorCounter extends Logger:
	var count := 0

	func _log_error(_function: String, _file: String, _line: int, _code: String, _rationale: String, _editor_notify: bool, _error_type: int, _script_backtrace: Array[ScriptBacktrace]) -> void:
		count += 1

	func _log_message(_message: String, error: bool) -> void:
		if error:
			count += 1


## Counts the lines that the app prints and the errors and the warnings that
## the engine logs, and keeps the printed lines.
class LineCounter extends Logger:
	var count := 0
	var messages: Array[String] = []

	func _log_error(_function: String, _file: String, _line: int, _code: String, _rationale: String, _editor_notify: bool, _error_type: int, _script_backtrace: Array[ScriptBacktrace]) -> void:
		count += 1

	func _log_message(message: String, _error: bool) -> void:
		count += 1
		messages.append(message)


## The interval that the fake backend names in its hello message. It is short,
## so that the test ends soon.
const ALIVE_INTERVAL_MS := 300
## The interval of the second hello on the same connection, which replaces
## ALIVE_INTERVAL_MS.
const SECOND_ALIVE_INTERVAL_MS := 700
## The time from the open to a hello with an invalid interval. It starts
## nothing.
const INVALID_HELLO_DELAY_MS := 100
## The time from the open to the first valid hello of the fake backend. The
## app must send nothing in this time, also after the invalid hello.
const HELLO_DELAY_MS := 500
## The number of alive messages that the fake backend waits for after each
## valid hello.
const ALIVE_COUNT := 3
## The greatest distance in milliseconds between the gap of two alive
## messages and their interval. The app and the fake backend each work
## once in a frame, so a gap moves by up to a few frames.
const ALIVE_GAP_TOLERANCE_MS := 150
## The time limit of the test with the fake backend.
const FAKE_BACKEND_TIMEOUT_MS := 15000
## The retry interval of the scene in the test of the outage. It is short, so
## that the test ends soon.
const OUTAGE_RETRY_SECONDS := 0.2
## The number of failed retries in one outage before the backend starts.
const OUTAGE_RETRIES := 3
## The time limit of the test of the outage.
const OUTAGE_TIMEOUT_MS := 15000


## A WebSocket server for one test, inside the test run. It accepts each
## connection of the app in turn, and records each packet from the app with
## the engine tick of its arrival.
class FakeBackend extends RefCounted:
	var server := TCPServer.new()
	var peer: WebSocketPeer
	## The tick of the open of the current connection, or -1.
	var open_msec := -1
	## Each packet of the current connection: [text, is_string, tick].
	var packets: Array = []
	## The error of the last accept_stream, or OK.
	var accept_error := OK

	func listen() -> int:
		# For port 0, the system chooses a free port, and get_local_port reads it.
		var err := server.listen(0, "127.0.0.1")
		if err != OK:
			return 0
		return server.get_local_port()

	## Polls the server and the current connection. Returns the ready state
	## of the current connection, and STATE_CLOSED with no connection.
	func poll(now_msec: int) -> WebSocketPeer.State:
		if peer == null:
			if not server.is_connection_available():
				return WebSocketPeer.STATE_CLOSED
			peer = WebSocketPeer.new()
			accept_error = peer.accept_stream(server.take_connection())
			if accept_error != OK:
				peer = null
				return WebSocketPeer.STATE_CLOSED
		peer.poll()
		var state := peer.get_ready_state()
		if state == WebSocketPeer.STATE_OPEN and open_msec < 0:
			open_msec = now_msec
		while peer.get_available_packet_count() > 0:
			var packet := peer.get_packet()
			packets.append([packet.get_string_from_utf8(), peer.was_string_packet(), now_msec])
		return state

	## Forgets the current connection, so that the next poll accepts the next
	## one.
	func next_connection() -> void:
		peer = null
		open_msec = -1
		packets = []


var _failures := 0
var _checks := 0
var _scene: Node
var _invalid_scene: Node
var _frames := 0
var _alive_scene: Node
var _backend: FakeBackend
var _backend_start_msec := 0
## The step of the test with the fake backend: "first", "closing", "second",
## then "done".
var _backend_step := "first"
var _invalid_hello_msec := -1
var _hello_msec := -1
var _second_hello_msec := -1
var _first_packets: Array = []
var _outage_scene: Node
var _outage_backend: FakeBackend
var _outage_port := 0
## The address of the outage scene at its start.
var _outage_url := ""
var _outage_counter: LineCounter
var _outage_start_msec := 0
## The step of the test of the outage: "retrying", "opening", then "done".
var _outage_step := "retrying"
## Each WebSocketPeer that the outage scene used, one for each try.
var _outage_sockets: Array = []


func _initialize() -> void:
	_test_format_around_utc_day_boundary()
	_test_weekday_names()
	_test_project_viewport_fits_the_display()
	_test_project_window_is_fullscreen()
	_test_backend_url_from_user_args()
	_test_time_message_sets_backend_line()
	_test_other_messages_keep_backend_line()
	_test_notice_visible_unless_open()
	_test_notice_visible_when_open_and_silent()
	_test_notice_follows_packets_over_time()
	_test_alive_interval_from_hello()
	_test_alive_interval_ignores_other_messages()
	_test_outage_line()
	_test_pointer_visible_over_time()
	# The scene gets _ready only after the tree starts, so the main scene is
	# checked in the first frame.
	var packed := load("res://main.tscn") as PackedScene
	_expect_true(packed != null, "res://main.tscn loads")
	if packed == null:
		return
	_scene = packed.instantiate()
	# Nothing listens on port 9, so the test opens no real connection.
	_scene.backend_url = "ws://127.0.0.1:9/ws"
	root.add_child(_scene)
	_invalid_scene = packed.instantiate()
	_invalid_scene.backend_url = "http://127.0.0.1/ws"
	root.add_child(_invalid_scene)
	_backend = FakeBackend.new()
	var port := _backend.listen()
	_expect_true(port > 0, "the fake backend listens")
	if port > 0:
		_alive_scene = packed.instantiate()
		_alive_scene.backend_url = "ws://127.0.0.1:%d/ws" % port
		root.add_child(_alive_scene)
		_backend_start_msec = Time.get_ticks_msec()


func _process(_delta: float) -> bool:
	_frames += 1
	# The tree calls this function before _process of the nodes, so the
	# nodes have run _process once only in the second frame.
	if _scene != null and _frames < 2:
		_test_main_scene_hides_pointer_in_ready()
		return false
	if _scene != null and _frames == 2:
		_test_main_scene_shows_current_time()
		_test_main_scene_uses_the_font()
		_test_main_scene_renders_again_each_second()
		_test_main_scene_shows_notice_before_connection()
		_test_main_scene_stops_retry_on_invalid_url()
		_test_main_scene_shows_pointer_on_motion()
		_invalid_scene.queue_free()
	# The scene hides the pointer in its _process, so the check of the hiding
	# again waits for the frame after the motion.
	if _scene != null and _frames == 3:
		_test_main_scene_hides_pointer_after_idle()
		_scene.queue_free()
	if _alive_scene != null and _backend_step != "done":
		if Time.get_ticks_msec() - _backend_start_msec < FAKE_BACKEND_TIMEOUT_MS:
			_step_fake_backend()
			return false
		_expect_true(false, "the test with the fake backend ends within %d ms, at step %s" % [FAKE_BACKEND_TIMEOUT_MS, _backend_step])
	if _alive_scene != null and not _alive_scene.is_queued_for_deletion():
		_alive_scene.queue_free()
	# The test of the outage counts every line of the run, so it starts only
	# after the other scenes are gone. A queued scene runs until the end of
	# its frame.
	if _outage_step != "done":
		if is_instance_valid(_alive_scene):
			return false
		if _outage_scene == null:
			_start_outage()
		if Time.get_ticks_msec() - _outage_start_msec < OUTAGE_TIMEOUT_MS:
			_step_outage()
			if _outage_step != "done":
				return false
		else:
			_expect_true(false, "the test of the outage ends within %d ms, at step %s" % [OUTAGE_TIMEOUT_MS, _outage_step])
		_stop_outage()
	print("%d checks, %d failures" % [_checks, _failures])
	quit(1 if _failures > 0 else 0)
	return true


## Moves the test with the fake backend one frame on. On the first
## connection, the fake backend sends a hello with an invalid interval, then a
## valid hello late, and waits for ALIVE_COUNT alive messages. Then it sends a
## second hello with another interval, waits for ALIVE_COUNT more, and closes
## the connection. On the second connection, it sends no hello and waits for
## three intervals.
func _step_fake_backend() -> void:
	var now := Time.get_ticks_msec()
	var state := _backend.poll(now)
	if _backend.accept_error != OK:
		_expect_true(false, "the fake backend accepts the connection: %s" % error_string(_backend.accept_error))
		_backend_step = "done"
		return
	var open := state == WebSocketPeer.STATE_OPEN
	match _backend_step:
		"first":
			if not open:
				return
			var since_open := now - _backend.open_msec
			if _invalid_hello_msec < 0 and since_open >= INVALID_HELLO_DELAY_MS:
				_backend.peer.send_text('{"type":"hello","alive_interval_ms":0}')
				_invalid_hello_msec = now
			if _hello_msec < 0 and since_open >= HELLO_DELAY_MS:
				_backend.peer.send_text('{"type":"hello","alive_interval_ms":%d}' % ALIVE_INTERVAL_MS)
				_hello_msec = now
			if _second_hello_msec < 0 and _backend.packets.size() >= ALIVE_COUNT:
				_backend.peer.send_text('{"type":"hello","alive_interval_ms":%d}' % SECOND_ALIVE_INTERVAL_MS)
				_second_hello_msec = now
			if _backend.packets.size() >= 2 * ALIVE_COUNT:
				_first_packets = _backend.packets
				_backend.peer.close()
				_backend_step = "closing"
		"closing":
			# The notice shows only after the app saw the close.
			var notice := _alive_scene.get_node("%Notice") as Control
			if state == WebSocketPeer.STATE_CLOSED and notice.visible:
				_test_main_scene_sends_alive_at_interval()
				_backend.next_connection()
				_backend_step = "second"
		"second":
			if open and now - _backend.open_msec >= 3 * ALIVE_INTERVAL_MS:
				_expect_equal(_backend.packets.size(), 0, "packets on a new connection with no hello")
				_backend.peer.close()
				_backend_step = "done"


## Starts the scene of the outage on a port where nothing listens yet, with a
## short retry interval, and counts the lines from then on.
func _start_outage() -> void:
	_outage_start_msec = Time.get_ticks_msec()
	# The system chooses a free port, and the server stops at once, so a try
	# to that port fails until the fake backend listens on it.
	var probe := TCPServer.new()
	if probe.listen(0, "127.0.0.1") == OK:
		_outage_port = probe.get_local_port()
	probe.stop()
	_expect_true(_outage_port > 0, "a free port for the test of the outage")
	_outage_counter = LineCounter.new()
	OS.add_logger(_outage_counter)
	_outage_scene = (load("res://main.tscn") as PackedScene).instantiate()
	_outage_url = "ws://127.0.0.1:%d/ws" % _outage_port
	_outage_scene.backend_url = _outage_url
	_outage_scene.retry_seconds = OUTAGE_RETRY_SECONDS
	root.add_child(_outage_scene)


## Moves the test of the outage one frame on. The scene first fails
## OUTAGE_RETRIES retries. Then the fake backend listens on the port and
## sends a time message on the connection.
func _step_outage() -> void:
	if _outage_port == 0:
		_outage_step = "done"
		return
	var socket: Variant = _outage_scene.get("_socket")
	if socket != null and not _outage_sockets.has(socket):
		_outage_sockets.append(socket)
	match _outage_step:
		"retrying":
			# The first try and OUTAGE_RETRIES retries failed when the next
			# retry starts.
			if _outage_sockets.size() < OUTAGE_RETRIES + 2:
				return
			_test_outage_writes_one_line()
			_outage_counter.count = 0
			_outage_counter.messages = []
			_outage_backend = FakeBackend.new()
			_outage_backend.server = TCPServer.new()
			var err := _outage_backend.server.listen(_outage_port, "127.0.0.1")
			if err != OK:
				# Another process took the port after the probe. The fake
				# backend takes a new free port, and the next retry of the
				# scene goes there.
				err = _outage_backend.server.listen(0, "127.0.0.1")
				if err == OK:
					_outage_scene.backend_url = "ws://127.0.0.1:%d/ws" % _outage_backend.server.get_local_port()
			_expect_equal(err, OK, "the fake backend listens")
			if err != OK:
				_outage_step = "done"
				return
			_outage_step = "opening"
		"opening":
			var state := _outage_backend.poll(Time.get_ticks_msec())
			if state != WebSocketPeer.STATE_OPEN:
				return
			var label := _outage_scene.get_node("%BackendLabel") as Label
			if label.text.is_empty():
				_outage_backend.peer.send_text('{"type":"time","unix_ms":1796635215000}')
				return
			_test_outage_end_writes_one_line()
			# After the check of the lines, so that a FAIL line here does not
			# count as a line of the app. 1796635215000 is
			# 2026-12-07T09:20:15Z, 18:20:15 in Asia/Tokyo.
			_expect_equal(label.text, "backend 18:20:15 Godot", "backend label of the scene after a time message")
			_outage_step = "done"


func _stop_outage() -> void:
	if _outage_counter != null:
		OS.remove_logger(_outage_counter)
	# The scene goes at once, so that it writes no line after the summary.
	if _outage_scene != null:
		_outage_scene.free()
		_outage_scene = null
	if _outage_backend != null:
		if _outage_backend.peer != null:
			_outage_backend.peer.close()
		_outage_backend.server.stop()
	_outage_step = "done"


func _test_outage_writes_one_line() -> void:
	# A copy, so that a FAIL line of a check does not count.
	var count := _outage_counter.count
	var lines := _outage_counter.messages.duplicate()
	_expect_equal(count, 1, "lines of the app and the engine across %d failed retries %s" % [OUTAGE_RETRIES, lines])
	var expected := "The backend %s is unreachable (closed). Trying again until it opens.\n" % _outage_url
	_expect_equal(lines, [expected], "line of the lost connection")


func _test_outage_end_writes_one_line() -> void:
	# A copy, so that a FAIL line of a check does not count.
	var count := _outage_counter.count
	_expect_true(not (_outage_scene.get_node("%Notice") as Control).visible, "notice hidden after the connection opens")
	var lines := _outage_counter.messages.duplicate()
	_expect_equal(count, 1, "lines of the app and the engine at the end of the outage %s" % [lines])
	var expected := "The backend %s is reachable.\n" % _outage_scene.backend_url
	_expect_equal(lines, [expected], "line of the end of the outage")


func _test_outage_line() -> void:
	var url := "ws://127.0.0.1:18080/ws"
	var cases := [
		[false, true, false, "The backend ws://127.0.0.1:18080/ws is unreachable (closed). Trying again until it opens.", "at the start before the first open"],
		[false, true, true, "The backend ws://127.0.0.1:18080/ws is unreachable (silent). Waiting for the next packet.", "when the open connection is silent"],
		[true, false, true, "The backend ws://127.0.0.1:18080/ws is reachable.", "when the notice disappears"],
		[true, true, false, "", "while the notice shows"],
		[true, true, true, "", "while the open connection stays silent"],
		[false, false, true, "", "while the connection works"],
	]
	for c in cases:
		_expect_equal(Connection.outage_line(c[0], c[1], c[2], url), c[3], "outage line %s" % c[4])


func _test_format_around_utc_day_boundary() -> void:
	var cases := [
		["2026-12-06T23:59:59", "2026年12月7日（月）", "08:59"],
		["2026-12-07T00:00:00", "2026年12月7日（月）", "09:00"],
		["2026-12-07T14:59:59", "2026年12月7日（月）", "23:59"],
		["2026-12-07T15:00:00", "2026年12月8日（火）", "00:00"],
	]
	for c in cases:
		var seconds := Time.get_unix_time_from_datetime_string(c[0])
		_expect_equal(Clock.format_date(seconds), c[1], "date of %sZ" % c[0])
		_expect_equal(Clock.format_time(seconds), c[2], "time of %sZ" % c[0])


func _test_weekday_names() -> void:
	# 2026-12-06 is a Sunday in Asia/Tokyo; check one full week from there.
	var start := Time.get_unix_time_from_datetime_string("2026-12-06T03:00:00")
	var expected := ["日", "月", "火", "水", "木", "金", "土"]
	for i in expected.size():
		var date := Clock.format_date(start + i * 24 * 60 * 60)
		_expect_equal(date, "2026年12月%d日（%s）" % [6 + i, expected[i]], "weekday %d" % i)


func _test_project_viewport_fits_the_display() -> void:
	_expect_equal(ProjectSettings.get_setting("display/window/size/viewport_width"), 1600, "viewport width")
	_expect_equal(ProjectSettings.get_setting("display/window/size/viewport_height"), 2560, "viewport height")


func _test_project_window_is_fullscreen() -> void:
	# Full screen, not exclusive full screen, so that the app fills the display
	# with no window frame and no command line argument.
	# The test reads the committed project.godot, not ProjectSettings, so that a
	# local override.cfg for a windowed start does not fail the test.
	var project := ConfigFile.new()
	_expect_equal(project.load("res://project.godot"), OK, "load project.godot")
	_expect_equal(project.get_value("display", "window/size/mode"), Window.MODE_FULLSCREEN, "window mode")
	_expect_equal(project.get_value("display", "window/stretch/mode"), "canvas_items", "stretch mode")
	_expect_equal(project.get_value("display", "window/stretch/aspect"), "keep", "stretch aspect")


func _test_main_scene_shows_current_time() -> void:
	var scene: Node = _scene
	var now := int(Time.get_unix_time_from_system())
	var time_text: String = scene.get_node("%TimeLabel").text
	var date_text: String = scene.get_node("%DateLabel").text
	# The second may change between _ready and this frame.
	var times := [Clock.format_time(now - 1), Clock.format_time(now)]
	var dates := [Clock.format_date(now - 1), Clock.format_date(now)]
	_expect_true(time_text in times, "main scene time %s is one of %s" % [time_text, times])
	_expect_true(date_text in dates, "main scene date %s is one of %s" % [date_text, dates])


func _test_main_scene_uses_the_font() -> void:
	# A project that was not imported falls back to the default font.
	for name in ["%TimeLabel", "%DateLabel"]:
		var font := (_scene.get_node(name) as Label).get_theme_font("font")
		var path := font.resource_path if font != null else ""
		_expect_equal(path, "res://fonts/NotoSansJP-Regular.otf", "font of %s" % name)


func _test_main_scene_renders_again_each_second() -> void:
	var timer := _scene.get_node("%Timer") as Timer
	var time_label := _scene.get_node("%TimeLabel") as Label
	var date_label := _scene.get_node("%DateLabel") as Label
	_expect_timer_armed(timer, "after _ready")
	# Each timeout renders the labels again and arms the timer again.
	for i in 2:
		time_label.text = ""
		date_label.text = ""
		timer.stop()
		timer.timeout.emit()
		var now := int(Time.get_unix_time_from_system())
		_expect_true(time_label.text in [Clock.format_time(now - 1), Clock.format_time(now)], "time rendered after timeout %d" % i)
		_expect_true(date_label.text in [Clock.format_date(now - 1), Clock.format_date(now)], "date rendered after timeout %d" % i)
		_expect_timer_armed(timer, "after timeout %d" % i)


func _test_backend_url_from_user_args() -> void:
	var cases := [
		[[], "ws://127.0.0.1:8080/ws"],
		[["--backend=ws://127.0.0.1:18080/ws"], "ws://127.0.0.1:18080/ws"],
		[["--other", "--backend=ws://a/ws", "--backend=ws://b/ws"], "ws://b/ws"],
		[["--backend="], "ws://127.0.0.1:8080/ws"],
		[["--backend=ws://a/ws", "--backend="], "ws://a/ws"],
	]
	for c in cases:
		_expect_equal(Connection.backend_url(PackedStringArray(c[0])), c[1], "backend url of %s" % [c[0]])


func _test_time_message_sets_backend_line() -> void:
	# 2026-12-07T09:20:15.999Z is 18:20:15 in Asia/Tokyo.
	var ms := Time.get_unix_time_from_datetime_string("2026-12-07T09:20:15") * 1000 + 999
	var cases := [
		['{"type":"time","unix_ms":%d}' % ms, "backend 18:20:15 Godot"],
		['{"unix_ms":%d,"type":"time","extra":1}' % ms, "backend 18:20:15 Godot"],
		# The second before the epoch is 1970-01-01T08:59:59 in Asia/Tokyo.
		['{"type":"time","unix_ms":-1}', "backend 08:59:59 Godot"],
	]
	for c in cases:
		var line: String = _with_error_count(func() -> String:
			return Connection.next_backend_line("backend 00:00:00 Godot", c[0].to_utf8_buffer(), true))
		_expect_equal(line, c[1], "backend line after %s" % c[0])


func _test_other_messages_keep_backend_line() -> void:
	var time := '{"type":"time","unix_ms":1796635215000}'.to_utf8_buffer()
	var texts := [
		'{"type":"hello","screen":"kiosk"}',
		'{"type":"alive"}',
		'{"type":7,"unix_ms":1796635215000}',
		'{"unix_ms":1796635215000}',
		'{"type":"time"}',
		'{"type":"time","unix_ms":"1796635215000"}',
		'{"type":"time","unix_ms":1796635215000.5}',
		'{"type":"time","unix_ms":true}',
		'{"type":"time","unix_ms":1e300}',
		'["time"]',
		'"time"',
		'null',
		'{"type":"time",',
		'not json',
		'',
	]
	for text in texts:
		var line: String = _with_error_count(func() -> String:
			return Connection.next_backend_line("backend 01:02:03 Godot", text.to_utf8_buffer(), true))
		_expect_equal(line, "backend 01:02:03 Godot", "backend line after %s" % text)
	# A binary message keeps the line, even when its bytes are a time message.
	var binary: String = _with_error_count(func() -> String:
		return Connection.next_backend_line("backend 01:02:03 Godot", time, false))
	_expect_equal(binary, "backend 01:02:03 Godot", "backend line after a binary message")
	var bytes: String = _with_error_count(func() -> String:
		return Connection.next_backend_line("", PackedByteArray([0, 255, 128]), false))
	_expect_equal(bytes, "", "backend line after binary bytes")


func _test_notice_visible_unless_open() -> void:
	# Every state other than open shows the notice at any age.
	var states := [WebSocketPeer.STATE_CONNECTING, WebSocketPeer.STATE_CLOSING, WebSocketPeer.STATE_CLOSED]
	var ages := [0.0, 0.5, 4.999, 5.0, 60.0]
	for state in states:
		for age in ages:
			_expect_equal(Connection.notice_visible(state, age), true, "notice visible in state %d at %s seconds" % [state, age])
	# A peer that never connected is closed, so the notice shows before the
	# first connection too.
	_expect_true(Connection.notice_visible(WebSocketPeer.new().get_ready_state(), 0.0), "notice visible before the first connection")


func _test_notice_visible_when_open_and_silent() -> void:
	_expect_equal(Connection.STALE_SECONDS, 5.0, "seconds of silence before the notice")
	var cases := [
		[0.0, false],
		[1.0, false],
		[4.999, false],
		[5.0, true],
		[5.001, true],
		[60.0, true],
	]
	for c in cases:
		_expect_equal(Connection.notice_visible(WebSocketPeer.STATE_OPEN, c[0]), c[1], "notice visible in state open at %s seconds" % c[0])


func _test_notice_follows_packets_over_time() -> void:
	# Each step is one frame: the tick, the state, and the packets of the
	# frame, then whether the notice shows. The ticks are fake.
	var open := WebSocketPeer.STATE_OPEN
	var closed := WebSocketPeer.STATE_CLOSED
	var steps := [
		[0, WebSocketPeer.STATE_CONNECTING, 0, true, "before the open"],
		[100000, open, 0, false, "right after the open, long after the start"],
		[104999, open, 0, false, "4.999 seconds after the open"],
		[105000, open, 0, true, "5 seconds after the open with no packet"],
		[107000, open, 1, false, "at the next packet"],
		[111999, open, 0, false, "4.999 seconds after the packet"],
		[112000, open, 0, true, "5 seconds after the packet"],
		[113000, closed, 0, true, "after the close"],
		[200000, open, 0, false, "right after the next open"],
		[200500, open, 3, false, "at three packets in one frame"],
		[205499, open, 0, false, "4.999 seconds after the three packets"],
	]
	var last_msec := 0
	var was_open := false
	for step in steps:
		var is_open: bool = step[1] == open
		last_msec = Connection.next_last_packet_msec(last_msec, was_open, is_open, step[2], step[0])
		was_open = is_open
		var visible := Connection.notice_visible(step[1], Connection.seconds_since(last_msec, step[0]))
		_expect_equal(visible, step[3], "notice visible %s" % step[4])


func _test_main_scene_shows_notice_before_connection() -> void:
	# The scene starts with the notice hidden, so only _process shows it.
	var fresh := (load("res://main.tscn") as PackedScene).instantiate()
	_expect_equal((fresh.get_node("%Notice") as Control).visible, false, "notice hidden in main.tscn")
	fresh.free()
	var notice := _scene.get_node("%Notice") as Control
	_expect_true(notice.is_visible_in_tree(), "notice visible before the first connection opens")
	_expect_equal((notice.get_node("NoticeLabel") as Label).text, "接続が切れています", "notice text")
	_expect_equal((_scene.get_node("%BackendLabel") as Label).text, "", "backend line before a time message")


func _test_main_scene_stops_retry_on_invalid_url() -> void:
	# connect_to_url refuses an http:// address at once, so a retry would
	# fail the same way.
	var retry := _invalid_scene.get_node("%RetryTimer") as Timer
	_expect_true(retry.is_stopped(), "no retry after an invalid address")
	_expect_true((_invalid_scene.get_node("%Notice") as Control).visible, "notice visible after an invalid address")


func _test_pointer_visible_over_time() -> void:
	_expect_equal(Pointer.IDLE_SECONDS, 3.0, "seconds with no motion before the pointer hides")
	# Each case: the tick of the last motion, the tick now, whether the
	# pointer shows. The ticks are fake.
	var none := Pointer.NO_MOTION_MSEC
	var cases := [
		[none, 0, false, "at the start"],
		[none, 100000, false, "long after the start with no motion"],
		[100000, 100000, true, "right after a motion"],
		[100000, 102999, true, "2999 ms after a motion"],
		[100000, 103000, false, "3000 ms after a motion"],
		[100000, 160000, false, "60 seconds after a motion"],
		[0, 0, true, "right after a motion at tick 0"],
	]
	for c in cases:
		_expect_equal(Pointer.pointer_visible(c[0], c[1]), c[2], "pointer visible %s" % c[3])


func _test_main_scene_hides_pointer_in_ready() -> void:
	# The headless display server has no pointer and keeps no mouse mode, so
	# the test reads the mode that the scene gave Input. The mode starts
	# visible, and the scene has run no _process yet, so only _ready hides it.
	_expect_equal(_scene.pointer_mode, Input.MOUSE_MODE_HIDDEN, "pointer hidden at the start, after _ready")


func _test_main_scene_shows_pointer_on_motion() -> void:
	_expect_equal(_scene.pointer_mode, Input.MOUSE_MODE_HIDDEN, "pointer hidden after the first frame with no motion")
	# A motion event with no move, like the one that the engine sends when the
	# cursor shape changes, does not count.
	var still := InputEventMouseMotion.new()
	still.position = Vector2(100, 100)
	root.push_input(still)
	_expect_equal(_scene.pointer_mode, Input.MOUSE_MODE_HIDDEN, "pointer hidden after a motion event with no move")
	var motion := InputEventMouseMotion.new()
	motion.relative = Vector2(4, 0)
	root.push_input(motion)
	_expect_equal(_scene.pointer_mode, Input.MOUSE_MODE_VISIBLE, "pointer visible right after a motion")
	# Make the motion IDLE_SECONDS old, so that the next _process hides the
	# pointer again.
	_scene._last_motion_msec = Time.get_ticks_msec() - int(Pointer.IDLE_SECONDS * 1000)


func _test_main_scene_hides_pointer_after_idle() -> void:
	_expect_equal(_scene.pointer_mode, Input.MOUSE_MODE_HIDDEN, "pointer hidden %s seconds after a motion" % Pointer.IDLE_SECONDS)


func _test_alive_interval_from_hello() -> void:
	var cases := [
		['{"type":"hello","alive_interval_ms":10000}', 10000],
		['{"alive_interval_ms":1,"type":"hello","extra":true}', 1],
		['{"type":"hello","alive_interval_ms":250.0}', 250],
		['{"type":"hello","alive_interval_ms":9007199254740992}', 9007199254740992],
	]
	for c in cases:
		var interval: int = _with_error_count(func() -> int:
			return Connection.alive_interval_ms(c[0].to_utf8_buffer(), true))
		_expect_equal(interval, c[1], "alive interval of %s" % c[0])


func _test_alive_interval_ignores_other_messages() -> void:
	var hello := '{"type":"hello","alive_interval_ms":10000}'.to_utf8_buffer()
	var texts := [
		'{"type":"hello"}',
		'{"type":"hello","alive_interval_ms":0}',
		'{"type":"hello","alive_interval_ms":-10000}',
		'{"type":"hello","alive_interval_ms":0.5}',
		'{"type":"hello","alive_interval_ms":10000.5}',
		'{"type":"hello","alive_interval_ms":"10000"}',
		'{"type":"hello","alive_interval_ms":true}',
		'{"type":"hello","alive_interval_ms":null}',
		'{"type":"hello","alive_interval_ms":1e300}',
		'{"type":"time","alive_interval_ms":10000}',
		'{"type":"alive"}',
		'{"alive_interval_ms":10000}',
		'["hello"]',
		'{"type":"hello",',
		'not json',
		'',
	]
	for text in texts:
		var interval: int = _with_error_count(func() -> int:
			return Connection.alive_interval_ms(text.to_utf8_buffer(), true))
		_expect_equal(interval, 0, "alive interval of %s" % text)
	# A binary message gives none, even when its bytes are a hello message.
	var binary: int = _with_error_count(func() -> int:
		return Connection.alive_interval_ms(hello, false))
	_expect_equal(binary, 0, "alive interval of a binary message")


func _test_main_scene_sends_alive_at_interval() -> void:
	_expect_true(_invalid_hello_msec >= 0, "the fake backend sent a hello with an invalid interval")
	_expect_true(_hello_msec >= 0, "the fake backend sent hello")
	_expect_true(_second_hello_msec >= 0, "the fake backend sent a second hello")
	if _first_packets.size() < 2 * ALIVE_COUNT:
		return
	# No alive may arrive before one interval after the valid hello, so the
	# hello with an invalid interval started nothing.
	_expect_alive_gaps(_first_packets.slice(0, ALIVE_COUNT), _hello_msec, ALIVE_INTERVAL_MS, "after hello")
	# The second hello replaces the interval.
	_expect_alive_gaps(_first_packets.slice(ALIVE_COUNT), _second_hello_msec, SECOND_ALIVE_INTERVAL_MS, "after the second hello")


## Checks that each packet is the alive message as text, that the first one
## arrives from one interval after hello_msec, and that the gaps are near
## interval_ms.
func _expect_alive_gaps(packets: Array, hello_msec: int, interval_ms: int, when: String) -> void:
	var last_msec := hello_msec
	for i in packets.size():
		var packet: Array = packets[i]
		_expect_equal(packet[0], '{"type":"alive"}', "text of packet %d %s" % [i, when])
		_expect_equal(packet[1], true, "packet %d %s is a text message" % [i, when])
		var gap: int = packet[2] - last_msec
		if i == 0:
			# The app gets hello after the fake backend sent it, so no alive
			# may arrive before one interval from the send.
			_expect_true(gap >= interval_ms, "first alive %s %d ms after the send, at least %d ms" % [when, gap, interval_ms])
			_expect_true(gap <= interval_ms + ALIVE_GAP_TOLERANCE_MS, "first alive %s %d ms after the send, at most %d ms" % [when, gap, interval_ms + ALIVE_GAP_TOLERANCE_MS])
		else:
			_expect_true(absi(gap - interval_ms) <= ALIVE_GAP_TOLERANCE_MS, "gap %d ms before alive %d %s, within %d ms of %d ms" % [gap, i, when, ALIVE_GAP_TOLERANCE_MS, interval_ms])
		last_msec = packet[2]


## Calls f, checks that it logs no error or warning, and returns its result.
func _with_error_count(f: Callable) -> Variant:
	var counter := ErrorCounter.new()
	OS.add_logger(counter)
	var result: Variant = f.call()
	OS.remove_logger(counter)
	_expect_equal(counter.count, 0, "errors logged")
	return result


func _expect_timer_armed(timer: Timer, when: String) -> void:
	var ok := not timer.is_stopped() and timer.time_left > 0.0 and timer.time_left <= 1.0
	_expect_true(ok, "next render within one second %s: stopped %s, time_left %s" % [when, timer.is_stopped(), timer.time_left])


func _expect_equal(actual: Variant, expected: Variant, name: String) -> void:
	_expect_true(actual == expected, "%s: got %s, want %s" % [name, actual, expected])


func _expect_true(ok: bool, message: String) -> void:
	_checks += 1
	if ok:
		return
	_failures += 1
	printerr("FAIL: " + message)
