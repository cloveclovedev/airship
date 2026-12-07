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

`scripts/local.sh down` also removes the image that `scripts/local.sh` built.

Each worktree runs its own project, named after its branch, so several worktrees run at the same time.
`scripts/local.sh down` stops only the project of the current worktree.
The name is the branch in lower case, with `-` for each other character.
With a detached HEAD, the name holds the short commit hash. So these cases share one project:

- Two worktrees that are detached at the same commit.
- Two branches that differ only in case or in the replaced characters, for example `feature/x` and `feature-x`.

Run `scripts/local.sh down` before you switch the branch of a worktree, or before you commit on a detached HEAD.
After that, the name changes, and `scripts/local.sh down` no longer finds the running project.
