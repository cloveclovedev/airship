# Room scene of candidate B (Godot app)

This Godot project draws the room scene of the expression trial (issue #63) for screen candidate B, the native Godot app.
It reads the shared art of [`../art/`](../art/README.md) at run time: `scene.json` and `textures/`.
It builds the scene in 3D space and draws it at 1600×2560: the floors, the walls, the doors, the windows, the balcony railing, the furniture, the dog, the two light items, and the other lights of the home (`fixed_lights`).
The camera blurs what is in front of and behind the two light items with its depth of field.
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

## Turn the lights on and off

Click a light item to turn that light on or off: `toilet_light` on the toilet ceiling, or `powder_room_light` on the powder room ceiling.
The brightness moves between 0 and 1 over `fade_ms` of `scene.json`.
A click during a fade turns the fade around from the current brightness.
Both lights start off.
The fixed lights are no light items: a click on a fixed lamp changes nothing.
The fades and the turns count the sum of the frame times, not the real time.
So a video of Movie Maker mode, which gives each frame a fixed time, keeps the length of each fade.

Two arguments after `--` help with screenshots, videos, and measurements:

| Argument | Effect |
|---|---|
| `--lights=on` | Start with both lights on. `--lights=off` keeps the default. |
| `--toggle-every=<ms>` | Turn both lights on and off at this interval in milliseconds, a whole number above 0. |

The two arguments leave the fixed lights at their usual state.
Any other value of the two arguments changes nothing. For example, `--toggle-every=0` or `--lights=yes` keeps the default.

```sh
godot --path screen-trial/godot -- --lights=on --toggle-every=2000
```

## Take a screenshot

Headless mode disables all rendering, so take the screenshot without `--headless`.
Movie Maker mode writes one PNG file for each frame:

```sh
mkdir -p /tmp/scene-b
godot --path screen-trial/godot --write-movie /tmp/scene-b/f.png --quit-after 10
godot --path screen-trial/godot --write-movie /tmp/scene-b/on.png --quit-after 10 -- --lights=on
```

The frames show the depth of field. The frames are `/tmp/scene-b/f00000000.png` to `/tmp/scene-b/f00000009.png`, each 1600×2560.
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
- The environment has glow, so only bright parts, such as a lit lamp, glow.
- `light.gd` builds the light items under the node `Lights`. Each item is a thin emissive cylinder (`toilet_light`, `powder_room_light`) under the ceiling, with the whole lamp picture on its top, and an `OmniLight3D` (`<name>_glow`) just under it.
- `light.gd` also builds each fixed light under `Lights`: a lamp named as in `scene.json`, and a 3D light `<name>_glow`. See "Fixed lights" below.
- See "Light and shadow" below for the light of the scene.
- The camera holds a `CameraAttributesPractical` with the near blur and the far blur on. See "Depth of field" below.
- A click casts a ray from the camera. The ray hits an item when it crosses the top or the bottom plane of the lamp within the radius `r` of the item.

## Depth of field

The depth of field of Godot blurs by the distance along the view of the camera, in cm here.
The focus distance is that distance from the camera to `focus` of the camera of `scene.json`: the ceiling point halfway between the two light items.
The scene is sharp from `DOF_SHARP_CM` in front of the focus to `DOF_SHARP_CM` behind the focus.
So the two light items, about 25 cm from the focus along the view, stay sharp.
The bed in front and the entrance door behind are blurred.
The floors of the toilet and the powder room are also at full blur. Their centers are about 130 cm to 200 cm behind the focus, and the full blur starts 100 cm behind it.
So only the lamps and the tops of the walls near them stay sharp. The light and the dark of the two rooms show on blurred floors.

The constants are in `room.gd`. They are not configuration:

| Constant | Value | Property of `CameraAttributesPractical` |
|---|---|---|
| `DOF_SHARP_CM` | 40 | `dof_blur_near_distance` is the focus distance minus 40, and `dof_blur_far_distance` is the focus distance plus 40 |
| `DOF_NEAR_TRANSITION_CM` | 60 | `dof_blur_near_transition`: the near blur grows to the full blur over 60 cm toward the camera |
| `DOF_FAR_TRANSITION_CM` | 60 | `dof_blur_far_transition`: the far blur grows to the full blur over 60 cm away from the camera |
| `DOF_BLUR_AMOUNT` | 0.1 | `dof_blur_amount`: the size of the full blur, the default of Godot |

The depth of field works only in the Forward+ and Mobile renderers, so it needs the Forward+ renderer of `project.godot`.

## Light and shadow

The two light items and the fixed lights are the only light of the scene. There is no `DirectionalLight3D`.

- A dim ambient light, `AMBIENT_ENERGY` (0.15) of `room.gd`, keeps a room with no light dark, and not black. The furniture stays visible.
- The `OmniLight3D` of a light item casts shadows (`shadow_enabled`) and lights every render layer. Its color follows `color` of `scene.json`, and its energy follows `brightness`. An unknown `color` logs an error and gives `warm_white`.
- The lamp glows at the same emission for every `brightness`, so that each lit lamp stays above the glow threshold.
- The furniture casts shadows. The lamp casts none, because it hangs above its light.
- Each wall and each door holds a child `Shadow`: a thin box (`SHADOW_CM`, 1 cm) on its center line, of the full `wall_height`, that casts only a shadow (`SHADOW_CASTING_SETTING_SHADOWS_ONLY`). So the light of a room stays in that room, also behind an inner wall of 60 cm. The visible wall and door cast no shadow of their own. The box is thin, so the half of the top of a cut wall on the side of a lamp gets the light.
- The nodes `<room>_seal_<k>` below also keep the light of the fixed lights of the other rooms out of the rooms of the light items. `washbasin_light` is inside `powder_room`, and it is usually off. So with both light items off, the toilet and the powder room stay dark.
- Some edges of a room have no wall, for example the edge of the toilet toward the hall nook. `light.gd` closes each such gap around the room of a light item with a node `<room>_seal_<k>` that casts only a shadow. The gaps are the parts of the box between the center lines of the walls around the room that no wall or door covers.
- The albedo of a material never changes with the brightness. A room is dark only because its light is off.

The shadow constants are in `light.gd`:

| Constant | Value | Property of `Light3D` |
|---|---|---|
| `SHADOW_BIAS` | 0.2 | `shadow_bias`, twice the default 0.1. At 0.1, the tops of the washing machines show stripes of shadow acne |
| `SHADOW_NORMAL_BIAS` | 1.0 | `shadow_normal_bias`, the default |

The shadow filter is the default of the project, `soft_shadow_filter_quality` 2 (soft low).
The two light items and the fixed lights use the same shadow constants.

### Fixed lights

`fixed_lights` of `scene.json` lists the nine other lights of the home. Each fixed light keeps its usual state, `on`.

| Kind | Lamp | 3D light |
|---|---|---|
| `ceiling`, `sink` | The round lamp of a light item, with its top at `z` | An `OmniLight3D`, `LIGHT_DROP_CM` (20 cm) under the lamp, with the range `LIGHT_RANGE_CM` (260 cm) |
| `bar` | A box from `x`, `y` of the size `w` by `d`, `LAMP_CM` (4 cm) thick, with its lower face at `z` | A `SpotLight3D` at the center, `BAR_DROP_CM` (1 cm) under the lower face, pointing straight down, with the range `BAR_RANGE_CM` (160 cm) and the angle `BAR_ANGLE_DEGREES` (60) |

- Each 3D light casts shadows. Its color follows `color`, and its energy follows `brightness`, as for a light item.
- A fixed light with `on` true shines, and its lamp glows. A fixed light with `on` false, such as `washbasin_light`, gives no light, and its lamp does not glow.
- The eleven shadowed lights share the positional shadow atlas of the project, the default of 4096 pixels. Its default quadrants hold up to 88 shadows (4 + 4 + 16 + 64), so every light gets a shadow.

## Run the tests

```sh
scripts/test-godot.sh
```

The script tests the clock project first, then this project, with the same rules; see "Run the tests" in [`../../godot/README.md`](../../godot/README.md).
The tests of this project check `project.godot`, the argument `--art`, the cut of an opening, one textured node for each item of `scene.json`, the camera against each case of `../art/projection-cases.json`, within 2 pixels, the depth of field of the camera around the focus distance, and the light items: the click, the fade with a given time, the turn of a fade, the light energy and the emission, and the arguments `--lights` and `--toggle-every`, the fixed lights: one 3D light of the kind at the place of each, a bar light that points down, the usual state under every argument, and a click on a fixed lamp that changes nothing, and the light of the scene: no directional light, a dim ambient light, the shadows of the lights, the shadow node of each wall and door, one albedo at each brightness, a light item whose light reaches no point of another room, and a fixed light whose light reaches no point of the rooms of the light items.

## Files

| File | Purpose |
|---|---|
| `project.godot` | Godot 4.7.2, the Forward+ renderer, a viewport of 1600×2560, a window |
| `main.tscn`, `main.gd` | The main scene. It reads the art directory, builds the scene, and turns the lights on a click |
| `room.gd` | Functions that read `scene.json` and build the camera, the meshes, and the dog |
| `light.gd` | The rules of the light items (fade, click, arguments) as functions, and the nodes of the light items |
| `tests/run_tests.gd` | The tests, a `SceneTree` script |
| `.gitignore` | Git ignores the cache `.godot/` and the local file `override.cfg` |
