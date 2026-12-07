extends RefCounted

## Formats an instant for the clock in Asia/Tokyo.
##
## Asia/Tokyo is UTC+9 with no daylight saving time, so a fixed offset is
## exact. The functions take Unix seconds and never read the time zone of
## the environment.

const TOKYO_OFFSET_SECONDS := 9 * 60 * 60
const WEEKDAYS := ["日", "月", "火", "水", "木", "金", "土"]


## Returns the time as "HH:MM" (24 hours) in Asia/Tokyo.
static func format_time(unix_seconds: int) -> String:
	var t := _tokyo(unix_seconds)
	return "%02d:%02d" % [t.hour, t.minute]


## Returns the date as "2026年12月7日（月）" in Asia/Tokyo.
static func format_date(unix_seconds: int) -> String:
	var t := _tokyo(unix_seconds)
	return "%d年%d月%d日（%s）" % [t.year, t.month, t.day, WEEKDAYS[t.weekday]]


static func _tokyo(unix_seconds: int) -> Dictionary:
	# get_datetime_dict_from_unix_time reads the value as UTC, so adding the
	# offset first gives the wall clock of Asia/Tokyo.
	return Time.get_datetime_dict_from_unix_time(unix_seconds + TOKYO_OFFSET_SECONDS)
