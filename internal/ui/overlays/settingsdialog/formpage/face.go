package formpage

import (
	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/settings"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/settings/form"
	w "github.com/gascoigne-ai/uitoolkit/core"
	. "github.com/gascoigne-ai/uitoolkit/view"
	. "github.com/gascoigne-ai/uitoolkit/widget"
)

// fontMinW is the least width the font drop-down keeps beside the stepper:
// it elides its name before it gives up more room (the toolkit has no
// wrapping, and a font that shrank to nothing could not be read).
const fontMinW = 120

// faceRow is one row for a font and its size: the title block of the font
// (its Reset icon, the description with the size's range), then the font
// drop-down, which grows, and the stepper with its own Reset icon. The icon's
// slot is reserved while the size is unchanged so the steppers of the faces
// line up and the font does not change width. A note of either setting shows
// under the line, the size's first.
func (p *Page) faceRow(ctx *w.Ctx, host Host, face form.Face) Node {
	font, size := form.SchemaRow(face.Font), form.SchemaRow(face.Size)
	fontControl := p.Fonts.Control(ctx, host, face.Role)
	sizeControl := p.stepControl(ctx, host, size)
	sizeChanged := settings.Changed(host.Settings(), size.Key)
	resetSize := func() { p.Reset(host, size.Key) }
	note := p.model.Note(size.Key)
	if note == "" {
		note = p.model.Note(font.Key)
	}
	view := settingView{
		Title:       font.Title,
		Changed:     settings.Changed(host.Settings(), font.Key),
		Reset:       func() { p.Reset(host, font.Key) },
		Description: Paragraph(form.FaceDescription(font, size)),
		Below: Row(Gap(ctx.Sizes.LooseGap), AlignItems(AlignCenter),
			Col(Grow(1), MinW(fontMinW),
				fontControl,
			),
			sizeControl,
			Row(W(ctx.Sizes.IconBtnW), H(ctx.Sizes.Compact), AlignItems(AlignCenter),
				If(sizeChanged, IconButton(Icon("undo", Grow(1)), W(ctx.Sizes.IconBtnW), H(ctx.Sizes.Compact), OnClick(resetSize),
					Tooltip("Changed from the default. Remove it from settings.json so the default applies"))),
			),
		),
		Note: note,
	}
	return view.row(ctx)
}
