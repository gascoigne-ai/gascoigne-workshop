package mcp

import (
	"encoding/json"
	"strings"

	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/send/mcpexplorer"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/workspace/tabs"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/ui/sizes"
	w "github.com/gascoigne-ai/uitoolkit/core"
	. "github.com/gascoigne-ai/uitoolkit/view"
	"github.com/gascoigne-ai/uitoolkit/widget"
)

// resultLines are the lines of an answer: indented JSON, or the plain
// message of an error the server sent.
func (c *Component) resultLines(state mcpexplorer.State) []widget.Line {
	if !json.Valid([]byte(state.Result)) {
		return c.deps.Looks.RawLines([]byte(state.Result))
	}
	return c.deps.Looks.CodeLines([]byte(state.Result))
}

// View is the MCP explorer: what the server says about itself, the lists it
// offers on the left and the open entry with its form and its answer on the
// right.
func (c *Component) View(ctx *w.Ctx, tab *tabs.Tab) Node {
	made := c.state(tab)
	return Col(Grow(1),
		c.header(ctx, tab),
		Row(Grow(1),
			c.list(ctx, tab, made),
			c.detail(ctx, tab, made),
		),
	)
}

// header is the header of the explorer of tab: the connection state until
// the server answered initialize, then what it said about itself. The
// capabilities and the instructions are left out when there are none.
func (c *Component) header(ctx *w.Ctx, tab *tabs.Tab) Node {
	gutter, looseGap := ctx.Sizes.Gutter, ctx.Sizes.LooseGap
	server := tab.Server
	if server == nil {
		state := c.deps.Looks.StateText(tab.State())
		return Row(H(ctx.Sizes.Row+gutter), PadX(gutter), AlignItems(AlignCenter), BorderB(w.Border),
			Text(state+": connect to see what the server offers", Muted()),
		)
	}
	offers := strings.Join(server.Capabilities, " · ")
	return Col(PadX(gutter), PadY(looseGap), Gap(ctx.Sizes.NearGap), BorderB(w.Border),
		Row(Gap(looseGap), AlignItems(AlignBaseline),
			Text(server.Name+" "+server.Version, Bold()),
			Text("protocol "+server.Protocol, Small(), Muted()),
		),
		If(offers != "", Text("Offers: "+offers, Small(), Muted())),
		If(server.Instructions != "", Lines(server.Instructions, w.Muted)),
	)
}

// list is the strip of lists and the entries of the shown one.
func (c *Component) list(ctx *w.Ctx, tab *tabs.Tab, made *state) Node {
	shown := made.explorer
	items := []widget.TabItem{{Label: "Tools", Badge: len(tab.Tools)}, {Label: "Resources", Badge: len(tab.Resources)}, {Label: "Prompts", Badge: len(tab.Prompts)}}
	entries := mcpexplorer.Entries(shown.Kind, tab.Tools, tab.Resources, tab.Prompts)
	gutter := ctx.Sizes.Gutter
	entryRow := func(index int, entry mcpexplorer.Entry) Node {
		return widget.ListRow(index == shown.Selected, PadX(gutter), PadY(ctx.Sizes.TightGap), OnClick(func() { c.Open(tab, index) }),
			Col(Grow(1),
				Text(entry.Title, Ellipsis()),
				If(entry.Detail != "", Text(entry.Detail, Small(), Muted(), Ellipsis())),
			),
		)
	}
	return Col(W(listW), BorderR(w.Border),
		widget.TabBar(
			widget.Tabs(items, int(shown.Kind), OnSelect(func(index int) { c.Choose(tab, mcpexplorer.Kind(index)) })),
		),
		widget.Scroll(&made.list, Grow(1),
			If(len(entries) == 0, Col(Pad(gutter),
				Text("Nothing announced", Small(), Muted()),
			)),
			For(entries, entryRow),
		),
	)
}

// listW is the width of the list next to the open entry.
const listW = 260

// detail is the open entry: its form, the button that sends it and the
// answer.
func (c *Component) detail(ctx *w.Ctx, tab *tabs.Tab, made *state) Node {
	shown := made.explorer
	entries := mcpexplorer.Entries(shown.Kind, tab.Tools, tab.Resources, tab.Prompts)
	gutter := ctx.Sizes.Gutter
	if shown.Selected == mcpexplorer.None || shown.Selected >= len(entries) {
		return Col(Grow(1), Pad(gutter),
			Text("Pick a tool, a resource or a prompt", Muted()),
		)
	}
	title := entries[shown.Selected].Title
	form := c.formNode(ctx, tab, made) // nil for a resource
	var result Node                    // the last answer, nil before one came
	if shown.Result != "" {
		result = c.resultNode(ctx, made)
	}
	return widget.Scroll(&made.detail, Grow(1), Pad(gutter), Gap(sizes.DetailGap),
		Text(title, Bold()),
		If(form != nil, form),
		// a resource has no form; the empty column keeps the gap a form takes
		If(form == nil, Col()),
		Row(Gap(ctx.Sizes.LooseGap), AlignItems(AlignCenter),
			widget.PrimaryButton(callLabel(shown), H(ctx.Sizes.Row), PadX(gutter), OnClick(func() { c.Call(tab) }),
				Tooltip("Send it to the server (Enter in a field)")),
			If(tab.Session() == nil, Text("Connect first", Small(), Muted())),
			If(shown.IsCalling(), Text("Waiting for the server...", Small(), Muted())),
		),
		If(result != nil, result),
	)
}

// formNode is the argument form of the open entry, nil for a resource.
func (c *Component) formNode(ctx *w.Ctx, tab *tabs.Tab, made *state) Node {
	if made.form == nil {
		return nil
	}
	return made.form.View(ctx, submit(func() { c.Call(tab) }))
}

// callLabel is the caption of the send button of the open entry.
func callLabel(shown mcpexplorer.State) string {
	if shown.Kind == mcpexplorer.Resources {
		return "Read"
	}
	return "Call"
}

// resultNode is the last answer, headed by whether it succeeded.
func (c *Component) resultNode(ctx *w.Ctx, made *state) Node {
	heading, color := "Result", w.OK
	if made.explorer.IsFailed() {
		heading, color = "Error", w.Error
	}
	return Col(Gap(ctx.Sizes.NearGap),
		Text(heading, Small(), Bold(), Color(color)),
		widget.Code(&made.result, H(resultH), Bg(w.Sunken)),
	)
}

// resultH is the height of the answer's view.
const resultH = 240

// submit is what Enter in a field of a form does, as the form's host.
type submit func()

// Submit runs the function.
func (run submit) Submit() { run() }

// command is the command the open entry sends, or the error that says which
// value of its form is wrong.
func command(tab *tabs.Tab, made *state) (string, error) {
	if made.explorer.Kind == mcpexplorer.Resources {
		return "read " + tab.Resources[made.explorer.Selected].URI, nil
	}
	arguments, err := made.form.Arguments()
	if err != nil {
		return "", err
	}
	verb := "call "
	if made.explorer.Kind == mcpexplorer.Prompts {
		verb = "prompt "
	}
	return verb + made.form.Tool.Name + " " + arguments, nil
}
