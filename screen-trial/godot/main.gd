extends Node3D

## The room scene of the room trial, drawn in 3D from scene.json. The art
## directory holds scene.json and textures/. "--art=<dir>" after "--" names
## it; the default is ../art next to the project.
##
## A click on a light item turns that light on or off. "--lights=on" after
## "--" starts with both lights on. "--toggle-every=<ms>" turns both lights on
## and off at that interval. The fixed lights of scene.json stay at their
## usual state.

const Room = preload("res://room.gd")
const Light = preload("res://light.gd")

var art_dir := Room.art_dir(OS.get_cmdline_user_args(), ProjectSettings.globalize_path("res://"))
var options := Light.options(OS.get_cmdline_user_args())

## The light items of scene.json, one fade for each, and the nodes of each.
var lights: Array = []
var fades: Array = []
var fade_ms := 0
var _items: Array = []
var _start_msec := 0
var _turns := 0
var _all_on := false
## The clock of the fades in seconds: the sum of the frame times. Movie Maker
## mode gives each frame a fixed time, so a recorded fade keeps its length.
var _clock := 0.0


func _ready() -> void:
	var scene := Room.load_scene(art_dir)
	if scene.is_empty():
		return
	Room.build(self, scene, art_dir)
	lights = scene.lights
	fade_ms = int(scene.fade_ms)
	_items = Light.build(self, scene, art_dir)
	Light.build_fixed(self, scene, art_dir)
	start(options, now_msec())


## Sets every light to rest at the state of options, and starts the turns of
## "--toggle-every" at now_msec.
func start(opts: Dictionary, now_msec: int) -> void:
	options = opts
	_all_on = opts.lights_on
	_start_msec = now_msec
	_turns = 0
	fades = []
	for l in lights:
		fades.append(Light.rest(_all_on))
	show_at(now_msec)


## Turns both lights toward one shared state for each interval of
## "--toggle-every" that passed, then shows the brightness at now_msec.
func step(now_msec: int) -> void:
	var t := Light.turns(_start_msec, now_msec, options.toggle_every_ms)
	while _turns < t:
		_turns += 1
		_all_on = not _all_on
		# Each turn starts at its planned time, also after a long frame.
		var turn_msec: int = _start_msec + _turns * int(options.toggle_every_ms)
		for i in fades.size():
			fades[i] = Light.aim(fades[i], _all_on, turn_msec, fade_ms)
	show_at(now_msec)


func show_at(now_msec: int) -> void:
	for i in _items.size():
		Light.show(_items[i], Light.brightness(fades[i], now_msec, fade_ms))


## Turns the light item under the pixel pos of the viewport on or off.
## Returns the index of that item, or -1 when pos shows no item.
func click_at(pos: Vector2, now_msec: int) -> int:
	var camera := get_viewport().get_camera_3d()
	if camera == null:
		return -1
	var i := Light.hit(lights, camera.project_ray_origin(pos), camera.project_ray_normal(pos))
	if i >= 0:
		fades[i] = Light.toggle(fades[i], now_msec, fade_ms)
		show_at(now_msec)
	return i


func now_msec() -> int:
	return int(_clock * 1000.0)


func _process(delta: float) -> void:
	_clock += delta
	if not _items.is_empty():
		step(now_msec())


func _unhandled_input(event: InputEvent) -> void:
	var click := event as InputEventMouseButton
	if click != null and click.pressed and click.button_index == MOUSE_BUTTON_LEFT:
		if click_at(click.position, now_msec()) >= 0:
			get_viewport().set_input_as_handled()
