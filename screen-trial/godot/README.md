# Room scene of candidate B (Godot app)

This Godot project draws the room scene of the expression trial (issue #63) for screen candidate B, the native Godot app.
It reads the shared art of [`../art/`](../art/README.md) at run time: `scene.json` and `textures/`.
It builds the scene in 3D space and draws it at 1600×2560: the floors, the walls, the doors, the windows, the balcony railing, the furniture, and the dog.
The light items and the depth of field are not drawn yet.
The project is apart from the clock project [`../../godot/`](../../godot/README.md), so the export of the clock does not hold the scene.
It needs Godot 4.7.2 as the command `godot`. It uses no add-on.

Run every command from the top of the repository.

## Open the scene

Import once after a clone. Godot writes its cache to `screen-trial/godot/.godot/`, which git ignores:

```sh
godot --headless --path screen-trial/godot --import
```

Then open the scene in a window:

```sh
godot --path screen-trial/godot
```

The viewport stays 1600×2560, with the stretch mode `canvas_items` and the aspect `keep`, so a smaller window shows the whole scene.

The app reads `scene.json` and `textures/<name>.png` from `../art`, next to the project.
Name another directory with the argument `--art` after `--`.
A relative directory is relative to `screen-trial/godot/`:

```sh
godot --path screen-trial/godot -- --art=/tmp/my-art
```

An absent or empty `scene.json` logs an error that names the file, and the screen stays black.

## Take a screenshot

Headless mode disables all rendering, so take the screenshot without `--headless`.
Movie Maker mode writes one PNG file for each frame:

```sh
mkdir -p /tmp/scene-b
godot --path screen-trial/godot --write-movie /tmp/scene-b/f.png --quit-after 10
```

The frames are `/tmp/scene-b/f00000000.png` to `/tmp/scene-b/f00000009.png`, each 1600×2560.
Movie Maker mode also writes the sound to `/tmp/scene-b/f.wav`.

## How the app draws

`room.gd` builds every node once, in `_ready` of the main scene.

- A point (x, y, z) in cm of `scene.json` is the point `Vector3(x, z, y)` of Godot. One unit is 1 cm.
- The camera is an orthogonal `Camera3D` (`Camera`), made from the camera of `scene.json`. It maps each point to the pixel of the projection of [`../art/README.md`](../art/README.md).
- The nodes `BaseFloors`, `Rooms`, `Walls`, `Doors`, `Windows`, `Railings`, and `Furniture` hold one `MeshInstance3D` for each item, named as in `scene.json`.
- The dog is a `Sprite3D` (`dog`) that faces the camera, standing on the floor at the center of its box.
- Each texture uses the nearest filter, so the pixel art keeps hard pixels. A surface tile repeats every 64 cm, so one texel is 1 cm.
- A wall, a door, and a window are boxes along their line. A wall box reaches 2 cm past each end of its line, so corners close.
- A door or a window on a cut wall ends at the height of its wall. An opening with no height left is not drawn, and the app logs an error.
- An ambient light and one soft directional light show the faces of each box. The light items of `scene.json` come in a later issue.

## Run the tests

```sh
scripts/test-godot.sh
```

The script tests the clock project first, then this project, with the same rules; see "Run the tests" in [`../../godot/README.md`](../../godot/README.md).
The tests of this project check `project.godot`, the argument `--art`, the cut of an opening, one textured node for each item of `scene.json`, and the camera against each case of `../art/projection-cases.json`, within 2 pixels.

## Files

| File | Purpose |
|---|---|
| `project.godot` | Godot 4.7.2, the Forward+ renderer, a viewport of 1600×2560, a window |
| `main.tscn`, `main.gd` | The main scene. It reads the art directory and builds the scene |
| `room.gd` | Functions that read `scene.json` and build the camera, the meshes, and the dog |
| `tests/run_tests.gd` | The tests, a `SceneTree` script |
| `.gitignore` | Git ignores the cache `.godot/` and the local file `override.cfg` |
