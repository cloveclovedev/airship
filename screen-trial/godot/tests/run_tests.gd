extends SceneTree

## Runs the tests of the room scene. Run it with:
##   scripts/test-godot.sh
## The run ends with status 0 when every test passes, and 1 otherwise.
## Godot itself ends with status 0 when this script cannot be loaded, so
## scripts/test-godot.sh also needs a line "<n> checks, 0 failures".

const Room = preload("res://room.gd")

## The greatest distance in pixels between a projected point and the pixel of
## its case.
const PIXEL_TOLERANCE := 2.0

var _failures := 0
var _checks := 0
var _scene: Node3D
var _data: Dictionary
var _frames := 0


func _initialize() -> void:
	_test_project_names_forward_plus_and_the_screen()
	_test_art_dir_from_user_args()
	_data = Room.load_scene(_art_dir())
	_expect_true(not _data.is_empty(), "scene.json loads")
	if _data.is_empty():
		return
	# The scene gets _ready only after the tree starts, so the scene is
	# checked in a later frame.
	var packed := load("res://main.tscn") as PackedScene
	_expect_true(packed != null, "res://main.tscn loads")
	if packed == null:
		return
	_scene = packed.instantiate()
	root.add_child(_scene)


func _process(_delta: float) -> bool:
	_frames += 1
	if _scene != null and _frames < 2:
		return false
	if _scene != null:
		_test_scene_has_a_node_for_each_item()
		_test_camera_maps_each_case_to_its_pixel()
	print("%d checks, %d failures" % [_checks, _failures])
	quit(1 if _failures > 0 else 0)
	return true


func _art_dir() -> String:
	return ProjectSettings.globalize_path("res://").path_join("../art").simplify_path()


func _test_project_names_forward_plus_and_the_screen() -> void:
	# The test reads the committed project.godot, not ProjectSettings, so that a
	# local override.cfg does not change the result.
	var project := ConfigFile.new()
	_expect_equal(project.load("res://project.godot"), OK, "load project.godot")
	_expect_equal(project.get_value("rendering", "renderer/rendering_method"), "forward_plus", "rendering method")
	_expect_equal(project.get_value("display", "window/size/viewport_width"), 1600, "viewport width")
	_expect_equal(project.get_value("display", "window/size/viewport_height"), 2560, "viewport height")
	_expect_equal(project.get_value("display", "window/size/mode"), Window.MODE_WINDOWED, "window mode")


func _test_art_dir_from_user_args() -> void:
	var project := "/home/a/screen-trial/godot/"
	_expect_equal(Room.art_dir(PackedStringArray(), project), "/home/a/screen-trial/art", "default art directory")
	_expect_equal(Room.art_dir(PackedStringArray(["--art=/srv/art"]), project), "/srv/art", "absolute art directory")
	_expect_equal(Room.art_dir(PackedStringArray(["--art=../../other"]), project), "/home/a/other", "relative art directory")
	_expect_equal(Room.art_dir(PackedStringArray(["--art=/x", "--art=/y"]), project), "/y", "the last --art wins")
	_expect_equal(Room.art_dir(PackedStringArray(["--art="]), project), "/home/a/screen-trial/art", "an empty --art keeps the default")


func _test_scene_has_a_node_for_each_item() -> void:
	var groups := {
		"Rooms": "rooms",
		"Walls": "walls",
		"Doors": "doors",
		"Windows": "windows",
		"Furniture": "furniture",
	}
	for group in groups:
		var items: Array = _data[groups[group]]
		var node := _scene.get_node_or_null(group)
		_expect_true(node != null, "node %s exists" % group)
		if node == null:
			continue
		_expect_equal(node.get_child_count(), items.size(), "children of %s" % group)
		for item in items:
			var child := node.get_node_or_null(NodePath(item.name))
			_expect_true(child is MeshInstance3D and child.mesh != null, "%s has a mesh node %s" % [group, item.name])
	var dog := _scene.get_node_or_null(NodePath(_data.dog.name))
	_expect_true(dog is Sprite3D and dog.texture != null, "the dog is a Sprite3D with a texture")
	if dog is Sprite3D:
		_expect_equal(dog.texture_filter, BaseMaterial3D.TEXTURE_FILTER_NEAREST, "dog texture filter")
	var wall := _scene.get_node_or_null("Walls").get_child(0) as MeshInstance3D
	var material := wall.material_override as StandardMaterial3D
	_expect_true(material != null and material.albedo_texture != null, "a wall has a texture")
	if material != null:
		_expect_equal(material.texture_filter, BaseMaterial3D.TEXTURE_FILTER_NEAREST, "wall texture filter")


func _test_camera_maps_each_case_to_its_pixel() -> void:
	var camera := _scene.get_node_or_null("Camera") as Camera3D
	_expect_true(camera != null, "node Camera exists")
	if camera == null:
		return
	_expect_equal(camera.projection, Camera3D.PROJECTION_ORTHOGONAL, "camera projection")
	_expect_true(camera.is_current(), "the camera is current")
	_expect_equal(camera.get_viewport().get_visible_rect().size, Vector2(1600, 2560), "viewport size")
	var file := FileAccess.get_file_as_string(_art_dir().path_join("projection-cases.json"))
	var cases: Variant = JSON.parse_string(file)
	_expect_true(cases is Dictionary and cases.cases.size() > 0, "projection-cases.json has cases")
	if not cases is Dictionary:
		return
	for c in cases.cases:
		var p: Dictionary = c.point
		var want := Vector2(float(c.pixel.x), float(c.pixel.y))
		var got := camera.unproject_position(Room.point(float(p.x), float(p.y), float(p.z)))
		_expect_true(got.distance_to(want) <= PIXEL_TOLERANCE, "point %s: pixel %s, want %s" % [p, got, want])


func _expect_equal(actual: Variant, expected: Variant, name: String) -> void:
	_expect_true(actual == expected, "%s: got %s, want %s" % [name, actual, expected])


func _expect_true(ok: bool, message: String) -> void:
	_checks += 1
	if ok:
		return
	_failures += 1
	printerr("FAIL: " + message)
