extends SceneTree

## Runs the tests of the room scene. Run it with:
##   scripts/test-godot.sh
## The run ends with status 0 when every test passes, and 1 otherwise.
## Godot itself ends with status 0 when this script cannot be loaded, so
## scripts/test-godot.sh also needs a line "<n> checks, 0 failures".

const Room = preload("res://room.gd")
const Light = preload("res://light.gd")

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
	_test_load_scene_rejects_an_empty_file()
	_test_opening_ends_under_a_cut_wall()
	_test_light_options_from_user_args()
	_test_fade_rises_over_fade_ms()
	_test_click_during_a_fade_turns_it_around()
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
		_test_camera_blurs_in_front_of_and_behind_the_focus()
		_test_click_changes_only_that_light()
		_test_light_and_emission_follow_the_brightness()
		_test_lights_of_the_home_are_the_only_light()
		_test_fixed_lights_stand_at_their_places()
		_test_fixed_lights_keep_their_usual_state()
		_test_click_on_a_fixed_lamp_changes_nothing()
		_test_lights_cast_shadows_on_every_layer()
		_test_each_wall_and_door_casts_a_full_wall_shadow()
		_test_albedo_stays_at_each_brightness()
		_test_light_stays_in_its_room()
		_test_fixed_lights_leave_the_rooms_of_the_items_dark()
		_test_toggle_every_turns_both_lights()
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


func _test_load_scene_rejects_an_empty_file() -> void:
	var dir := ProjectSettings.globalize_path("user://empty-art")
	DirAccess.make_dir_recursive_absolute(dir)
	FileAccess.open(dir.path_join("scene.json"), FileAccess.WRITE).close()
	_expect_true(Room.load_scene(dir).is_empty(), "an empty scene.json gives no scene")
	_expect_true(Room.load_scene(dir.path_join("absent")).is_empty(), "an absent scene.json gives no scene")
	DirAccess.remove_absolute(dir.path_join("scene.json"))


func _test_opening_ends_under_a_cut_wall() -> void:
	var walls := [
		{"x1": 0.0, "y1": 0.0, "x2": 100.0, "y2": 0.0, "height": 60.0},
		{"x1": 0.0, "y1": 0.0, "x2": 0.0, "y2": 100.0, "height": 240.0},
	]
	var cut := {"x1": 10.0, "y1": 0.0, "x2": 50.0, "y2": 0.0, "bottom": 90.0, "top": 180.0}
	_expect_equal(Room._opening_top(walls, cut), 60.0 - Room.DOOR_TOP_GAP_CM, "a window on a cut wall ends under the wall")
	var full := {"x1": 0.0, "y1": 10.0, "x2": 0.0, "y2": 50.0, "bottom": 0.0, "top": 200.0}
	_expect_equal(Room._opening_top(walls, full), 200.0, "a door on a full wall keeps its top")
	var free := {"x1": 50.0, "y1": 50.0, "x2": 50.0, "y2": 90.0, "bottom": 90.0, "top": 180.0}
	_expect_equal(Room._opening_top(walls, free), 180.0, "a window on no wall keeps its top")


func _test_scene_has_a_node_for_each_item() -> void:
	var groups := {
		"BaseFloors": "base_floors",
		"Rooms": "rooms",
		"Walls": "walls",
		"Doors": "doors",
		"Windows": "windows",
		"Furniture": "furniture",
		"Railings": "railings",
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
			if child is MeshInstance3D:
				var material := child.material_override as StandardMaterial3D
				_expect_true(material != null and material.albedo_texture != null, "%s %s has a texture" % [group, item.name])
				if material != null:
					_expect_equal(material.texture_filter, BaseMaterial3D.TEXTURE_FILTER_NEAREST, "texture filter of %s" % item.name)
	# A wall box reaches past both ends of its line, so that corners close.
	var outer_left := _scene.get_node_or_null("Walls/outer_left") as MeshInstance3D
	_expect_true(outer_left != null, "node Walls/outer_left exists")
	if outer_left != null:
		var box := outer_left.mesh.get_aabb()
		_expect_true(is_equal_approx(box.position.z, 95.2 - Room.WALL_CM / 2.0) and is_equal_approx(box.end.z, 842.2 + Room.WALL_CM / 2.0), "outer_left reaches past its ends: %s" % box)
	var dog := _scene.get_node_or_null(NodePath(_data.dog.name))
	_expect_true(dog is Sprite3D and dog.texture != null, "the dog is a Sprite3D with a texture")
	if dog is Sprite3D:
		_expect_equal(dog.texture_filter, BaseMaterial3D.TEXTURE_FILTER_NEAREST, "dog texture filter")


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


func _test_camera_blurs_in_front_of_and_behind_the_focus() -> void:
	var camera := _scene.get_node_or_null("Camera") as Camera3D
	_expect_true(camera != null, "node Camera exists for the depth of field")
	if camera == null:
		return
	var attributes := camera.attributes as CameraAttributesPractical
	_expect_true(attributes != null, "the camera holds a CameraAttributesPractical")
	if attributes == null:
		return
	_expect_true(attributes.dof_blur_near_enabled, "the near blur is on")
	_expect_true(attributes.dof_blur_far_enabled, "the far blur is on")
	# The distance to the focus point along the view of the camera, the
	# distance by which the depth of field blurs. The test computes it on its
	# own, so that it also checks Room.focus_depth.
	var f: Dictionary = _data.camera.focus
	var focus_point := Room.point(float(f.x), float(f.y), float(f.z))
	var focus := _view_depth(camera, focus_point)
	_expect_true(is_equal_approx(Room.focus_depth(camera, focus_point), focus), "Room.focus_depth %s, want %s" % [Room.focus_depth(camera, focus_point), focus])
	var near := attributes.dof_blur_near_distance
	var far := attributes.dof_blur_far_distance
	_expect_true(near < focus, "near blur distance %s is below the focus distance %s" % [near, focus])
	_expect_true(far > focus, "far blur distance %s is above the focus distance %s" % [far, focus])
	_expect_true(absf(near - (focus - Room.DOF_SHARP_CM)) < 0.01, "near blur distance %s, want the focus distance minus %s" % [near, Room.DOF_SHARP_CM])
	_expect_true(absf(far - (focus + Room.DOF_SHARP_CM)) < 0.01, "far blur distance %s, want the focus distance plus %s" % [far, Room.DOF_SHARP_CM])
	# Each light item stays sharp: the top and the bottom of its lamp lie
	# between the near blur and the far blur.
	for l in _data.lights:
		for z in [float(l.z), float(l.z) - Light.LAMP_CM]:
			var depth := _view_depth(camera, Room.point(float(l.x), float(l.y), z))
			_expect_true(depth > near and depth < far, "%s at z %s: view depth %s is in the sharp zone %s to %s" % [l.name, z, depth, near, far])
	# The center of the bed lies in the full near blur, and the center of the
	# entrance door in the full far blur.
	var beds: Array = _data.furniture.filter(func(i): return i.name == "bed")
	var doors: Array = _data.doors.filter(func(i): return i.name == "entrance_door")
	_expect_equal([beds.size(), doors.size()], [1, 1], "scene.json has one bed and one entrance_door")
	for b in beds:
		var depth := _view_depth(camera, Room.point(float(b.x) + float(b.w) / 2.0, float(b.y) + float(b.d) / 2.0, float(b.h) / 2.0))
		_expect_true(depth < near - attributes.dof_blur_near_transition, "bed: view depth %s is in the full near blur" % depth)
	for d in doors:
		var depth := _view_depth(camera, Room.point((float(d.x1) + float(d.x2)) / 2.0, (float(d.y1) + float(d.y2)) / 2.0, (float(d.bottom) + float(d.top)) / 2.0))
		_expect_true(depth > far + attributes.dof_blur_far_transition, "entrance_door: view depth %s is in the full far blur" % depth)
	_expect_equal(attributes.dof_blur_near_transition, Room.DOF_NEAR_TRANSITION_CM, "near blur transition")
	_expect_equal(attributes.dof_blur_far_transition, Room.DOF_FAR_TRANSITION_CM, "far blur transition")
	# The property holds a 32-bit float, so the test compares it approximately.
	_expect_true(is_equal_approx(attributes.dof_blur_amount, Room.DOF_BLUR_AMOUNT), "blur amount %s, want %s" % [attributes.dof_blur_amount, Room.DOF_BLUR_AMOUNT])


## Returns the distance from the camera to p along the view of the camera.
func _view_depth(camera: Camera3D, p: Vector3) -> float:
	return -(camera.transform.affine_inverse() * p).z


func _test_light_options_from_user_args() -> void:
	var none := Light.options(PackedStringArray())
	_expect_equal(none, {"lights_on": false, "toggle_every_ms": Light.NO_TOGGLE}, "no option")
	_expect_equal(Light.options(PackedStringArray(["--lights=on"])).lights_on, true, "--lights=on")
	_expect_equal(Light.options(PackedStringArray(["--lights=on", "--lights=off"])).lights_on, false, "the last --lights wins")
	_expect_equal(Light.options(PackedStringArray(["--toggle-every=2000"])).toggle_every_ms, 2000, "--toggle-every=2000")
	_expect_equal(Light.options(PackedStringArray(["--lights=on", "--toggle-every=2000"])), {"lights_on": true, "toggle_every_ms": 2000}, "both options")
	for bad in ["--lights=", "--lights=ON", "--lights=1", "--lights=yes", "--toggle-every=", "--toggle-every=0", "--toggle-every=-5", "--toggle-every=+5", "--toggle-every=1.5", "--toggle-every=abc", "--toggle-every=2000ms"]:
		_expect_equal(Light.options(PackedStringArray([bad])), none, "%s changes nothing" % bad)


func _test_fade_rises_over_fade_ms() -> void:
	var fade_ms := 600
	var start := 10000
	var fade := Light.aim(Light.rest(false), true, start, fade_ms)
	_expect_equal(Light.brightness(fade, start, fade_ms), 0.0, "brightness at the click")
	_expect_true(is_equal_approx(Light.brightness(fade, start + 300, fade_ms), 0.5), "brightness halfway through the fade")
	_expect_equal(Light.brightness(fade, start + fade_ms, fade_ms), 1.0, "brightness at the end of the fade")
	_expect_equal(Light.brightness(fade, start + 5000, fade_ms), 1.0, "brightness after the fade")
	var last := -1.0
	var rising := true
	for t in range(start, start + fade_ms + 1, 10):
		var b := Light.brightness(fade, t, fade_ms)
		rising = rising and b >= last
		last = b
	_expect_true(rising, "the brightness never decreases during the fade")


func _test_click_during_a_fade_turns_it_around() -> void:
	var fade_ms := 600
	var fade := Light.toggle(Light.rest(false), 1000, fade_ms)
	var before := Light.brightness(fade, 1150, fade_ms)
	var back := Light.toggle(fade, 1150, fade_ms)
	_expect_equal(back.on, false, "the second click aims at off")
	_expect_true(is_equal_approx(Light.brightness(back, 1150, fade_ms), before), "no jump at the second click: %s" % before)
	_expect_true(Light.brightness(back, 1160, fade_ms) < before, "the brightness falls after the second click")
	_expect_equal(Light.brightness(back, 1150 + 150, fade_ms), 0.0, "the fade back ends after the same time")


func _test_click_changes_only_that_light() -> void:
	var camera := _scene.get_node_or_null("Camera") as Camera3D
	_expect_true(camera != null, "node Camera exists for the click")
	if camera == null:
		return
	_scene.start(Light.options(PackedStringArray()), 0)
	var lights: Array = _data.lights
	_expect_equal(lights.size(), 2, "two light items")
	for i in lights.size():
		var l: Dictionary = lights[i]
		var pixel := camera.unproject_position(Room.point(float(l.x), float(l.y), float(l.z)))
		var before: Array = _scene.fades.duplicate(true)
		_expect_equal(_scene.click_at(pixel, 1000), i, "a click at the pixel of %s hits it" % l.name)
		for k in lights.size():
			_expect_equal(_scene.fades[k].on, before[k].on != (k == i), "after a click on %s, light %s" % [l.name, lights[k].name])
	var others: Array = _scene.fades.duplicate(true)
	_expect_equal(_scene.click_at(Vector2(10, 10), 2000), -1, "a click on no item hits nothing")
	_expect_equal(_scene.fades, others, "a click on no item changes no light")
	# A pixel on the side band of a lamp, just above its bottom edge.
	var l0: Dictionary = lights[0]
	var side := camera.unproject_position(Room.point(float(l0.x) + float(l0.r) * 0.5, float(l0.y) + float(l0.r) * 0.8, float(l0.z) - Light.LAMP_CM + 0.5))
	_expect_equal(_scene.click_at(side, 3000), 0, "a click on the side of %s hits it" % l0.name)
	# A click fades the shadowed light of the item in over fade_ms.
	var fade_ms := int(_data.fade_ms)
	var glow := _scene.get_node_or_null("Lights/%s_glow" % l0.name) as OmniLight3D
	_scene.start(Light.options(PackedStringArray()), 0)
	var pixel := camera.unproject_position(Room.point(float(l0.x), float(l0.y), float(l0.z)))
	_scene.click_at(pixel, 1000)
	_scene.show_at(1000 + fade_ms / 2)
	var want := Light.light_energy(float(l0.brightness), 0.5)
	_expect_true(glow != null and absf(glow.light_energy - want) < 0.01 and glow.visible and glow.shadow_enabled, "halfway through the fade after a click, %s has the energy %s" % [l0.name, want])


func _test_light_and_emission_follow_the_brightness() -> void:
	for l in _data.lights:
		var lamp := _scene.get_node_or_null("Lights/%s" % l.name) as MeshInstance3D
		var glow := _scene.get_node_or_null("Lights/%s_glow" % l.name) as OmniLight3D
		_expect_true(lamp != null and glow != null, "%s has a lamp and a 3D light" % l.name)
		if lamp == null or glow == null:
			continue
		var material := lamp.material_override as StandardMaterial3D
		_expect_true(material.emission_enabled, "the lamp of %s is emissive" % l.name)
		_scene.start({"lights_on": false, "toggle_every_ms": Light.NO_TOGGLE}, 0)
		_expect_equal(glow.light_energy, 0.0, "light energy of %s at brightness 0" % l.name)
		_expect_equal(material.emission_energy_multiplier, 0.0, "emission of %s at brightness 0" % l.name)
		_scene.start({"lights_on": true, "toggle_every_ms": Light.NO_TOGGLE}, 0)
		_expect_true(glow.light_energy > 0.0, "light energy of %s at brightness 1" % l.name)
		_expect_true(material.emission_energy_multiplier > 0.0, "emission of %s at brightness 1" % l.name)
	# The energy and the color follow brightness and color of scene.json.
	var fake := {"lamp": StandardMaterial3D.new(), "light": OmniLight3D.new(), "brightness": 0.4}
	Light.show(fake, 1.0)
	_expect_true(is_equal_approx(fake.light.light_energy, Light.LIGHT_ENERGY * 0.4), "light energy of a light of brightness 0.4: %s" % fake.light.light_energy)
	# The lamp glows at full emission, so that it stays above the glow threshold.
	_expect_true(is_equal_approx(fake.lamp.emission_energy_multiplier, Light.EMISSION_ENERGY), "emission of a light of brightness 0.4: %s" % fake.lamp.emission_energy_multiplier)
	Light.show(fake, 0.5)
	_expect_true(is_equal_approx(fake.light.light_energy, Light.LIGHT_ENERGY * 0.2), "light energy of a light of brightness 0.4 at half the fade: %s" % fake.light.light_energy)
	fake.light.free()
	_expect_true(Light.color("white") != Light.color("warm_white"), "white and warm_white differ")
	_expect_equal(Light.color("warm-white"), Light.color("warm_white"), "an unknown color gives warm_white")
	for l in _data.lights:
		var glow := _scene.get_node_or_null("Lights/%s_glow" % l.name) as OmniLight3D
		var lamp := _scene.get_node_or_null("Lights/%s" % l.name) as MeshInstance3D
		if glow == null or lamp == null:
			continue
		_expect_equal(glow.light_color, Light.color(l.color), "light color of %s" % l.name)
		_expect_equal((lamp.material_override as StandardMaterial3D).emission, Light.color(l.color), "emission color of %s" % l.name)
		_scene.start({"lights_on": true, "toggle_every_ms": Light.NO_TOGGLE}, 0)
		_expect_true(is_equal_approx(glow.light_energy, Light.LIGHT_ENERGY * float(l.brightness)), "light energy of %s at brightness 1: %s" % [l.name, glow.light_energy])


func _test_lights_of_the_home_are_the_only_light() -> void:
	var suns := _scene.find_children("*", "DirectionalLight3D", true, false)
	_expect_equal(suns.size(), 0, "the scene holds no DirectionalLight3D")
	var worlds := _scene.find_children("*", "WorldEnvironment", true, false)
	_expect_equal(worlds.size(), 1, "the scene holds one WorldEnvironment")
	for w: WorldEnvironment in worlds:
		_expect_true(w.environment.ambient_light_energy < 0.7, "ambient energy %s is below 0.7" % w.environment.ambient_light_energy)
		_expect_true(is_equal_approx(w.environment.ambient_light_energy, Room.AMBIENT_ENERGY), "ambient energy %s, want %s" % [w.environment.ambient_light_energy, Room.AMBIENT_ENERGY])
		_expect_true(Room.AMBIENT_ENERGY > 0.0, "the ambient energy is above 0, so a dark room is not black")
	var lights := _scene.find_children("*", "Light3D", true, false)
	_expect_equal(lights.size(), _data.lights.size() + _data.fixed_lights.size(), "the scene holds one Light3D for each light item and each fixed light")


## Returns the point of Godot at the center of the top face of the lamp of l.
func _lamp_top(l: Dictionary) -> Vector3:
	if l.kind == "bar":
		return Room.point(float(l.x) + float(l.w) / 2.0, float(l.y) + float(l.d) / 2.0, float(l.z) + Light.LAMP_CM)
	return Room.point(float(l.x), float(l.y), float(l.z))


func _test_fixed_lights_stand_at_their_places() -> void:
	var fixed: Array = _data.fixed_lights
	_expect_equal(fixed.size(), 9, "nine fixed lights")
	for l in fixed:
		var lamp := _scene.get_node_or_null("Lights/%s" % l.name) as MeshInstance3D
		var glow := _scene.get_node_or_null("Lights/%s_glow" % l.name) as Light3D
		_expect_true(lamp != null and lamp.mesh != null, "%s has a lamp" % l.name)
		_expect_true(glow != null, "%s has a 3D light" % l.name)
		if lamp == null or glow == null:
			continue
		var want := "SpotLight3D" if l.kind == "bar" else "OmniLight3D"
		_expect_equal(glow.get_class(), want, "the 3D light of %s, of the kind %s" % [l.name, l.kind])
		var place := _lamp_top(l)
		var depth := Light.LAMP_CM + (Light.BAR_DROP_CM if l.kind == "bar" else Light.LIGHT_DROP_CM)
		var under := Vector3(place.x, place.y - depth, place.z)
		_expect_true(glow.global_position.is_equal_approx(under), "the 3D light of %s is at %s, want %s" % [l.name, glow.global_position, under])
		# The lamp covers its place: the top of its box is at the top of the lamp.
		var box := lamp.global_transform * lamp.mesh.get_aabb()
		_expect_true(box.grow(0.01).has_point(place) and is_equal_approx(box.end.y, place.y), "the lamp of %s holds %s: %s" % [l.name, place, box])
		_expect_true(glow.shadow_enabled, "the light of %s casts shadows" % l.name)
		_expect_equal(glow.light_cull_mask, 0xFFFFFFFF, "the light of %s lights every render layer" % l.name)
		_expect_equal(glow.light_color, Light.color(l.color), "light color of %s" % l.name)
		var material := lamp.material_override as StandardMaterial3D
		_expect_true(material != null and material.emission_enabled and material.emission == Light.color(l.color), "the lamp of %s glows in its color" % l.name)
	var bar := _scene.get_node_or_null("Lights/display_bar_glow") as SpotLight3D
	_expect_true(bar != null, "display_bar has a SpotLight3D")
	if bar != null:
		# A SpotLight3D shines along its -Z axis.
		var down := bar.global_basis * Vector3.FORWARD
		_expect_true(down.is_equal_approx(Vector3.DOWN), "the light of display_bar points straight down: %s" % down)
	var washbasin := _scene.get_node_or_null("Lights/washbasin_light_glow") as Light3D
	_expect_true(washbasin != null and not washbasin.visible, "washbasin_light, usually off, gives no light")


## Checks that each fixed light shows its usual state on of scene.json.
func _expect_usual_state(when: String) -> void:
	for l in _data.fixed_lights:
		var lamp := _scene.get_node_or_null("Lights/%s" % l.name) as MeshInstance3D
		var glow := _scene.get_node_or_null("Lights/%s_glow" % l.name) as Light3D
		if lamp == null or glow == null:
			continue
		var b := 1.0 if l.on else 0.0
		var material := lamp.material_override as StandardMaterial3D
		_expect_equal(glow.visible, bool(l.on), "%s: %s shines" % [when, l.name])
		_expect_true(is_equal_approx(glow.light_energy, Light.light_energy(float(l.brightness), b)), "%s: light energy of %s is %s" % [when, l.name, glow.light_energy])
		_expect_true(is_equal_approx(material.emission_energy_multiplier, Light.emission_energy(b)), "%s: emission of %s is %s" % [when, l.name, material.emission_energy_multiplier])


func _test_fixed_lights_keep_their_usual_state() -> void:
	var kitchen: Array = _data.fixed_lights.filter(func(i): return i.name == "kitchen_light")
	_expect_equal(kitchen.size(), 1, "scene.json has one kitchen_light")
	for l in kitchen:
		var glow := _scene.get_node_or_null("Lights/kitchen_light_glow") as Light3D
		_expect_true(glow != null and is_equal_approx(glow.light_energy, Light.LIGHT_ENERGY * float(l.brightness)), "the energy of kitchen_light follows its brightness")
	for opts in [["--lights=off"], ["--lights=on"], ["--toggle-every=2000"]]:
		_scene.start(Light.options(PackedStringArray(opts)), 0)
		_scene.step(4500)
		_expect_usual_state(" ".join(opts))
	_scene.start(Light.options(PackedStringArray()), 0)


func _test_click_on_a_fixed_lamp_changes_nothing() -> void:
	var camera := _scene.get_node_or_null("Camera") as Camera3D
	if camera == null:
		return
	_scene.start(Light.options(PackedStringArray()), 0)
	for l in _data.fixed_lights:
		var before: Array = _scene.fades.duplicate(true)
		var pixel := camera.unproject_position(_lamp_top(l))
		_expect_equal(_scene.click_at(pixel, 1000), -1, "a click at the pixel of %s hits no light item" % l.name)
		_expect_equal(_scene.fades, before, "a click on %s changes no fade" % l.name)
	_expect_usual_state("after the clicks")


func _test_lights_cast_shadows_on_every_layer() -> void:
	for l in _data.lights:
		var glow := _scene.get_node_or_null("Lights/%s_glow" % l.name) as OmniLight3D
		_expect_true(glow != null, "%s has an OmniLight3D" % l.name)
		if glow == null:
			continue
		_expect_true(glow.shadow_enabled, "the light of %s casts shadows" % l.name)
		_expect_equal(glow.light_cull_mask, 0xFFFFFFFF, "the light of %s lights every render layer" % l.name)
	var furniture := _scene.get_node_or_null("Furniture")
	if furniture != null:
		for node: MeshInstance3D in furniture.get_children():
			_expect_equal(node.cast_shadow, GeometryInstance3D.SHADOW_CASTING_SETTING_ON, "%s casts a shadow" % node.name)


func _test_each_wall_and_door_casts_a_full_wall_shadow() -> void:
	var wall_height := float(_data.wall_height)
	for group in ["Walls", "Doors"]:
		for item in _data[group.to_lower()]:
			var node := _scene.get_node_or_null("%s/%s" % [group, item.name]) as MeshInstance3D
			if node == null:
				continue
			var shadow := node.get_node_or_null(Room.SHADOW_NODE) as MeshInstance3D
			_expect_true(shadow != null and shadow.mesh != null, "%s %s has a shadow node" % [group, item.name])
			if shadow == null or shadow.mesh == null:
				continue
			_expect_equal(shadow.cast_shadow, GeometryInstance3D.SHADOW_CASTING_SETTING_SHADOWS_ONLY, "the shadow node of %s casts only a shadow" % item.name)
			var box := shadow.mesh.get_aabb()
			_expect_true(is_equal_approx(box.position.y, 0.0) and is_equal_approx(box.end.y, wall_height), "the shadow node of %s reaches from the floor to %s: %s" % [item.name, wall_height, box])
			# The shadow node is thin, on the center line, along the whole line.
			var own := node.mesh.get_aabb()
			var along := 0 if own.size.x >= own.size.z else 2
			var center := own.get_center()
			_expect_true(box.position[along] <= own.position[along] + 0.01 and box.end[along] >= own.end[along] - 0.01, "the shadow node of %s runs along its line: %s" % [item.name, box])
			_expect_true(box.has_point(Vector3(center.x, 1.0, center.z)), "the shadow node of %s is on its center line: %s" % [item.name, box])


## Returns the boxes of every node that casts only a shadow.
func _shadow_boxes() -> Array:
	var boxes := []
	for node: MeshInstance3D in _scene.find_children("*", "MeshInstance3D", true, false):
		if node.cast_shadow == GeometryInstance3D.SHADOW_CASTING_SETTING_SHADOWS_ONLY:
			boxes.append(node.global_transform * node.mesh.get_aabb())
	return boxes


func _test_light_stays_in_its_room() -> void:
	var boxes := _shadow_boxes()
	var nook := Room.point(160.0, 105.0, 0.0)
	_expect_true(nook.distance_to(_scene.get_node("Lights/toilet_light_glow").global_position) < Light.LIGHT_RANGE_CM, "the hall nook is in the range of toilet_light")
	# Every point on the floor of another room, and 100 cm above it, within
	# the range of a light, lies behind a node that casts only a shadow.
	for l in _data.lights:
		var glow := _scene.get_node_or_null("Lights/%s_glow" % l.name) as OmniLight3D
		if glow == null:
			continue
		var others: Array = _data.rooms.filter(func(r): return r.name != l.room)
		var lit := _lit_points(glow.global_position, Light.LIGHT_RANGE_CM, others, boxes)
		_expect_true(lit.is_empty(), "the light of %s reaches no other room: %d points, first %s" % [l.name, lit.size(), lit.slice(0, 3)])


func _test_fixed_lights_leave_the_rooms_of_the_items_dark() -> void:
	var boxes := _shadow_boxes()
	var item_rooms: Array = _data.lights.map(func(l): return l.room)
	var dark: Array = _data.rooms.filter(func(r): return r.name in item_rooms)
	_expect_equal(dark.size(), 2, "the light items light two rooms")
	# With both light items off, no fixed light that is on reaches a point of
	# the rooms of the light items. The range of a SpotLight3D is used as a
	# sphere, which holds its cone.
	for l in _data.fixed_lights:
		var glow := _scene.get_node_or_null("Lights/%s_glow" % l.name) as Light3D
		if glow == null or not l.on:
			continue
		var reach: float = glow.spot_range if glow is SpotLight3D else glow.omni_range
		var lit := _lit_points(glow.global_position, reach, dark, boxes)
		_expect_true(lit.is_empty(), "the light of %s reaches no room of a light item: %d points, first %s" % [l.name, lit.size(), lit.slice(0, 3)])


## Returns the points on the floor of the rooms, and 100 cm above it, within
## reach of from, that no box of boxes hides from from. Points are 5 cm apart.
func _lit_points(from: Vector3, reach: float, rooms: Array, boxes: Array) -> Array:
	var lit := []
	for r in rooms:
		var polygon := Light._polygon(r.polygon)
		var bounds := Rect2(polygon[0], Vector2.ZERO)
		for p in polygon:
			bounds = bounds.expand(p)
		for x in range(int(bounds.position.x), int(bounds.end.x) + 1, 5):
			for y in range(int(bounds.position.y), int(bounds.end.y) + 1, 5):
				if not Geometry2D.is_point_in_polygon(Vector2(x, y), polygon):
					continue
				for z in [Room.ROOM_FLOOR_CM, 100.0]:
					var to := Room.point(float(x), float(y), z)
					if to.distance_to(from) >= reach:
						continue
					var blocked := false
					for box: AABB in boxes:
						if box.intersects_segment(from, to):
							blocked = true
							break
					if not blocked:
						lit.append("%s (%d, %d, %d)" % [r.name, x, y, z])
	return lit


## Returns the albedo color of each material of the floors, the walls, the
## doors, and the furniture.
func _albedo_colors() -> Dictionary:
	var colors := {}
	for group in ["BaseFloors", "Rooms", "Walls", "Doors", "Windows", "Railings", "Furniture"]:
		var node := _scene.get_node_or_null(group)
		if node == null:
			continue
		for child: MeshInstance3D in node.get_children():
			colors["%s/%s" % [group, child.name]] = (child.material_override as StandardMaterial3D).albedo_color
	return colors


func _test_albedo_stays_at_each_brightness() -> void:
	_scene.start({"lights_on": false, "toggle_every_ms": Light.NO_TOGGLE}, 0)
	var off := _albedo_colors()
	_scene.start({"lights_on": true, "toggle_every_ms": Light.NO_TOGGLE}, 0)
	var on := _albedo_colors()
	_expect_true(off.size() > 0, "the scene has materials")
	_expect_equal(on, off, "the albedo colors at brightness 1 and at brightness 0")


func _test_toggle_every_turns_both_lights() -> void:
	var fade_ms := int(_data.fade_ms)
	_scene.start(Light.options(PackedStringArray(["--toggle-every=2000"])), 0)
	_scene.step(1999)
	_expect_equal(_scene.fades.map(func(f): return f.on), [false, false], "both lights off before the first turn")
	_scene.step(2000)
	_expect_equal(_scene.fades.map(func(f): return f.on), [true, true], "both lights on at 2000 ms")
	_scene.step(2000 + fade_ms)
	_expect_equal(_scene.fades.map(func(f): return Light.brightness(f, 2000 + fade_ms, fade_ms)), [1.0, 1.0], "both lights at full brightness after the fade")
	_scene.step(4000)
	_expect_equal(_scene.fades.map(func(f): return f.on), [false, false], "both lights off at 4000 ms")
	# A long frame: the turn at 6000 ms starts its fade at 6000 ms, not at 6500 ms.
	_scene.step(6500)
	_expect_equal(_scene.fades.map(func(f): return f.start_msec), [6000, 6000], "a late turn starts at its planned time")
	_scene.start(Light.options(PackedStringArray(["--toggle-every=abc"])), 0)
	_scene.step(10000)
	_expect_equal(_scene.fades.map(func(f): return f.on), [false, false], "an invalid interval turns no light")


func _expect_equal(actual: Variant, expected: Variant, name: String) -> void:
	_expect_true(actual == expected, "%s: got %s, want %s" % [name, actual, expected])


func _expect_true(ok: bool, message: String) -> void:
	_checks += 1
	if ok:
		return
	_failures += 1
	printerr("FAIL: " + message)
