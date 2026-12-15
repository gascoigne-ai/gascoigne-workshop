package body

import (
	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/request"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/send/requestedit"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/workspace/tabs"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/ui/format"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/ui/sizes"
	. "github.com/gascoigne-ai/uitoolkit/view"
	"github.com/gascoigne-ai/uitoolkit/widget"

	// The view DSL is dot-imported so views read as a tree: Row(...), Text(...).
	w "github.com/gascoigne-ai/uitoolkit/core"
)

// bodyChoice is one choice of the body type row.
type bodyChoice struct {
	id    request.BodyType
	label string
}

// bodyTypes are the choices of the body type row, in the order they are
// shown. A table, not a map: the order is the row's.
var bodyTypes = []bodyChoice{
	{request.BodyNone, "None"},
	{request.BodyJSON, "JSON"},
	{request.BodyText, "Text"},
	{request.BodyForm, "Form"},
	{request.BodyMultipart, "Multipart"},
	{request.BodyGraphQL, "GraphQL"},
	{request.BodyFile, "File"},
}

// View is the body pane of tab: a type chooser, then an editor that fits
// the type. scroll is the scroll state of the table editors.
func (c *Component) View(ctx *w.Ctx, tab *tabs.Tab, scroll *widget.ScrollState) Node {
	state := c.state(tab)
	kind := tab.Req.BodyType
	isJSON := kind == request.BodyJSON
	canWrap := isJSON || kind == request.BodyText // the editors that are a text area
	status, valid := format.JSONStatus(state.area.Text)
	statusColor := w.Error
	if valid {
		statusColor = w.OK
	}
	tightGap := ctx.Sizes.TightGap
	// The type chips keep their own widths, so that the seven fit the request
	// pane at the default size. At the widest label's width they do not. With
	// Format and Wrap beside them (a JSON body) the last ones still scroll.
	chip := func(_ int, bodyType bodyChoice) Node {
		id := bodyType.id
		selected := id == kind
		return widget.SegmentChip(bodyType.label, selected, When(selected, KeepInView()),
			OnClick(func() { c.ChooseType(tab, id) }))
	}
	return Col(Grow(1), Pad(ctx.Sizes.Gutter), Gap(ctx.Sizes.LooseGap),
		Row(H(ctx.Sizes.Row), Gap(tightGap),
			// the type chips scroll sideways when the pane is narrow
			widget.HScroll(&state.typesX, Grow(1), Gap(tightGap),
				For(bodyTypes, chip),
			),
			If(isJSON && status != "", Text(status, Small(), Color(statusColor), Ellipsis(), Optional())),
			If(canWrap, widget.SegmentChip("Wrap", state.area.Wrap, OnClick(func() { c.ToggleWrap(tab) }))),
			If(isJSON, widget.Button("Format", MinWOf(sizes.ActionWOf), OnClick(func() { c.format(tab) }))),
		),
		c.editor(ctx, tab, scroll),
	)
}

// editor is the part of the body pane under the type chooser.
func (c *Component) editor(ctx *w.Ctx, tab *tabs.Tab, scroll *widget.ScrollState) Node {
	switch tab.Req.BodyType {
	case request.BodyJSON, request.BodyText:
		return c.areaEditor(tab)
	case request.BodyForm, request.BodyMultipart:
		return c.deps.Slots.FormTable(tab, scroll)
	case request.BodyFile:
		return c.fileBody(ctx, tab)
	case request.BodyGraphQL:
		return c.deps.Slots.GraphQL(tab)
	}
	return Lines("This request has no body", w.Muted)
}

// areaEditor is the text area of a JSON or Text body, colored by the type
// with the {{variables}} standing out, as in the URL.
func (c *Component) areaEditor(tab *tabs.Tab) Node {
	state := c.state(tab)
	base := plainStyler
	if tab.Req.BodyType == request.BodyJSON {
		base = jsonStyler
	}
	state.area.Styler = withVariables(base, c.deps.Vars.VarsFor(tab.Req))
	sync := func() { c.edit(tab, requestedit.BodyTyped{Text: state.area.Text}) }
	return widget.Area(&state.area, Grow(1), Bg(w.Sunken), When(state.area.Wrap, widget.Wrap()), OnChange(sync),
		widget.TextMenu(&state.area.TextField))
}
