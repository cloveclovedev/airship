# airship

airship is a dashboard that shows the state of each product of the owner and calls their operations.
The documents are in Japanese under [`docs/ja/`](docs/ja/index.md).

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

Each worktree runs its own project, named after its branch, so several worktrees run at the same time.
`scripts/local.sh down` stops only the project of the current worktree.
