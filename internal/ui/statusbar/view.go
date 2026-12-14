package statusbar

import (
	"github.com/gascoigne-ai/gascoigne-workshop/internal/ui/sizes"
	w "github.com/gascoigne-ai/uitoolkit/core"
	"github.com/gascoigne-ai/uitoolkit/widget"

	// The view DSL is dot-imported so views read as a tree: Row(...), Text(...).
	. "github.com/gascoigne-ai/uitoolkit/view"
)

// View is the bar for the frame: the status, the Log button and the version.
func (c *Component) View(ctx *w.Ctx) Node {
	gutter := ctx.Sizes.Gutter
	return Row(HOf(sizes.StatusBarOf), PadX(gutter), Gap(gutter), Bg(w.Frame), Control("statusbar"), BorderT(w.Border),
		Text(c.deps.Status.Status(), Small(), Muted(), Ellipsis(), Grow(1)),
		widget.Button("Log", W(ctx.Sizes.WordBtnW), H(ctx.Sizes.Slim), OnClick(c.deps.Log.Open), Tooltip("Show the log of calls")),
		Row(OnClick(c.deps.Welcome.OpenWelcome), Tooltip("What is in this version"),
			Text(c.deps.Version, Small(), Muted()),
		),
	)
}
