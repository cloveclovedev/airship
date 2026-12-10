# Shared art of the room trial

These files hold the scene of the room trial (issue #63): the home that both screen candidates draw.
Both candidates read the same files, so that the comparison is about rendering, not about art.
Candidate A reads them in [`../browser/`](../browser/README.md), and candidate B in [`../godot/`](../godot/README.md).

| File | Content |
|---|---|
| `scene.json` | The layout of the home, the camera, the light items, and the fixed lights. |
| `projection-cases.json` | Points of the scene with their pixels, for the tests of both candidates. |
| `textures/<name>.png` | One placeholder texture for each texture name of `scene.json`. |

The layout follows [`docs/ja/designs/screen-trial/floor-plan.md`](../../docs/ja/designs/screen-trial/floor-plan.md) and its `floor-plan.svg`.
The Go types, `Load`, and `Project` are in `internal/screentrial/domain.go`.
`go test ./internal/screentrial/` compares the scene with `floor-plan.svg`: the outline, the balcony outline, the labelled rectangles, the pillar, the chair, the light items, the fixed lights, the walls, the doors, and the windows. It also checks the cases.

## Units and axes

- Every length is in cm. `units` is always `"cm"`.
- x and y are the coordinates of `floor-plan.svg`. x points to the right. y points down, from the entrance (y = 0) to the balcony (y = 942.8).
- z points up from the floor (z = 0).
- Angles are in degrees. `fade_ms` is in milliseconds. `screen` is in pixels.

## Format

`scene.json` is one JSON object. Every name is English, in lower case, and unique in the file.
`Load` fails on an unknown key, on data after the object, on units other than cm, on a projection other than orthogonal, on a size or a height that is not positive, on an empty or repeated name, on an unknown wall `kind`, item `shape`, light `kind`, or light `color`, on a light `brightness` that is not positive, and on a light or a fixed light whose `room` names no room.
It also fails on a light item of the kind `"bar"`, on a fixed light with no `on`, on a fixed light whose `z` is not above 0 and at most `wall_height`, on a bar whose `w` or `d` is not positive or that has `r`, and on a round fixed light whose `r` is not positive or that has `w` or `d`.

| Key | Content |
|---|---|
| `screen` | The size of the screen: 1600×2560, the size of the mobile display. |
| `camera` | The projection (always `"orthogonal"`), `azimuth_deg`, `elevation_deg`, `scale` (pixels for 1 cm), `origin` (the pixel of (0, 0, 0)), and `focus` (the point in focus for the depth of field: halfway between the two light items, on the ceiling). |
| `fade_ms` | The length of the fade between the two states of a light. |
| `wall_height` | The full height of the outer walls and of the ceiling. |
| `inner_wall_height` | The one cut height of every inner wall, so that each room shows. |
| `base_floors` | The floors under the rooms: `home_floor` (the outline of the home) and `balcony_floor` (the dashed balcony outline). Each has `name`, `polygon`, and `texture`. A screen draws them first, so that the strips between the rooms and the walls have a floor. |
| `rooms` | Each room: `name`, the floor as a `polygon` of `[x, y]` points, and the floor `texture`. |
| `walls` | Each wall: `name`, `kind` (`"outer"` or `"inner"`), the line `x1`, `y1`, `x2`, `y2`, `height`, and `texture`. |
| `doors`, `windows` | Each opening: `name`, the line `x1`, `y1`, `x2`, `y2` on its wall, the heights `bottom` and `top`, and `texture`. |
| `furniture` | Each piece: `name`, `shape`, `h` (height), and `texture`. A `"box"` covers `x`, `y` with the width `w` along x and the depth `d` along y. A `"cylinder"` has the center `cx`, `cy` and the radius `r`. |
| `dog` | The dog, an apricot toy poodle at the dog place, in the form of a piece of furniture. |
| `railings` | The glass railing of the balcony: `name`, the line `x1`, `y1`, `x2`, `y2`, `height`, and `texture`. |
| `lights` | Each light item on the ceiling: `name`, `room` (the name of its room), `kind`, `color`, `brightness`, the center `x`, `y`, `z`, the radius `r`, and `texture`. The two light items are `toilet_light` and `powder_room_light`, in this order. A click turns them on and off, so they have no usual state. |
| `fixed_lights` | Every other light of the home, from the orange marks of `floor-plan.svg`: the keys of a light item, and `on`. A `"bar"` has no `r`: it is a box from `x`, `y` with the width `w` along x and the depth `d` along y, and `z` is the height of its lower face. |

Each `texture` is the name of a texture file in `textures/`: `textures/<texture>.png`.

The fields of a light:

| Key | Content |
|---|---|
| `kind` | `"ceiling"` (on the ceiling), `"sink"` (over a sink), or `"bar"` (the display bar over the desk, facing down onto the desk). |
| `color` | `"warm_white"` or `"white"`. Only the two sink lights are white. |
| `brightness` | Above 0. A ceiling light has 1, and the other kinds are smaller. `go test ./internal/screentrial/` checks this rule, and that each `z` is above 0 and at most `wall_height`. |
| `on` | Only on a fixed light, and required there: the usual state. Only `washbasin_light` is usually off. |

Only candidate B (Godot app) reads `fixed_lights`, `kind`, and `on`: it builds a 3D light for each fixed light, by its kind, in its usual state. Both screens read `color` and `brightness` of the two light items. Candidate B uses `color` and `brightness` for the color and the energy of each light, also of each fixed light.

## What the scene leaves out

The camera looks from the lower right corner, so the walls that face it are left out:

- The outer right walls: x = 279.8, and x = 174.8 beside the entrance.
- The outer near wall: y = 842.2, on the balcony side. The balcony window stays.
- Each window on an absent wall stays as a frame with glass, on the line of the absent wall, from `bottom` to `top`.
- The pillar (PS) has the cut height of the inner walls, so that it does not hide the desk.

The outer far wall `outer_far_toilet` keeps the full height, so it hides the right part of the shoe cabinet and of the entrance floor.

A door on a cut wall is taller than its wall. A screen draws such a door only up to the height of its wall.

## Projection

`Project` maps a point (x, y, z) in cm to a pixel. With the azimuth a, the elevation e, the scale s, and the origin (ox, oy):

```
u = x cos(a) - y sin(a)
w = x sin(a) + y cos(a)
v = w sin(e) - z cos(e)
pixel x = ox + s u
pixel y = oy + s v
```

- u is the distance to the right on the screen. w is the distance toward the camera on the floor.
- The pixel (0, 0) is the top left corner of the screen. Pixel y grows down.
- A larger w is nearer to the camera.

`projection-cases.json` lists points with their pixels. A candidate passes a case when both coordinates are within `tolerance_px` of the pixel.

## Textures

The art is original. The command `go run ./cmd/screen-trial-art` draws every pixel in Go code and writes `textures/<name>.png` for each texture name of `scene.json`.
No file comes from a game, an asset store, or another source.
The command writes the same bytes on every run, and `go test ./cmd/screen-trial-art/` compares its output with the committed files.
After a change to the drawing or to the texture names, run the command again and commit the files.
The command removes each PNG file in `textures/` that names no texture of `scene.json`.

Each texture is 64 pixels wide. A screen lays it on a shape as follows:

| Kind | Size | Names | Use |
|---|---|---|---|
| Surface | 64×64 | `floor_*`, `wall_*`, `window_glass`, `glass_railing` | One tile that repeats in both directions. The glass is partly transparent. |
| Furniture | 64×128 | `wood_*`, `metal_*`, `fabric_*`, `plastic_*`, `ceramic_white`, `kitchen_counter` | The upper half is the top of the piece. The lower half is its side. A screen stretches the top over the whole top face, and the side over each side face. |
| Door | 64×128 | `door_*` | One door leaf, from the top of the door down to the floor. A screen stretches it over the door. |
| Sprite | 64×64 | `dog_apricot`, `ceiling_light` | One picture on a transparent background: the dog seen from the side, and the lamp seen from below. |

The pillar uses `wall_inner`, a surface. A screen repeats that tile on the top and on the sides of the pillar.

The colors are warm and light, and each surface has a pattern or shading, so that the light and the blur have detail to act on:

| Texture | Color and material |
|---|---|
| `floor_wood` | Oak boards with grain. |
| `floor_tile` | Terracotta tiles, 32 pixels, in the entrance. |
| `floor_vinyl` | Sand cushion floor with a tile pattern. |
| `floor_bath` | Small cream tiles. |
| `floor_concrete` | Warm grey concrete with dots. |
| `wall_outer` | Light plaster with dots. |
| `wall_inner` | Cream wallpaper with faint vertical stripes. |
| `door_entrance`, `door_inner`, `door_bath` | Walnut, beech, and white doors. The bath door has frosted glass. |
| `wood_light`, `wood_white`, `wood_dark` | Beech, white wood, and walnut. |
| `kitchen_counter` | A stone top with a sink and two burners, and white doors. |
| `metal_white`, `metal_black` | Brushed light steel and dark metal. |
| `ceramic_white` | A white top with an oval bowl. |
| `plastic_white`, `plastic_blue` | Smooth cream and light blue. |
| `fabric_beige`, `fabric_grey`, `fabric_blue` | Woven cloth. |
| `dog_apricot` | The apricot toy poodle, with curls. |
| `ceiling_light` | A warm white round cover with a rim. |
