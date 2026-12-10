extends RefCounted

## The rules of the two light items of scene.json, and the nodes that show
## them. The rules use no node, so that a test can call them with a given time.
##
## A light has a fade: the brightness "from" at the clock time "start_msec",
## moving toward "on" (1) or off (0) at the speed of 1 for each fade_ms. A
## click sets the other state as the new goal from the current brightness, so
## a click during a fade turns the fade around with no jump.
##
## The two light items are the only light of the scene. While a light is on,
## the item glows and a 3D light at the item lights its room and casts
## shadows. The walls and the doors keep the light in its room. While both
## lights are off, only the dim ambient light of room.gd shows the scene.

const LIGHTS_ARGUMENT := "--lights="
const TOGGLE_ARGUMENT := "--toggle-every="
## No turn of both lights at an interval.
const NO_TOGGLE := 0

## The thickness of the lamp under the ceiling, in cm.
const LAMP_CM := 4.0
## The 3D light hangs this much under the lamp, so that it lights the lamp's
## side of the room and not the lamp itself.
const LIGHT_DROP_CM := 20.0
## The reach of the 3D light in cm. The light fades to 0 at this distance.
const LIGHT_RANGE_CM := 260.0
## The energy of the 3D light and of the emission of the lamp at brightness 1,
## for a light of the brightness 1 of scene.json.
const LIGHT_ENERGY := 2.2
const EMISSION_ENERGY := 8.0
## The color of the light for each color of scene.json.
const COLORS := {
	"warm_white": Color(1.0, 0.82, 0.6),
	"white": Color(0.95, 0.97, 1.0),
}
## The shadow bias of the 3D light, in cm. See "Light and shadow" of README.md.
const SHADOW_BIAS := 0.2
const SHADOW_NORMAL_BIAS := 1.0


## Returns the options of the lights from the user arguments, the arguments
## after "--". "--lights=on" starts with both lights on, and "--lights=off"
## with both off. "--toggle-every=<ms>" turns both lights at that interval, for
## a whole number above 0. A value that is not valid changes nothing.
static func options(user_args: PackedStringArray) -> Dictionary:
	var result := {"lights_on": false, "toggle_every_ms": NO_TOGGLE}
	for arg in user_args:
		if arg.begins_with(LIGHTS_ARGUMENT):
			var value := arg.substr(LIGHTS_ARGUMENT.length())
			if value == "on" or value == "off":
				result.lights_on = value == "on"
		elif arg.begins_with(TOGGLE_ARGUMENT):
			var value := arg.substr(TOGGLE_ARGUMENT.length())
			if value.is_valid_int() and not value.begins_with("+") and value.to_int() > 0:
				result.toggle_every_ms = value.to_int()
	return result


## Returns a fade that rests at on or off.
static func rest(on: bool) -> Dictionary:
	return {"from": 1.0 if on else 0.0, "on": on, "start_msec": 0}


## Returns the brightness of a fade, from 0 to 1, at the clock time now_msec in ms.
static func brightness(fade: Dictionary, now_msec: int, fade_ms: int) -> float:
	var goal := 1.0 if fade.on else 0.0
	if fade_ms <= 0:
		return goal
	var step := float(now_msec - int(fade.start_msec)) / fade_ms
	return move_toward(float(fade.from), goal, maxf(step, 0.0))


## Returns the fade that moves toward on from the brightness at now_msec.
static func aim(fade: Dictionary, on: bool, now_msec: int, fade_ms: int) -> Dictionary:
	return {"from": brightness(fade, now_msec, fade_ms), "on": on, "start_msec": now_msec}


## Returns the fade after a click at now_msec: it moves toward the other state.
static func toggle(fade: Dictionary, now_msec: int, fade_ms: int) -> Dictionary:
	return aim(fade, not fade.on, now_msec, fade_ms)


## Returns the number of turns of both lights from start_msec to now_msec at
## the interval every_ms.
static func turns(start_msec: int, now_msec: int, every_ms: int) -> int:
	if every_ms <= NO_TOGGLE or now_msec < start_msec:
		return 0
	return (now_msec - start_msec) / every_ms


## Returns the energy of the 3D light of a light of the brightness of
## scene.json at the brightness b of its fade.
static func light_energy(brightness_of_scene: float, b: float) -> float:
	return LIGHT_ENERGY * brightness_of_scene * b


static func emission_energy(brightness_of_scene: float, b: float) -> float:
	return EMISSION_ENERGY * brightness_of_scene * b


## Returns the color of the light for a color of scene.json.
static func color(name: String) -> Color:
	return COLORS[name]


## Returns the index of the light item whose lamp the ray meets, or -1. The
## ray meets a lamp when it crosses the top or the bottom plane of the lamp
## within the radius r of the center on that plane. A ray through the side of
## the lamp crosses the bottom plane inside the lamp. Points are points of Godot.
static func hit(lights: Array, ray_origin: Vector3, ray_normal: Vector3) -> int:
	var Room := preload("res://room.gd")
	for i in lights.size():
		var l: Dictionary = lights[i]
		for z in [float(l.z), float(l.z) - LAMP_CM]:
			var center := Room.point(float(l.x), float(l.y), z)
			var crossing: Variant = Plane(Vector3.UP, center.y).intersects_ray(ray_origin, ray_normal)
			if crossing != null and (crossing as Vector3).distance_to(center) <= float(l.r):
				return i
	return -1


## Builds the light items under parent, which holds the scene of room.gd.
## For each item: a lamp (a MeshInstance3D named as in scene.json, with an
## emissive material) and an OmniLight3D "<name>_glow" with shadows under the
## node "Lights". Returns one dictionary for each item: the lamp material, the
## 3D light, and the brightness of scene.json.
static func build(parent: Node3D, scene: Dictionary, dir: String) -> Array:
	var Room := preload("res://room.gd")
	var group := Node3D.new()
	group.name = "Lights"
	parent.add_child(group)
	var items := []
	for l in scene.lights:
		var top := float(l.z)
		var light_color := color(String(l.color))
		var lamp := MeshInstance3D.new()
		lamp.name = l.name
		lamp.mesh = _lamp_mesh(float(l.x), float(l.y), float(l.r), LAMP_CM)
		lamp.position = Room.point(0.0, 0.0, top - LAMP_CM)
		# The lamp hangs above its light, so its shadow would fall only on the
		# ceiling, which the scene does not have.
		lamp.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
		var material := Room._material(l.texture, dir, {})
		# The round lamp picture has transparent corners.
		material.transparency = BaseMaterial3D.TRANSPARENCY_ALPHA_SCISSOR
		material.emission_enabled = true
		material.emission = light_color
		material.emission_texture = material.albedo_texture
		lamp.material_override = material
		group.add_child(lamp)
		var glow := OmniLight3D.new()
		glow.name = "%s_glow" % l.name
		glow.position = Room.point(float(l.x), float(l.y), top - LAMP_CM - LIGHT_DROP_CM)
		glow.light_color = light_color
		glow.omni_range = LIGHT_RANGE_CM
		# An attenuation of 0 leaves only the fade to the range, so that the
		# light does not depend on the unit, 1 cm.
		glow.omni_attenuation = 0.0
		glow.shadow_enabled = true
		glow.shadow_bias = SHADOW_BIAS
		glow.shadow_normal_bias = SHADOW_NORMAL_BIAS
		group.add_child(glow)
		items.append({"lamp": material, "light": glow, "brightness": float(l.brightness)})
	return items


## Makes the lamp: a cylinder with the whole lamp picture on its top disk. The
## side takes the color of the bottom edge of the picture, the rim of the lamp.
static func _lamp_mesh(cx: float, cy: float, r: float, h: float) -> ArrayMesh:
	var Room := preload("res://room.gd")
	var st := SurfaceTool.new()
	st.begin(Mesh.PRIMITIVE_TRIANGLES)
	var rim := Vector2(0.5, 0.97)
	for k in Room.CYLINDER_SEGMENTS:
		var t0 := TAU * k / Room.CYLINDER_SEGMENTS
		var t1 := TAU * (k + 1) / Room.CYLINDER_SEGMENTS
		var p0 := Vector2(cx + r * cos(t0), cy + r * sin(t0))
		var p1 := Vector2(cx + r * cos(t1), cy + r * sin(t1))
		var uvs := [Vector2(0.5, 0.5), Vector2(0.5 + 0.5 * cos(t0), 0.5 + 0.5 * sin(t0)), Vector2(0.5 + 0.5 * cos(t1), 0.5 + 0.5 * sin(t1))]
		var points := [Room.point(cx, cy, h), Room.point(p0.x, p0.y, h), Room.point(p1.x, p1.y, h)]
		for n in 3:
			st.set_normal(Vector3.UP)
			st.set_uv(uvs[n])
			st.add_vertex(points[n])
		var normal := Room.point(cos((t0 + t1) / 2.0), sin((t0 + t1) / 2.0), 0.0)
		Room._quad(st, [Room.point(p0.x, p0.y, 0.0), Room.point(p1.x, p1.y, 0.0), Room.point(p1.x, p1.y, h), Room.point(p0.x, p0.y, h)], [rim, rim, rim, rim], normal)
	return st.commit()


## Shows the brightness b of one item of build.
static func show(item: Dictionary, b: float) -> void:
	item.light.light_energy = light_energy(item.brightness, b)
	item.light.visible = b > 0.0
	item.lamp.emission_energy_multiplier = emission_energy(item.brightness, b)
