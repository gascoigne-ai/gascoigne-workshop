# Feature: workspace

Tabs, remembered state, the bus, the file browser, autosave, overlays, and the files, state and platform behavior around them.

## Layout
- `internal/feature/workspace`: the model (root package `workspace`) with the ports `Folders` and `StateStore`.
- Controllers as sub-packages: `tabs` (the `Set` that owns the open tabs and the current one, the pure `List` and `Update` under it, connection state; whether a request is sending is `send/sends`, not the tab), `state` (the remembered-state record), `filebrowser`, `autosave` (the `Debounce` that says when a changing piece is due, `StateFile`, the remembered state file: path, read-only access, pause, welcomed version, trusted accesses, `Load`, `Begin`, `Tick`, `Save` (it asks the app's `Window` and `Reports` ports and imports the root for `StateStore`), `Keys`, the cache of the comparable forms of the collections and the state that the app's per-frame checks compare (it asks the app's `Sources` port to build them), and `Collections`, the pause and the write of each open collection (through its `Saver` port, which `collection.Store` satisfies)), `bus`, `overlay`, `serial` (the `Writer`: background writes one per file, newest last, reported on the bus; its `Queue` holds the rule), `notice` (the status line under the window; the toasts join it when their view leaves the app).
- `adapter/statefile`: the `state.json` store.
- `adapter/folders` is the user's file system on the disk (`Folders`); `adapter/statefile` keeps the remembered state.
- Imports: the base feature (`feature/request` for the MCP server info a connection keeps) plus the toolkit for the icon. The root imports its own `state` sub-package.

## Files, state and platforms

### Remembered state

`state.json` (model `workspace/state`, adapter `workspace/adapter/statefile` (both under `internal/feature/`), sync in
`autosave.StateFile`, the window's part in `internal/ui/window/hosts.go`) sits next to the settings and is separate from them: settings are
what users edit, state is bookkeeping (window geometry, splits, expanded folders, open tabs, table
column weights, the settings dialog's size).

- A missing, broken or partly stale file only means a fresh start; it never stops the program.
- Tabs and expanded folders are found again by collection folder and path, so several open
  collections restore into the right one.
- `StateFile.Tick` (called by the App each frame) writes, off the UI goroutine, once the state stayed unchanged for a second;
  `main` writes once more on exit (`StateFile.Save`). `-state PATH` picks the file, `-state ""` keeps it in memory.

### Choosing a file

```mermaid
flowchart LR
  caller["body file, settings file, export"] --> pick["App.pickFile"]
  pick -- "a dialog program is installed" --> native["filedialog: native panel or zenity, kdialog..."]
  pick -- "none" --> browser["in-app file browser"]
  native -- "answer as a dispatched func" --> busq["bus"]
```

- `App.pickFile` forwards to `ui/overlays/filebrowser`, which takes the first usable row of its `choosers`: the desktop's dialog, else the in-app
  file browser (why not a D-Bus portal: the `filedialog` package doc). It returns a cancel function, which the settings dialog uses to take
  its question back when it closes.
- `uitoolkit/desktop/filedialog` (the app's `FileDialog` port) picks the program order per desktop from a table (`detect.go`);
  that choice is pure and tested per desktop without a display. Both choosers start in the user's
  home folder every time (user's decision 2026-11-15).
- The in-app browser (rules in `workspace/filebrowser`, listing through `workspace.Folders`)
  is a fallback: its footer names the program to install for native dialogs
  (`FileDialog.Suggested`).
- A `File` body sends a file as it is; whether the path exists is asked in the background and an
  answer for an older path is dropped. A multipart value `@path` sends a file part.

### Platforms

- Linux is the tested target. CI compiles and vets for Windows and macOS; nothing has been run on
  them yet.
- `core.Input.Ctrl` is the platform's primary modifier (Command too on macOS). Settings and key
  strings keep the name `Ctrl`; only displayed key text goes through `core.PlatformKeyText`. The OS
  comes from `Ctx.HostOS` (`app.Options.HostOS`), not a package variable, so tests pin it per
  context and run in parallel.
- **IME and dead keys**: text widgets take the composed text the window reports, so accents, CJK
  and emoji arrive whole. The window does not report the composition in progress, so no preedit is
  drawn and the candidate window may sit away from the caret. This is a toolkit limit.
- **Accessibility**: contrast and tooltip rules are in `style.md`, Rules; Tab cycles through the
  text widgets and code views (`window_focusorder_test.go`). Buttons are reached by pointer or shortcut, not Tab. No screen reader:
  The renderer's window has no accessibility tree to publish.

### Icon and packaging

- `internal/ui/appicon` rasterizes `appicon.svg` in software, so the icon exists before any window.
  `main` sets it as the window icon, `desktop.SetDockIcon` (toolkit) as the macOS Dock icon, and
  `-icon-png FILE` writes it for packaging.
- `make install` installs the binary and, on Linux, `packaging/gascoigne-workshop.desktop` and the
  icon. `check.yml` runs `make check` under xvfb.
- A `v*` tag runs `release.yml`: Linux (amd64, arm64) and macOS arm64
  (`packaging/macos/make-app.sh` builds the `.app`) builds, all with `-tags release`, published as
  one GitHub release. A version with a `-` is a pre-release and updates the Homebrew formula
  `gascoigne-workshop-beta`; the formula is install-tested before anything is published.
  `packaging_test.go` checks the macOS property list; the jobs themselves run only in CI.
