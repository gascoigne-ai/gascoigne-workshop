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

// tabItem is what the strip shows of one open request.
type tabItem struct {
	Badge string  // the request's method or protocol
	Color w.Token // the badge's color
	Name  string
	// Folder tells apart tabs with one name; "" for a name no other tab has.
	Folder string
	Tip    string
	// Tag is the initials of the tab's collection, "" for a request in none.
	Tag      string
	TagColor w.Token // the token the tag's text is drawn in
	Dirty    bool
	Active   bool
	Stripe   w.Token // the color of the tab's collection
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
	items := c.items()
	for i := 1; i < len(items); i++ {
		// the line between two tabs stays off the strip's edges, so the tabs
		// read as one strip and not as boxes
		items[i].Separator = ctx.Sizes.TabSepInset
	}
	badgeW := sizes.BadgeSlot(ctx, sizes.TabBadgeWOf(ctx.Sizes))
	closeTip := c.deps.Hints.Hint("Close tab", "close-tab")
	newTip := c.deps.Hints.Hint("New request", "new-request")
	tabView := func(_ int, tab tabItem) Node {
		return Row(When(tab.Active, widget.ActiveTab()), When(tab.Separator > 0, Separator(tab.Separator)), OnMiddleClick(tab.MiddlePress), OnRightClick(tab.Menu),
			Row(WOf(sizes.StripeWOf), AlignSelf(AlignStretch), When(tab.Stripe != "", Bg(tab.Stripe))),
			Row(PadLOf(w.LabelPadOf), Gap(ctx.Sizes.LooseGap), AlignItems(AlignBaseline), OnClick(tab.Press), OnDragOver(tab.DragOver), Tooltip(tab.Tip),
				If(tab.Tag != "", Text(tab.Tag, Small(), TextCenter(), Bg(tab.Stripe), Color(tab.TagColor), Control("pill"), W(sizes.CollectionTagW(ctx, tab.Tag)))),
				Text(tab.Badge, Small(), When(tab.Color != "", Color(tab.Color)), W(badgeW)),
				// siblings, not a row of their own: a nested row has no baseline
				Text(tab.Name, When(!tab.Active, Muted())),
				If(tab.Folder != "", Text("· "+tab.Folder, Muted())),
				Row(WOf(w.GutterOf), AlignSelf(AlignStretch),
					If(tab.Dirty, Text(DirtyMark, Color(w.AccentLine), Grow(1))),
				),
			),
			Row(WOf(w.CompactOf), OnClick(tab.Close), Tooltip(closeTip),
				widget.Icon("cross", Grow(1)),
			),
		)
	}
	return Row(HOf(sizes.TabsOf), PadT(ctx.Sizes.TabGap), Bg(w.Frame), Control("tabstrip"), BorderB(w.Border),
		widget.HScroll(&c.scroll, Grow(1),
			For(items, tabView),
		),
		Row(WOf(sizes.NewTabWOf), OnClick(c.deps.Requests.NewRequest), Tooltip(newTip),
			widget.Icon("plus", Grow(1)),
		),
	)
}

// items are the view models of the open tabs, in order. A tab whose name
// another one has too shows the folder that holds its request.
func (c *Component) items() []tabItem {
	open := c.deps.Tabs.Tabs()
	shared := sharedNames(open)
	items := make([]tabItem, 0, len(open))
	for i, tab := range open {
		item := c.item(i, tab)
		folders := c.deps.Marks.Folders(tab.Req)
		if shared[tab.Req.Name] && len(folders) > 0 {
			item.Folder = folders[len(folders)-1]
		}
		item.Tip = tooltip(tab.Req, folders)
		if len(folders) > 0 && item.Stripe != "" {
			item.Tag, item.TagColor = initials(folders[0]), theme.TextOnCollection(item.Stripe)
		}
		items = append(items, item)
	}
	return items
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
