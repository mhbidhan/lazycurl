# LazyCurl

A Go TUI that aims to be a Postman/Insomnia-like client while keeping vim-style
navigation. The product goal, coding guidelines and guardrails are in
[`AGENTS.md`](AGENTS.md).

## Current features

- Home screen with inline key hints and a scrollable `?` keybinds popup.
- Collections browser: navigate with `j`/`k`, fuzzy-filter with `/`, create with
  `n`, delete with `ctrl+d`, rename with `ctrl+e`, dismiss with `esc`.
- Create and rename prompts, delete/rename confirmations, and a status line that
  reports failed database operations.
- Explorer: pressing `enter` on a collection replaces the home screen with a
  full-screen tree browser. Navigate with vim motions, filter with `/`, create,
  rename, delete, mark to move or copy, paste and reorder nodes. Directories may
  contain other nodes; requests are leaves.
- Quick requests: press `n` on home to create a session-only GET request in the
  in-memory `tmp` collection. Press `T` to reopen `tmp`. On a temp request, `:w`
  opens a collection picker, saves the request to the selected collection root
  (creating a unique name when needed), removes it from `tmp`, and opens the
  saved request.
- Curl: press `I` to import a curl command into a new temp request, or `X` in a
  request panel to export an editable request as one copyable curl line.
- Collection import/export: `:import <path>` imports a Postman v2.1 JSON or
  Insomnia v5 YAML collection as a new collection; `:export <path>` exports the
  current collection as Postman Collection v2.1 JSON.
- Headers and params can be edited as JSON in `$EDITOR`; params/headers views
  are read-only.
- Request scripts: per-request pre/post JavaScript scripts run with Node in a
  restricted VM (`lz.env`, `lz.req`, `lz.res`) with a 5-second timeout.

Request editing, sending HTTP calls, and viewing responses live in the request
panel. Method, URL, request, and response are separate chromes; request fields
can be edited and saved, and requests can be executed against HTTP endpoints.

## Keys

| Key                      | Action                                                         |
| ------------------------ | -------------------------------------------------------------- |
| `?`                      | keybinds popup                                                 |
| `n`                      | quick request in session-only `tmp`                            |
| `I`                      | import curl into a temp request                                |
| `C`                      | collections popup                                              |
| `T`                      | open session temp collection                                   |
| `q` / `ctrl+c`           | quit (home screen only)                                        |
| `j` / `down`, `k` / `up` | move the collection cursor                                     |
| `/`                      | filter collections (`enter` keeps the filter, `esc` clears it) |
| `a`                      | new collection (in collections popup)                          |
| `ctrl+d`                 | delete selected collection                                     |
| `ctrl+e`                 | rename selected collection                                     |
| `esc` / `ctrl+c`         | close the active popup or prompt                               |

### Explorer keys

| Key                         | Action                                           |
| --------------------------- | ------------------------------------------------ |
| `enter` (collections popup) | open the selected collection                     |
| `j` / `down`, `k` / `up`    | move the tree cursor                             |
| `h` / `left`, `l` / `right` | collapse or expand a directory                   |
| `enter`                     | toggle the selected directory                    |
| `=` / `-`                   | expand / collapse all directories                |
| `g` / `G`                   | jump to top / bottom                             |
| `/`                         | fuzzy-filter nodes (`enter` keeps, `esc` clears) |
| `a` / `A`                   | add a request / directory (one name prompt)      |
| `d`                         | delete the selected node and its descendants     |
| `r`                         | rename the selected node                         |
| `x` / `c`                   | mark the selected node to move / copy it         |
| `p`                         | paste the marked node into or after the target   |
| `J` / `K`                   | move the node down / up among its siblings       |
| `e`                         | environments for the collection                  |
| `C`                         | collections popup                                |
| `:`                         | command line (`import`/`export`, temp `:w` save) |
| `?`                         | keybinds popup                                   |
| `esc` / `q`                 | return to the home screen                        |

The tree starts with a virtual directory named after the collection. Its
children are the collection's real root nodes; select it to add a request or
directory to the root, or to paste into the root. Directories start collapsed by
default. It can be collapsed and expanded, but cannot be renamed, deleted, moved
or copied.

`a` creates a request from the name you type; ending the name with `/` creates a
directory instead and the slash is not stored. `A` always creates a directory.
`x` marks a node to move; `c` marks it to copy. `p` pastes into a selected
directory as its last child, or after a selected request as the next sibling.
Copies get fresh IDs; copying a directory also copies its whole subtree and the
original stays untouched. The explorer expands a collapsed target directory so
the result stays visible. Cycles and moves into requests are rejected and shown
on the status line; a rejected paste keeps the mark so the target can be changed
without re-marking.

### Environments and variables

Each collection can have named environments. The active environment is shown on
the explorer footer as `env: <name>` (or `env: none`) and is remembered for that
collection.

Press `e` in the explorer to open the environment popup:

| Key     | Action                                    |
| ------- | ----------------------------------------- |
| `j`/`k` | move                                      |
| `enter` | select environment or clear with `(none)` |
| `a`     | create environment                        |
| `r`     | rename environment                        |
| `d`     | delete environment                        |
| `e`     | edit variables in `$EDITOR` as JSON       |
| `esc`   | close                                     |

Variables use `{{name}}` placeholders in URL, headers, params, and bodies.
Values are resolved once at execution time; undefined variables block the
request with an error. Raw placeholders stay visible in the UI and are saved and
exported unchanged.

## Request panel

Opening a request with `enter` opens a split view: the collection explorer keeps
20% of the width (minimum 20 columns) with a border highlighted when focused,
and the request panel takes the remaining width. Method and URL share the top
row; request and response fill the remaining height. Request and response render
side by side at `width >= 82` at 50/50, otherwise they stack; in stacked mode
the focused request or response section takes 80% of the available height and
returns to 50/50 when unfocused. Very narrow top rows stack method above URL.
Raw request bodies open in `$EDITOR`; params, headers, and form bodies use
structured key/value tables.

| Key               | Action                                             |
| ----------------- | -------------------------------------------------- |
| `:`               | command line (`:w`, `:q`, `:import`, `:export`)    |
| `tab` / `j`       | next section when inactive                         |
| `shift+tab` / `k` | previous section when inactive                     |
| `h` / `l`         | focus left / right section in request panel        |
| `ctrl+h`          | focus explorer pane                                |
| `ctrl+l`          | focus request panel                                |
| `enter`           | activate section; press again to edit the body     |
| `esc`             | deactivate section (or clear request)              |
| `q`               | back to home from any active request section       |
| `e`               | edit body / headers / params / script in `$EDITOR` |
| `C`               | collections popup                                  |
| `X`               | export active request as curl                      |
| `ctrl+c`          | cancel in-flight request; stay in request view     |
| `j` / `k`         | scroll the active section or move table rows       |
| `g` / `G`         | jump to top/bottom of the active section           |
| `ctrl+m`          | focus method; `enter` opens method picker          |
| `I`               | import curl into a temp request                    |
| `4`               | focus response                                     |
| `1` / `2` / `3`   | body / params / headers tab                        |
| `5`               | scripts tab                                        |
| `[` / `]`         | previous / next tab (pre/post on scripts)          |
| `y`               | yank focused URL, body, or response                |
| `ctrl+enter`      | execute the focused request                        |
| `?`               | keybinds popup                                     |

## Scripting

Requests can have `pre` and `post` JavaScript scripts (Request tab: `scripts`,
then `[`/`]` to switch pre/post). Press `enter` to activate the Scripts section,
then `enter` or `e` to edit the active script in `$EDITOR` (`.js` temp file).
Script source is syntax-highlighted in the TUI and is never auto-formatted.

Scripts run synchronously with Node (`node` on PATH) in a restricted VM (5s
timeout). Available API:

- `lz.env.get/set/unset/all()` and `lz.env.name` access (writes persist to the
  active environment only after a successful script; no active env makes writes
  fail)
- `lz.req` (mutable in pre scripts; frozen snapshot in post scripts)
- `lz.res` (mutable in post scripts)
- `console.log/info/warn/error` and `lz.log()` (captured in Scripts output)

Pre scripts run after `{{variable}}` resolution and before HTTP; pre failure
aborts the request. Post scripts run after a successful HTTP response; post
failure keeps the response and shows an error.

## Develop

- `go build ./...` — build every package.
- `go test ./... -cover` — run tests with per-package coverage; the project
  target is at least 70%.
- `air` — rebuild and restart on source changes using `air.toml`; output goes to
  `bin/`.

The database is created and migrated on startup. It lives in the OS user data
directory by default:

- Linux: `$XDG_DATA_HOME/lazycurl/lazycurl.db` or
  `~/.local/share/lazycurl/lazycurl.db`
- macOS: `~/Library/Application Support/lazycurl/lazycurl.db`
- Windows: `%AppData%\lazycurl\lazycurl.db`

When running from the source tree, set `LAZYCURL_DEV=1` to use
`tmp/lazycurl.db`; `air` sets this automatically. Set `LAZYCURL_DB` to a full
path to override the database location. Both `bin/` and `tmp/` are gitignored.

## Layout

`main.go` starts the Bubble Tea program and delegates to `screen.Root`, which
owns the active screen and switches between `screen.HomeScreen` and
`screen.ExplorerScreen` on `OpenCollectionMsg` / `BackToHomeMsg`. `screen` owns
window sizing and closes popups; `chrome` holds the popup manager and widgets;
`keybind` defines bindings and help text; `store` owns GORM/SQLite persistence
and tree operations; `ui` and `theme` hold shared drawing helpers and colors.

Popups have one active model at a time and report results as messages rather
than acting directly. Store failures become `chrome.OperationError` messages
that render in the collections popup's status line or the explorer's status
line.
