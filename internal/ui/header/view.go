package header

import (
	"github.com/gascoigne-ai/gascoigne-workshop/internal/ui/sizes"
	w "github.com/gascoigne-ai/uitoolkit/core"
	"github.com/gascoigne-ai/uitoolkit/widget"

	// The view DSL is dot-imported so views read as a tree: Row(...), Text(...).
	. "github.com/gascoigne-ai/uitoolkit/view"
)

// View is the banner: the collection's name, the environment chip and the
// settings button.
func (c *Component) View(ctx *w.Ctx) Node {
	gutter := ctx.Sizes.Gutter
	return Row(HOf(sizes.HeaderOf), PadX(gutter), Bg(w.Hero), Control("hero"),
		Text(c.deps.Title.Title(), Bold(), Ellipsis(), Shrink(), MinWOf(sizes.TitleMinWOf), Color(w.HeroText)),
		Spacer(),
		c.chip.View(ctx),
		Spacer(W(gutter)),
		Row(WOf(sizes.HeaderOf), OnClick(c.deps.Settings.Toggle), Tooltip(c.deps.Hints.Hint("Settings", "settings")),
			widget.Icon("gear", Grow(1), Color(w.HeroMuted), HoverColor(w.HeroText)),
		),
	)
}
