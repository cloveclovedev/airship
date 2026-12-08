# airship

airship is a dashboard for checking and operating the state of each of the
owner's products. It runs on the home server and is shown all the time on a
portrait 1600×2560 mobile display connected to it, operated with a trackball or
mouse. Each product builds its own features; airship shows their state and
notifications and calls their operations through APIs.

## Read first

All documents are in Japanese under `docs/ja/`. Start at `docs/ja/requirements/index.md`
and read every document that your task touches before you change code.

- `docs/ja/requirements/overview.md` holds the goal, scope, and phases.
- `docs/ja/requirements/technology.md` names each technology and why, and
  holds the rules of the code structure. The screen technology (kiosk
  browser or native Godot app) is not decided yet.
- `docs/ja/requirements/backlog.md` lists candidate features that are not in
  the current version. Do not build those things.
- The Maintainer writes `overview.md`; fill the other pages from it.
- Use the `cumin-trace-docs` skill before you write a requirement or design
  document.

## Rules that you must not break

- Do not change anything under `docs/ja/requirements/` without the
  Maintainer's approval in the conversation.
- Do not commit to `main`. Create a branch for every change.
- Do not read or print secret values: API keys, private keys, `.env` files.
- Never touch the production Matter server or the real lights from a local
  environment or a test. Use a fake.
- Do not copy art, names, or music from an existing game. The look and the
  icon are original.

## How we work

- Requirement first. Every behavior traces to a requirement such as
  `AIR-DISPLAY-001`. If no requirement covers a behavior, ask.
- Test first. A requirement verified by `test` gets a test that proves it.
- Verify external APIs and libraries (the Matter server, Godot, WebSocket
  libraries) in their official documentation before use, and say which page
  you checked.

## Code

- Go, standard library first. Module path: `github.com/cloveclovedev/airship`.
- Feature packages under `internal/<feature>/` with `domain.go`,
  `service.go`, `store.go`, and `handler.go`; shared provider-neutral code in
  `internal/core/`; shared provider-specific code in `internal/platform/`;
  wiring in `cmd/`. Provider types stop at the adapter boundary.
- Times are stored in UTC and shown in `Asia/Tokyo`, named explicitly.
- Code, comments, test names, commit messages, and pull request titles are in
  English. Documents under `docs/ja/` are in Japanese.
- Do not write requirement IDs in code, comments, test names, or
  configuration files. Name them in issues and pull requests.
