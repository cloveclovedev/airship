extends Control

## Shows the date and time in Asia/Tokyo, counted by the clock of the system.
## Shows a notice while the connection to the backend is not open, or while
## the open connection brings no packet for Connection.STALE_SECONDS, and the
## backend time of the last "time" message. Sends an "alive" message at the
## interval of the last "hello" message while the connection is open.

const Clock = preload("res://clock.gd")
const Connection = preload("res://connection.gd")

@onready var _time_label: Label = %TimeLabel
@onready var _date_label: Label = %DateLabel
@onready var _timer: Timer = %Timer
@onready var _notice: Control = %Notice
@onready var _backend_label: Label = %BackendLabel
@onready var _retry_timer: Timer = %RetryTimer

## The address of the backend. A test sets it before the scene enters the tree.
var backend_url := Connection.backend_url(OS.get_cmdline_user_args())

var _socket := WebSocketPeer.new()
var _invalid_url := false
## The engine ticks in milliseconds of the last packet, or of the open when no
## packet came yet. Time.get_ticks_msec is monotonic, so a change of the
## system clock does not move it.
var _last_packet_msec := 0
var _was_open := false
## The interval in milliseconds of the last hello message on the connection.
var _alive_interval_ms := 0
## The engine tick in milliseconds at which the app sends the next alive
## message, or -1 before a hello message on the connection.
var _next_alive_msec := -1


func _ready() -> void:
	_timer.timeout.connect(_tick)
	_tick()
	_retry_timer.timeout.connect(_connect)
	_connect()


func _process(_delta: float) -> void:
	_socket.poll()
	var state := _socket.get_ready_state()
	var is_open := state == WebSocketPeer.STATE_OPEN
	var now_msec := Time.get_ticks_msec()
	_last_packet_msec = Connection.next_last_packet_msec(_last_packet_msec, _was_open, is_open, _socket.get_available_packet_count(), now_msec)
	_was_open = is_open
	while _socket.get_available_packet_count() > 0:
		var packet := _socket.get_packet()
		var is_string := _socket.was_string_packet()
		_backend_label.text = Connection.next_backend_line(_backend_label.text, packet, is_string)
		var interval_ms := Connection.alive_interval_ms(packet, is_string)
		if interval_ms > 0:
			# A second hello replaces the interval. The first alive goes one
			# interval after the hello.
			_alive_interval_ms = interval_ms
			_next_alive_msec = now_msec + interval_ms
	if not is_open:
		# A new connection waits for its own hello.
		_next_alive_msec = -1
	elif _next_alive_msec >= 0 and now_msec >= _next_alive_msec:
		# The tick, and no Timer node, decides the time: a Timer counts the
		# delta of whole frames, so it can fire up to one frame early.
		_send_alive()
		_next_alive_msec = now_msec + _alive_interval_ms
	_notice.visible = Connection.notice_visible(state, Connection.seconds_since(_last_packet_msec, now_msec))
	if state == WebSocketPeer.STATE_CLOSED and not _invalid_url and _retry_timer.is_stopped():
		_retry_timer.start(Connection.RETRY_SECONDS)


func _connect() -> void:
	# A new peer for each try, so that no state of the closed one remains.
	# A try that fails later leaves the peer closed, and _process tries again.
	_socket = WebSocketPeer.new()
	_next_alive_msec = -1
	var err := _socket.connect_to_url(backend_url)
	if err != OK:
		# connect_to_url fails at once only for an invalid address, so a retry
		# fails the same way. Report it once and keep the notice.
		_invalid_url = true
		push_error("Invalid backend address \"%s\" (%s). Name a ws:// or wss:// address with --backend=<url>." % [backend_url, error_string(err)])


func _tick() -> void:
	var now := Time.get_unix_time_from_system()
	# Arm the timer before the labels change, so that the clock keeps
	# running even when rendering fails. The timer fires just after the next
	# second starts, so the minute changes within one second.
	_timer.start(maxf(1.0 - fmod(now, 1.0), 0.01))
	var seconds := int(floor(now))
	_time_label.text = Clock.format_time(seconds)
	_date_label.text = Clock.format_date(seconds)


func _send_alive() -> void:
	var err := _socket.send_text(Connection.ALIVE_MESSAGE)
	if err != OK:
		push_warning("Failed to send alive to the backend (%s)." % error_string(err))
