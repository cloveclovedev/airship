# Shared art of the room trial

These files hold the scene of the room trial (issue #63): the home that both screen candidates draw.
Both candidates read the same files, so that the comparison is about rendering, not about art.
No screen reads them yet.

| File | Content |
|---|---|
| `scene.json` | The layout of the home, the camera, and the light items. |
| `projection-cases.json` | Points of the scene with their pixels, for the tests of both candidates. |

The layout follows [`docs/ja/designs/screen-trial/floor-plan.md`](../../docs/ja/designs/screen-trial/floor-plan.md) and its `floor-plan.svg`.
The Go types, `Load`, and `Project` are in `internal/screentrial/domain.go`.
`go test ./internal/screentrial/` compares the scene with `floor-plan.svg`: the outline, the balcony outline, the labelled rectangles, the pillar, the chair, the lights, the walls, the doors, and the windows. It also checks the cases.

## Units and axes

- Every length is in cm. `units` is always `"cm"`.
- x and y are the coordinates of `floor-plan.svg`. x points to the right. y points down, from the entrance (y = 0) to the balcony (y = 942.8).
- z points up from the floor (z = 0).
- Angles are in degrees. `fade_ms` is in milliseconds. `screen` is in pixels.

## Format

`scene.json` is one JSON object. Every name is English, in lower case, and unique in the file.
`Load` fails on an unknown key, on data after the object, on units other than cm, on a projection other than orthogonal, on a size or a height that is not positive, on an empty or repeated name, on an unknown wall `kind` or item `shape`, and on a light whose `room` names no room.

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
| `lights` | Each light item on the ceiling: `name`, `room` (the name of its room), the center `x`, `y`, `z`, the radius `r`, and `texture`. |

Each `texture` is the name of a texture file that a later issue draws.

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
