// Package systempage is the System page of the settings dialog: what the
// program runs on, the display and the GPU rendering, read-only, with a
// button that copies the report as text. The numbers are read when the page
// is built, so they are as fresh as the last redraw. The page was the
// user's request. The Ebitengine side comes in through the host, so
// tests need no display.
package systempage

import (
	"github.com/gascoigne-ai/gascoigne-workshop/internal/ui/sizes"
	w "github.com/gascoigne-ai/uitoolkit/core"
	"github.com/gascoigne-ai/uitoolkit/desktop/systeminfo"
	. "github.com/gascoigne-ai/uitoolkit/view"
	"github.com/gascoigne-ai/uitoolkit/widget"
)

// Host is what the page needs of the application.
type Host interface {
	// System is the report as it is now.
	System() systeminfo.Report
	// CopyText puts text on the clipboard.
	CopyText(text string)
}

// View is the page: a table of labelled values for each section of the
// report, then the button that copies it all as text.
func View(ctx *w.Ctx, host Host) Node {
	report := host.System()
	copyReport := func() { host.CopyText(report.Text()) }
	var labels []string
	for _, section := range report.Sections {
		for _, row := range section.Rows {
			labels = append(labels, row.Label)
		}
	}
	labelW := sizes.LabelColumnW(ctx, labels...)
	return Col(Gap(ctx.Sizes.LooseGap),
		For(report.Sections, func(_ int, section systeminfo.Section) Node {
			return Col(
				Caption(section.Title, H(ctx.Sizes.Label)),
				For(section.Rows, func(_ int, row systeminfo.Row) Node {
					return Row(H(ctx.Sizes.Row), Gap(ctx.Sizes.LooseGap),
						Text(row.Label, Small(), W(labelW), Color(w.Muted)),
						Text(row.Value, Small(), Ellipsis(), Grow(1)),
					)
				}),
			)
		}),
		Row(H(ctx.Sizes.Row), widget.Button("Copy report", MinW(sizes.ActionWOf(ctx.Sizes)), OnClick(copyReport))),
	)
}
