# AGENTS.md

## Goal
This is a Go TUI application. The goal of this application is to make a functional clone of applications like Postman or Insomnia while also preserving the vim motions of its predecessors like lazygit, vi-mongo, or lazysql.

## Project
- Go TUI (Bubble Tea v1, Lip Gloss, bubbles) intended as a Postman/Insomnia-like client with vim-style navigation.
- No Makefile, CI workflows, linter or codegen config: `go build ./...` and `go test ./... -cover` are the verification loop. Feature and key docs are in README.md.

## Verify and run
- Run `go build ./...` and `go test ./... -cover`. Write testable code with tests beside each package; the target is ≥70% coverage, so new code should bring its own tests.
- `air` is the live-reload dev loop (`air.toml` builds `./bin/main`, excludes `tmp/` and `bin/`); go.mod targets Go 1.26.7.

## Runtime and state
- `store.InitDB` resolves the DB path with `store.DBPath` and runs `AutoMigrate` on every start. Installed builds use the OS user data directory; `LAZYCURL_DEV=1` uses `tmp/lazycurl.db` (air sets it), and `LAZYCURL_DB` overrides the full path. `bin/` and `tmp/` are gitignored; keep build output and the DB out of commits.

## Wiring worth knowing
- `main.go` → `screen.Root` → `screen.HomeScreen`. HomeScreen registers the top-level popups and is the only place they are sized.
- Only one popup is active. Popups request closure by emitting `chrome.DismissPopup`; HomeScreen closes it. Never close a popup from inside the popup.
- Resize path: `HomeScreen.SetSize` caps content at 40x14 (room for four two-line collection rows), then `PopupManager.SetSize` resizes *all* registered popups, including inactive ones. A popup frame costs 6x4 (`ui.PopupFrameWidth/Height`, including its own bottom padding); nested popups subtract another frame.
- `chrome.CollectionsPopup` has its own nested `PopupManager`, dispatches by `state` in `Update`, and puts each flow in its own `collections_*.go` file. Flows that mutate data end in `reload()`; store failures become `chrome.OperationError` messages shown in the popup's status line.
- `View()` must not mutate state: fill viewports from `refresh()` during `Update`, not during render.
- `collectionList` renders its title outside the viewport so scrolling cannot hide it; `listRowLines` drives both row spacing and scroll offsets, so change them together.

## Conventions
- Preserve `Idiomatic Go` principles and patterns. Use consistent, concise file/directory names that convey intent, maintain consistent variable naming across the project, and document code and features.
- Bindings live in `keybind/`; the home and collection key structs expose `ShortHelp()` and `GetKeybinds()` (`[]KeyInfo`). Add new bindings to both or they stay invisible in the hint line and `?` help popup.

## Guardrails
- Do not make commits without explicit instructions.
- All design decisions are to be reviewed and verified before implementation.
- Any gaps in the requirements/prompts or confusion should be cleared with questions rather than assumptions.
