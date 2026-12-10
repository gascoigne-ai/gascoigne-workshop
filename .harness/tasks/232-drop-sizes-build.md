status: todo
kind: chore
commit: refactor(sizes): drop the template scope; no view imports markup
scope: internal/**,.harness/rules.md,.harness/style.md,.harness/overview.md,.harness/architecture.md,.harness/architecture/app.md,.harness/architecture/toolkit.md
depends_on: 228-port-chrome-views,229-port-editor-views,230-port-overlay-views,231-port-settings-dialog

# Drop sizes.Build and the last markup mentions

Goal: after 228-231 no view builds a template. This task removes what only templates used, so the program no longer imports `uitoolkit/markup` and can move to a toolkit without it (233). The user decided (2026-12-10) to drop templates; tests of the removed template scope go with it.

## Items
- [ ] `internal/ui/sizes/sizes.go`: delete `Build`, `fixedSizes` and the markup import; package doc: "the fixed sizes of the app's chrome". Delete `build_test.go`: it tests only the template scope.
- [ ] Reword the remaining "read like markup" dot-import comments in `internal/**` ("so views read as a tree: Row(...), Text(...)").
- [ ] Comments only, no test logic: `window/snapshot_draw_test.go:60`, `response/view_test.go:62`, `window/protocol_messages_view_test.go:63`, `window/request_tableview_view_test.go:73`, `editor/ws/toolbar_test.go:14-45` (test names may stay).
- [ ] Docs: `rules.md` (drop the "being ported" sentence and the word VML), `style.md:9, 36, 138`, `overview.md:18, 53` (Mermaid), `66` (point the rebuild-every-frame why at its new home), `73-74` (a view is Go DSL pinned with `view.Dump`), `architecture.md:15-16, 22` (Mermaid), `120`, `architecture/app.md:20, 78, 179` (`window.vml` and "template" go), `architecture/toolkit.md:7`, `internal/CLAUDE.md:12, 21`. `reorg.md` is superseded and stays. Each edited Mermaid block passes `mermaid.parse`.

Model: unchanged

## Acceptance
- `go list -deps ./... | grep uitoolkit/markup` is empty.
- `git grep -n -i -E 'markup|\.vml|\bVML\b|SizesScope' -- internal e2e cmd .harness ':!.harness/common' ':!.harness/reorg.md' ':!.harness/tasks'` is empty.
- `git diff --exit-code <base> -- '*.dump' 'e2e/testdata/golden/*.png'`.
- `make check` green in the CI-like container (`xvfb-run -a`), with a temp `HOME` and `XDG_*`.
