package formpage

import (
	"fmt"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/settings/prefs"
	"strings"

	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/request/severity"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/settings"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/settings/form"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/ui/sizes"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/ui/theme"
	w "github.com/gascoigne-ai/uitoolkit/core"
	. "github.com/gascoigne-ai/uitoolkit/view"
	. "github.com/gascoigne-ai/uitoolkit/widget"
)

// settingControl draws the control of one setting.
type settingControl func(ctx *w.Ctx, page *Page, host Host, field settings.Field) Node

// settingControls are the settings whose control is not the plain one for
// their kind. Everything else is a row of chips (an enum), On / Off (a
// boolean) or a text field (text and numbers).
var settingControls = map[string]settingControl{
	"smallFontSize": stepControlOf,
	"theme": func(ctx *w.Ctx, page *Page, host Host, _ settings.Field) Node {
		return page.themeChips(ctx, host)
	},
	"corners": func(ctx *w.Ctx, page *Page, host Host, field settings.Field) Node {
		return page.enumChips(ctx, host, field, labelsOf(theme.CornerChoices, cornerLabel))
	},
	"contrast": func(ctx *w.Ctx, page *Page, host Host, field settings.Field) Node {
		return page.enumChips(ctx, host, field, labelsOf(theme.ContrastChoices, contrastLabel))
	},
	"layout": func(ctx *w.Ctx, page *Page, host Host, field settings.Field) Node {
		return page.enumChips(ctx, host, field, labelsOf(settings.LayoutChoices, layoutLabel))
	},
	"responseView": func(ctx *w.Ctx, page *Page, host Host, field settings.Field) Node {
		return page.enumChips(ctx, host, field, nil)
	},
	"uiScale": func(ctx *w.Ctx, page *Page, host Host, _ settings.Field) Node {
		return page.scaleControl(ctx, host)
	},
}

// stepControlOf is the control of a size: a number field with a stepper.
func stepControlOf(ctx *w.Ctx, page *Page, host Host, field settings.Field) Node {
	return page.stepControl(ctx, host, field)
}

func cornerLabel(cornerChoice theme.CornerChoice) (string, string) {
	return cornerChoice.ID, cornerChoice.Label
}
func contrastLabel(contrastChoice theme.ContrastChoice) (string, string) {
	return contrastChoice.ID, contrastChoice.Label
}
func layoutLabel(layoutChoice settings.LayoutChoice) (string, string) {
	return layoutChoice.ID, layoutChoice.Label
}

// labelsOf maps ids to the labels a table of choices gives them.
func labelsOf[T any](choices []T, pick func(T) (id, label string)) map[string]string {
	labels := map[string]string{}
	for _, choice := range choices {
		id, label := pick(choice)
		labels[id] = label
	}
	return labels
}

// capitalized is id with a capital first letter, the label of a value
// that has no better one.
func capitalized(id string) string {
	if id == "" {
		return id
	}
	return strings.ToUpper(id[:1]) + id[1:]
}

// Widths of the controls of a setting row, by role.
const (
	scaleShownW = 40  // the percent beside the interface scale slider
	openPageW   = 120 // the button from a search result to its page
	chooseFileW = 150 // the Choose file button of an empty file setting
	folderIconW = 16  // the folder icon in that button
	stepFieldW  = 56  // the number between the minus and plus buttons of a stepped setting
)

// chip is one value of a segmented choice: gold when selected.
type chip struct {
	Label    string
	Selected bool
	Pick     func()
}

// choice is one chip of a segmented choice.
func choice(host Host, label string, selected bool, edit func(*settings.Settings)) chip {
	pick := func() { host.Send(prefs.Change{Edit: edit}) }
	return chip{Label: label, Selected: selected, Pick: pick}
}

// setKey is the edit that sets key to value; a refusal is shown as a toast,
// not dropped.
func setKey(host Host, key string, value settings.Value) func(*settings.Settings) {
	return func(edited *settings.Settings) {
		if err := settings.Set(edited, key, value); err != nil {
			host.Send(prefs.Toast{Text: "Could not change the setting: " + err.Error(), Level: severity.Error})
		}
	}
}

// resetKey puts the default back for key; a refusal is shown as a toast.
func resetKey(host Host, edited *settings.Settings, key string) {
	if err := settings.Reset(edited, key); err != nil {
		host.Send(prefs.Toast{Text: "Could not reset the setting: " + err.Error(), Level: severity.Error})
	}
}

// chipRow is a row of chips. Under the title the chips share the row's width;
// beside it each is as wide as its label, since an equal share cut the longer
// labels ("Side by...") while the shorter ones had room to spare.
func chipRow(ctx *w.Ctx, chips []chip, place form.Place) Node {
	share := 1
	if place == form.PlaceRight {
		share = 0
	}
	return Row(H(ctx.Sizes.Row), Gap(ctx.Sizes.TightGap),
		For(chips, func(_ int, chip chip) Node {
			return SegmentChip(chip.Label, chip.Selected, Grow(float64(share)), OnClick(chip.Pick))
		}),
	)
}

// enumChips is a row of chips, one per allowed value; the current one is lit.
func (p *Page) enumChips(ctx *w.Ctx, host Host, field settings.Field, labels map[string]string) Node {
	value, _ := settings.Get(host.Settings(), field.Key)
	text, _ := value.(settings.Text)
	current := string(text)
	if field.Key == "corners" {
		current = theme.CornerIDOf(current)
	}
	chips := make([]chip, 0, len(field.Allowed))
	for _, id := range field.Allowed {
		label := labels[id]
		if label == "" {
			label = capitalized(id)
		}
		edit := setKey(host, field.Key, settings.Text(id))
		chips = append(chips, choice(host, label, id == current, edit))
	}
	return chipRow(ctx, chips, form.PlaceOf(field))
}

func (p *Page) themeChips(ctx *w.Ctx, host Host) Node {
	current := host.Settings().Theme
	themes := theme.AllThemeChoices()
	chips := make([]chip, 0, len(themes))
	for _, theme := range themes {
		edit := func(edited *settings.Settings) { edited.Theme = theme.ID }
		chips = append(chips, choice(host, theme.Label, theme.ID == current, edit))
	}
	return chipRow(ctx, chips, form.PlaceBelow)
}

func (p *Page) scaleControl(ctx *w.Ctx, host Host) Node {
	percent := int(host.Settings().UIScale()*100 + 0.5)
	slide := func(percent int) { host.Send(prefs.ScaleLive{Percent: percent}) } // live: the UI resizes while dragging
	slideEnd := func(int) { host.Send(prefs.Save{}) }
	shown := fmt.Sprintf("%d%%", p.scale.Shown(percent))
	return Row(H(ctx.Sizes.Row), Gap(ctx.Sizes.LooseGap),
		Slider(&p.scale, settings.ScaleSliderMin, settings.ScaleSliderMax, settings.ScaleSliderStep, percent,
			SliderMid(settings.DefaultUIScalePct), OnSlide(slide), OnSlideEnd(slideEnd)),
		Text(shown, W(sizes.SliderValueWOf(ctx.Sizes)), Color(w.Muted)),
	)
}

// boolSwitch is the toggle of a true-or-false setting.
func (p *Page) boolSwitch(host Host, field settings.Field) Node {
	value, _ := settings.Get(host.Settings(), field.Key)
	on, _ := value.(settings.Flag)
	flip := func() { host.Send(prefs.Change{Edit: setKey(host, field.Key, settings.Flag(!on))}) }
	return Switch(bool(on), OnChange(flip))
}

// Input is the text field of a text or number setting, filled from the
// setting the first time it is needed.
func (p *Page) Input(host Host, key string) *TextField {
	if input, ok := p.inputs[key]; ok {
		return input
	}
	if p.inputs == nil {
		p.inputs = map[string]*TextField{}
	}
	input := new(TextField)
	*input = NewTextField(form.TextOf(host.Settings(), key))
	p.inputs[key] = input
	return input
}

// Edited applies the text typed into the field of key. A number that is not
// whole or outside its range is refused and explained under the row.
func (p *Page) Edited(host Host, key string) {
	p.update(host, form.Typed{Key: key, Text: p.Input(host, key).Text})
}

// Note is why the value typed for key was refused, "" when it was not.
func (p *Page) Note(key string) string { return p.model.Note(key) }

// update runs msg through the form model and carries out what it asks.
func (p *Page) update(host Host, msg form.Msg) {
	model, effects := form.Update(p.model, host.Settings(), msg)
	p.model = model
	for _, effect := range effects {
		p.carryOut(host, effect)
	}
}

func (p *Page) carryOut(host Host, effect form.Effect) {
	switch effect := effect.(type) {
	case form.Apply:
		host.Send(prefs.Change{Edit: setKey(host, effect.Key, effect.Value)})
	case form.Restore:
		host.Send(prefs.Change{Edit: func(current *settings.Settings) { resetKey(host, current, effect.Key) }})
	case form.Fill:
		*p.Input(host, effect.Key) = NewTextField(effect.Text)
	case form.ForgetTexts:
		p.inputs = nil
	case form.ApplyFonts:
		p.Fonts.Apply(host)
	case form.AskFile:
		host.Send(prefs.PickFile{Title: effect.Title, Done: func(path string) { p.update(host, form.Picked{Key: effect.Key, Path: path}) }})
	}
}

// textControl is the field of a text or number setting.
func (p *Page) textControl(ctx *w.Ctx, host Host, field settings.Field) Node {
	input := p.Input(host, field.Key)
	edited := func() { p.Edited(host, field.Key) }
	return Field(input, H(ctx.Sizes.Row), Bg(w.Sunken), Placeholder("Default"), OnChange(edited), TextMenu(input))
}

// stepControl is the control of a whole-number setting that is changed in
// small steps: a minus button, the number as a field and a plus button. A
// step starts from the setting, not from the text, so it recovers from an
// entry that was refused; at the end of the range it does nothing.
func (p *Page) stepControl(ctx *w.Ctx, host Host, field settings.Field) Node {
	input := p.Input(host, field.Key)
	edited := func() { p.Edited(host, field.Key) }
	less := func() { p.Step(host, field, -1) }
	more := func() { p.Step(host, field, 1) }
	return Row(H(ctx.Sizes.Row), Gap(ctx.Sizes.TightGap), AlignItems(AlignCenter),
		Button("-", W(ctx.Sizes.IconBtnW), H(ctx.Sizes.Compact), OnClick(less), Tooltip("Smaller")),
		Field(input, W(sizes.StepFieldWOf(ctx.Sizes)), H(ctx.Sizes.Row), Bg(w.Sunken), OnChange(edited), TextMenu(input)),
		Button("+", W(ctx.Sizes.IconBtnW), H(ctx.Sizes.Compact), OnClick(more), Tooltip("Larger")),
	)
}

// Step moves the number setting of field by delta, within its range, and
// refreshes its field; at an end of the range nothing happens.
func (p *Page) Step(host Host, field settings.Field, delta int) {
	p.update(host, form.Stepped{Key: field.Key, Delta: delta})
}

// Reset puts the default back for key and drops it from the file.
func (p *Page) Reset(host Host, key string) { p.update(host, form.Reset{Key: key}) }

// Forget drops the typed text and the notes, so the fields are rebuilt from
// the settings in effect.
func (p *Page) Forget() { p.model, p.inputs = form.Model{}, nil }

// settingRow is one setting: the title block (the title with a reset icon
// when it differs from the default, the description under it) and its
// control, beside the block or under it as form.PlaceOf says. A refused
// value is explained under the whole row.
func (p *Page) settingRow(ctx *w.Ctx, host Host, field settings.Field) Node {
	var control Node
	switch custom, ok := settingControls[field.Key]; {
	case ok:
		control = custom(ctx, p, host, field)
	case field.Kind == settings.Enum:
		control = p.enumChips(ctx, host, field, nil)
	case field.Kind == settings.Bool:
		control = p.boolSwitch(host, field)
	case field.Kind == settings.Shortcuts || field.Kind == settings.Colors:
		control = p.openPageButton(ctx, host, field)
	case field.Kind == settings.File:
		control = p.fileControl(ctx, host, field)
	default:
		control = p.textControl(ctx, host, field)
	}
	view := settingView{
		Title:       field.Title,
		Changed:     settings.Changed(host.Settings(), field.Key),
		Reset:       func() { p.Reset(host, field.Key) },
		Description: Paragraph(field.Description),
		Note:        p.model.Note(field.Key),
	}
	if form.PlaceOf(field) == form.PlaceRight {
		view.Side = control
	} else {
		view.Below = control
	}
	return view.row(ctx)
}

// settingView is what the row of a setting shows: a setting of the schema
// (settingRow) or a font with its size (faceRow).
type settingView struct {
	Title       string
	Changed     bool // differs from the default: the reset icon
	Reset       func()
	Description Node   // wraps to the room the control leaves
	Side        Node   // the control beside the title block, nil when it is below
	Below       Node   // the control under the title block, nil when it is beside
	Note        string // why the typed value was refused, "" when it was not
}

// row is the setting's row: the title with the reset icon and the
// description beside the control or over it, then the note.
func (view settingView) row(ctx *w.Ctx) Node {
	return Col(PadY(ctx.Sizes.LooseGap), Gap(ctx.Sizes.TightGap), BorderB(w.BorderSoft),
		Row(Gap(ctx.Sizes.LooseGap), AlignItems(AlignCenter),
			Col(Grow(1),
				Row(H(ctx.Sizes.Row), Gap(ctx.Sizes.TightGap), AlignItems(AlignCenter),
					Text(view.Title, Bold()),
					If(view.Changed, IconButton(Icon("undo", Grow(1)), W(ctx.Sizes.IconBtnW), H(ctx.Sizes.Compact), OnClick(view.Reset),
						Tooltip("Changed from the default. Remove it from settings.json so the default applies"))),
				),
				view.Description,
			),
			If(view.Side != nil, view.Side),
		),
		If(view.Below != nil, view.Below),
		If(view.Note != "", Note(view.Note, w.Error)),
	)
}

// openPageButton leads from a search result to the page that edits the
// setting, which is a table and not a single control.
func (p *Page) openPageButton(ctx *w.Ctx, host Host, field settings.Field) Node {
	page := "colors"
	if field.Kind == settings.Shortcuts {
		page = "shortcuts"
	}
	open := func() { host.OpenPage(page) }
	return Row(H(ctx.Sizes.Row),
		Button("Open "+strings.ToLower(field.Category), MinW(sizes.ActionWOf(ctx.Sizes)), OnClick(open)),
	)
}

// View is the settings of one category, or, while a search text is typed,
// those of every category that match it.
func (p *Page) View(ctx *w.Ctx, host Host, category, query string) Node {
	searching := strings.TrimSpace(query) != ""
	var rows []Node
	last := ""
	for _, field := range settings.Schema {
		face, isFont := form.FaceOfFont(field.Key)
		if field.Hidden || form.IsFaceSize(field.Key) || !form.Lists(field, face, isFont, query) || (!searching && field.Category != category) {
			continue
		}
		if searching && field.Category != last {
			last = field.Category
			rows = append(rows, Col(PadT(ctx.Sizes.LooseGap),
				Row(H(ctx.Sizes.Label), BorderB(w.BorderSoft), AlignItems(AlignCenter),
					Caption(field.Category),
				),
			))
		}
		if isFont {
			rows = append(rows, p.faceRow(ctx, host, face))
			continue
		}
		rows = append(rows, p.settingRow(ctx, host, field))
	}
	if len(rows) == 0 {
		return Text("No settings match", Muted())
	}
	// a search lists captions between the rows, so the page walks built nodes
	return Col(
		For(rows, func(_ int, row Node) Node { return row }),
	)
}

// fileControl is the control of a file setting. With no file it is one
// button, a folder icon and "Choose file", since an empty field has nothing
// to show; with a file it is a field with the path and a folder button inside
// it at the right, which chooses another.
func (p *Page) fileControl(ctx *w.Ctx, host Host, field settings.Field) Node {
	input := p.Input(host, field.Key)
	choose := func() { p.ChooseFile(host, field.Key) }
	if strings.TrimSpace(input.Text) == "" && !input.Focused {
		// with no file there is no field, only a button
		return Row(H(ctx.Sizes.Row),
			Row(W(sizes.FileButtonW(ctx, "Choose file")), H(ctx.Sizes.Row), Bg(w.Sunken), Control("button"), Lighten(), PadX(ctx.Sizes.LabelPad), Gap(ctx.Sizes.LooseGap), AlignItems(AlignCenter),
				OnClick(choose), Tooltip("Choose the file"),
				Icon("folder", W(sizes.IconWOf(ctx.Sizes))),
				Text("Choose file", Grow(1), Color(w.ChipText)),
			),
			Spacer(),
		)
	}
	edited := func() { p.Edited(host, field.Key) }
	return Row(H(ctx.Sizes.Row), Bg(w.Sunken), Control("field"), AlignItems(AlignCenter),
		Field(input, H(ctx.Sizes.Row), Grow(1), Placeholder("No file"), OnChange(edited), TextMenu(input)),
		IconButton(Icon("folder", Grow(1)), W(ctx.Sizes.IconBtnW), H(ctx.Sizes.Compact), OnClick(choose), Tooltip("Choose another file")),
	)
}

// ChooseFile asks for a file for the setting key and puts its path in the
// setting.
func (p *Page) ChooseFile(host Host, key string) { p.update(host, form.Choose{Key: key}) }
