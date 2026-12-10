// Package welcome is the dialog with the release notes of this version,
// shown the first time a version runs and again from the version in the
// status bar.
//
// Whether a version was welcomed is the application's to remember (it is
// part of the saved state), so the component only shows the dialog. The
// dialog itself belongs to the window, which holds one at a time: the
// component asks for it through Dialogs and keeps no state of its own.
package welcome

import (
	w "github.com/gascoigne-ai/uitoolkit/core"
	. "github.com/gascoigne-ai/uitoolkit/view"
	. "github.com/gascoigne-ai/uitoolkit/widget"
)

const (
	// welcomeW is wider than a message dialog: the notes are lines of prose.
	welcomeW = 560
	// welcomeCols is how many characters of a point fit a line beside its bullet.
	welcomeCols  = 64
	welcomeTitle = "Welcome to Gascoigne Workshop 0.1.0 beta"
	welcomeLead  = "The first beta. Here is what is in it and what to expect."
)

// Component is the welcome dialog. It keeps no scroll of its own: the
// message dialog scrolls the lead text and the notes together once it reaches
// its height limit, and a second scroll inside it showed two bars.
type Component struct {
	deps Deps
}

// New is the component; nothing is shown until Open.
func New(deps Deps) *Component { return &Component{deps: deps} }

// Open shows the release notes, scrolled to the top: each opening hands the
// window a new dialog state, whose scroll starts at zero.
func (c *Component) Open() {
	var closeDialog func()
	state := DialogState{Title: welcomeTitle, Body: welcomeLead, Buttons: []DialogButton{
		{Label: "Get started", Primary: true, Run: func() { closeDialog() }},
	}}
	closeDialog = c.deps.Dialogs.Open(state, c.content, welcomeW)
}

// content builds the notes between the lead text and the button: a heading
// and a bulleted list per section.
func (c *Component) content(ctx *w.Ctx) Node {
	looseGap := ctx.Sizes.LooseGap
	return Col(Gap(ctx.Sizes.Gutter),
		For(wrapped(welcomeNotes, welcomeCols), func(_ int, section welcomeSection) Node {
			return Col(Gap(ctx.Sizes.NearGap),
				Text(section.Title, Bold()),
				For(section.Items, func(_ int, item string) Node {
					return Row(Gap(looseGap), AlignItems(AlignStart),
						Icon("dot", Color(w.Muted), MarginT(looseGap)),
						Lines(item, w.Muted, Grow(1)),
					)
				}),
			)
		}),
	)
}
