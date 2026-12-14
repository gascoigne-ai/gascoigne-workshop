package tabstrip

import (
	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/workspace/tabs"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/ui/sizes"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/ui/theme"
	w "github.com/gascoigne-ai/uitoolkit/core"
	"github.com/gascoigne-ai/uitoolkit/widget"

	// The view DSL is dot-imported so views read as a tree: Row(...), Text(...).
	. "github.com/gascoigne-ai/uitoolkit/view"
)

// tabSeparatorInset keeps the line between two tabs off the strip's
// edges, so the tabs read as one strip and not as boxes.
const tabSeparatorInset = 12

// tabItem is what the strip shows of one open request.
type tabItem struct {
	Badge  string  // the request's method or protocol
	Color  w.Token // the badge's color
	Name   string
	Dirty  bool
	Active bool
	Stripe w.Token // the color of the tab's collection
	// Separator is the line's inset before the tab; 0, no line (the first tab).
	Separator   int
	Press       func()
	MiddlePress func()
	DragOver    func()
	Menu        func(pointerX, pointerY int)
	Close       func()
}

// View is the strip of open requests, with a "+" for a new one.
func (c *Component) View(ctx *w.Ctx) Node {
	var items []tabItem
	for i, tab := range c.deps.Tabs.Tabs() {
		items = append(items, c.item(i, tab))
	}
	badgeW := sizes.BadgeSlot(ctx, sizes.TabBadgeW)
	closeTip := c.deps.Hints.Hint("Close tab", "close-tab")
	newTip := c.deps.Hints.Hint("New request", "new-request")
	tabView := func(_ int, tab tabItem) Node {
		return Row(When(tab.Active, widget.ActiveTab()), When(tab.Separator > 0, Separator(tab.Separator)), OnMiddleClick(tab.MiddlePress), OnRightClick(tab.Menu),
			Row(W(sizes.TabStripeW), AlignSelf(AlignStretch), When(tab.Stripe != "", Bg(tab.Stripe))),
			Row(PadL(sizes.TabLabelInset), Gap(ctx.Sizes.LooseGap), AlignItems(AlignBaseline), OnClick(tab.Press), OnDragOver(tab.DragOver),
				Text(tab.Badge, Small(), When(tab.Color != "", Color(tab.Color)), W(badgeW)),
				Text(tab.Name),
				Row(W(sizes.TabDirtyW), AlignSelf(AlignStretch),
					If(tab.Dirty, Text(DirtyMark, Color(w.AccentLine), Grow(1))),
				),
			),
			Row(W(sizes.TabCloseW), OnClick(tab.Close), Tooltip(closeTip),
				widget.Icon("cross", Grow(1)),
			),
		)
	}
	return Row(HOf(sizes.TabsOf), PadT(ctx.Sizes.TabGap), Bg(w.Frame), Control("tabstrip"), BorderB(w.Border),
		widget.HScroll(&c.scroll, Grow(1),
			For(items, tabView),
		),
		Row(W(sizes.NewTabW), OnClick(c.deps.Requests.NewRequest), Tooltip(newTip),
			widget.Icon("plus", Grow(1)),
		),
	)
}

// item is the view model of tab index: badge, name, dirty mark and handlers.
func (c *Component) item(index int, tab *tabs.Tab) tabItem {
	item := tabItem{
		Badge:       theme.RequestBadge(tab.Req.Protocol, tab.Req.Method),
		Color:       theme.MethodToken(tab.Req.Method),
		Name:        tab.Req.Name,
		Dirty:       c.deps.Marks.Dirty(tab),
		Active:      index == c.deps.Tabs.Active(),
		Stripe:      c.deps.Marks.Stripe(tab.Req),
		Press:       func() { c.press(index) },
		MiddlePress: func() { c.deps.Tabs.Update(tabs.DragBegin{Index: index}) },
		DragOver:    func() { c.deps.Tabs.Update(tabs.DragOver{Index: index}) },
		Menu:        func(pointerX, pointerY int) { c.deps.Menus.OpenTabMenu(pointerX, pointerY, index) },
		Close:       func() { c.deps.Tabs.Update(tabs.Close{Index: index}) },
	}
	if index > 0 {
		item.Separator = tabSeparatorInset
	}
	return item
}

// press activates tab index and starts dragging it, unless the strip
// overflows: a left drag then pans the strip, and the middle button reorders.
func (c *Component) press(index int) {
	c.deps.Tabs.Update(tabs.Activate{Index: index})
	if !c.scroll.Overflowing {
		c.deps.Tabs.Update(tabs.DragBegin{Index: index})
	}
}
