package fontlist

import (
	"strings"

	"github.com/gascoigne-ai/uitoolkit/render"

	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/settings/form"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/ui/overlays/settingsdialog/formpage/fontlist/logic"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/ui/sizes"
	w "github.com/gascoigne-ai/uitoolkit/core"
	"github.com/gascoigne-ai/uitoolkit/desktop/fonts"
	. "github.com/gascoigne-ai/uitoolkit/view"
	"github.com/gascoigne-ai/uitoolkit/widget"
)

// choice is what is shown of one family: a row of the list, or the family in
// use in the font control.
type choice struct {
	Name     string
	Face     render.FontSource // the name is drawn in it; the interface font when unset
	Muted    bool              // Built-in, which has no font of its own, or a family not installed
	Ellipsis bool              // a family name, which can be long
}

// label is the name of a family as a row and the control show it: drawn in
// its font, muted and elided as choice says. A nil Face is "not set" to
// FontSource, so the name is drawn in the interface font and is not marked as
// custom.
func (shown choice) label() *El {
	return Text(shown.Name, Grow(1), When(shown.Muted, Muted()), When(shown.Ellipsis, Ellipsis()), FontSource(shown.Face))
}

// Control is the control of a font setting: the current family, drawn in its
// font, and a chevron; clicking opens the list.
func (l *List) Control(ctx *w.Ctx, host Host, role form.FontRole) Node {
	name := form.SavedFont(host.Settings(), role)
	family, found := fonts.Find(l.Families, name)
	current := choice{Name: builtIn, Muted: true}
	switch {
	case found:
		current = choice{Name: family.Name, Face: l.face(ctx, host, family), Ellipsis: true}
	case name != "":
		current = choice{Name: name + " (not installed)", Muted: true, Ellipsis: true}
	}
	open := func() { l.Open(ctx, host, role) }
	return Row(H(ctx.Sizes.Row), Bg(w.Sunken), Control("field"), PadX(ctx.Sizes.LooseGap), Gap(ctx.Sizes.TightGap), AlignItems(AlignCenter),
		OnClick(open), Tooltip("Pick an installed font"),
		current.label(),
		widget.Icon("chevron-down", W(sizes.ChevronWOf(ctx.Sizes))),
	)
}

// View is the list while it is open: a search field and the families, each in
// its own font; nil while closed. Only the rows in view are built, so only
// their fonts are read.
func (l *List) View(ctx *w.Ctx, host Host) Node {
	if l.open == nil {
		return nil
	}
	rowH := ctx.Sizes.Row
	current := form.SavedFont(host.Settings(), l.open.Role)
	families := l.matching()
	showBuiltIn := logic.ShowsBuiltIn(l.Search.Text)
	count := len(families)
	if showBuiltIn {
		count++
	}
	listH := sizes.FontListHOf(ctx.Sizes)
	first, last := logic.Visible(l.scroll.Y, rowH, count, listH)
	// the rows in view are first to last; with Built-in shown it is row 0 and
	// the families start at row 1
	var shownFamilies []fonts.Family
	if showBuiltIn {
		shownFamilies = families[max(first, 1)-1 : max(last, 1)-1]
	} else {
		shownFamilies = families[first:last]
	}
	builtInRow := func() Node { return l.row(ctx, host, choice{Name: builtIn, Muted: true}, current == "", "") }
	familyRow := func(_ int, family fonts.Family) Node {
		shown := choice{Name: family.Name, Face: l.face(ctx, host, family), Ellipsis: true}
		return l.row(ctx, host, shown, strings.EqualFold(family.Name, current), family.Name)
	}
	note := logic.Note(len(l.Families), count)
	searchChanged := func() { l.scroll.Y = 0 }
	return Col(W(sizes.FontListWOf(ctx.Sizes)), Pad(ctx.Sizes.TightGap), Gap(ctx.Sizes.TightGap), Bg(w.Bg), Border(w.Border), Control("menu"), Shadow(),
		FloatAt(l.open.X, l.open.Y), Modal(), FocusScope(), OnDismiss(l.Close),
		widget.Field(&l.Search, H(rowH), Bg(w.Sunken), widget.Placeholder("Search fonts"), OnChange(searchChanged), widget.TextMenu(&l.Search)),
		If(note != "", Row(H(rowH), PadX(ctx.Sizes.LooseGap),
			Text(note, Small(), Muted()),
		)),
		widget.Scroll(&l.scroll, H(listH),
			Col(
				Spacer(H(first*rowH)),
				If(showBuiltIn && first == 0 && last > 0, builtInRow()),
				For(shownFamilies, familyRow),
				Spacer(H((count-last)*rowH)),
			),
		),
	)
}

// row is one row of the list; picking it applies the family called name, ""
// for Built-in.
func (l *List) row(ctx *w.Ctx, host Host, shown choice, selected bool, name string) Node {
	pick := func() { l.Pick(host, name) }
	return widget.ListRow(selected, H(ctx.Sizes.Row), PadX(ctx.Sizes.LooseGap), AlignItems(AlignCenter), OnClick(pick),
		shown.label(),
	)
}
