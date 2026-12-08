## toolkit: an external module

The UI toolkit is the separate module `github.com/gascoigne-ai/uitoolkit` (repo `gascoigne-ai/uitoolkit`),
pinned in `go.mod`. Its architecture, API rules and look are in that repo's `.harness/architecture/toolkit.md`,
`CLAUDE.md` and `docs/`. This app uses:

- `core`, `view`, `widget`, `markup`, `theming`, `engine`: the widgets, layout, templates and themes.
- `desktop/*`: Dock icon, display scale, key repeat, file chooser, installed fonts, system report.
- `backend/wgpu` (packages `wgpurender`, `wgpuwindow`, its own module): the renderer and the window, wgpu-native
  bound without cgo; it downloads the pinned library on the first run. `cmd/workshop` opens the window; `internal/app`
  and the views see only `render.Host`, `render.Canvas` and `ctx.Device`.
- `backend/ebiten` is used by tests (`ebitenrender.NewDevice` as the headless device) and by the screenshot tool
  `e2e/cmd/shot`, whose goldens are Ebitengine's.

**What the app owns.**
- `app.App` is a `render.Host`: `Layout`, `Update` (samples input from the window's `ReadInput`), `Draw`, `Cursor`.
  The wgpu window has no call for the title or the window position, so the title is fixed at start, the pacer's
  rate is applied through `render.Scheduler` and only the size of the last run is restored (clamped to 3840 px). The window runs under
  XWayland at scale 1 on Wayland until the toolkit has a native window (its task 016z).
- `window.Ports.Device` is the renderer; it is required. `cmd/workshop` passes the window's device in `Options.Device`.
- Layer check (`e2e/layers_test.go`): imports of the toolkit count as the zone `toolkit` under the path
  `uitoolkit/...`, so the rules in `internal/CLAUDE.md` still apply to them.
- Sizes are not constants: read them from `ctx.Sizes`, or pass `...Of` options (`PadOf(w.GutterOf)`); tests read
  the default theme's sizes from `internal/ui/uitest`.
- Text size defaults: the toolkit's are 15/13/14 px, the app's settings keep 14/12/13 (`TestFontSizeRangeMatchesToolkit`
  compares the ranges only).

**Updating the toolkit.** Bump the three requires together (`go get github.com/gascoigne-ai/uitoolkit@<tag>
github.com/gascoigne-ai/uitoolkit/backend/ebiten@<tag>`), run `make check`, and review the changed goldens
(`e2e/testdata/golden`, `testdata/*.dump`) by eye before regenerating them.
