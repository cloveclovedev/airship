extends Control

## Shows the date and time in Asia/Tokyo, counted by the clock of the system.
## Shows a notice while the connection to the backend is not open, and the
## backend time of the last "time" message.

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


func _ready() -> void:
	_timer.timeout.connect(_tick)
	_tick()
	_retry_timer.timeout.connect(_connect)
	_connect()


func _process(_delta: float) -> void:
	_socket.poll()
	var state := _socket.get_ready_state()
	_notice.visible = Connection.notice_visible(state)
	while _socket.get_available_packet_count() > 0:
		var packet := _socket.get_packet()
		_backend_label.text = Connection.next_backend_line(_backend_label.text, packet, _socket.was_string_packet())
	if state == WebSocketPeer.STATE_CLOSED and not _invalid_url and _retry_timer.is_stopped():
		_retry_timer.start(Connection.RETRY_SECONDS)


func _connect() -> void:
	# A new peer for each try, so that no state of the closed one remains.
	# A try that fails later leaves the peer closed, and _process tries again.
	_socket = WebSocketPeer.new()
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
