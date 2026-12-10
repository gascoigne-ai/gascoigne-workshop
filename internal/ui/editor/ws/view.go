package ws

import (
	"fmt"

	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/workspace/tabs"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/ui/sizes"
	w "github.com/gascoigne-ai/uitoolkit/core"
	. "github.com/gascoigne-ai/uitoolkit/view"
	"github.com/gascoigne-ai/uitoolkit/widget"
)

// stateTexts is what the connection bar says in each state, indexed by
// tabs.ConnState: a small dense enum, so an array that a test walks.
var stateTexts = [...]string{
	tabs.ConnIdle:       "Not connected",
	tabs.ConnConnecting: "Connecting...",
	tabs.ConnOpen:       "Connected",
	tabs.ConnClosing:    "Connected",
	tabs.ConnRetrying:   "Not connected",
}

// StateText is what the connection bar says in state.
func StateText(state tabs.ConnState) string { return stateTexts[state] }

// View is the log of tab with its toolbar and the composer. The response
// side's scroll is not taken: the log scrolls itself.
func (c *Component) View(ctx *w.Ctx, tab *tabs.Tab) Node {
	state := c.state(tab)
	composer := c.deps.Composers.Composer(tab)
	gutter, looseGap, tightGap := ctx.Sizes.Gutter, ctx.Sizes.LooseGap, ctx.Sizes.TightGap
	send := func() { c.SendMessage(tab) }
	return Col(Grow(1),
		// same top inset as the request pane, so first rows line up
		Spacer(H(gutter)),
		c.toolbar(ctx, tab),
		widget.Code(&state.log, Grow(1), Bg(w.Sunken)),
		// an event stream only receives, so it has no composer
		If(composer.Shown, Row(H(ctx.Sizes.Row+2*looseGap), PadX(gutter), PadY(looseGap), Gap(tightGap), BorderT(w.Border),
			widget.Field(&state.composer, Grow(1), widget.Placeholder(composer.HintFor(tab.Session() != nil)), widget.OnEnter(send),
				widget.TextMenu(&state.composer)),
			If(composer.FormatsJSON, widget.Button("{ }", MinW(sizes.FormatMsgMinW), OnClick(func() { c.formatMessage(tab) }),
				Tooltip("Make the message one line of JSON, or say where it is not JSON"))),
			widget.PrimaryButton("Send", MinW(sizes.SendMsgMinW), OnClick(send), Tooltip("Send the message (Enter)")),
		)),
	)
}

// toolbar is the bar above the message log: the connection state, the
// auto-reconnect chip, the pickers an MCP server enabled, Ping and Clear.
func (c *Component) toolbar(ctx *w.Ctx, tab *tabs.Tab) Node {
	pick := func(menu func(*tabs.Tab) []widget.MenuItem) func() {
		return func() { c.deps.Window.Open(ctx.In.X, ctx.In.Y, menu(tab)) }
	}
	compactH := ctx.Sizes.Compact
	return Row(H(ctx.Sizes.Row+ctx.Sizes.LooseGap), PadX(ctx.Sizes.Gutter), Gap(ctx.Sizes.TightGap), AlignItems(AlignCenter), BorderB(w.Border),
		Text(StateText(tab.State()), Small(), Muted()),
		Spacer(),
		widget.SegmentChip("Auto-reconnect", tab.Reconnect, W(sizes.ReconnectChipW), H(compactH), OnClick(func() { tab.Reconnect = !tab.Reconnect })),
		If(len(tab.Tools) > 0, widget.Button(fmt.Sprintf("Tools (%d)", len(tab.Tools)), MinW(sizes.ToolsBtnMinW), H(compactH), OnClick(pick(c.toolMenu)),
			Tooltip("Pick a tool: the composer gets a call with its arguments filled in"))),
		If(len(tab.Resources) > 0, widget.Button(fmt.Sprintf("Resources (%d)", len(tab.Resources)), MinW(sizes.ResourcesMinW), H(compactH), OnClick(pick(c.resourceMenu)),
			Tooltip("Pick a resource: the composer gets a read of it"))),
		If(len(tab.Prompts) > 0, widget.Button(fmt.Sprintf("Prompts (%d)", len(tab.Prompts)), MinW(sizes.PromptsBtnMinW), H(compactH), OnClick(pick(c.promptMenu)),
			Tooltip("Pick a prompt: the composer gets a request for it"))),
		widget.Button("Ping", MinW(sizes.SmallBtnMinW), H(compactH), OnClick(func() { c.Ping(tab) }), Tooltip("Send a ping frame")),
		widget.Button("Clear", MinW(sizes.SmallBtnMinW), H(compactH), OnClick(func() { c.Clear(tab) }), Tooltip("Empty the message log")),
	)
}
