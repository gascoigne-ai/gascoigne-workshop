package response

import (
	"fmt"

	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/request"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/send/viewer"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/workspace/tabs"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/ui/format"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/ui/response/respview"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/ui/sizes"
	w "github.com/gascoigne-ai/uitoolkit/core"
	"github.com/gascoigne-ai/uitoolkit/widget"

	// The view DSL is dot-imported so views read as a tree: Row(...), Text(...).
	. "github.com/gascoigne-ai/uitoolkit/view"
)

// paneViews draws each pane, by its Pane. An array over the enum: the panes
// are fixed and each has exactly one view.
var paneViews = [PaneCount]func(c *Component, ctx *w.Ctx, tab *tabs.Tab, scroll *widget.ScrollState) Node{
	Body:     (*Component).bodyView,
	Headers:  (*Component).headersView,
	Timeline: (*Component).timelineView,
	Tests:    (*Component).testsView,
}

// View is the contents of pane for tab, scrolled with scroll where the pane
// scrolls itself. The application draws the strip above it and the message
// that replaces it while there is no response to show.
func (c *Component) View(ctx *w.Ctx, tab *tabs.Tab, pane Pane, scroll *widget.ScrollState) Node {
	return paneViews[pane](c, ctx, tab, scroll)
}

// Empty is the message that replaces the Body pane for a response that has
// no text to show, and whether it is an error. A picture and a body that is
// not text are told apart here; "no response" is the application's, which
// knows what is in flight.
func (c *Component) Empty(tab *tabs.Tab) (message string, isErr bool) {
	if tab.Resp == nil {
		return "", false
	}
	if state, ok := c.states[tab]; ok && state.picture != nil {
		return "", false
	}
	if respview.LooksBinary(tab.Resp.Body) {
		return fmt.Sprintf("Binary body, %s (not shown)", format.Size(len(tab.Resp.Body))), false
	}
	return "", false
}

// bodyView is the response body with its toolbar and find bar, or
// the picture of an image body with its size and a Save button.
func (c *Component) bodyView(ctx *w.Ctx, tab *tabs.Tab, _ *widget.ScrollState) Node {
	state := c.state(tab)
	if state.picture != nil {
		if state.shown == nil {
			state.shown = ctx.Device.NewImage(state.picture)
		}
		gutter := ctx.Sizes.Gutter
		return Col(Grow(1),
			Spacer(H(gutter)),
			// written out, a copy of widget.Toolbar, as in the text view's
			Row(H(ctx.Sizes.Toolbar), PadX(gutter), Gap(ctx.Sizes.TightGap), AlignItems(AlignCenter), BorderB(w.Border),
				Text(state.pictureInfo, Small(), Muted()),
				Spacer(),
				widget.Button("Save", W(sizes.SaveBtnW), H(ctx.Sizes.Compact), OnClick(func() { c.saveBody(tab) }), Tooltip("Save the image to a file")),
			),
			widget.Image(state.shown, Grow(1), Bg(w.Sunken), Tooltip("The image, scaled down to fit")),
		)
	}
	var findBar Node // stays nil, so it is left out, while the bar is closed
	if state.look.FindOpen {
		findBar = c.findBar(ctx, tab)
	}
	gutter, compactH, iconBtnW := ctx.Sizes.Gutter, ctx.Sizes.Compact, ctx.Sizes.IconBtnW
	openHistory := func(posX, posY int) { c.deps.Window.Open(posX, posY, c.historyMenu(tab)) }
	openMenu := func(posX, posY int) { c.deps.Window.Open(posX, posY, c.menuItems(ctx, tab)) }
	return Col(Grow(1),
		// same top inset as the request pane, so first rows line up
		Spacer(H(gutter)),
		// written out, a copy of widget.Toolbar, as in the picture's
		Row(H(ctx.Sizes.Toolbar), PadX(gutter), Gap(ctx.Sizes.TightGap), AlignItems(AlignCenter), BorderB(w.Border),
			widget.SegmentChip("Compact", state.look.Compact(), W(sizes.CompactChipW), H(compactH), OnClick(func() { c.SetMode(tab, viewer.Compact) })),
			widget.SegmentChip("Pretty", state.look.Mode == viewer.Pretty, W(sizes.PrettyChipW), H(compactH), OnClick(func() { c.SetMode(tab, viewer.Pretty) })),
			widget.SegmentChip("Raw", state.look.Raw(), W(sizes.RawChipW), H(compactH), OnClick(func() { c.SetMode(tab, viewer.Raw) })),
			Row(W(gutter)),
			widget.SegmentChip("Wrap", state.view.Wrap, W(sizes.WrapChipW), H(compactH), OnClick(func() { c.toggleWrap(tab) })),
			Spacer(),
			If(len(tab.Earlier) > 0, widget.Button("History", W(sizes.HistoryBtnW), H(compactH), OnClickAt(openHistory), Tooltip("Earlier responses of this request"))),
			widget.IconButton(widget.Icon("search", Grow(1)), W(iconBtnW), H(compactH), OnClick(c.OpenFind), Tooltip(c.deps.Hints.Hint("Find in response", "find"))),
			widget.IconButton(widget.Icon("copy", Grow(1)), W(iconBtnW), H(compactH), OnClick(func() { c.copyBody(ctx, tab) }), Tooltip("Copy the response body")),
			widget.IconButton(widget.Icon("prompt", Grow(1)), W(iconBtnW), H(compactH), OnClick(func() { c.copyCurl(ctx, tab) }), Tooltip("Copy the request as a cURL command")),
		),
		If(findBar != nil, findBar),
		widget.Code(&state.view, Grow(1), Bg(w.Sunken), When(state.view.Wrap, widget.Wrap()), OnRightClick(openMenu)),
	)
}

// findBar is the search row above the response: the query, the hit
// counter and the previous, next and close buttons.
func (c *Component) findBar(ctx *w.Ctx, tab *tabs.Tab) Node {
	state := c.state(tab)
	iconBtnW, compactH := ctx.Sizes.IconBtnW, ctx.Sizes.Compact
	count := viewer.Count(state.find.Text, len(state.view.Matches()), state.look.Match)
	return Row(H(ctx.Sizes.Row), PadX(ctx.Sizes.Gutter), Gap(ctx.Sizes.TightGap), BorderB(w.Border),
		widget.Field(&state.find, Grow(1), widget.Placeholder("Find"), OnChange(func() { c.runFind(tab) }), widget.OnEnter(func() { c.findEnter(ctx, tab) }), widget.TextMenu(&state.find)),
		Text(count, Small(), Muted(), W(sizes.CountW)),
		widget.IconButton(widget.Icon("chevron-up", Grow(1)), W(iconBtnW), H(compactH), OnClick(func() { c.findStep(tab, -1) }), Tooltip("Previous match")),
		widget.IconButton(widget.Icon("chevron-down", Grow(1)), W(iconBtnW), H(compactH), OnClick(func() { c.findStep(tab, 1) }), Tooltip("Next match")),
		widget.IconButton(widget.Icon("cross", Grow(1)), W(iconBtnW), H(compactH), OnClick(func() { c.CloseFind(tab) }), Tooltip("Close search (Esc)")),
	)
}

// headersView is the response headers as a table to read: no checkboxes and
// no edit, a menu that copies a row.
func (c *Component) headersView(ctx *w.Ctx, tab *tabs.Tab, scroll *widget.ScrollState) Node {
	var rows []request.KV
	if tab.Resp != nil {
		rows = tab.Resp.Headers
	}
	spec := widget.TableSpec{
		Styler:  c.deps.Headers.CellStyler(tab.Req),
		State:   c.deps.Headers.Widths(),
		Columns: []string{"Name", "Value"},
		Weights: []float64{35, 65},
		Rows:    headerRows(rows),
		OnRowMenu: func(row, posX, posY int) {
			c.deps.Window.Open(posX, posY, copyRowItems(ctx, rows, row))
		},
	}
	return widget.Scroll(scroll, Pad(ctx.Sizes.Gutter), Gap(ctx.Sizes.TightGap),
		widget.Table(spec),
	)
}

// headerRows turns the headers into table rows of a name and a value.
func headerRows(headers []request.KV) []widget.TableRow {
	out := make([]widget.TableRow, len(headers))
	for i, header := range headers {
		out[i] = widget.TableRow{Cells: []string{header.Name, header.Value}, Checked: header.Enabled, Muted: !header.Enabled}
	}
	return out
}

// timelineView is the timing of the response as text.
func (c *Component) timelineView(ctx *w.Ctx, tab *tabs.Tab, scroll *widget.ScrollState) Node {
	return widget.Scroll(scroll, Pad(ctx.Sizes.Gutter),
		Lines(respview.Timeline(tab.Resp), w.Text),
	)
}

// testsView is the Tests pane, which the assertions component draws.
func (c *Component) testsView(_ *w.Ctx, tab *tabs.Tab, scroll *widget.ScrollState) Node {
	return c.deps.Slots.Results(tab, scroll)
}

// StatusView is "200 OK  1.4s  156.67KB" in a pill colored by the status,
// nil while there is no answer to show; the window drops it when the tabs
// need the room.
func (c *Component) StatusView(ctx *w.Ctx, tab *tabs.Tab) Node {
	if tab.Resp == nil || tab.Resp.Err != "" {
		return nil
	}
	fg, bg := statusPill(tab.Resp.Status)
	gutter := ctx.Sizes.Gutter
	return Row(Gap(gutter), PadR(gutter), Optional(), AlignItems(AlignCenter),
		Row(PadX(ctx.Sizes.LabelPad), H(ctx.Sizes.Slim), When(bg != "", Bg(bg)), Control("pill"), AlignItems(AlignCenter),
			Text(fmt.Sprintf("%d %s", tab.Resp.Status, tab.Resp.StatusText), Small(), Bold(), When(fg != "", Color(fg))),
		),
		Text(fmt.Sprintf("%s  %s", format.Duration(tab.Resp.Duration), format.Size(tab.Resp.Size))),
	)
}

// statusPill is the text and background colors of a response status:
// success, redirect or failure, as the dashboard's badges.
func statusPill(status int) (fg, bg w.Token) {
	switch {
	case status >= 400:
		return w.Error, w.ErrorSoft
	case status >= 300:
		return w.Warn, w.WarnSoft
	}
	return w.OK, w.OKSoft
}
