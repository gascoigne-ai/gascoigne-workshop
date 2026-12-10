status: todo
kind: chore
commit: refactor(ui): build the chrome views with the Go DSL
scope: internal/ui/statusbar/*.go,internal/ui/header/**/*.go,internal/ui/tabstrip/*.go,internal/ui/sidebar/*.go,internal/ui/sidebar/sentlog/*.go,internal/ui/response/*.go,internal/ui/window/window.go,internal/ui/window/panes.go
depends_on: 227-views-in-go-rule

# Port the chrome views from templates to the Go DSL

Goal: the user decided (2026-12-10) to drop the toolkit's HTML-style templates (`markup`); views become the existing typed Go DSL of `view` and `widget`, and `markup.Scope` maps become plain Go values. This task rewrites every `markup.Must` template of the chrome (19 templates, list below). Moving a view between Go and templates "must not change a pixel; golden scenes and pinned view.Dump output are the check" (markup package doc).

## Files
All under `internal/ui/`; the count is the number of `markup.Must` templates.
- `statusbar/view.go` 1, `header/view.go` 1, `header/envchip/view.go` 1, `tabstrip/view.go` 1
- `sidebar/view.go` 3, `sidebar/sentlog/sentlog.go` 3, `response/view.go` 6
- `window/window.go` 2, `window/panes.go` 1

## Design (Opus, 2026-12-10)
Follow these rules exactly:
1. Tag to constructor (the table in uitoolkit `markup/elements.go`); attributes first, in template order (a later option wins); then children. `<text>x</text>` is `Text(x, opts...)`, `<button>` is `widget.Button(label, opts...)`; constructor params are positional (`form-row label label-width`, `slider state min max step value`, `split state default`, `tabs items active`).
2. Attribute to its Go option (kebab-case of the Go name: `pad-x` is `PadX`, `border-t` is `BorderT`, `align-self="stretch"` is `AlignSelf(AlignStretch)`); a bare flag is the flag option (`small` is `Small()`); tokens are `w.Token` (`bg="frame"` is `Bg(w.Frame)`).
3. `{{size}}` names: context sizes are literal `ctx.Sizes.<Field>` (`gutter` Gutter, `rowH` Row, `slimH` Slim, `wordBtnW` WordBtnW...); app widths are the `sizes.<Name>` constants (`wrapChipW` is `sizes.WrapChipW`). No `*Of` roles in this task: a role holds `DefaultSizes` until layout and could drift a pinned dump.
4. Handlers: `on-click="f"` is `OnClick(f)` with the same value; the same for every `on-*`, `moved`, `styled`, `text-menu` and `font-source`.
5. `<slot name="x"/>`: the node itself, in the item list.
6. `for="it in list"`: `For(list, func(i int, it T) Node {...})`, `$index` is `i`; never a hand-built slice (the `Frag` is in the dump).
7. `if`: `If(cond, node)` with markup's truth by type: bool as is; `len(x) > 0` for string, slice, array; `!= nil` for pointer, func, map, interface; `!= 0` for numbers; `!` negates. `If` builds its node eagerly: use a Go `if` where the hidden branch would dereference nil or do real work.
8. Silent value rules: an empty token is `When(t != "", Bg(t))` (and Border*, Edge*, HoverBg, HoverColor, Color); `separator="{{n}}"` is `When(n > 0, Separator(n))`; a flag from `{{bool}}` is `When(b, Flag())`; `pad="a b"` is `PadX(a), PadY(b)`.
9. Literal text is whitespace-collapsed (`strings.Fields` joined by a space); a non-string `{{v}}` goes through `fmt.Sprint`.
10. `<icon-button icon="n">` is `widget.IconButton(widget.Icon("n", Grow(1)), ...)`.
11. Delete each `…Source` const, `markup.Must` var and `markup.Scope`; view models that exist only for the template become locals or plain fields. Calls of `sizes.Build` and `ctx.SizesScope()` in these files go.
12. The dot-import comment in touched files becomes "so views read as a tree: Row(...), Text(...)".

Example, `statusbar/view.go`:

```go
func (c *Component) View(ctx *w.Ctx) Node {
	gutter := ctx.Sizes.Gutter
	return Row(H(sizes.StatusH), PadX(gutter), Gap(gutter), Bg(w.Frame), Control("statusbar"), BorderT(w.Border),
		Text(c.deps.Status.Status(), Small(), Muted(), Ellipsis(), Grow(1)),
		widget.Button("Log", W(ctx.Sizes.WordBtnW), H(ctx.Sizes.Slim), OnClick(c.deps.Log.Open), Tooltip("Show the log of calls")),
		Row(OnClick(c.deps.Welcome.OpenWelcome), Tooltip("What is in this version"),
			Text(c.deps.Version, Small(), Muted()),
		),
	)
}
```

Do not touch `internal/ui/sizes`, any `_test.go`, any `testdata` or docs. If a test stops compiling because it names a removed template symbol, stop and report `RESULT: blocked`.

Model: unchanged

## Acceptance
- `git grep -n -E 'uitoolkit/markup|markup\.|sizes\.Build|SizesScope'` over the files above is empty.
- Unchanged: `git diff --exit-code <base> -- '*_test.go' '*.dump' 'e2e/testdata/golden/*.png'`.
- `make check` green on Linux in the CI-like container of `release.md` (`ubuntu:24.04`, `--platform linux/amd64`, `--init`, `xvfb-run -a`), with a temp `HOME` and `XDG_*`. Record a green run on the base first; goldens are compared, never regenerated.
