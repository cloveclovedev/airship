extends SceneTree

## Runs the tests of the clock. Run it with:
##   godot --headless --path godot --script res://tests/run_tests.gd
## The run ends with status 0 when every test passes, and 1 otherwise.

const Clock = preload("res://clock.gd")

var _failures := 0
var _checks := 0
var _scene: Node


func _initialize() -> void:
	_test_format_around_utc_day_boundary()
	_test_weekday_names()
	_test_project_viewport_is_portrait_wqhd()
	# The scene gets _ready only after the tree starts, so the main scene is
	# checked in the first frame.
	_scene = load("res://main.tscn").instantiate()
	root.add_child(_scene)


func _process(_delta: float) -> bool:
	_test_main_scene_shows_current_time()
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
	var scene := _scene
	var now := int(Time.get_unix_time_from_system())
	var time_text: String = scene.get_node("%TimeLabel").text
	var date_text: String = scene.get_node("%DateLabel").text
	# The second may change between _ready and this frame.
	var times := [Clock.format_time(now - 1), Clock.format_time(now)]
	var dates := [Clock.format_date(now - 1), Clock.format_date(now)]
	_expect_true(time_text in times, "main scene time %s is one of %s" % [time_text, times])
	_expect_true(date_text in dates, "main scene date %s is one of %s" % [date_text, dates])
	_expect_true(scene.get_node("%Timer").time_left <= 1.0, "next render within one second")
	scene.queue_free()


func _expect_equal(actual: Variant, expected: Variant, name: String) -> void:
	_expect_true(actual == expected, "%s: got %s, want %s" % [name, actual, expected])


func _expect_true(ok: bool, message: String) -> void:
	_checks += 1
	if ok:
		return
	_failures += 1
	printerr("FAIL: " + message)
