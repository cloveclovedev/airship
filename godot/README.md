# airship screen (Godot candidate)

This Godot project is candidate B (native Godot app) of the screen trial.
It shows the date and the time in `Asia/Tokyo` on a portrait WQHD screen (1440×2560).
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

## Run the tests

```sh
godot --headless --path godot --script res://tests/run_tests.gd
```

The run ends with status 0 when every test passes, and with status 1 when a test fails.
The tests format the time with a fixed offset of UTC+9, so they also pass with another `TZ`, for example `TZ=America/New_York`.

## Take a screenshot

Headless mode disables all rendering, so take the screenshot without `--headless`.
Movie Maker mode writes one PNG file for each frame:

```sh
mkdir -p /tmp/airship-godot
godot --path godot --write-movie /tmp/airship-godot/clock.png --quit-after 10
```

The frames are `/tmp/airship-godot/clock00000000.png` and the next ones, each 1440×2560.

## Files

| File | Purpose |
|---|---|
| `project.godot` | Godot 4.7.2, the Forward+ renderer, a viewport of 1440×2560 |
| `main.tscn`, `main.gd` | The main scene. It renders the clock again just after each second starts |
| `clock.gd` | Functions that format Unix seconds as the date and the time in `Asia/Tokyo` |
| `tests/run_tests.gd` | The tests, a `SceneTree` script |
| `fonts/NotoSansJP-Regular.otf` | Noto Sans JP Regular, under the SIL Open Font License 1.1 (`fonts/OFL.txt`) |
