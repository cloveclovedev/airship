extends SceneTree

## Runs the tests of the clock and the connection. Run it with:
##   scripts/test-godot.sh
## The run ends with status 0 when every test passes, and 1 otherwise.
## Godot itself ends with status 0 when this script cannot be loaded, so
## scripts/test-godot.sh also needs a line "<n> checks, 0 failures".

const Clock = preload("res://clock.gd")
const Connection = preload("res://connection.gd")


## Counts the errors and the warnings that the engine logs, so that a test
## can check that a call raises none.
class ErrorCounter extends Logger:
	var count := 0

	func _log_error(_function: String, _file: String, _line: int, _code: String, _rationale: String, _editor_notify: bool, _error_type: int, _script_backtrace: Array[ScriptBacktrace]) -> void:
		count += 1

	func _log_message(_message: String, error: bool) -> void:
		if error:
			count += 1


var _failures := 0
var _checks := 0
var _scene: Node
var _invalid_scene: Node
var _frames := 0


func _initialize() -> void:
	_test_format_around_utc_day_boundary()
	_test_weekday_names()
	_test_project_viewport_is_portrait_wqhd()
	_test_backend_url_from_user_args()
	_test_time_message_sets_backend_line()
	_test_other_messages_keep_backend_line()
	_test_notice_visible_unless_open()
	_test_notice_visible_when_open_and_silent()
	_test_notice_follows_packets_over_time()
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


func _process(_delta: float) -> bool:
	_frames += 1
	# The tree calls this function before _process of the nodes, so the
	# nodes have run _process once only in the second frame.
	if _scene != null and _frames < 2:
		return false
	if _scene != null:
		_test_main_scene_shows_current_time()
		_test_main_scene_uses_the_font()
		_test_main_scene_renders_again_each_second()
		_test_main_scene_shows_notice_before_connection()
		_test_main_scene_stops_retry_on_invalid_url()
		_scene.queue_free()
		_invalid_scene.queue_free()
	print("%d checks, %d failures" % [_checks, _failures])
	quit(1 if _failures > 0 else 0)
	return true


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


func _test_project_viewport_is_portrait_wqhd() -> void:
	_expect_equal(ProjectSettings.get_setting("display/window/size/viewport_width"), 1440, "viewport width")
	_expect_equal(ProjectSettings.get_setting("display/window/size/viewport_height"), 2560, "viewport height")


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
		['{"type":"time","unix_ms":%d}' % ms, "backend 18:20:15"],
		['{"unix_ms":%d,"type":"time","extra":1}' % ms, "backend 18:20:15"],
		# The second before the epoch is 1970-01-01T08:59:59 in Asia/Tokyo.
		['{"type":"time","unix_ms":-1}', "backend 08:59:59"],
	]
	for c in cases:
		var line: String = _with_error_count(func() -> String:
			return Connection.next_backend_line("backend 00:00:00", c[0].to_utf8_buffer(), true))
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
			return Connection.next_backend_line("backend 01:02:03", text.to_utf8_buffer(), true))
		_expect_equal(line, "backend 01:02:03", "backend line after %s" % text)
	# A binary message keeps the line, even when its bytes are a time message.
	var binary: String = _with_error_count(func() -> String:
		return Connection.next_backend_line("backend 01:02:03", time, false))
	_expect_equal(binary, "backend 01:02:03", "backend line after a binary message")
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
