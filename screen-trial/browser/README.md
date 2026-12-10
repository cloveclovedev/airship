# Room scene of candidate A (browser page)

This page draws the room scene of the expression trial (issue #63) for screen candidate A, the kiosk browser.
It reads the shared art of [`../art/`](../art/README.md): `scene.json` and `textures/`.
It draws at 1600×2560 with no scroll bar, and fits the scene to a smaller window: the floors, the walls, the doors, the windows, the balcony railing, the furniture, the dog, the two light items, and the fixed lights.
Things in front of and behind the focus plane are blurred, as a depth-of-field effect.
The page is apart from `internal/kiosk`, so the backend image does not serve it.

## Open the page

Run the command from the top of the repository:

```
go run ./cmd/screen-trial
```

The command serves the directory `screen-trial/` on `127.0.0.1` and prints one URL, for example `http://127.0.0.1:52344/browser/`.
Open that URL in Chrome. Press Ctrl+C to stop the command.

| Flag | Default | Meaning |
|---|---|---|
| `-addr` | `127.0.0.1:0` | The address to listen on. Port 0 lets the system choose the port. The command refuses an address that is not a loopback IP address. |
| `-dir` | `screen-trial` | The directory to serve. |

To write a 1600×2560 screenshot, start the command in one terminal:

```
go run ./cmd/screen-trial -addr 127.0.0.1:18095
```

Then run Chrome in a second terminal, and stop the command with Ctrl+C after the screenshot:

```
"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" --headless --screenshot=/tmp/scene-a.png --window-size=1600,2560 --virtual-time-budget=3000 http://127.0.0.1:18095/browser/
```

## The light items

The two light items are `toilet_light` and `powder_room_light` of `scene.json`. Each one is a round lamp on the ceiling of its room, at 240 cm.
Both lights start off. The state of a light lives in the page only: a reload turns both lights off.

- Click an item to turn its light on or off. The mouse pointer changes to a hand over an item.
- The brightness moves between off and on over `fade_ms` of `scene.json`. A click during a fade turns the fade around from the current brightness.
- One dark layer covers the whole scene: every room, the balcony, and the background. The light items and the fixed lights are the only sources of brightness.
- A room with no light that is on is dark, but not black: the furniture stays visible.
- While a light is on, the item glows, and the light lightens the dark layer on its room: the floor, the faces of the walls that face the room, the doors, and the furniture. A face is brighter when it is nearer to the item.
- The strength of the light follows the fade, the distance to the item, and `brightness` of `scene.json`. The tint follows `color`: `warm_white` is yellow, and `white` is a little blue.
- The light of an item reaches only its own room, `room` of `scene.json`, because Canvas 2D cannot stop light at a wall.

Two options in the URL help with screenshots, videos, and measurements:

| Option | Meaning |
|---|---|
| `?lights=on` | Both lights start on, with no fade. |
| `?toggle-every=<ms>` | Both lights turn on and off together every `<ms>` milliseconds, also after a click. `<ms>` is a whole number from 1 to 2147483647. |

The page ignores any other value, for example `?lights=1` or `?toggle-every=0`. The two options work together: `?lights=on&toggle-every=2000`.

To write the screenshot with both lights on, add the option to the URL of the Chrome command above:

```
"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" --headless --screenshot=/tmp/scene-a-on.png --window-size=1600,2560 --virtual-time-budget=3000 "http://127.0.0.1:18095/browser/?lights=on"
```

## The fixed lights

The fixed lights are the other lights of the home: `fixed_lights` of `scene.json`. Each one keeps its usual state, `on`.

- A round light (`ceiling` or `sink`) is drawn as a lamp at its place, as a light item is. The bar (`bar`) is a box of 3 cm from its height `z` up, over the desk.
- A fixed light with `on` true glows, and lightens the dark layer on its own room, as a light item does at full brightness. A glow and a light have the tint of `color`, so the kitchen light is whiter than the hall lights.
- A fixed light with `on` false is grey, and adds no light and no glow. Today, only the washbasin light is off.
- The bar faces down. Its tinted light ("lit") reaches only the faces below its height: the desk top and the things under the bar. The walls above its height, and a top at its height or higher, get none of its tint. Its "dim" layer still lightens the whole main room, as the layer of every light does. The two ceiling lights of the main room lighten that room anyway.
- On a flat face (the floor, a wall, a side of a box), the light of the bar takes the distance from the middle of the bar, because a radial gradient is round. On a cylinder and on the dog, it takes the distance from the nearest point of the bar. The light of a round light comes from its center.
- A fixed light is not a light item. A click on it changes nothing, the pointer stays an arrow over it, and the options `lights` and `toggle-every` leave it as it is.
- The hall and the main room hold more than one light. Canvas 2D stops each color at full intensity, so two or three full lights paint a wall flat white. When the sum of `brightness` in one room is above 1, the page divides the light of each light by that sum. The sum counts the light items, as if they are on, and the fixed lights that are on. So a light item keeps its strength when the fixed lights do not change.

## The blur

The focus plane goes through `camera.focus` of `scene.json`, at a right angle to the view direction of the camera.
Each part of the scene gets a blur radius from its signed distance to that plane:

- Inside the band around the plane, the radius is 0. The two light items are inside the band.
- Outside the band, the radius grows with the distance, in front of the plane and behind it, up to a maximum.

The constants are in `blur.js`. They are constants of the page, not configuration.

| Constant | Value | Meaning |
|---|---|---|
| `focusBand` | 40 cm | The half width of the band where the radius is 0. |
| `blurSlope` | 0.04 px per cm | The growth of the radius outside the band. |
| `maxBlur` | 10 px | The largest radius. |
| `blurStep` | 0.5 px | The step of the radii of the strips of a plane. |

The radius is the standard deviation of the canvas filter `blur()`.

- A piece of furniture and the dog get one radius, from the center of their box.
- The floors, the walls, the doors, the windows, and the railing are large planes. Each one is blurred in strips: one strip for each step of the radius, cut along the lines of equal distance on the plane.
- The page paints each part sharp on a canvas in memory. It copies each strip with `ctx.filter = "blur(<radius>px)"`, within the clip of the strip, and only the box of the strip.
- Two strips touch with no overlap. The page adds the strips on a second canvas with the composite operation `lighter`, so the partly covered pixels at a strip edge add up to one whole pixel, with no seam. Then it copies the sum to the scene.
- The nearest and the farthest strip of a plane run past the plane, so they hold its blur halo past its corners.
- The mask and the light of each room get the same blur, so the light on a room gets the blur of the things that it lies on. The edge of a blurred mask is partly transparent.
- A light item and its glow get the radius of the item, so they are sharp.

## How the page draws

The page draws with Canvas 2D. After it loads every texture, it paints the scene once on a canvas in memory with the blur, and builds two layers for each light item.
Then it paints the dark layer and the light of the fixed lights once over the scene, on a second canvas in memory, because the fixed lights never change.
It also paints the lamps of the fixed lights once: on the second canvas, or on a lamp layer when the box of a layer of a light item covers the lamp.
Each frame copies the second canvas, paints the layers of the light items over it, copies the lamp layer, and paints the two light items. The page paints a frame only after a click or a toggle, and while a light fades.

| File | Content |
|---|---|
| `index.html` | The page: one canvas of 1600×2560. |
| `main.js` | Reads `scene.json` and the textures, paints the scene, and handles the clicks, the options, and the frames. |
| `draw.js` | Paints the floors first, then each thing in the draw order, each blurred by its distance. Builds the layers of each light, paints the dark layer and the light of the fixed lights once, and paints the light of the light items and the lamps. |
| `scene.js` | The projection, the matrix of each plane, and the draw order, with no canvas. |
| `light.js` | The fade, the hit test of a click, the options in the URL, the parts of the scene in each room, the strength and the tint of a light, the alpha of its layers at a fade level, the level of a fixed light, the heights that a light reaches, and the share of a light in its room, with no canvas. |
| `blur.js` | The distance to the focus plane, the blur radius, and its constants, with no canvas. |

- The projection is the formula of [`../art/README.md`](../art/README.md).
- An orthogonal projection maps each plane by an affine matrix. `faceMatrix` returns that matrix for `setTransform`, so each texture lies exactly on its plane.
- The draw order puts each thing after every thing behind it that it overlaps on the screen. The camera looks from the larger x and the larger y. So a thing is behind another when its whole footprint has a smaller x or a smaller y. A door or a window comes after its wall.
- The mask of a room paints the scene again in the draw order: white for the parts of the room, black for the rest. So a thing in front of the room hides the room in the mask too.
- The layers of a light are "dim", the scene on the mask under the night color with less alpha, and "lit", the scene on the mask, multiplied by the tinted light. Each face of the room gets a radial gradient on its own plane, from its distance to the item. Each layer covers only the box around its room, about 1 MB (megabyte) each.
- The second canvas holds the scene under the night color as the dark layer. For each light that is on, the page paints "dim" with the alpha of `layerAlpha` for the brightness, so the dark layer on the room moves toward the alpha of "dim". Then it adds "lit" with the composite operation `lighter` and the same alpha. In each group, it paints every "dim" first and every "lit" after, so a "dim" never covers the "lit" of another light of the group in the same room. The second canvas gets the group of the fixed lights once, at full brightness. Each frame gets the group of the light items. So the blurred edge of the "dim" of a light item covers a little of the "lit" of a fixed light next to its room. Today, 639 of the 4,096,000 pixels get darker when the light items turn on, by 14 of 765 at most (the sum of red, green, and blue).
- Two lights in one room share the mask of the room.
- On the bar, the light on a vertical face stops at the height of the bar (`faceCut`), and the rest of its "lit" is black.
- The lamp layer holds two canvases over the box around its lamps: the lamps, copied as they are, and their glows, added with `lighter`, as a glow is light.
- The hit test maps the pixel back to the plane of the ceiling. A click hits an item when the point is within the radius `r` of the item.

## Test

`scripts/test-kiosk.sh` runs `test/*.test.mjs` with the other tests of candidate A.
To run only these tests: `node --test screen-trial/browser/test/scene.test.mjs screen-trial/browser/test/light.test.mjs screen-trial/browser/test/blur.test.mjs`.
`go test -race ./cmd/screen-trial/` tests the command.
