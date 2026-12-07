extends Control

## Shows the date and time in Asia/Tokyo, counted by the clock of the system.

const Clock = preload("res://clock.gd")

@onready var _time_label: Label = %TimeLabel
@onready var _date_label: Label = %DateLabel
@onready var _timer: Timer = %Timer


func _ready() -> void:
	_timer.timeout.connect(_tick)
	_tick()


func _tick() -> void:
	var now := Time.get_unix_time_from_system()
	# Arm the timer before the labels change, so that the clock keeps
	# running even when rendering fails. The timer fires just after the next
	# second starts, so the minute changes within one second.
	_timer.start(maxf(1.0 - fmod(now, 1.0), 0.01))
	var seconds := int(floor(now))
	_time_label.text = Clock.format_time(seconds)
	_date_label.text = Clock.format_date(seconds)
