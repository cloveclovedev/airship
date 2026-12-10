extends RefCounted

## The rules of the two light items of scene.json, and the nodes that show
## them. The rules use no node, so that a test can call them with a given time.
##
## A light has a fade: the brightness "from" at the clock time "start_msec",
## moving toward "on" (1) or off (0) at the speed of 1 for each fade_ms. A
## click sets the other state as the new goal from the current brightness, so
## a click during a fade turns the fade around with no jump.
##
## While a light is off, its room is darker than the rooms that have no light
## item. While it is on, the item glows and a 3D light at the item lights the
## floor, the walls, and the furniture of its room.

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
## The energy of the 3D light and of the emission of the lamp at brightness 1.
const LIGHT_ENERGY := 2.2
const EMISSION_ENERGY := 8.0
const LIGHT_COLOR := Color(1.0, 0.82, 0.6)
## The color that multiplies the albedo of the room of a light that is off.
const DARK_TINT := Color(0.28, 0.28, 0.36)
## A wall belongs to a room when a point this far from its line is in the room.
const WALL_SIDE_CM := 6.0
## The distance between the points along a wall that the test of a room uses.
const WALL_STEP_CM := 10.0
## The patch of base floor around a room reaches this far past the room floor.
const PATCH_CM := 12.0
## The first render layer of a room light. The light of item i lights only the
## nodes on the layer FIRST_ROOM_LAYER + i, so that it stays in its room.
const FIRST_ROOM_LAYER := 2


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


static func light_energy(b: float) -> float:
	return LIGHT_ENERGY * b


static func emission_energy(b: float) -> float:
	return EMISSION_ENERGY * b


static func tint(b: float) -> Color:
	return DARK_TINT.lerp(Color.WHITE, b)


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
## emissive material) and an OmniLight3D "<name>_glow" under the node
## "Lights". It puts the nodes of the room of each item on the render layer
## of its light. Returns one dictionary for each item: the lamp material, the
## 3D light, and the materials that darken while the light is off.
static func build(parent: Node3D, scene: Dictionary, dir: String) -> Array:
	var Room := preload("res://room.gd")
	var group := Node3D.new()
	group.name = "Lights"
	parent.add_child(group)
	var items := []
	for i in scene.lights.size():
		var l: Dictionary = scene.lights[i]
		var layer: int = FIRST_ROOM_LAYER + i
		var top := float(l.z)
		var lamp := MeshInstance3D.new()
		lamp.name = l.name
		lamp.mesh = _lamp_mesh(float(l.x), float(l.y), float(l.r), LAMP_CM)
		lamp.position = Room.point(0.0, 0.0, top - LAMP_CM)
		var material := Room._material(l.texture, dir, {})
		# The round lamp picture has transparent corners.
		material.transparency = BaseMaterial3D.TRANSPARENCY_ALPHA_SCISSOR
		material.emission_enabled = true
		material.emission = LIGHT_COLOR
		material.emission_texture = material.albedo_texture
		lamp.material_override = material
		group.add_child(lamp)
		var glow := OmniLight3D.new()
		glow.name = "%s_glow" % l.name
		glow.position = Room.point(float(l.x), float(l.y), top - LAMP_CM - LIGHT_DROP_CM)
		glow.light_color = LIGHT_COLOR
		glow.omni_range = LIGHT_RANGE_CM
		# An attenuation of 0 leaves only the fade to the range, so that the
		# light does not depend on the unit, 1 cm.
		glow.omni_attenuation = 0.0
		glow.light_cull_mask = 1 << (layer - 1)
		group.add_child(glow)
		var dark := _room_nodes(parent, scene, String(l.room), layer)
		var patch := _floor_patch(scene, String(l.room), dir)
		if patch != null:
			group.add_child(patch)
			_add_layer(patch, layer)
			dark.append(patch.material_override)
		items.append({"lamp": material, "light": glow, "dark": dark})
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


## Makes the patch of base floor around the room room_name: the room polygon
## grown by PATCH_CM, cut to the base floor under the room and to the box
## between the center lines of the walls around the room, less every room.
## It covers the strip of base floor between the room floor and its walls, so
## that the strip darkens and lights with the room. Returns null when no
## strip is left. The patch lies between the base floor and the room floors.
static func _floor_patch(scene: Dictionary, room_name: String, dir: String) -> MeshInstance3D:
	var Room := preload("res://room.gd")
	var own := PackedVector2Array()
	var rooms := []
	for r in scene.rooms:
		rooms.append(_polygon(r.polygon))
		if r.name == room_name:
			own = rooms.back()
	var base: Dictionary = {}
	for f in scene.base_floors:
		if Geometry2D.is_point_in_polygon(_centroid(own), _polygon(f.polygon)):
			base = f
	if base.is_empty():
		return null
	var cell := _wall_box(scene.walls, own)
	var pieces := []
	for grown in Geometry2D.offset_polygon(own, PATCH_CM, Geometry2D.JOIN_MITER):
		for piece in Geometry2D.intersect_polygons(grown, _polygon(base.polygon)):
			pieces.append_array(Geometry2D.intersect_polygons(piece, cell))
	for room in rooms:
		var rest := []
		for piece in pieces:
			rest.append_array(Geometry2D.clip_polygons(piece, room))
		pieces = rest
	var st := SurfaceTool.new()
	st.begin(Mesh.PRIMITIVE_TRIANGLES)
	for piece: PackedVector2Array in pieces:
		if Geometry2D.is_polygon_clockwise(piece):
			continue
		for i in Geometry2D.triangulate_polygon(piece):
			st.set_normal(Vector3.UP)
			st.set_uv(piece[i] / Room.TILE_CM)
			st.add_vertex(Room.point(piece[i].x, piece[i].y, Room.ROOM_FLOOR_CM / 2.0))
	var mesh := st.commit()
	if mesh.get_surface_count() == 0:
		return null
	var node := MeshInstance3D.new()
	node.name = "%s_floor_patch" % room_name
	node.mesh = mesh
	node.material_override = Room._material(base.texture, dir, {})
	return node


## Returns the box around the polygon own, grown on each side to the center
## line of the nearest wall along that side, within PATCH_CM. A side with no
## wall within PATCH_CM grows by PATCH_CM. So a patch never crosses a wall.
static func _wall_box(walls: Array, own: PackedVector2Array) -> PackedVector2Array:
	var bounds := Rect2(own[0], Vector2.ZERO)
	for p in own:
		bounds = bounds.expand(p)
	var lo := bounds.position - Vector2(PATCH_CM, PATCH_CM)
	var hi := bounds.end + Vector2(PATCH_CM, PATCH_CM)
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


static func _centroid(points: PackedVector2Array) -> Vector2:
	var sum := Vector2.ZERO
	for p in points:
		sum += p
	return sum / maxi(points.size(), 1)


## Shows the brightness b of one item of build.
static func show(item: Dictionary, b: float) -> void:
	item.light.light_energy = light_energy(b)
	item.light.visible = b > 0.0
	item.lamp.emission_energy_multiplier = emission_energy(b)
	for material in item.dark:
		material.albedo_color = tint(b)


## Puts the nodes of the room room_name on the render layer layer: the floor,
## each piece of furniture whose center is in the room, and each wall and door
## with a side in the room. Returns the materials that darken while the light
## is off: those of the floor, of the furniture, and of the walls whose other
## side is in no room.
static func _room_nodes(parent: Node3D, scene: Dictionary, room_name: String, layer: int) -> Array:
	var polygons := {}
	for r in scene.rooms:
		polygons[r.name] = _polygon(r.polygon)
	var own: PackedVector2Array = polygons[room_name]
	var dark := []
	var floor_node := parent.get_node_or_null("Rooms/%s" % room_name) as MeshInstance3D
	if floor_node != null:
		_add_layer(floor_node, layer)
		dark.append(floor_node.material_override)
	for f in scene.furniture:
		var center := Vector2(float(f.cx), float(f.cy)) if f.shape == "cylinder" else Vector2(float(f.x) + float(f.w) / 2.0, float(f.y) + float(f.d) / 2.0)
		var node := parent.get_node_or_null("Furniture/%s" % f.name) as MeshInstance3D
		if node != null and Geometry2D.is_point_in_polygon(center, own):
			_add_layer(node, layer)
			dark.append(node.material_override)
	for group in ["Walls", "Doors"]:
		for w in scene[group.to_lower()]:
			var node := parent.get_node_or_null("%s/%s" % [group, w.name]) as MeshInstance3D
			if node == null or not w.has("x1"):
				continue
			var sides := _sides_in(w, own, polygons.values())
			if sides.x:
				_add_layer(node, layer)
				if group == "Walls" and not sides.y:
					dark.append(node.material_override)
	return dark


## Reports for a line item, in x, whether a point beside its line is in the
## polygon own, and, in y, whether a point on the other side is in any room.
static func _sides_in(item: Dictionary, own: PackedVector2Array, rooms: Array) -> Vector2i:
	var a := Vector2(float(item.x1), float(item.y1))
	var b := Vector2(float(item.x2), float(item.y2))
	var across := (b - a).normalized().orthogonal() * WALL_SIDE_CM
	# The points leave out the two ends, where the line touches the rooms
	# that meet it at a corner.
	var steps := maxi(2, int(a.distance_to(b) / WALL_STEP_CM))
	var inside := false
	var other := false
	for k in range(1, steps):
		var p := a.lerp(b, float(k) / steps)
		for side in [across, -across]:
			if Geometry2D.is_point_in_polygon(p + side, own):
				inside = true
				for poly in rooms:
					if Geometry2D.is_point_in_polygon(p - side, poly):
						other = true
	return Vector2i(int(inside), int(other))


static func _polygon(points: Array) -> PackedVector2Array:
	var result := PackedVector2Array()
	for p in points:
		result.append(Vector2(float(p[0]), float(p[1])))
	return result


static func _add_layer(node: VisualInstance3D, layer: int) -> void:
	node.set_layer_mask_value(layer, true)
