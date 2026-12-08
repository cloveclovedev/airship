extends RefCounted

## The rule of the mouse cursor of the app. The function uses no node, so
## that a test can call it.
##
## The app starts with the mouse cursor hidden. A mouse motion shows the
## mouse cursor at once. IDLE_SECONDS after the last mouse motion, the app
## hides the mouse cursor again. The home server draws the pointer also with
## no pointing device connected, so the app hides it before any motion.

## The time in seconds with no mouse motion, from the last mouse motion, at
## which the app hides the mouse cursor. The kiosk page uses the same time.
const IDLE_SECONDS := 3.0

## The engine tick of the last mouse motion before any mouse motion.
const NO_MOTION_MSEC := -1


## Reports whether the app shows the mouse cursor. last_motion_msec is the
## engine tick in milliseconds of the last mouse motion, or NO_MOTION_MSEC
## before any mouse motion. now_msec is the engine tick of this frame.
static func pointer_visible(last_motion_msec: int, now_msec: int) -> bool:
	if last_motion_msec == NO_MOTION_MSEC:
		return false
	return (now_msec - last_motion_msec) / 1000.0 < IDLE_SECONDS
