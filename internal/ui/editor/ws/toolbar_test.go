package ws

import (
	"fmt"
	"testing"

	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/request"
	w "github.com/gascoigne-ai/uitoolkit/core"
	. "github.com/gascoigne-ai/uitoolkit/view"
	"github.com/gascoigne-ai/uitoolkit/widget"
)

// The toolbar renders exactly what the reference view below builds, with
// and without the MCP pickers.
func TestMessagesToolbarTemplateMatchesTheGoView(t *testing.T) {
	world := newWorld(t, request.ProtocolWebSocket)
	tab := world.tab
	for _, mcp := range []bool{false, true} {
		tab.Tools, tab.Resources, tab.Prompts = nil, nil, nil
		if mcp {
			tab.Tools = []request.MCPTool{{Name: "a"}, {Name: "b"}}
			tab.Resources = []request.MCPResource{{URI: "file:///x"}}
			tab.Prompts = []request.MCPPrompt{{Name: "p"}}
		}
		goView := widget.Toolbar(GapOf(w.TightGapOf),
			Text(StateText(tab.State()), Small(), Muted()),
			Spacer(),
			widget.SegmentChip("Auto-reconnect", tab.Reconnect, HOf(w.CompactOf), OnClick(func() {})),
			If(len(tab.Tools) > 0, widget.Button(fmt.Sprintf("Tools (%d)", len(tab.Tools)), HOf(w.CompactOf), OnClick(func() {}), Tooltip("Pick a tool: the composer gets a call with its arguments filled in"))),
			If(len(tab.Resources) > 0, widget.Button(fmt.Sprintf("Resources (%d)", len(tab.Resources)), HOf(w.CompactOf), OnClick(func() {}), Tooltip("Pick a resource: the composer gets a read of it"))),
			If(len(tab.Prompts) > 0, widget.Button(fmt.Sprintf("Prompts (%d)", len(tab.Prompts)), HOf(w.CompactOf), OnClick(func() {}), Tooltip("Pick a prompt: the composer gets a request for it"))),
			widget.Button("Ping", HOf(w.CompactOf), OnClick(func() {}), Tooltip("Send a ping frame")),
			widget.Button("Clear", HOf(w.CompactOf), OnClick(func() {}), Tooltip("Empty the message log")),
		)
		tplView := world.pane.toolbar(world.ctx, tab)
		Layout(world.ctx, goView, 700, 36)
		Layout(world.ctx, tplView, 700, 36)
		if got, want := Dump(tplView), Dump(goView); got != want {
			t.Fatalf("mcp=%v\ntemplate:\n%s\nGo:\n%s", mcp, got, want)
		}
	}
}
