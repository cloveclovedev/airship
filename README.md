# airship

airship is a dashboard that shows the state of each product of the owner and calls their operations.
The documents are in Japanese under [`docs/ja/`](docs/ja/index.md).

## Run the tests of the screens

Each screen candidate has one test command.
Each command takes no argument, needs no secret, and runs from any directory.

| Command | Screen candidate | Needs |
|---|---|---|
| `scripts/test-kiosk.sh` | A, the kiosk browser: every `internal/kiosk/test/*.test.mjs` and `screen-trial/browser/test/*.test.mjs` file with `node --test` | Node.js 18.15 or later as the command `node`, tested with 26.14 |
| `scripts/test-godot.sh` | B, the native Godot app: for `godot/` and then `screen-trial/godot/`, the import, then `res://tests/run_tests.gd` | Godot 4.7.2 as the command that `GODOT` names, `godot` by default |

Each command ends with status 0 when every test passes.
It ends with status 1 when a test fails, when a script cannot be loaded, when it finds no test, or when its tool is absent.
See [`godot/README.md`](godot/README.md) for the Godot project.
See [`screen-trial/browser/README.md`](screen-trial/browser/README.md) to open the room scene of candidate A.
See [`screen-trial/godot/README.md`](screen-trial/godot/README.md) to open the room scene of candidate B.

## Build the Linux binary of the Godot app

`scripts/export-godot.sh <output path>` writes screen candidate B as one executable file for Linux x86_64.
It downloads Godot 4.7.2 and its export templates, checks each file by SHA-256, and exports with the preset of `godot/export_presets.cfg`.
It runs only on Linux x86_64, with no GPU and no secret.
The environment variable `AIRSHIP_GODOT_DIR` keeps the downloads for the next run.
See "Export the Linux binary" in [`godot/README.md`](godot/README.md).

## Run the backend locally

You need Docker with Docker Compose, git, and curl. No secret and no `.env` file is needed.

Start the backend:

```sh
scripts/local.sh
```

The script builds the image and starts the Compose project `airship-<branch>`.
It waits until `/readyz` succeeds, then prints the address, for example `http://127.0.0.1:32768`.
Docker chooses the port, on `127.0.0.1` only.
When `/readyz` does not succeed within 60 seconds, the script ends with status 1.

Stop the backend:

```sh
scripts/local.sh down
```

`scripts/local.sh down` also removes the image that `scripts/local.sh` built.

Each worktree runs its own project, named after its branch, so several worktrees run at the same time.
`scripts/local.sh down` stops only the project of the current worktree.
The name is the branch in lower case, with `-` for each other character.
With a detached HEAD, the name holds the short commit hash. So these cases share one project:

- Two worktrees that are detached at the same commit.
- Two branches that differ only in case or in the replaced characters, for example `feature/x` and `feature-x`.

Run `scripts/local.sh down` before you switch the branch of a worktree, or before you commit on a detached HEAD.
After that, the name changes, and `scripts/local.sh down` no longer finds the running project.

## Check the production Compose file

`deploy/compose.yaml` is the production Compose file. home-infra's deploy steps run it on the home server.
Check it locally:

```sh
scripts/deploy-check.sh
```

You need Docker with Docker Compose and curl. The script takes no argument and needs no secret.
The script runs these steps:

1. Check that `docker compose config` fails when `APP_LOOPBACK_PORT`, `APP_UID`, or `APP_GID` is empty.
2. Build the image from `Dockerfile`.
3. Start `deploy/compose.yaml` with made-up values: UID and GID `54321`, which the image does not know, a made-up ping key file, and the host port `18080` on `127.0.0.1`.
4. Wait until `http://127.0.0.1:18080/readyz` succeeds.
5. Check that the container runs as `54321:54321`.
6. Remove the Compose project, the image, and the temporary files.

Set `APP_LOOPBACK_PORT` to use another host port, for example `APP_LOOPBACK_PORT=28080 scripts/deploy-check.sh`.
The script ends with status 0 when `/readyz` succeeds.
It ends with status 1 when `/readyz` does not succeed within 60 seconds, after it prints the last logs of the backend.
The script opens no WebSocket, so no screen reports alive and the backend sends no ping.
Its project name starts with `airship_deploy_check_`, so it runs beside the project of `scripts/local.sh`.
Run one check at a time, or set `APP_LOOPBACK_PORT` to another port for each run: two runs use the same host port.
The script keeps its temporary files in `.deploy-check.*` under the repository, because some Docker runtimes on macOS share only the home directory.

`deploy/compose.yaml` needs these variables. `docker compose config` fails with a message that names the variable when `APP_LOOPBACK_PORT`, `APP_UID`, or `APP_GID` is missing.

| Variable | Meaning |
|---|---|
| `AIRSHIP_IMAGE` | The image of the backend, already on the host |
| `APP_LOOPBACK_PORT` | The host port on `127.0.0.1` |
| `APP_UID`, `APP_GID` | The user and the group that the backend runs as |
| `APP_SECRETS_DIR` | The directory of the file `healthchecks_ping_key` |
| `WEB_CGROUP_PARENT` | The cgroup parent, empty by default |
