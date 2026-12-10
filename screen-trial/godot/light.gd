extends RefCounted

## The rules of the two light items of scene.json, and the nodes that show
## them. The rules use no node, so that a test can call them with a given time.
##
## A light has a fade: the brightness "from" at the clock time "start_msec",
## moving toward "on" (1) or off (0) at the speed of 1 for each fade_ms. A
## click sets the other state as the new goal from the current brightness, so
## a click during a fade turns the fade around with no jump.
##
## The two light items and the fixed lights are the only light of the scene.
## While a light is on, its lamp glows and a 3D light at the lamp lights its
## room and casts shadows. The walls and the doors keep the light in its room.
## A fixed light stays at its usual state. While both light items are off,
## their rooms show only the dim ambient light of room.gd.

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
## The SpotLight3D of a bar hangs this much under the lower face of its lamp,
## so that the lamp does not hide it.
const BAR_DROP_CM := 1.0
## The reach of the SpotLight3D of a bar in cm, past the desk to the floor.
const BAR_RANGE_CM := 160.0
## The angle of the cone of the SpotLight3D of a bar from its axis, in degrees.
## It covers the desk under the bar.
const BAR_ANGLE_DEGREES := 60.0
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
## The side of the box around a room reaches to the center line of a wall
## within this distance from the room floor, and to this distance otherwise.
const SEAL_REACH_CM := 12.0
## A gap in the walls around a room that is shorter than this, in cm, stays open.
const SEAL_MIN_CM := 0.5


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


## Returns the emission energy of a lamp at the brightness b of its fade. It
## does not follow the brightness of scene.json, so that every lit lamp stays
## above the glow threshold of room.gd.
static func emission_energy(b: float) -> float:
	return EMISSION_ENERGY * b


## Returns the color of the light for a color of scene.json. An unknown name
## logs an error and gives warm_white, so that the other lights still work.
static func color(name: String) -> Color:
	if not COLORS.has(name):
		push_error("The light color %s is unknown; warm_white is used." % name)
	return COLORS.get(name, COLORS.warm_white)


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
## node "Lights". It closes each gap in the walls around the room of an item
## with a node "<room>_seal_<k>" that casts only a shadow. Returns one dictionary for each item: the lamp material, the
## 3D light, and the brightness of scene.json.
static func build(parent: Node3D, scene: Dictionary, dir: String) -> Array:
	var Room := preload("res://room.gd")
	var group := Node3D.new()
	group.name = "Lights"
	parent.add_child(group)
	var items := []
	for l in scene.lights:
		var top := float(l.z)
		var lamp := MeshInstance3D.new()
		lamp.name = l.name
		lamp.mesh = _lamp_mesh(float(l.x), float(l.y), float(l.r), LAMP_CM)
		lamp.position = Room.point(0.0, 0.0, top - LAMP_CM)
		# The lamp hangs above its light, so its shadow would fall only on the
		# ceiling, which the scene does not have.
		lamp.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
		var material := _lamp_material(l, dir)
		lamp.material_override = material
		group.add_child(lamp)
		var glow := _omni_light(l)
		group.add_child(glow)
		items.append({"lamp": material, "light": glow, "brightness": float(l.brightness)})
		var k := 0
		for mesh in seal_meshes(scene, String(l.room)):
			group.add_child(Room._shadow_node(mesh, "%s_seal_%d" % [l.room, k]))
			k += 1
	return items


## Builds the fixed lights of scene.json under the node "Lights" of build. A
## fixed light is no light item: a click and the options of the lights leave it
## at its usual state "on". For each fixed light: a lamp (a MeshInstance3D
## named as in scene.json, with an emissive material) and a 3D light
## "<name>_glow" with shadows. A light of the kind "bar" is a box lamp with a
## SpotLight3D that points down, and any other kind is a round lamp with an
## OmniLight3D. A light that is off gives no light, and its lamp does not glow.
static func build_fixed(parent: Node3D, scene: Dictionary, dir: String) -> void:
	var Room := preload("res://room.gd")
	var group := parent.get_node("Lights") as Node3D
	for l in scene.fixed_lights:
		var lamp := MeshInstance3D.new()
		lamp.name = l.name
		var glow: Light3D
		if l.kind == "bar":
			# z of a bar is the height of its lower face.
			var bottom := float(l.z)
			lamp.mesh = Room._box_mesh(float(l.x), float(l.y), bottom, float(l.x) + float(l.w), float(l.y) + float(l.d), bottom + LAMP_CM, Room.UV.SURFACE, 0.0)
			glow = _spot_light(l)
		else:
			lamp.mesh = _lamp_mesh(float(l.x), float(l.y), float(l.r), LAMP_CM)
			lamp.position = Room.point(0.0, 0.0, float(l.z) - LAMP_CM)
			glow = _omni_light(l)
		# The lamp would cast its shadow only above or onto its own light.
		lamp.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
		var material := _lamp_material(l, dir)
		lamp.material_override = material
		group.add_child(lamp)
		group.add_child(glow)
		show({"lamp": material, "light": glow, "brightness": float(l.brightness)}, 1.0 if l.on else 0.0)


## Returns the emissive material of the lamp of the light l, in its color.
static func _lamp_material(l: Dictionary, dir: String) -> StandardMaterial3D:
	var Room := preload("res://room.gd")
	var material := Room._material(l.texture, dir, {})
	# The round lamp picture has transparent corners.
	material.transparency = BaseMaterial3D.TRANSPARENCY_ALPHA_SCISSOR
	material.emission_enabled = true
	material.emission = color(String(l.color))
	material.emission_texture = material.albedo_texture
	return material


## Returns the OmniLight3D "<name>_glow" of the round light l, LIGHT_DROP_CM
## under its lamp, with shadows.
static func _omni_light(l: Dictionary) -> OmniLight3D:
	var Room := preload("res://room.gd")
	var glow := OmniLight3D.new()
	glow.position = Room.point(float(l.x), float(l.y), float(l.z) - LAMP_CM - LIGHT_DROP_CM)
	glow.omni_range = LIGHT_RANGE_CM
	# An attenuation of 0 leaves only the fade to the range, so that the
	# light does not depend on the unit, 1 cm.
	glow.omni_attenuation = 0.0
	_set_light(glow, l)
	return glow


## Returns the SpotLight3D "<name>_glow" of the bar l, at the center of the
## lower face of its lamp. It points straight down onto the desk.
static func _spot_light(l: Dictionary) -> SpotLight3D:
	var Room := preload("res://room.gd")
	var glow := SpotLight3D.new()
	glow.position = Room.point(float(l.x) + float(l.w) / 2.0, float(l.y) + float(l.d) / 2.0, float(l.z) - BAR_DROP_CM)
	# A SpotLight3D shines along its -Z axis. The turn about the X axis by -90
	# degrees moves -Z to -Y, straight down.
	glow.rotation = Vector3(-PI / 2.0, 0.0, 0.0)
	glow.spot_range = BAR_RANGE_CM
	glow.spot_angle = BAR_ANGLE_DEGREES
	glow.spot_attenuation = 0.0
	_set_light(glow, l)
	return glow


## Sets the name, the color, and the shadows of the 3D light of the light l.
static func _set_light(glow: Light3D, l: Dictionary) -> void:
	glow.name = "%s_glow" % l.name
	glow.light_color = color(String(l.color))
	glow.shadow_enabled = true
	glow.shadow_bias = SHADOW_BIAS
	glow.shadow_normal_bias = SHADOW_NORMAL_BIAS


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
	item.lamp.emission_energy_multiplier = emission_energy(b)


## Returns the boxes that close the gaps in the walls around the room
## room_name, from the floor to wall_height. The sides of the box of _wall_box
## lie on the center lines of the walls around the room. Each part of a side
## that no wall or door covers gets a box. A gap such as an edge of the room
## toward another room would otherwise let the light out of the room.
static func seal_meshes(scene: Dictionary, room_name: String) -> Array:
	var Room := preload("res://room.gd")
	var own := PackedVector2Array()
	for r in scene.rooms:
		if r.name == room_name:
			own = _polygon(r.polygon)
	if own.is_empty():
		return []
	var box := _wall_box(scene.walls, own)
	var lo := box[0]
	var hi := box[2]
	var meshes := []
	# axis 0: a side along y, at a fixed x. axis 1: a side along x.
	for axis in 2:
		var across := 1 - axis
		for line in [lo[axis], hi[axis]]:
			var gaps := [Vector2(lo[across], hi[across])]
			for group in ["walls", "doors"]:
				for w in scene[group]:
					var a := Vector2(float(w.x1), float(w.y1))
					var b := Vector2(float(w.x2), float(w.y2))
					if not (is_equal_approx(a[axis], line) and is_equal_approx(b[axis], line)):
						continue
					var extend := Room.WALL_CM / 2.0 if group == "walls" else 0.0
					gaps = _cut(gaps, minf(a[across], b[across]) - extend, maxf(a[across], b[across]) + extend)
			for g: Vector2 in gaps:
				if g.y - g.x < SEAL_MIN_CM:
					continue
				var item := {"x1": line, "y1": g.x, "x2": line, "y2": g.y} if axis == 0 else {"x1": g.x, "y1": line, "x2": g.y, "y2": line}
				meshes.append(Room._line_box(item, Room.SHADOW_CM, 0.0, float(scene.wall_height), Room.UV.SURFACE, 0.0, 0.0))
	return meshes


## Returns the intervals of gaps less the interval from a to b.
static func _cut(gaps: Array, a: float, b: float) -> Array:
	var result := []
	for g: Vector2 in gaps:
		if b <= g.x or a >= g.y:
			result.append(g)
			continue
		if a > g.x:
			result.append(Vector2(g.x, a))
		if b < g.y:
			result.append(Vector2(b, g.y))
	return result


## Returns the box around the polygon own, grown on each side to the center
## line of the nearest wall along that side, within SEAL_REACH_CM. A side with
## no wall within SEAL_REACH_CM grows by SEAL_REACH_CM. Returns the four
## corners, the lowest first.
static func _wall_box(walls: Array, own: PackedVector2Array) -> PackedVector2Array:
	var bounds := Rect2(own[0], Vector2.ZERO)
	for p in own:
		bounds = bounds.expand(p)
	var lo := bounds.position - Vector2(SEAL_REACH_CM, SEAL_REACH_CM)
	var hi := bounds.end + Vector2(SEAL_REACH_CM, SEAL_REACH_CM)
	for w in walls:
		var a := Vector2(float(w.x1), float(w.y1))
		var b := Vector2(float(w.x2), float(w.y2))
		# axis 0: a wall along y, at a fixed x. axis 1: a wall along x.
		for axis in 2:
			var across := 1 - axis
			if not is_equal_approx(a[axis], b[axis]):
				continue
			var line := a[axis]
			# The wall must run along the side of the box, not only touch a corner.
			if minf(a[across], b[across]) >= bounds.end[across] or maxf(a[across], b[across]) <= bounds.position[across]:
				continue
			if line <= bounds.position[axis] and line > lo[axis]:
				lo[axis] = line
			if line >= bounds.end[axis] and line < hi[axis]:
				hi[axis] = line
	return PackedVector2Array([lo, Vector2(hi.x, lo.y), hi, Vector2(lo.x, hi.y)])


static func _polygon(points: Array) -> PackedVector2Array:
	var result := PackedVector2Array()
	for p in points:
		result.append(Vector2(float(p[0]), float(p[1])))
	return result
