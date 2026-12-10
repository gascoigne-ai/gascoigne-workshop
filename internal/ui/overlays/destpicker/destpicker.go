// Package destpicker is the dialog that asks where a request or folder goes
// when it is moved or copied: every folder of every open collection in a
// list, some of them refused with a reason. The rules (which rows are
// refused) come from feature/collections/transfer; this package holds the selection
// and draws the list.
package destpicker

import (
	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/collections/transfer"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/request"
	w "github.com/gascoigne-ai/uitoolkit/core"
	. "github.com/gascoigne-ai/uitoolkit/view"
	. "github.com/gascoigne-ai/uitoolkit/widget"
)

// The size of the dialog and what its footer is made of.
const (
	dialogW    = 440
	dialogMaxH = 480
	stripeW    = 3
	stripeH    = 14
)

// footH is the height of the footer: its buttons and the padding around them.
func footH(sizes w.Sizes) int { return sizes.Row + 2*sizes.Gutter }

// Host is what the dialog needs from the application that shows it.
type Host interface {
	// Size is the window's size in logical pixels.
	Size() (width, height int)
	// Pick is the destination the user chose; the host closes the dialog.
	Pick(destination transfer.Destination)
	// Dismiss closes the dialog without a choice.
	Dismiss()
}

// Entry is one row of the list: a destination and what the list says of it.
type Entry struct {
	transfer.Destination
	Name   string
	Stripe w.Token // the color of the collection, on its root row only
	Reason string  // why the row is refused, "" when it can be picked
}

// modeText is what the dialog says for each mode.
type modeText struct{ title, primary string }

var modeTexts = map[transfer.Mode]modeText{
	transfer.Move: {"Move to", "Move here"},
	transfer.Copy: {"Copy to", "Copy here"},
}

// reasons is the small note on a refused row.
var reasons = map[transfer.Why]string{
	transfer.WhyItself:     "itself",
	transfer.WhyInside:     "inside itself",
	transfer.WhySameParent: "current folder",
}

// Picker is the open dialog: the rows, which one is selected and where the
// user dragged the dialog.
type Picker struct {
	entries  []Entry
	selected int // index of the selected row, -1 for none
	node     string
	mode     modeText
	scroll   ScrollState
	move     MoveState
}

// New is the dialog for moving or copying node to one of destinations.
// stripe gives the color of a collection, shown on its root row.
func New(node request.Node, mode transfer.Mode, destinations []transfer.Destination, stripe func(*request.Collection) w.Token) *Picker {
	picker := &Picker{selected: -1, node: node.Name(), mode: modeTexts[mode]}
	for _, destination := range destinations {
		entry := Entry{Destination: destination, Name: destination.Folder.Name, Reason: reasons[destination.Why]}
		if destination.Depth == 0 {
			entry.Name, entry.Stripe = destination.Collection.Name, stripe(destination.Collection)
		}
		picker.entries = append(picker.entries, entry)
	}
	return picker
}

// Rows are the destinations in the order they are listed.
func (picker *Picker) Rows() []Entry { return picker.entries }

// Selected is the index of the selected row, -1 for none.
func (picker *Picker) Selected() int { return picker.selected }

// Select selects row index and reports whether it could be: a refused row
// cannot.
func (picker *Picker) Select(index int) bool {
	if index < 0 || index >= len(picker.entries) || picker.entries[index].Reason != "" {
		return false
	}
	picker.selected = index
	return true
}

// Step moves the selection by one pickable row in direction delta (-1 up,
// 1 down), skipping refused rows. With nothing selected, down goes to the
// first row and up to the last; at the end the selection stays.
func (picker *Picker) Step(delta int) {
	start := picker.selected
	if start < 0 && delta < 0 {
		start = len(picker.entries)
	}
	for index := start + delta; index >= 0 && index < len(picker.entries); index += delta {
		if picker.Select(index) {
			return
		}
	}
}

// choose tells host the selected row, if there is one.
func (picker *Picker) choose(host Host) {
	if picker.selected >= 0 {
		host.Pick(picker.entries[picker.selected].Destination)
	}
}

// Keys does what the frame's keys ask: Up and Down move the selection,
// Enter picks. Escape is the overlay's, not the dialog's.
func (picker *Picker) Keys(in w.Input, host Host) {
	for _, edit := range in.Edits {
		switch edit {
		case w.EditUp:
			picker.Step(-1)
		case w.EditDown:
			picker.Step(1)
		}
	}
	if in.Enter {
		picker.choose(host)
	}
}

// View is the dialog: the folders of every open collection in a list, the
// footer says what is not changed and holds the buttons.
func (picker *Picker) View(ctx *w.Ctx, host Host) Node {
	sizes := ctx.Sizes
	_, windowH := host.Size()
	height := min(dialogMaxH, windowH-2*sizes.DialogMargin)
	listH := height - sizes.DialogTitle - footH(sizes)
	first, last := shownRows(picker.scroll.Y, listH, sizes.Row, len(picker.entries))
	canPick := picker.selected >= 0
	pick := func() { picker.choose(host) }
	return Dialog(W(dialogW), H(height), Moved(&picker.move), OnDismiss(host.Dismiss),
		DialogTitle(picker.mode.title, OnDismiss(host.Dismiss),
			DialogSubtitle(picker.node),
		),
		Scroll(&picker.scroll, Grow(1), Bg(w.Sunken),
			Col(
				Spacer(H(first*sizes.Row)),
				For(picker.entries[first:last], func(i int, _ Entry) Node { return picker.row(ctx, first+i, host) }),
				Spacer(H((len(picker.entries)-last)*sizes.Row)),
			),
		),
		Row(H(footH(sizes)), PadX(sizes.DialogPad), Gap(sizes.LooseGap), AlignItems(AlignCenter), BorderT(w.BorderSoft),
			Text("Variables are not changed", Small(), Muted(), Ellipsis(), Grow(1), Shrink()),
			SegmentChip("Cancel", false, MinW(sizes.DialogButtonMinW), H(sizes.Row), OnClick(host.Dismiss)),
			If(canPick, SegmentChip(picker.mode.primary, true, MinW(sizes.DialogButtonMinW), H(sizes.Row), OnClick(pick))),
			If(!canPick, SegmentChip(picker.mode.primary, false, MinW(sizes.DialogButtonMinW), H(sizes.Row), Muted())),
		),
	)
}

// row is one entry of the list: a click selects it, a double click picks it.
func (picker *Picker) row(ctx *w.Ctx, index int, host Host) Node {
	entry := picker.entries[index]
	selected := index == picker.selected
	root := entry.Depth == 0
	open := func() {
		if picker.Select(index) {
			picker.choose(host)
		}
	}
	return ListRow(selected, H(ctx.Sizes.Row), PadL(ctx.Sizes.Gutter*(1+entry.Depth)), PadR(ctx.Sizes.Gutter), Gap(ctx.Sizes.TightGap),
		AlignItems(AlignCenter), When(selected, KeepInView()), OnClick(func() { picker.Select(index) }), OnDoubleClick(open),
		If(entry.Stripe != "", Row(W(stripeW), H(stripeH), Bg(entry.Stripe))),
		If(entry.Reason == "", Text(entry.Name, When(root, Bold()), Ellipsis(), Grow(1))),
		If(entry.Reason != "", Text(entry.Name, When(root, Bold()), Muted(), Ellipsis(), Grow(1))),
		If(entry.Reason != "", Text(entry.Reason, Small(), Muted())),
	)
}

// shownRows are the rows built for a list scrolled to scrollY: those in
// view and one more at each end, so Up and Down can bring the next row into
// view.
func shownRows(scrollY, listH, rowH, count int) (first, last int) {
	first = min(max(scrollY/rowH-1, 0), count)
	last = min(first+listH/rowH+3, count)
	return first, last
}
