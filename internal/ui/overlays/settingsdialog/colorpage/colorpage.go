// Package colorpage is the Colors page of the settings dialog: one row per
// customizable color with a hex field, a swatch and a Reset, checked for
// readable contrast. The application is reached through Host.
package colorpage

import (
	"fmt"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/settings/prefs"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/ui/sizes"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/ui/theme"
	"image/color"

	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/settings"
	w "github.com/gascoigne-ai/uitoolkit/core"
	. "github.com/gascoigne-ai/uitoolkit/view"
	. "github.com/gascoigne-ai/uitoolkit/widget"
)

// Host is what the page needs of the application.
type Host interface {
	// Settings are the settings in effect.
	Settings() settings.Settings
	// Send asks the application to change the settings (prefs.Edit).
	Send(msg prefs.Msg)
	// Color is the color in effect for a token.
	Color(tok w.Token) color.RGBA
}

// Page holds the hex fields of the colors and why a typed one was refused.
type Page struct {
	fields NotedFields[w.Token]
}

// Forget drops the fields and notes, so they are rebuilt from the colors in
// effect.
func (p *Page) Forget() { p.fields.Forget() }

// Note is why the color typed for tok was refused, "" when it was not.
func (p *Page) Note(tok w.Token) string { return p.fields.Note(tok) }

// Input is the hex field of a custom color, created on first use from the
// color in effect.
func (p *Page) Input(host Host, tok w.Token) *TextField {
	return p.fields.Input(tok, func() string { return w.FormatHex(host.Color(tok)) })
}

// edited applies the hex a user typed for customColor, or says why not: a
// color that does not parse, or whose text would be unreadable on it
// (with the ratio), is refused and nothing changes.
func (p *Page) edited(host Host, customColor theme.CustomColor) {
	text := p.Input(host, customColor.Token).Text
	col, err := w.ParseHex(text)
	if err != nil {
		p.fields.SetNote(customColor.Token, "Use #rrggbb")
		return
	}
	need := theme.RequiredRatio(host.Settings().Contrast)
	if ratio := w.ContrastRatio(col, host.Color(customColor.Text)); ratio < need {
		p.fields.SetNote(customColor.Token, fmt.Sprintf("Contrast %.1f:1 is below %.1f:1", ratio, need))
		return
	}
	p.fields.SetNote(customColor.Token, "")
	host.Send(prefs.Edit{Edit: func(current *settings.Settings) {
		id := theme.ThemeIDOf(current.Theme)
		if current.Colors == nil {
			current.Colors = map[string]map[string]string{}
		}
		if current.Colors[id] == nil {
			current.Colors[id] = map[string]string{}
		}
		current.Colors[id][string(customColor.Token)] = w.FormatHex(col)
	}})
}

// resetColor drops the override of one color in the current theme.
func (p *Page) reset(host Host, tok w.Token) {
	host.Send(prefs.Edit{Edit: func(current *settings.Settings) {
		delete(current.Colors[theme.ThemeIDOf(current.Theme)], string(tok))
	}})
	p.fields.DropInput(tok)
	p.fields.SetNote(tok, "")
}

// resetColors drops every color override of the current theme.
func (p *Page) resetAll(host Host) {
	host.Send(prefs.Edit{Edit: func(current *settings.Settings) { delete(current.Colors, theme.ThemeIDOf(current.Theme)) }})
	p.Forget()
}

// labelColumnW is the label column of the color rows, measured so that no text
// size clips a name.
func labelColumnW(ctx *w.Ctx) int {
	labels := make([]string, len(theme.CustomColors))
	for i, custom := range theme.CustomColors {
		labels[i] = custom.Label
	}
	return sizes.LabelColumnW(ctx, labels...)
}

// View is the Colors section of the settings menu: one row per
// customizable color with a swatch, its hex and a reset button.
func (p *Page) View(ctx *w.Ctx, host Host) Node {
	return Col(
		Caption("Colors", H(ctx.Sizes.Label)),
		For(theme.CustomColors, func(_ int, custom theme.CustomColor) Node { return p.row(ctx, host, custom) }),
		Row(H(ctx.Sizes.Row), Button("Reset colors", MinW(sizes.ActionWOf(ctx.Sizes)), OnClick(func() { p.resetAll(host) }))),
	)
}

// row is one customizable color: its label, a swatch of the color in effect,
// the hex field, red while the typed hex is refused, and Reset; why the hex
// was refused under it.
func (p *Page) row(ctx *w.Ctx, host Host, custom theme.CustomColor) Node {
	note := p.fields.Note(custom.Token)
	border := w.Border
	if note != "" {
		border = w.Error
	}
	input := p.Input(host, custom.Token)
	return Col(
		Row(H(ctx.Sizes.Row), Gap(ctx.Sizes.TightGap),
			Text(custom.Label, Small(), W(labelColumnW(ctx))),
			Row(W(sizes.SwatchWOf(ctx.Sizes)), H(ctx.Sizes.Note), Bg(custom.Token), Control("swatch")),
			Field(input, W(sizes.HexFieldWOf(ctx.Sizes)), H(ctx.Sizes.Compact), Bg(w.Sunken), Border(border),
				OnChange(func() { p.edited(host, custom) }), TextMenu(input)),
			Button("Reset", H(ctx.Sizes.Compact), OnClick(func() { p.reset(host, custom.Token) })),
		),
		If(note != "", Note(note, w.Error)),
	)
}
