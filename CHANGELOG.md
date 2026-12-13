# Changelog

## Unreleased

- macOS: Homebrew installs the app as a cask (`brew install --cask gascoigne-workshop-beta`), so it shows up in `/Applications`, Spotlight and Launchpad. The app carries the renderer library inside the bundle (no download on the first run) and is signed ad hoc, not notarized. The Linux install stays a formula.

## 0.1.0 beta.2 (2026-12-12)

- A URL typed without a scheme gets the protocol's default one when you send it (`https://` for REST, `wss://` for WebSocket and so on).
- Fixed: on macOS the window did not open, because the wgpu renderer refuses a window icon there; the icon is now asked for on other systems only.
- Fixed: the welcome dialog showed two scroll bars in a tall window; it has one.
- Text scrolls sideways with the trackpad on a Mac (uitoolkit v0.0.3).
- Internal: the views are built with the Go DSL, no markup templates.

## 0.1.0 beta.1 (2026-12-08)

First release, a beta: ready for daily use and still growing.

- Drawn by the wgpu renderer (wgpu-native, without cgo). Builds for Linux amd64 and arm64 and macOS arm64; no Windows or Intel Mac build.
- Install with Homebrew as `gascoigne-workshop-beta`, which also installs the renderer's library. The other downloads fetch it once, on the first run.

- Requests: REST, WebSocket, SSE, MCP (tools explorer, streamable HTTP and stdio) and gRPC (reflection or `.proto` files with import paths, chosen on the Proto tab; unary calls and streams), with params, headers, bodies (JSON, text, form, multipart, file), auth, assertions and variables from the collection, its folders and environments.
- Collections are folders of JSON files; several open side by side; create, open, rename, save, reorder, close (Ctrl+Shift+W) and delete them from the sidebar, each a root of the tree with a bold name; tree with rename, duplicate, move and delete; secrets kept out of request files.
- Response viewer: pretty, raw and compact views, foldable and searchable JSON, history, timeline, call log, sent-request log.
- Import cURL, OpenAPI and Postman; export Postman.
- Settings: one `settings.json` with a form and a raw editor, shortcut editor, colors page, System page (GPU rendering), dark and light themes, JSON theme files.
- A release build starts with no collection; example server for every protocol in the default build.
- The default (dev) build keeps its data in `gascoigne-workshop-dev`, apart from the release build's `gascoigne-workshop`, and reopens the collections open last.
- In-app movable and resizable dialogs; a gear icon for the settings button.
- Native file dialogs on macOS and Linux (zenity, kdialog, yad, qarma or matedialog, ordered by the desktop); without a dialog program, an in-app file browser for opening and saving.
- A welcome dialog with these notes opens the first time a version runs and from the version in the status bar.
- Tabs and the root rows of the tree show their collection's color.
- Drag a request or folder onto another open collection to move it, or hold Alt to copy it; a name already taken gets a number, and a note lists the variables the new collection does not define. The row menu has Move to... and Copy to... for the same, with a picker of every open collection and folder.
- Every saved file now starts with a `version`; the first save after upgrading rewrites each collection file once (and wraps `.secrets.json`), so a collection in git shows a one-time diff. Files from a newer build are not overwritten.
- Text size is now a number of pixels (10 to 24, default 14) with a minus and a plus button; the old small, medium and large become 13, 14 and 16.
- Each font has its own size setting. Existing sizes stay as they were.
- `make install` installs the release build, with its desktop entry and icon, under `~/.local`.
