extends RefCounted

## The rules of the connection of the app to the backend. The functions use
## no node, so that a test can call them.
##
## The app connects to the backend with a WebSocket and connects again every
## 2 seconds while the WebSocket is closed. While the WebSocket is not open,
## the app shows a notice. The app also shows the notice while the open
## WebSocket brings no packet for STALE_SECONDS. The app shows the backend time of each "time"
## message in Asia/Tokyo, with the name of the screen candidate. After a
## "hello" message, the app sends an "alive" message at the interval that the
## "hello" names. The app ignores every other message.
##
## The app writes one line when the notice appears, also at the start, and
## one line when the notice disappears. A retry between them writes nothing.

const Clock = preload("res://clock.gd")

const DEFAULT_BACKEND_URL := "ws://127.0.0.1:8080/ws"
const BACKEND_ARGUMENT := "--backend="

## The time in seconds from a close to the next connection.
const RETRY_SECONDS := 2.0

## The time in seconds with no packet on the open WebSocket, from the last
## packet or from the open, at which the app shows the notice. The backend
## sends a "time" message every second, so this silence shows that the
## backend stopped. The kiosk page uses the same time.
const STALE_SECONDS := 5.0

## The largest distance in milliseconds from the Unix epoch that a time
## message may carry. It is the same limit as the Date of the kiosk page.
const MAX_UNIX_MS := 8640000000000000

## The largest interval in milliseconds that a hello message may name. JSON
## gives every number as a float, and a float holds each whole number up to
## 2^53 exactly.
const MAX_ALIVE_INTERVAL_MS := 9007199254740992

## The message that the app sends at the interval of the hello message.
const ALIVE_MESSAGE := '{"type":"alive"}'

## The name of this screen candidate at the end of the backend time line, so
## that the Maintainer can tell the two candidates apart on the display.
## Remove the name when the screen technology is decided.
const CANDIDATE_NAME := "Godot"


## Returns the address of the backend from the user arguments, the arguments
## after "--". "--backend=<url>" names the address. The last one wins. An
## empty value keeps the default.
static func backend_url(user_args: PackedStringArray) -> String:
	var url := DEFAULT_BACKEND_URL
	for arg in user_args:
		if arg.begins_with(BACKEND_ARGUMENT) and arg.length() > BACKEND_ARGUMENT.length():
			url = arg.substr(BACKEND_ARGUMENT.length())
	return url


## Reports whether the app shows the notice for the ready state of its
## WebSocketPeer and the seconds since the last packet, or since the open
## when no packet came yet. The app shows the notice in every state other
## than open, and in the state open after STALE_SECONDS with no packet.
static func notice_visible(state: WebSocketPeer.State, seconds_since_last_packet: float) -> bool:
	return state != WebSocketPeer.STATE_OPEN or seconds_since_last_packet >= STALE_SECONDS


## Returns the line that the app writes when the notice changes, or an empty
## string when the app writes nothing. was_visible and visible tell whether
## the notice showed in the frame before and shows now. is_open tells whether
## the WebSocket is open, and url names the backend. The notice starts hidden,
## so the notice at the start also writes the line of a lost connection.
static func outage_line(was_visible: bool, visible: bool, is_open: bool, url: String) -> String:
	if visible == was_visible:
		return ""
	if not visible:
		return "The backend %s is reachable." % url
	# An open connection that is silent stays open, so the app waits for a
	# packet and does not connect again.
	if is_open:
		return "The backend %s is unreachable (silent). Waiting for the next packet." % url
	return "The backend %s is unreachable (closed). Trying again until it opens." % url


## Returns the engine tick in milliseconds of the last packet, or of the open
## when no packet came yet. last_msec is the tick of the frame before.
## was_open and is_open tell whether the WebSocket was open in the frame
## before and is open now. packet_count is the number of packets that arrived
## in this frame, and now_msec is the tick of this frame.
static func next_last_packet_msec(last_msec: int, was_open: bool, is_open: bool, packet_count: int, now_msec: int) -> int:
	if packet_count > 0 or (is_open and not was_open):
		return now_msec
	return last_msec


## Returns the seconds from the tick since_msec to the tick now_msec, both in
## milliseconds.
static func seconds_since(since_msec: int, now_msec: int) -> float:
	return (now_msec - since_msec) / 1000.0


## Returns the backend time line ("backend 18:20:15 Godot") for the instant
## unix_ms, in milliseconds since the Unix epoch, in Asia/Tokyo, with the
## name of the candidate.
static func format_backend_time(unix_ms: int) -> String:
	var seconds := (unix_ms - posmod(unix_ms, 1000)) / 1000
	var t := Time.get_datetime_dict_from_unix_time(seconds + Clock.TOKYO_OFFSET_SECONDS)
	return "backend %02d:%02d:%02d %s" % [t.hour, t.minute, t.second, CANDIDATE_NAME]


## Returns the backend time line after the packet. is_string tells whether
## the packet came as a text message. A "time" message gives a new line.
## Any other message, a malformed message, or a binary message keeps the
## line as it is.
static func next_backend_line(line: String, packet: PackedByteArray, is_string: bool) -> String:
	var message := _message(packet, is_string, "time")
	if message.is_empty():
		return line
	var unix_ms: Variant = message.get("unix_ms")
	if not _is_whole_number(unix_ms) or absf(unix_ms) > MAX_UNIX_MS:
		return line
	return format_backend_time(int(unix_ms))


## Returns the interval in milliseconds of alive messages that the packet
## names. is_string tells whether the packet came as a text message. A
## "hello" message with a positive whole number in alive_interval_ms gives
## that number. Any other message, a malformed message, or a binary message
## gives 0, which starts nothing.
static func alive_interval_ms(packet: PackedByteArray, is_string: bool) -> int:
	var message := _message(packet, is_string, "hello")
	if message.is_empty():
		return 0
	var interval: Variant = message.get("alive_interval_ms")
	if not _is_whole_number(interval) or interval <= 0 or interval > MAX_ALIVE_INTERVAL_MS:
		return 0
	return int(interval)


## Returns the JSON object of the packet when it is a text message whose
## "type" is type, and an empty dictionary otherwise.
static func _message(packet: PackedByteArray, is_string: bool, type: String) -> Dictionary:
	if not is_string:
		return {}
	# JSON.parse returns an error code and prints nothing on a malformed text.
	var json := JSON.new()
	if json.parse(packet.get_string_from_utf8()) != OK:
		return {}
	var message: Variant = json.data
	if typeof(message) != TYPE_DICTIONARY:
		return {}
	var message_type: Variant = message.get("type")
	if typeof(message_type) != TYPE_STRING or message_type != type:
		return {}
	return message


## Reports whether value is a whole number. JSON gives every number as a
## float, so a finite float with no fraction counts.
static func _is_whole_number(value: Variant) -> bool:
	if typeof(value) == TYPE_FLOAT:
		return is_finite(value) and value == floorf(value)
	return typeof(value) == TYPE_INT
