extends RefCounted

## Functions that build the room scene from the data of scene.json.
## The scene uses cm. A point (x, y, z) of scene.json is the point
## Vector3(x, z, y) of Godot: x to the right, z up, and y toward the near side.

const ART_ARGUMENT := "--art="
const DEFAULT_ART_DIR := "../art"
## The world size in cm of one 64-pixel surface tile, so that one texel is 1 cm.
const TILE_CM := 64.0
## The thickness of a wall, a door, a window, and a railing, in cm.
const WALL_CM := 4.0
const DOOR_CM := 6.0
const GLASS_CM := 2.0
## The floors of the rooms lie this much above the base floors, so that the two
## do not fight for the same pixels.
const ROOM_FLOOR_CM := 0.3
## A door or a window on a cut wall ends this much under the top of its wall, so that the
## top faces of the two do not fight for the same pixels.
const DOOR_TOP_GAP_CM := 0.3
## The size of one pixel of the dog sprite in cm.
const DOG_PIXEL_CM := 0.5
const CYLINDER_SEGMENTS := 32
## The depth of field of the camera, in cm along the view. The scene is sharp
## within DOF_SHARP_CM in front of and behind the focus point of scene.json.
## The near blur grows over DOF_NEAR_TRANSITION_CM toward the camera, and the
## far blur grows over DOF_FAR_TRANSITION_CM away from it.
const DOF_SHARP_CM := 40.0
const DOF_NEAR_TRANSITION_CM := 60.0
const DOF_FAR_TRANSITION_CM := 60.0
## The size of the full blur, the dof_blur_amount of CameraAttributesPractical.
const DOF_BLUR_AMOUNT := 0.1
## The energy of the ambient light: a room with no light is dark, and not black.
const AMBIENT_ENERGY := 0.15
## The name of the child of each wall and door that casts only a shadow.
const SHADOW_NODE := "Shadow"
## The thickness of a shadow node, in cm. A thin box on the center line leaves
## the half of the top face of a cut wall on the side of a lamp in the light.
const SHADOW_CM := 1.0

enum UV { SURFACE, FURNITURE, DOOR }


## Returns the art directory from the user arguments, the arguments after "--".
## "--art=<dir>" names it, and the last one wins. A relative directory is
## relative to project_dir. An empty value keeps the default.
static func art_dir(user_args: PackedStringArray, project_dir: String) -> String:
	var dir := DEFAULT_ART_DIR
	for arg in user_args:
		if arg.begins_with(ART_ARGUMENT) and arg.length() > ART_ARGUMENT.length():
			dir = arg.substr(ART_ARGUMENT.length())
	if dir.is_relative_path():
		dir = project_dir.path_join(dir)
	return dir.simplify_path()


## Reads scene.json of the art directory. Returns an empty dictionary and logs
## an error when the file cannot be read, is empty, or is not a JSON object.
static func load_scene(dir: String) -> Dictionary:
	var path := dir.path_join("scene.json")
	var text := FileAccess.get_file_as_string(path)
	var err := FileAccess.get_open_error()
	if err != OK:
		push_error("Cannot read %s (%s). Name the art directory with --art=<dir>." % [path, error_string(err)])
		return {}
	if text.is_empty():
		push_error("%s is empty." % path)
		return {}
	var data: Variant = JSON.parse_string(text)
	if not data is Dictionary:
		push_error("%s is not a JSON object." % path)
		return {}
	return data


## Converts a point of scene.json to a point of Godot.
static func point(x: float, y: float, z: float) -> Vector3:
	return Vector3(x, z, y)


## Makes the orthogonal camera of the camera of scene.json. A point (x, y, z)
## then shows at the pixel of the projection of screen-trial/art/README.md.
static func make_camera(camera: Dictionary, screen: Dictionary) -> Camera3D:
	var a := deg_to_rad(float(camera.azimuth_deg))
	var e := deg_to_rad(float(camera.elevation_deg))
	var s := float(camera.scale)
	# The screen directions in scene.json coordinates: right is +u, down is +v,
	# and forward points from the camera into the scene.
	var right := point(cos(a), -sin(a), 0.0)
	var down := point(sin(a) * sin(e), cos(a) * sin(e), -cos(e))
	var forward := point(-sin(a) * cos(e), -cos(a) * cos(e), -sin(e))
	var width := float(screen.width)
	var height := float(screen.height)
	var u := (width / 2.0 - float(camera.origin.x)) / s
	var v := (height / 2.0 - float(camera.origin.y)) / s
	# The camera stands back along the view, so that the whole home is in front.
	var distance := 3000.0
	var cam := Camera3D.new()
	cam.name = "Camera"
	cam.projection = Camera3D.PROJECTION_ORTHOGONAL
	cam.keep_aspect = Camera3D.KEEP_HEIGHT
	cam.size = height / s
	cam.near = 1.0
	cam.far = distance * 2.0
	cam.transform = Transform3D(Basis(right, -down, -forward), right * u + down * v - forward * distance)
	cam.current = true
	var f: Dictionary = camera.focus
	cam.attributes = make_depth_of_field(focus_depth(cam, point(float(f.x), float(f.y), float(f.z))))
	return cam


## Returns the distance from cam to the point p along the view of cam. The
## depth of field of Godot blurs by this distance.
static func focus_depth(cam: Camera3D, p: Vector3) -> float:
	return -(cam.transform.affine_inverse() * p).z


## Makes the depth of field of the camera with the focus at the distance
## focus_cm along the view: a near blur in front of the focus and a far blur
## behind it, with a sharp zone of DOF_SHARP_CM on each side.
static func make_depth_of_field(focus_cm: float) -> CameraAttributesPractical:
	var attributes := CameraAttributesPractical.new()
	attributes.dof_blur_near_enabled = true
	attributes.dof_blur_near_distance = focus_cm - DOF_SHARP_CM
	attributes.dof_blur_near_transition = DOF_NEAR_TRANSITION_CM
	attributes.dof_blur_far_enabled = true
	attributes.dof_blur_far_distance = focus_cm + DOF_SHARP_CM
	attributes.dof_blur_far_transition = DOF_FAR_TRANSITION_CM
	attributes.dof_blur_amount = DOF_BLUR_AMOUNT
	return attributes


## Builds the whole scene under parent: the camera, the environment, and one
## node for each floor, room, wall, door, window, railing, and piece of
## furniture, and the dog. Each wall and door holds a child that casts only
## the shadow of a wall of the full wall_height.
static func build(parent: Node3D, scene: Dictionary, dir: String) -> void:
	var textures := {}
	parent.add_child(make_camera(scene.camera, scene.screen))
	parent.add_child(_make_environment())
	var floors := _group(parent, "BaseFloors")
	for f in scene.base_floors:
		floors.add_child(_mesh_node(f.name, _floor_mesh(f.polygon, 0.0), _material(f.texture, dir, textures)))
	var rooms := _group(parent, "Rooms")
	for r in scene.rooms:
		rooms.add_child(_mesh_node(r.name, _floor_mesh(r.polygon, ROOM_FLOOR_CM), _material(r.texture, dir, textures)))
	var walls := _group(parent, "Walls")
	for w in scene.walls:
		# A wall box reaches half its thickness past each end of its line, so
		# that two walls meet with no notch at a corner.
		var wall := _mesh_node(w.name, _line_box(w, WALL_CM, 0.0, float(w.height), UV.SURFACE, 0.0, WALL_CM / 2.0), _material(w.texture, dir, textures))
		# The shadow node casts the shadow of the wall.
		wall.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
		wall.add_child(_shadow_node(_line_box(w, SHADOW_CM, 0.0, float(scene.wall_height), UV.SURFACE, 0.0, WALL_CM / 2.0)))
		walls.add_child(wall)
	var doors := _group(parent, "Doors")
	for d in scene.doors:
		var top := _opening_top(scene.walls, d)
		if top <= float(d.bottom):
			push_error("The door %s has no height under its wall; it is not drawn." % d.name)
			continue
		# The door texture runs from the top of the door to the floor, so a
		# door cut by its wall shows only the lower part of the texture.
		var v_top := (float(d.top) - top) / (float(d.top) - float(d.bottom))
		var door := _mesh_node(d.name, _line_box(d, DOOR_CM, float(d.bottom), top, UV.DOOR, v_top, 0.0), _material(d.texture, dir, textures))
		door.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
		door.add_child(_shadow_node(_line_box(d, SHADOW_CM, 0.0, float(scene.wall_height), UV.SURFACE, 0.0, 0.0)))
		doors.add_child(door)
	var windows := _group(parent, "Windows")
	for w in scene.windows:
		var top := _opening_top(scene.walls, w)
		if top <= float(w.bottom):
			push_error("The window %s has no height under its wall; it is not drawn." % w.name)
			continue
		windows.add_child(_mesh_node(w.name, _line_box(w, GLASS_CM, float(w.bottom), top, UV.SURFACE, 0.0, 0.0), _material(w.texture, dir, textures)))
	var railings := _group(parent, "Railings")
	for r in scene.railings:
		railings.add_child(_mesh_node(r.name, _line_box(r, GLASS_CM, 0.0, float(r.height), UV.SURFACE, 0.0, 0.0), _material(r.texture, dir, textures)))
	var furniture := _group(parent, "Furniture")
	for f in scene.furniture:
		var mode := UV.SURFACE if _is_surface(f.texture) else UV.FURNITURE
		var mesh: ArrayMesh
		if f.shape == "cylinder":
			mesh = _cylinder_mesh(float(f.cx), float(f.cy), float(f.r), float(f.h))
		else:
			mesh = _box_mesh(float(f.x), float(f.y), 0.0, float(f.x) + float(f.w), float(f.y) + float(f.d), float(f.h), mode, 0.0)
		furniture.add_child(_mesh_node(f.name, mesh, _material(f.texture, dir, textures)))
	parent.add_child(_make_dog(scene.dog, dir, textures))


static func _group(parent: Node3D, group_name: String) -> Node3D:
	var node := Node3D.new()
	node.name = group_name
	parent.add_child(node)
	return node


## Makes the environment: a dim ambient light and the glow. The scene has no
## other light than the light items and the fixed lights of light.gd.
static func _make_environment() -> Node3D:
	var node := Node3D.new()
	node.name = "WorldLight"
	var env := Environment.new()
	env.background_mode = Environment.BG_COLOR
	env.background_color = Color.BLACK
	env.ambient_light_source = Environment.AMBIENT_SOURCE_COLOR
	env.ambient_light_color = Color.WHITE
	env.ambient_light_energy = AMBIENT_ENERGY
	# Only bright parts, such as a glowing lamp, glow.
	env.glow_enabled = true
	# A lit room surface reaches about 2.4, so the threshold stays above it.
	env.glow_hdr_threshold = 3.0
	env.glow_intensity = 1.0
	env.glow_bloom = 0.0
	var world := WorldEnvironment.new()
	world.environment = env
	node.add_child(world)
	return node


## Makes a node that casts the shadow of mesh and draws nothing. A cut wall is
## lower than the light items, so its shadow node keeps the light in its room.
static func _shadow_node(mesh: ArrayMesh, node_name: String = SHADOW_NODE) -> MeshInstance3D:
	var node := MeshInstance3D.new()
	node.name = node_name
	node.mesh = mesh
	node.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_SHADOWS_ONLY
	return node


static func _mesh_node(node_name: String, mesh: ArrayMesh, material: Material) -> MeshInstance3D:
	var node := MeshInstance3D.new()
	node.name = node_name
	node.mesh = mesh
	node.material_override = material
	return node


## Reports whether a texture is a repeating surface tile.
static func _is_surface(texture: String) -> bool:
	for prefix in ["floor_", "wall_", "window_glass", "glass_railing"]:
		if texture.begins_with(prefix):
			return true
	return false


## Loads textures/<name>.png of the art directory at run time, with the
## nearest filter so that pixel art keeps hard pixels. Each name loads once.
static func _texture(texture: String, dir: String, cache: Dictionary) -> Texture2D:
	if cache.has(texture):
		return cache[texture]
	var path := dir.path_join("textures").path_join(texture + ".png")
	var image := Image.load_from_file(path)
	var tex: Texture2D = null
	if image == null:
		push_error("Cannot load the texture %s." % path)
	else:
		tex = ImageTexture.create_from_image(image)
	cache[texture] = tex
	return tex


static func _material(texture: String, dir: String, cache: Dictionary) -> StandardMaterial3D:
	var mat := StandardMaterial3D.new()
	mat.albedo_texture = _texture(texture, dir, cache)
	mat.texture_filter = BaseMaterial3D.TEXTURE_FILTER_NEAREST
	mat.texture_repeat = true
	mat.cull_mode = BaseMaterial3D.CULL_DISABLED
	if texture.contains("glass"):
		mat.transparency = BaseMaterial3D.TRANSPARENCY_ALPHA
	return mat


## Returns the top of a door or a window as drawn. An opening on a wall that
## is lower than the opening ends just under the top of that wall.
static func _opening_top(walls: Array, opening: Dictionary) -> float:
	var top := float(opening.top)
	var wall_height := _wall_height_at(walls, opening)
	if wall_height > 0.0 and wall_height < top:
		top = wall_height - DOOR_TOP_GAP_CM
	return top


## Returns the height of the wall that holds the line of an opening, or 0 when
## no wall holds it.
static func _wall_height_at(walls: Array, opening: Dictionary) -> float:
	for w in walls:
		if _on_segment(w, float(opening.x1), float(opening.y1)) and _on_segment(w, float(opening.x2), float(opening.y2)):
			return float(w.height)
	return 0.0


static func _on_segment(w: Dictionary, x: float, y: float) -> bool:
	var a := Vector2(float(w.x1), float(w.y1))
	var b := Vector2(float(w.x2), float(w.y2))
	var p := Vector2(x, y)
	return Geometry2D.get_closest_point_to_segment(p, a, b).distance_to(p) < 0.01


## Makes a flat floor at the height z from a polygon of [x, y] points.
static func _floor_mesh(polygon: Array, z: float) -> ArrayMesh:
	var points := PackedVector2Array()
	for p in polygon:
		points.append(Vector2(float(p[0]), float(p[1])))
	var indices := Geometry2D.triangulate_polygon(points)
	var st := SurfaceTool.new()
	st.begin(Mesh.PRIMITIVE_TRIANGLES)
	for i in indices:
		var p := points[i]
		st.set_normal(Vector3.UP)
		st.set_uv(p / TILE_CM)
		st.add_vertex(point(p.x, p.y, z))
	return st.commit()


## Makes a box around the line x1, y1, x2, y2 of an item, thick across the
## line, from the height bottom to the height top. The box reaches the length
## extend past each end of the line. The lines are along x or y.
static func _line_box(item: Dictionary, thickness: float, bottom: float, top: float, mode: UV, v_top: float, extend: float) -> ArrayMesh:
	var x1 := minf(float(item.x1), float(item.x2))
	var x2 := maxf(float(item.x1), float(item.x2))
	var y1 := minf(float(item.y1), float(item.y2))
	var y2 := maxf(float(item.y1), float(item.y2))
	var half := thickness / 2.0
	if x2 - x1 >= y2 - y1:
		return _box_mesh(x1 - extend, y1 - half, bottom, x2 + extend, y2 + half, top, mode, v_top)
	return _box_mesh(x1 - half, y1 - extend, bottom, x2 + half, y2 + extend, top, mode, v_top)


## Makes a box from (x0, y0, z0) to (x1, y1, z1) with no bottom face.
## SURFACE repeats one tile of TILE_CM on each face. FURNITURE stretches the
## upper half of the texture over the top and the lower half over each side.
## DOOR stretches the texture from v_top to the bottom over each side.
static func _box_mesh(x0: float, y0: float, z0: float, x1: float, y1: float, z1: float, mode: UV, v_top: float) -> ArrayMesh:
	var st := SurfaceTool.new()
	st.begin(Mesh.PRIMITIVE_TRIANGLES)
	var top_uv: Array
	match mode:
		UV.SURFACE:
			top_uv = [Vector2(x0, y0) / TILE_CM, Vector2(x1, y0) / TILE_CM, Vector2(x1, y1) / TILE_CM, Vector2(x0, y1) / TILE_CM]
		UV.FURNITURE:
			top_uv = [Vector2(0, 0), Vector2(1, 0), Vector2(1, 0.5), Vector2(0, 0.5)]
		UV.DOOR:
			top_uv = [Vector2(0, v_top), Vector2(1, v_top), Vector2(1, v_top), Vector2(0, v_top)]
	_quad(st, [point(x0, y0, z1), point(x1, y0, z1), point(x1, y1, z1), point(x0, y1, z1)], top_uv, Vector3.UP)
	var h := z1 - z0
	# Each side: the start and the end corner on the floor plan, and the normal.
	var sides := [
		[Vector2(x0, y0), Vector2(x1, y0), Vector3.FORWARD],
		[Vector2(x1, y1), Vector2(x0, y1), Vector3.BACK],
		[Vector2(x0, y1), Vector2(x0, y0), Vector3.LEFT],
		[Vector2(x1, y0), Vector2(x1, y1), Vector3.RIGHT],
	]
	for side in sides:
		var a: Vector2 = side[0]
		var b: Vector2 = side[1]
		var length := a.distance_to(b)
		var uv: Array
		match mode:
			UV.SURFACE:
				uv = [Vector2(0, h / TILE_CM), Vector2(length / TILE_CM, h / TILE_CM), Vector2(length / TILE_CM, 0), Vector2(0, 0)]
			UV.FURNITURE:
				uv = [Vector2(0, 1), Vector2(1, 1), Vector2(1, 0.5), Vector2(0, 0.5)]
			UV.DOOR:
				uv = [Vector2(0, 1), Vector2(1, 1), Vector2(1, v_top), Vector2(0, v_top)]
		_quad(st, [point(a.x, a.y, z0), point(b.x, b.y, z0), point(b.x, b.y, z1), point(a.x, a.y, z1)], uv, side[2])
	return st.commit()


## Makes a cylinder with no bottom face. The top is a circle cut from the
## upper half of the texture, and the side is the lower half around it.
static func _cylinder_mesh(cx: float, cy: float, r: float, h: float) -> ArrayMesh:
	var st := SurfaceTool.new()
	st.begin(Mesh.PRIMITIVE_TRIANGLES)
	for i in CYLINDER_SEGMENTS:
		var t0 := TAU * i / CYLINDER_SEGMENTS
		var t1 := TAU * (i + 1) / CYLINDER_SEGMENTS
		var p0 := Vector2(cx + r * cos(t0), cy + r * sin(t0))
		var p1 := Vector2(cx + r * cos(t1), cy + r * sin(t1))
		var top_uvs := [Vector2(0.5, 0.25), Vector2(0.5 + 0.5 * cos(t0), 0.25 + 0.25 * sin(t0)), Vector2(0.5 + 0.5 * cos(t1), 0.25 + 0.25 * sin(t1))]
		var top_points := [point(cx, cy, h), point(p0.x, p0.y, h), point(p1.x, p1.y, h)]
		for k in 3:
			st.set_normal(Vector3.UP)
			st.set_uv(top_uvs[k])
			st.add_vertex(top_points[k])
		var normal := point(cos((t0 + t1) / 2.0), sin((t0 + t1) / 2.0), 0.0)
		var u0 := float(i) / CYLINDER_SEGMENTS
		var u1 := float(i + 1) / CYLINDER_SEGMENTS
		_quad(st, [point(p0.x, p0.y, 0.0), point(p1.x, p1.y, 0.0), point(p1.x, p1.y, h), point(p0.x, p0.y, h)], [Vector2(u0, 1), Vector2(u1, 1), Vector2(u1, 0.5), Vector2(u0, 0.5)], normal)
	return st.commit()


static func _quad(st: SurfaceTool, corners: Array, uvs: Array, normal: Vector3) -> void:
	for k in [0, 1, 2, 0, 2, 3]:
		st.set_normal(normal)
		st.set_uv(uvs[k])
		st.add_vertex(corners[k])


## Makes the dog as a sprite that faces the camera, standing on the floor at
## the center of its box.
static func _make_dog(dog: Dictionary, dir: String, cache: Dictionary) -> Sprite3D:
	var sprite := Sprite3D.new()
	sprite.name = dog.name
	sprite.texture = _texture(dog.texture, dir, cache)
	sprite.texture_filter = BaseMaterial3D.TEXTURE_FILTER_NEAREST
	sprite.alpha_cut = SpriteBase3D.ALPHA_CUT_DISCARD
	sprite.billboard = BaseMaterial3D.BILLBOARD_ENABLED
	sprite.pixel_size = DOG_PIXEL_CM
	var size := 0.0
	if sprite.texture != null:
		size = sprite.texture.get_height() * DOG_PIXEL_CM
	sprite.position = point(float(dog.x) + float(dog.w) / 2.0, float(dog.y) + float(dog.d) / 2.0, size / 2.0)
	return sprite
