## toolkit: an external module

The UI toolkit is the separate module `github.com/gascoigne-ai/uitoolkit` (repo `gascoigne-ai/uitoolkit`),
pinned in `go.mod`. Its architecture, API rules and look are in that repo's `.harness/architecture/toolkit.md`,
`CLAUDE.md` and `docs/`. This app uses:

- `core`, `view`, `widget`, `markup`, `theming`, `engine`: the widgets, layout, templates and themes.
- `desktop/*`: Dock icon, display scale, key repeat, file chooser, installed fonts, system report.
- `backend/ebiten` (package `ebitenrender`, its own module): the renderer. Only `internal/app`, `cmd` and
  test code import it; views draw on a `render.Canvas` and make images and fonts through `ctx.Device`.

**What the app owns.**
- `app.App` is an `ebiten.Game` that samples input with `ebitenrender.ReadInput`, wraps the screen with
  `Device.NewCanvas` and calls `ui/window`. The window calls (title, size, icon, TPS) stay in `cmd/workshop`.
  Why not `ebitenrender.Window` with a `render.Scheduler` host: it paces frames on its own and would fight the
  app's pacer. Revisit when the pacer moves into the toolkit.
- `window.Ports.Device` is the renderer; it is required. `app.NewApp` makes an Ebitengine one when
  `Options.Device` is nil.
- Layer check (`e2e/layers_test.go`): imports of the toolkit count as the zone `toolkit` under the path
  `uitoolkit/...`, so the rules in `internal/CLAUDE.md` still apply to them.
- Sizes are not constants: read them from `ctx.Sizes`, or pass `...Of` options (`PadOf(w.GutterOf)`); tests read
  the default theme's sizes from `internal/ui/uitest`.
- Text size defaults: the toolkit's are 15/13/14 px, the app's settings keep 14/12/13 (`TestFontSizeRangeMatchesToolkit`
  compares the ranges only).

**Updating the toolkit.** Bump the three requires together (`go get github.com/gascoigne-ai/uitoolkit@<tag>
github.com/gascoigne-ai/uitoolkit/backend/ebiten@<tag>`), run `make check`, and review the changed goldens
(`e2e/testdata/golden`, `testdata/*.dump`) by eye before regenerating them.
