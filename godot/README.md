# airship screen (Godot candidate)

This Godot project is candidate B (native Godot app) of the screen trial.
It shows the date and the time in `Asia/Tokyo` on a portrait screen of 1600×2560.
It connects to the backend with a WebSocket and shows a notice while the connection is not open or the backend is silent.
It sends `alive` to the backend at the interval that the backend names in `hello`.
It hides the mouse cursor while the mouse does not move.
It needs Godot 4.7.2 as the command `godot`. It uses no add-on.

Run every command from the root of the repository.

## Import the project

Godot writes its cache to `godot/.godot/`, which git ignores.
Import once after a clone, and after a change to a file under `godot/fonts/`:

```sh
godot --headless --path godot --import
```

## Run the app

```sh
godot --path godot
```

The app starts full screen with no window frame.
The project setting `display/window/size/mode` is `3`, which is `Window.MODE_FULLSCREEN`, not exclusive full screen.
The viewport stays 1600×2560, with the stretch mode `canvas_items` and the aspect `keep`, so nothing scrolls.

### Run the app in a window

The option `--windowed` of Godot has no effect on this project.
It changes only the window of the editor.
For a window, override the project setting in the file `godot/override.cfg`, which git ignores:

```sh
printf '[display]\nwindow/size/mode=0\n' > godot/override.cfg
godot --path godot
```

Delete the file to start full screen again:

```sh
rm godot/override.cfg
```

The app connects to the backend at `ws://127.0.0.1:8080/ws`.
Name another address with the argument `--backend` after `--`:

```sh
AIRSHIP_PORT=18080 go run ./cmd/airship
godot --path godot -- --backend=ws://127.0.0.1:18080/ws
```

While the connection is not open, a band at the top shows `接続が切れています`.
The band also shows while the open connection brings no packet for 5 seconds (`STALE_SECONDS`), for example under `docker pause`.
The app counts this time from the last packet of any kind, or from the open, with the monotonic clock `Time.get_ticks_msec()`.
The connection stays open while the backend is silent, and the next packet hides the band.
The app connects again every 2 seconds.
An empty `--backend=` keeps the default.
An invalid address, for example one that does not start with `ws://` or `wss://`, logs one error, and the app keeps the notice with no retry.

The app writes two lines for each outage of the connection, one when it starts and one when it ends, and no line for each retry.
An outage starts when the band appears, also at the start before the first connection opens, and ends when the band disappears.

| When | Line |
|---|---|
| The band appears, the connection is not open | `The backend ws://127.0.0.1:18080/ws is unreachable (closed). Trying again until it opens.` |
| The band appears, the open connection brings no packet for 5 seconds | `The backend ws://127.0.0.1:18080/ws is unreachable (silent). Waiting for the next packet.` |
| The band disappears | `The backend ws://127.0.0.1:18080/ws is reachable.` |

The band shows at the start until the first connection opens, so every start writes the first two lines.

Between these two lines, a retry writes nothing.
A failed try makes the engine warn `Unable to set TCP no delay option.`, so the app sets `Engine.print_error_messages` to `false` only while it polls a try.
This also hides the other errors of a try, for example a TLS (Transport Layer Security) error of a `wss://` address or a handshake error of a wrong path.
To see the cause, try the address with another tool, for example `curl -i -N -H "Connection: Upgrade" -H "Upgrade: websocket" -H "Sec-WebSocket-Version: 13" -H "Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==" http://127.0.0.1:18080/ws`, which shows `101 Switching Protocols` for a working backend.
An invalid address writes only its error, and no outage line.

A small line at the bottom shows the backend time of the last `time` message and the name of the candidate, for example `backend 18:20:15 Godot`.
The line stays empty until the first `time` message.
The name `Godot` goes when the screen technology is decided.
The clock counts with the clock of the system in every state.

The backend sends `{"type":"hello","alive_interval_ms":<n>}` first on each connection.
The app then sends `{"type":"alive"}` as a text message every `n` milliseconds on that connection.
The first `alive` goes one interval after `hello`, and a second `hello` replaces the interval.
A `hello` whose `alive_interval_ms` is not a positive whole number starts nothing.
The app stops sending when the connection closes, and a new connection waits for its own `hello`.
The backend pings Healthchecks.io only while a screen sends `alive`; see `docs/ja/designs/screen-heartbeat/index.md`.

The app starts with the mouse cursor hidden, because the home server draws the pointer also with no pointing device connected.
A mouse motion (`InputEventMouseMotion` in `_input`) shows the mouse cursor at once.
A motion event with no relative motion does not count, for example the event that the engine sends when the cursor shape changes.
3 seconds after the last mouse motion (`IDLE_SECONDS` of `pointer.gd`, not configuration), the app hides the mouse cursor again.
The app sets `Input.mouse_mode` to `MOUSE_MODE_HIDDEN` or `MOUSE_MODE_VISIBLE`, only when the mode changes.
It measures the time in each frame with `Time.get_ticks_msec()`, so it hides the mouse cursor within one frame after 3 seconds.
In headless mode, `Input.mouse_mode` always reads `MOUSE_MODE_VISIBLE`, so the tests read the variable `pointer_mode` of the main scene.

## Run the tests

```sh
scripts/test-godot.sh
```

The script imports the project, then runs `res://tests/run_tests.gd`.
It uses the Godot binary that the environment variable `GODOT` names; the default is `godot`.
It ends with status 0 when every test passes.
It ends with status 1 in each of these cases:

- A test fails.
- A script cannot be loaded. Godot itself ends with status 0 in this case, so the script reads the output.
- The tests run no check.
- The Godot binary is absent.

The script runs this command after the import:

```sh
godot --headless --path godot --script res://tests/run_tests.gd
```

The tests format the time with a fixed offset of UTC+9, so they also pass with another `TZ`, for example `TZ=America/New_York`.

## Take a screenshot

Headless mode disables all rendering, so take the screenshot without `--headless`.
Movie Maker mode writes one PNG file for each frame:

```sh
mkdir -p /tmp/airship-godot
godot --path godot --write-movie /tmp/airship-godot/clock.png --quit-after 10
```

For a screenshot with the notice, name an address where no backend listens:

```sh
godot --path godot --write-movie /tmp/airship-godot/notice.png --quit-after 300 -- --backend=ws://127.0.0.1:9/ws
```

The frames are `/tmp/airship-godot/clock00000000.png` and the next ones, each 1600×2560.
The frames keep this size in the full screen mode and in a window, with no extra option.

## Export the Linux binary

`scripts/export-godot.sh` writes the app as one executable file for Linux x86_64.
The deploy workflow runs it on `ubuntu-latest`, with no GPU and no secret:

```sh
scripts/export-godot.sh /tmp/out/airship-screen
```

The script runs only on Linux x86_64, and it needs `curl`, `unzip`, and `sha256sum`.
It takes these steps:

1. It downloads the Godot 4.7.2 editor for Linux x86_64 and the export templates from the official release.
2. It checks each file against the SHA-256 that the script pins. A file with another SHA-256 stops the script with status 1, before the script unpacks the file.
3. It imports the project, then runs `godot --headless --path godot --export-release Linux <output path>`.
4. It moves the one exported file to the output path. The preset `Linux` of `export_presets.cfg` embeds the `.pck` file in the binary.

The environment variable `AIRSHIP_GODOT_DIR` names the directory for the downloads.
The editor is `$AIRSHIP_GODOT_DIR/godot`.
The data directory of Godot is `$AIRSHIP_GODOT_DIR/editor_data` (self-contained mode, from the file `_sc_`).
A second run uses the downloads there again when their SHA-256 matches.
Without `AIRSHIP_GODOT_DIR`, the script uses a temporary directory and removes it at the end.
One `AIRSHIP_GODOT_DIR` serves only one run at a time, because the runs share the editor and the stage directory.
The script changes only that directory, the output path, and `godot/.godot/`.

Start the binary as the app, for example in headless mode for 10 frames:

```sh
/tmp/out/airship-screen --headless --quit-after 10
```

## Files

| File | Purpose |
|---|---|
| `project.godot` | Godot 4.7.2, the Forward+ renderer, a viewport of 1600×2560, the full screen window mode |
| `export_presets.cfg` | The export preset `Linux`: Linux x86_64, with the `.pck` file embedded in the binary |
| `main.tscn`, `main.gd` | The main scene. It renders the clock again just after each second starts, keeps the connection to the backend, sends `alive`, and hides the idle mouse cursor |
| `clock.gd` | Functions that format Unix seconds as the date and the time in `Asia/Tokyo` |
| `connection.gd` | Functions with no node: the address from `--backend`, the rule of the notice with the tick of the last packet, the line of an outage, the handling of a message, and the interval of `alive` from `hello` |
| `pointer.gd` | A function with no node: the rule that shows or hides the mouse cursor, from the tick of the last mouse motion |
| `tests/run_tests.gd` | The tests, a `SceneTree` script. A fake backend inside the test run checks the `alive` messages and the lines of an outage |
| `.gitignore` | Git ignores the cache `.godot/` and the local file `override.cfg` |
| `fonts/NotoSansJP-Regular.otf` | Noto Sans JP Regular, under the SIL Open Font License 1.1 (`fonts/OFL.txt`) |
