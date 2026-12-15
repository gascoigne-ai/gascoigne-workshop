package window

import (
	"fmt"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/ui/sizes"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/ui/uitest"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/render"

	"github.com/gascoigne-ai/uitoolkit/core"
	"github.com/gascoigne-ai/uitoolkit/widget"
)

// Widths the URL bar is pinned at: the main column of the test window,
// and the narrowest one the sidebar divider allows.
const urlWideW = winW - sidebarW

// grpcMethod is the method the gRPC states call.
const grpcMethod = "grpc.health.v1.Health/Check"

// urlBarState is a named look of the URL bar and how to give the open
// tab that look.
type urlBarState struct {
	name  string
	setUp func(t *testing.T, app *Component, tab *reqTab)
}

// urlBarStates put the open tab in each look the URL bar has: one per
// protocol, the gRPC chip empty and streaming, an open connection, a
// request in flight and a URL with variables, which has a tooltip.
var urlBarStates = []urlBarState{
	{"rest-get", func(t *testing.T, app *Component, tab *reqTab) {
		tab.Req.Protocol, tab.Req.Method = "rest", "GET"
		app.pointTabAt(tab, "https://api.example.test/users")
	}},
	{"rest-post-vars", func(t *testing.T, app *Component, tab *reqTab) {
		tab.Req.Protocol, tab.Req.Method = "rest", "POST"
		app.pointTabAt(tab, "{{base}}/users/{{id}}")
	}},
	{"websocket", func(t *testing.T, app *Component, tab *reqTab) {
		tab.Req.Protocol = "websocket"
		app.pointTabAt(tab, "ws://127.0.0.1:1/")
	}},
	{"websocket-connected", func(t *testing.T, app *Component, tab *reqTab) {
		tab.Req.Protocol = "websocket"
		app.pointTabAt(tab, echoServer(t))
		app.toggleConnection(tab)
		t.Cleanup(func() { app.disconnect(tab) })
	}},
	{"sse", func(t *testing.T, app *Component, tab *reqTab) {
		tab.Req.Protocol = "sse"
		app.pointTabAt(tab, "http://127.0.0.1:1/events")
	}},
	{"mcp", func(t *testing.T, app *Component, tab *reqTab) {
		tab.Req.Protocol = "mcp"
		app.pointTabAt(tab, "http://127.0.0.1:1/mcp")
	}},
	{"grpc-no-method", func(t *testing.T, app *Component, tab *reqTab) {
		tab.Req.Protocol, tab.Req.Method = "grpc", ""
		app.pointTabAt(tab, "grpc://127.0.0.1:1")
	}},
	{"grpc-method", func(t *testing.T, app *Component, tab *reqTab) {
		tab.Req.Protocol, tab.Req.Method = "grpc", grpcMethod
		app.pointTabAt(tab, "grpc://127.0.0.1:1")
	}},
	{"grpc-stream", func(t *testing.T, app *Component, tab *reqTab) {
		tab.Req.Protocol, tab.Req.Method = "grpc", grpcMethod
		app.pointTabAt(tab, "grpc://127.0.0.1:1")
		app.editor.GRPC.ToggleStream(tab.Tab)
	}},
	{"sending", func(t *testing.T, app *Component, tab *reqTab) {
		tab.Req.Protocol, tab.Req.Method = "rest", "GET"
		app.pointTabAt(tab, silentServer(t))
		app.send(tab)
	}},
}

// Points of the URL bar in the test window: the protocol chip, the method
// chip and the Stream chip right of it (gRPC), and the URL field.
// Each point is the middle of its chip. The protocol and method controls are
// drop-downs as wide as their widest label ("REST"/"gRPC", "DELETE") plus the
// chevron, and the Stream chip as its own, at the default text size; a
// one-pixel divider follows each but the last.
const (
	protocolChipW = 77
	methodChipW   = 94
	streamChipW   = 65
)

var (
	protocolLeft  = sidebarW + uitest.Sizes.Gutter
	methodLeft    = protocolLeft + protocolChipW + 1
	protocolChipX = protocolLeft + protocolChipW/2
	methodChipX   = methodLeft + methodChipW/2
	streamChipX   = methodLeft + sizes.GRPCMethodWOf(uitest.Sizes) + 1 + streamChipW/2
)

const urlFieldX = 1100

// Every part of the URL bar says what it does on hover; the field tells
// what its variables resolve to.
func TestTheURLBarsPartsHaveTooltips(t *testing.T) {
	cases := []struct {
		name  string
		state string
		x     int
		tip   string
	}{
		{"protocol", "rest-get", protocolChipX, "Protocol: click to choose"},
		{"method", "rest-get", methodChipX, "Method: click to choose"},
		{"grpc method", "grpc-method", methodChipX, "Method: click to list the server's methods"},
		{"stream", "grpc-method", streamChipX, "Stream: keep the call open and show every message in the Messages pane"},
		{"send", "rest-get", sendX, "Send the request (Ctrl+Enter)"},
		{"cancel", "sending", sendX, "Cancel the running request"},
		{"connect", "websocket", sendX, "Open the connection (Ctrl+Enter)"},
		{"disconnect", "websocket-connected", sendX, "Close the connection (Ctrl+Enter)"},
		{"field", "rest-post-vars", urlFieldX, "Resolves to {{base}}/users/{{id}}\nNot defined: base, id"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a := testApp(t)
			t.Cleanup(a.WaitWrites)
			stateNamed(t, tc.state).setUp(t, a, a.cur())
			if got := tipAt(a, tc.x, urlBarY); got != tc.tip {
				t.Fatalf("tooltip %q, want %q", got, tc.tip)
			}
		})
	}
}

// silentServer takes requests and never answers them, so a request sent
// to it stays in flight until it is cancelled.
func silentServer(t *testing.T) string {
	t.Helper()
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, request *http.Request) {
		select {
		case <-request.Context().Done():
		case <-release:
		}
	}))
	t.Cleanup(srv.Close)
	t.Cleanup(func() { close(release) })
	return srv.URL
}

// stateNamed is the URL bar state called name.
func stateNamed(t *testing.T, name string) urlBarState {
	t.Helper()
	for _, state := range urlBarStates {
		if state.name == name {
			return state
		}
	}
	t.Fatalf("no URL bar state %q", name)
	return urlBarStates[0]
}

// Clicking a chip does its job: the protocol and the method open their lists
// (and change nothing until one is picked), Stream turns streaming on.
func TestClickingTheURLBarsChipsChangesTheRequest(t *testing.T) {
	cases := []struct {
		name  string
		state string
		x     int
		check func(a *Component, tab *reqTab) bool
	}{
		{"protocol", "rest-get", protocolChipX, func(a *Component, tab *reqTab) bool {
			return a.editor.URLBar.MenuOpen() && tab.Req.Protocol == "rest"
		}},
		{"method", "rest-get", methodChipX, func(a *Component, tab *reqTab) bool {
			return a.editor.URLBar.MenuOpen() && tab.Req.Method == "GET"
		}},
		{"stream", "grpc-method", streamChipX, func(a *Component, tab *reqTab) bool { return a.editor.GRPC.Streaming(tab.Tab) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a := testApp(t)
			t.Cleanup(a.WaitWrites)
			tab := a.cur()
			stateNamed(t, tc.state).setUp(t, a, tab)
			click(a, tc.x, urlBarY)
			if !tc.check(a, tab) {
				t.Fatalf("after the click: protocol %q, method %q, stream %v", tab.Req.Protocol, tab.Req.Method, a.editor.GRPC.Streaming(tab.Tab))
			}
		})
	}
}

// The button of the bar does what its label says: Send starts the
// request, Cancel stops it, Connect opens the connection.
func TestTheURLBarsButtonFollowsItsLabel(t *testing.T) {
	cases := []struct {
		name  string
		state string
		check func(a *Component, tab *reqTab) bool
	}{
		{"send", "rest-get", func(a *Component, tab *reqTab) bool { return a.sends.Sending(tab.Req) }},
		{"cancel", "sending", func(a *Component, tab *reqTab) bool { return !a.sends.Sending(tab.Req) }},
		{"connect", "websocket", func(a *Component, tab *reqTab) bool { return tab.Active() }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a := testApp(t)
			t.Cleanup(a.WaitWrites)
			tab := a.cur()
			stateNamed(t, tc.state).setUp(t, a, tab)
			click(a, sendX, urlBarY)
			if !tc.check(a, tab) {
				t.Fatalf("after the click: sending %v, connection active %v", a.sends.Sending(tab.Req), tab.Active())
			}
			a.cancelSend(tab)
			a.disconnect(tab)
		})
	}
}

// Typing into the URL field edits the request, which Dump does not show,
// and Enter sends it.
func TestTypingAURLEditsTheRequestAndEnterSendsIt(t *testing.T) {
	a := testApp(t)
	t.Cleanup(a.WaitWrites)
	tab := a.cur()
	stateNamed(t, "rest-get").setUp(t, a, tab)
	click(a, urlFieldX, urlBarY)
	a.typeText("/1")
	if tab.Req.URL != "https://api.example.test/users/1" {
		t.Fatalf("URL %q", tab.Req.URL)
	}
	a.Step(core.Input{Keys: []render.Key{render.KeyEnter}, Enter: true})
	if !a.sends.Sending(tab.Req) {
		t.Fatal("Enter in the URL field should send the request")
	}
	a.cancelSend(tab)
}

// The URL field edits the tab's URL, shows a placeholder while empty,
// colors its variables and sends on Enter: settings Dump does not print,
// read from the field's own widget.
func TestTheURLFieldIsWiredToTheTab(t *testing.T) {
	a := testApp(t)
	t.Cleanup(a.WaitWrites)
	tab := a.cur()
	field := findWidget(a.editor.URLBar.View(a.ctx), "*widget.fieldB")
	if field == nil {
		t.Fatal("the URL bar has no field")
	}
	settings := fmt.Sprintf("%+v", field.Behavior())
	for _, want := range []string{
		fmt.Sprintf("field:%p", a.editor.URLBar.Field(tab.Tab)),
		"placeholder:Enter URL ",
		"segments:0x",
		"onEnter:0x",
	} {
		if !strings.Contains(settings, want) {
			t.Errorf("the URL field lacks %q: %s", want, settings)
		}
	}
}

// Right-clicking the URL field opens the text menu.
func TestTheURLFieldHasTheTextMenu(t *testing.T) {
	a := testApp(t)
	t.Cleanup(a.WaitWrites)
	rightClick(a, urlFieldX, urlBarY)
	if widget.PopupMenu(a.ctx) == nil || menuLabels(a)[0] != "Undo" {
		t.Fatalf("menu = %v", widget.PopupMenu(a.ctx))
	}
}
