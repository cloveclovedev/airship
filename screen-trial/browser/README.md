# Room scene of candidate A (browser page)

This page draws the room scene of the expression trial (issue #63) for screen candidate A, the kiosk browser.
It reads the shared art of [`../art/`](../art/README.md): `scene.json` and `textures/`.
It draws at 1600×2560 with no scroll bar, and fits the scene to a smaller window: the floors, the walls, the doors, the windows, the balcony railing, the furniture, the dog, and the two light items.
The blur is not drawn yet.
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
- While a light is off, its room is dark, darker than the rooms that have no light item.
- While a light is on, the item glows, and its room is lit: the floor, the faces of the walls that face the room, the doors, and the furniture. A face is brighter when it is nearer to the item.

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

## How the page draws

The page draws with Canvas 2D. After it loads every texture, it paints the scene once on a canvas in memory, and builds two layers for each light.
Each frame copies the scene and paints the layers of the lights over it. The page paints a frame only after a click or a toggle, and while a light fades.

| File | Content |
|---|---|
| `index.html` | The page: one canvas of 1600×2560. |
| `main.js` | Reads `scene.json` and the textures, paints the scene, and handles the clicks, the options, and the frames. |
| `draw.js` | Paints the floors first, then each thing in the draw order. Builds the layers of each light, and paints the light and the items. |
| `scene.js` | The projection, the matrix of each plane, and the draw order, with no canvas. |
| `light.js` | The fade, the hit test of a click, the options in the URL, and the parts of the scene in each room, with no canvas. |

- The projection is the formula of [`../art/README.md`](../art/README.md).
- An orthogonal projection maps each plane by an affine matrix. `faceMatrix` returns that matrix for `setTransform`, so each texture lies exactly on its plane.
- The draw order puts each thing after every thing behind it that it overlaps on the screen. The camera looks from the larger x and the larger y. So a thing is behind another when its whole footprint has a smaller x or a smaller y. A door or a window comes after its wall.
- The mask of a room paints the scene again in the draw order: white for the parts of the room, black for the rest. So a thing in front of the room hides the room in the mask too.
- The layers of a light are "dark", the night color on the mask, and "lit", the scene on the mask, multiplied by the warm light. Each face of the room gets a radial gradient on its own plane, from its distance to the item. Each layer covers only the box around its room, about 1 MB (megabyte) each.
- A frame paints "dark" with less alpha as the brightness rises, then adds "lit" with the composite operation `lighter` and the brightness as alpha.
- The hit test maps the pixel back to the plane of the ceiling. A click hits an item when the point is within the radius `r` of the item.

## Test

`scripts/test-kiosk.sh` runs `test/*.test.mjs` with the other tests of candidate A.
To run only these tests: `node --test screen-trial/browser/test/scene.test.mjs screen-trial/browser/test/light.test.mjs`.
`go test -race ./cmd/screen-trial/` tests the command.
