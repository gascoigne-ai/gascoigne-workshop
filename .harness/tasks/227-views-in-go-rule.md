status: todo
kind: docs
commit: docs(harness): views are written with the Go DSL, not templates
scope: .harness/rules.md,.harness/style.md

# Rule: views are Go, templates are being ported

Goal: the user decided (2026-12-10) to drop the toolkit's HTML-style templates (`markup`); views become the typed Go DSL of `view` and `widget`. `rules.md:9` still requires VML templates, so the ports (228-231) would break a live rule. This task changes the rule first.

## Items
- [ ] `rules.md:9`: views dot-import `view` (`core` aliased `w`) and are built with the typed Go DSL of `view` and `widget`; options come before children; a handler longer than a call is a named closure or method. The template sentence ("UI is written as VML templates … `markup.Must`") goes; the widget, `view.Custom` and `core` part stays. Add: "Templates left in the code are being ported (tasks 228-232); do not add new ones."
- [ ] `style.md:9`: tokens and sizes come from `core` and `ctx.Sizes` (`ctx.Sizes.Gutter`, `sizes.WrapChipW`); drop "Markup has no constants … `{{rowH}}`". Lines 36 and 138 wait for 232.

Model: unchanged

## Acceptance
- `make check` passes with a temp `HOME` and `XDG_*`.
