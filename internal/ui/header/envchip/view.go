package envchip

import (
	"github.com/gascoigne-ai/gascoigne-workshop/internal/ui/sizes"
	. "github.com/gascoigne-ai/uitoolkit/view"
	// The view DSL is dot-imported so views read as a tree: Row(...), Text(...).
	w "github.com/gascoigne-ai/uitoolkit/core"
)

// View is the chip; clicking it opens the menu where the pointer is.
func (c *Component) View(ctx *w.Ctx) Node {
	openMenu := func(posX, posY int) { c.deps.Menus.Open(posX, posY, c.menu()) }
	return Row(PadX(ctx.Sizes.LabelPad), H(ctx.Sizes.Compact), MaxW(sizes.EnvMaxWOf(ctx.Sizes)), MinWOf(w.CompactOf), Shrink(), Bg(w.HeroText), Control("pill"), AlignItems(AlignCenter),
		OnClickAt(openMenu), Tooltip("Environment: variables that override the collection's"),
		Text(c.label(), Small(), Bold(), Ellipsis(), Grow(1), Color(w.Hero)),
	)
}
