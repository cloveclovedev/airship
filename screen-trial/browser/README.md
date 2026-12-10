# Room scene of candidate A (browser page)

This page draws the room scene of the expression trial (issue #63) for screen candidate A, the kiosk browser.
It reads the shared art of [`../art/`](../art/README.md): `scene.json` and `textures/`.
It draws at 1600×2560 with no scroll bar, and fits the scene to a smaller window: the floors, the walls, the doors, the windows, the balcony railing, the furniture, and the dog.
The light items and the blur are not drawn yet.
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

## How the page draws

The page draws with Canvas 2D, once, after it loads every texture.

| File | Content |
|---|---|
| `index.html` | The page: one canvas of 1600×2560. |
| `main.js` | Reads `scene.json` and the textures, then calls `drawScene`. |
| `draw.js` | Paints the floors first, then each thing in the draw order. |
| `scene.js` | The projection, the matrix of each plane, and the draw order, with no canvas. |

- The projection is the formula of [`../art/README.md`](../art/README.md).
- An orthogonal projection maps each plane by an affine matrix. `faceMatrix` returns that matrix for `setTransform`, so each texture lies exactly on its plane.
- The draw order puts each thing after every thing behind it that it overlaps on the screen. The camera looks from the larger x and the larger y. So a thing is behind another when its whole footprint has a smaller x or a smaller y. A door or a window comes after its wall.

## Test

`scripts/test-kiosk.sh` runs `test/*.test.mjs` with the other tests of candidate A.
To run only these tests: `node --test screen-trial/browser/test/scene.test.mjs`.
`go test -race ./cmd/screen-trial/` tests the command.
