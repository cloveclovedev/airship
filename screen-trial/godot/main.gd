extends Node3D

## The room scene of the room trial, drawn in 3D from scene.json. The art
## directory holds scene.json and textures/. "--art=<dir>" after "--" names
## it; the default is ../art next to the project.

const Room = preload("res://room.gd")

var art_dir := Room.art_dir(OS.get_cmdline_user_args(), ProjectSettings.globalize_path("res://"))


func _ready() -> void:
	var scene := Room.load_scene(art_dir)
	if scene.is_empty():
		return
	Room.build(self, scene, art_dir)
