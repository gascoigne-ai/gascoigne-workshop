package filebrowser

import (
	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/workspace"
	browsing "github.com/gascoigne-ai/gascoigne-workshop/internal/feature/workspace/filebrowser"
	w "github.com/gascoigne-ai/uitoolkit/core"
	. "github.com/gascoigne-ai/uitoolkit/view"
	. "github.com/gascoigne-ai/uitoolkit/widget"
)

// The size of the browser.
const (
	browserW      = 640
	browserMaxH   = 520
	browserMargin = 40
	browserIconW  = 16
)

// browserFootH is the footer's buttons and its padding.
func browserFootH(faces w.Sizes) int { return faces.Row + 2*faces.Gutter }

// View is the browser while it is open, nothing otherwise: the path field
// filters the list or takes a path, the list shows the folder, the footer
// says what went wrong and holds the buttons.
func (c *Component) View(ctx *w.Ctx) Node {
	open := c.session
	if open == nil {
		return nil
	}
	if !c.deps.Dialogs.Asking() { // the field keeps the keyboard, unless a question is asked over it
		open.path.Focused = true
	}
	model := open.model
	_, windowH := c.deps.Window.Size()
	height := min(browserMaxH, windowH-2*browserMargin)
	faces := ctx.Sizes
	listH := height - faces.DialogTitle - faces.DialogToolbar - browserFootH(faces)
	visible := model.Visible()
	first, last := shownRows(open.scroll.Y, listH, faces.Row, len(visible))
	primary := "Open"
	if model.Mode == browsing.Save {
		primary = "Save"
	}
	up := func() { c.update(browsing.WentUp{}) }
	toggle := func() { c.update(browsing.HiddenToggled{}) }
	enter := func() { c.update(browsing.Entered{}) }
	problem := model.Problem
	return Dialog(W(browserW), H(height), Moved(&open.move), OnDismiss(c.Close),
		DialogTitle(open.title, OnDismiss(c.Close),
			DialogSubtitle(model.Count()),
		),
		DialogToolbar(
			IconButton(Icon("chevron-up", Grow(1)), W(faces.IconBtnW), H(faces.Compact), OnClick(up), Tooltip("Parent folder (Alt+Up)")),
			Field(&open.path, H(faces.Row), Grow(1), Bg(w.Sunken), Placeholder("Folder, file name or pattern such as *.json"), OnChange(c.typed), TextMenu(&open.path)),
			CheckRow(model.ShowHidden, OnClick(toggle),
				Text("Hidden files"),
			),
		),
		Scroll(&open.scroll, Grow(1), Bg(w.Sunken),
			Col(
				Spacer(H(first*faces.Row)),
				For(visible[first:last], func(i int, entry workspace.FolderEntry) Node {
					return c.row(ctx, first+i, entry, first+i == model.Selected)
				}),
				Spacer(H((len(visible)-last)*faces.Row)),
				If(len(visible) == 0, Row(H(faces.Row), PadX(faces.Gutter),
					Text("Nothing to show", Muted()),
				)),
			),
		),
		Row(H(browserFootH(faces)), PadX(faces.DialogPad), Gap(faces.LooseGap), AlignItems(AlignCenter), BorderT(w.BorderSoft),
			If(problem != "", Text(problem, Small(), Color(w.Error), Ellipsis(), Grow(1), Shrink())),
			If(problem == "", Text(c.hint(), Small(), Muted(), Ellipsis(), Grow(1), Shrink())),
			SegmentChip("Cancel", false, MinW(faces.DialogButtonMinW), H(faces.Row), OnClick(c.Close)),
			SegmentChip(primary, true, MinW(faces.DialogButtonMinW), H(faces.Row), OnClick(enter)),
		),
	)
}

// hint names the program that would give native dialogs, so the user learns
// that the browser is a fallback; "" when there is none to name.
func (c *Component) hint() string {
	program := c.deps.Desktop.Suggested()
	if program == "" {
		return ""
	}
	return "For native dialogs install " + program
}

// typed follows an edit of the path field; the list goes back to its top,
// where the new first match is.
func (c *Component) typed() {
	c.session.scroll.Y = 0
	c.update(browsing.Typed{Text: c.session.path.Text})
}

// openRow selects a row and takes it, as Enter would.
func (c *Component) openRow(index int) {
	c.update(browsing.Picked{Index: index})
	c.update(browsing.Entered{})
}

// shownRows are the rows built for a list scrolled to scrollY: those in
// view and one more at each end, so Up and Down can bring the next row into
// view. Only these are built, since a folder may hold thousands of names.
func shownRows(scrollY, listH, rowH, count int) (first, last int) {
	first = min(max(scrollY/rowH-1, 0), count)
	last = min(first+listH/rowH+3, count)
	return first, last
}

// row is one entry of the list: a click selects it, a double click opens it.
func (c *Component) row(ctx *w.Ctx, index int, entry workspace.FolderEntry, selected bool) Node {
	return ListRow(selected, H(ctx.Sizes.Row), PadX(ctx.Sizes.Gutter), Gap(ctx.Sizes.LooseGap), AlignItems(AlignCenter),
		When(selected, KeepInView()), OnClick(func() { c.update(browsing.Picked{Index: index}) }), OnDoubleClick(func() { c.openRow(index) }),
		If(entry.Dir, Icon("folder", W(browserIconW), Muted())),
		If(!entry.Dir, Spacer(W(browserIconW))),
		Text(entry.Name, Ellipsis(), Grow(1)),
	)
}
