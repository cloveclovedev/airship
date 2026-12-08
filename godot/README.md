# airship screen (Godot candidate)

This Godot project is candidate B (native Godot app) of the screen trial.
It shows the date and the time in `Asia/Tokyo` on a portrait WQHD screen (1440×2560).
It connects to the backend with a WebSocket and shows a notice while the connection is not open or the backend is silent.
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
A small line at the bottom shows the backend time of the last `time` message, for example `backend 18:20:15`.
The clock counts with the clock of the system in every state.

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

The frames are `/tmp/airship-godot/clock00000000.png` and the next ones, each 1440×2560.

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
The script changes only that directory, the output path, and `godot/.godot/`.

Start the binary as the app, for example in headless mode for 10 frames:

```sh
/tmp/out/airship-screen --headless --quit-after 10
```

## Files

| File | Purpose |
|---|---|
| `project.godot` | Godot 4.7.2, the Forward+ renderer, a viewport of 1440×2560 |
| `export_presets.cfg` | The export preset `Linux`: Linux x86_64, with the `.pck` file embedded in the binary |
| `main.tscn`, `main.gd` | The main scene. It renders the clock again just after each second starts, and keeps the connection to the backend |
| `clock.gd` | Functions that format Unix seconds as the date and the time in `Asia/Tokyo` |
| `connection.gd` | Functions with no node: the address from `--backend`, the rule of the notice with the tick of the last packet, and the handling of a message |
| `tests/run_tests.gd` | The tests, a `SceneTree` script |
| `fonts/NotoSansJP-Regular.otf` | Noto Sans JP Regular, under the SIL Open Font License 1.1 (`fonts/OFL.txt`) |
