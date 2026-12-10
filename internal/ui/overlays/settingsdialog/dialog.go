// Package settingsdialog is the settings dialog shell: a title bar, a list of
// pages with the search field on top, a title row over every page, and the
// text of settings.json with live validation and completion. The pages are
// drawn by the application through Host: the form of a category from the
// settings schema (package formpage) and the tables (colors, shortcuts,
// system). The shell and the pages reach the application through Host. The
// Component of this package is that Host: it imports the pages below it
// (a parent imports its children, no sibling) and asks the application
// only for the narrow interfaces of Deps.
package settingsdialog

import (
	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/settings/prefs"
	"strings"

	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/settings"
	w "github.com/gascoigne-ai/uitoolkit/core"
	. "github.com/gascoigne-ai/uitoolkit/view"
	. "github.com/gascoigne-ai/uitoolkit/widget"
)

// The size of the dialog: a title bar, a list of pages on the left and the
// page on the right.
const (
	DialogWidth  = 760
	DialogMaxH   = 560 // the tallest the dialog grows by itself
	ScreenMargin = 40  // kept free around the dialog in a small window
	MinWidth     = 520 // the smallest the user can make it
	MinHeight    = 360
	DialogNavW   = 170
)

// toolbarBtnW is the width of Save in the dialog's toolbar; editBtnW is that
// of the button in the page title row that opens the text of the file.
const (
	toolbarBtnW = 60
	editBtnW    = 150
)

// Host is what the dialog needs from the application: reads, and Send for
// everything it asks to be done.
type Host interface {
	// Size is the window's size in logical pixels.
	Size() (width, height int)
	// Settings are the settings in effect.
	Settings() settings.Settings
	// Send asks the application to do something (see package prefs).
	Send(msg prefs.Msg)
	// SettingsPath is the settings file, "" when settings are not kept.
	SettingsPath() string
	// SettingsStore reads, stats and writes the settings file.
	SettingsStore() settings.SettingsStore
	// FormPage is the form of the settings of a category, or of every
	// category that matches the search text. The application draws it
	// (package formpage) because this package imports no other ui package.
	FormPage(category, query string) Node
	// ExtraPage is the content of a page the application draws itself, nil
	// for an id it does not know.
	ExtraPage(id string) Node
	// ActionIDs are the ids of the shortcut actions, offered when completing.
	ActionIDs() []string
	// Unsaved reports whether changes were applied but not written to the
	// file (auto-save is off).
	Unsaved() bool
	// Pointer is the pointer position in the window, where a dropdown opens.
	Pointer() (x, y int)
}

// page is one entry of the dialog's list: a form of the settings of a
// category, or a page the host draws.
type page struct {
	id, label string
	category  string // the schema category a form page shows; "" for a host page
}

var pages = []page{
	{"appearance", "Appearance", "Appearance"},
	{"colors", "Colors", ""},
	{"shortcuts", "Shortcuts", ""},
	{"requests", "Requests", "Requests"},
	{"general", "General", "General"},
	{"experimental", "Experimental", "Experimental"},
	{"system", "System", ""},
}

// SettingsDialog is the state of the settings dialog. The zero value is ready.
type SettingsDialog struct {
	Size   ResizeState // the size the user gave the dialog; 0 is the default
	Move   MoveState   // where the user dragged it; 0,0 is the center
	Cat    string      // the page shown
	Search TextField   // filters the settings across pages
	scroll ScrollState

	Raw        bool               // the dialog shows settings.json as text
	RawText    TextArea           // that text
	Problems   []settings.Problem // what is wrong with it
	rawBefore  string             // the text before the last change, to tell a typed quote from a paste
	rawPending bool               // the raw text was applied but not written (auto-save is off)
	stamp      settings.FileStamp // settings.json as last written or read
}

// pageID is the page shown: the chosen one, else the first.
func (d *SettingsDialog) pageID() string {
	for _, p := range pages {
		if p.id == d.Cat {
			return p.id
		}
	}
	return pages[0].id
}

// Fresh forgets everything the user did in the dialog, as closing it does:
// the page, the search, the raw view, what was typed and any open list. What
// the program learned (installed fonts, the file's stamp) stays.
func (d *SettingsDialog) Fresh() {
	d.Cat, d.Search = "", NewTextField("")
	d.scroll = ScrollState{} // the size the user chose stays
	d.Raw, d.RawText, d.Problems, d.rawBefore = false, TextArea{}, nil, ""
}

// ResetScroll puts the page back at its top.
func (d *SettingsDialog) ResetScroll() { d.scroll.Y = 0 }

// View is the dialog, centered over a dimmed window: the title bar, then the
// raw text or the list of pages beside the page shown. Go sizes it to the
// window.
func (d *SettingsDialog) View(ctx *w.Ctx, host Host) Node {
	width, height := host.Size()
	maxW, maxH := max(width-2*ScreenMargin, 1), max(height-2*ScreenMargin, 1)
	dw, dh := d.Size.W, d.Size.H
	if dw == 0 {
		dw = DialogWidth
	}
	if dh == 0 {
		dh = DialogMaxH
	}
	dw, dh = min(max(dw, min(MinWidth, maxW)), maxW), min(max(dh, min(MinHeight, maxH)), maxH)
	cur := d.pageID()
	var raw Node
	if d.Raw {
		raw = d.rawView(ctx, host)
	}
	titleBar := d.titleBar(host)
	toolbar := d.toolbar(ctx, host)
	titleRow := d.pageTitleRow(ctx, host)
	content := d.pageContent(ctx, host, cur)
	navGap := ctx.Sizes.Steps.Hair // the gap between two pages in the list beside the form
	return ResizableDialog(&d.Size, min(MinWidth, maxW), min(MinHeight, maxH), maxW, maxH,
		W(dw), H(dh), Moved(&d.Move),
		titleBar,
		If(toolbar != nil, toolbar),
		If(d.Raw, Col(Grow(1), Pad(ctx.Sizes.DialogPad), Gap(ctx.Sizes.LooseGap),
			titleRow,
			raw,
		)),
		If(!d.Raw, Row(Grow(1),
			Col(W(DialogNavW), Pad(ctx.Sizes.LooseGap), Gap(navGap), Bg(w.Frame), RoundBL("menu"),
				Field(&d.Search, H(ctx.Sizes.Row), Bg(w.Sunken), Placeholder("Search settings"), OnChange(d.ResetScroll), TextMenu(&d.Search)),
				For(pages, func(_ int, entry page) Node { return d.navItem(ctx, entry, entry.id == cur) }),
			),
			Col(Grow(1), BorderL(w.BorderSoft),
				Col(PadX(ctx.Sizes.DialogPad), PadT(ctx.Sizes.DialogPad), PadB(ctx.Sizes.LooseGap), BorderB(w.Border),
					titleRow,
				),
				Scroll(&d.scroll, Grow(1), Pad(ctx.Sizes.DialogPad),
					If(content != nil, content),
				),
			),
		)),
	)
}

// pageContent is the content of page id.
func (d *SettingsDialog) pageContent(ctx *w.Ctx, host Host, id string) Node {
	for _, p := range pages {
		if p.id != id {
			continue
		}
		if p.category != "" {
			return host.FormPage(p.category, d.Search.Text)
		}
		return host.ExtraPage(id)
	}
	return nil
}

// titleBar is the dialog's title bar: the name, the page shown and the close
// button; the rest is where the user drags the dialog. The controls are in
// the toolbar.
func (d *SettingsDialog) titleBar(host Host) Node {
	return DialogTitle("Settings", OnDismiss(func() { host.Send(prefs.Close{}) }),
		DialogSubtitle(d.subtitle()),
	)
}

// subtitle is what the title bar says besides the name: the file in the raw
// view, which has no nav to say where the user is, and nothing in the form,
// whose nav marks the page (naming it here and in a pill above the page said
// the same thing three times).
func (d *SettingsDialog) subtitle() string {
	if d.Raw {
		return "settings.json"
	}
	return ""
}

// toolbar is the row under the title bar: Save, when there is something to
// save; nil when there is not, so no empty row is left.
func (d *SettingsDialog) toolbar(ctx *w.Ctx, host Host) Node {
	save := d.saveButton(ctx, host)
	if save == nil {
		return nil
	}
	return DialogToolbar(
		Spacer(Grow(1)),
		save,
	)
}

// pageTitleRow is the first row of every page: the button that switches
// between the form and the text of the settings file.
func (d *SettingsDialog) pageTitleRow(ctx *w.Ctx, host Host) Node {
	openRaw := func() { d.OpenRaw(host) }
	return Row(Gap(ctx.Sizes.LooseGap), AlignItems(AlignCenter),
		Spacer(),
		If(!d.Raw, Button("Edit in settings.json", W(editBtnW), H(ctx.Sizes.Compact), OnClick(openRaw), Tooltip("Edit settings.json as text"))),
		If(d.Raw, Button("Back to the form", W(editBtnW), H(ctx.Sizes.Compact), OnClick(d.CloseRaw), Tooltip("Back to the settings form"))),
	)
}

// navItem is one page in the list: the open one is tinted and bold.
func (d *SettingsDialog) navItem(ctx *w.Ctx, entry page, open bool) Node {
	pick := func() { d.Cat, d.scroll.Y = entry.id, 0 }
	if open {
		return Row(H(ctx.Sizes.Row), PadX(ctx.Sizes.Gutter), AlignItems(AlignCenter), Control("button"), OnClick(pick), Bg(w.AccentSoft),
			Text(entry.label, Bold(), Color(w.AccentLine), Grow(1)),
		)
	}
	return Row(H(ctx.Sizes.Row), PadX(ctx.Sizes.Gutter), AlignItems(AlignCenter), Control("button"), OnClick(pick), HoverBg(w.Hover),
		Text(entry.label, Muted(), Grow(1)),
	)
}

// OpenPage shows the page with the given id at its top and clears the
// search, as a click on its entry in the list does.
func (d *SettingsDialog) OpenPage(id string) {
	d.Cat, d.Search = id, NewTextField("")
	d.scroll.Y = 0
}

// Searching reports whether a search text is typed.
func (d *SettingsDialog) Searching() bool { return strings.TrimSpace(d.Search.Text) != "" }

// saveButton writes the changes that were applied but not stored; it is lit
// while there are some. With auto-save on and nothing pending there is
// nothing to save and there is no button.
func (d *SettingsDialog) saveButton(ctx *w.Ctx, host Host) Node {
	save := func() { d.Save(host) }
	switch {
	case host.Unsaved():
		return PrimaryButton("Save", W(toolbarBtnW), H(ctx.Sizes.Compact), OnClick(save), Tooltip("Write the changes to settings.json"))
	case host.Settings().AutoSave:
		return nil
	}
	return Button("Save", W(toolbarBtnW), H(ctx.Sizes.Compact), OnClick(save), Tooltip("Nothing to save yet; changes are written when you click Save"))
}

// Save writes what is applied but not stored: the raw text as typed when
// that is what was held back, else the settings in effect.
func (d *SettingsDialog) Save(host Host) {
	if d.rawPending && d.Raw && len(d.Problems) == 0 && host.SettingsPath() != "" {
		if !d.writeText(host, host.SettingsPath(), d.RawText.Text) {
			return
		}
		d.rawPending = false
		host.Send(prefs.FileMarked{Saved: true})
		return
	}
	d.rawPending = false
	host.Send(prefs.Persist{})
}
