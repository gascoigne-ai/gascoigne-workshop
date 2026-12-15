package urlbar

import (
	"context"
	ebitenrender "github.com/gascoigne-ai/uitoolkit/backend/ebiten"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/render"

	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/request"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/settings"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/workspace/tabs"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/ui/sizes"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/ui/theme"
	"github.com/gascoigne-ai/uitoolkit/core"
	. "github.com/gascoigne-ai/uitoolkit/view"
	"github.com/gascoigne-ai/uitoolkit/widget"
)

// Widths the bar is pinned at: the main column of a 1280px window with the
// default sidebar, and the narrowest the dividers allow.
const (
	wideW   = 1020
	narrowW = 420
)

// grpcMethod is the method the gRPC states call.
const grpcMethod = "grpc.health.v1.Health/Check"

// fakeSession is an open connection that does nothing.
type fakeSession struct{}

func (fakeSession) Events() <-chan request.Event                { return nil }
func (fakeSession) Send(ctx context.Context, text string) error { return nil }
func (fakeSession) Ping(ctx context.Context) error              { return nil }
func (fakeSession) Close(ctx context.Context) error             { return nil }

// fake is every dependency of the bar at once: a real tab list, and a
// record of what the bar asked of the host.
type fake struct {
	set       *tabs.Set
	sending   map[*tabs.Tab]bool
	streaming map[*tabs.Tab]bool
	asked     []string // what the bar asked for, in order
	confirms  []string // the titles of the questions it asked
	confirmed func()   // what a yes to the last question does
}

func (fake *fake) Confirm(title, body, okLabel string, onOK func()) {
	fake.confirms, fake.confirmed = append(fake.confirms, title), onOK
}

func (fake *fake) Current() *tabs.Tab { return fake.set.Current() }
func (fake *fake) IsOpen(tab *tabs.Tab) bool {
	for _, open := range fake.set.Tabs() {
		if open == tab {
			return true
		}
	}
	return false
}
func (fake *fake) Send(*tabs.Tab)                   { fake.asked = append(fake.asked, "send") }
func (fake *fake) Cancel(*tabs.Tab)                 { fake.asked = append(fake.asked, "cancel") }
func (fake *fake) Sending(tab *tabs.Tab) bool       { return fake.sending[tab] }
func (fake *fake) ToggleConnection(*tabs.Tab)       { fake.asked = append(fake.asked, "toggle-connection") }
func (fake *fake) PickMethod(*tabs.Tab)             { fake.asked = append(fake.asked, "pick-method") }
func (fake *fake) Streaming(tab *tabs.Tab) bool     { return fake.streaming[tab] }
func (fake *fake) ToggleStream(tab *tabs.Tab)       { fake.streaming[tab] = !fake.streaming[tab] }
func (fake *fake) Hint(label, action string) string { return label + " (Ctrl+Enter)" }

func (fake *fake) Socket(tab *tabs.Tab) bool {
	connection := tab.Req.Protocol.Info().Connection
	return connection == request.Always || (connection == request.OnStream && fake.streaming[tab])
}

func (fake *fake) Offered(current request.Protocol) []request.Protocol {
	// like the real one: the current protocol is offered even when settings hide it
	offered := []request.Protocol{request.ProtocolREST, request.ProtocolWebSocket, request.ProtocolMCP}
	if !slices.Contains(offered, current) {
		offered = append(offered, current)
	}
	return offered
}

func (fake *fake) Choose(tab *tabs.Tab, protocol request.Protocol) { tab.Req.Protocol = protocol }

// Segments colors nothing: the dump does not show colors of a field's text.
func (fake *fake) Segments(req *request.Request, raw string) []widget.Span { return nil }

// Tip is what the URL resolves to when no variable is defined.
func (fake *fake) Tip(tab *tabs.Tab) string {
	names := request.VarNames(tab.Req.URL)
	if len(names) == 0 {
		return ""
	}
	return "Resolves to " + request.Expand(tab.Req.URL, nil) + "\nNot defined: " + strings.Join(names, ", ")
}

// world is a bar over a fake, driven frame by frame like the window does.
type world struct {
	t    *testing.T
	ctx  *core.Ctx
	fake *fake
	bar  *Component
	tab  *tabs.Tab
}

// newWorld is a bar over one open request.
func newWorld(t *testing.T, req *request.Request) *world {
	t.Helper()
	ctx, err := core.NewCtx(theme.ThemeWith(settings.Default()), ebitenrender.NewDevice())
	if err != nil {
		t.Fatal(err)
	}
	fake := &fake{set: tabs.NewSet(), sending: map[*tabs.Tab]bool{}, streaming: map[*tabs.Tab]bool{}}
	fake.set.Open(req)
	bar := New(Deps{Tabs: fake, Sends: fake, Connections: fake, GRPC: fake, Protocols: fake, Dialogs: fake, Styles: fake, Hints: fake})
	return &world{t: t, ctx: ctx, fake: fake, bar: bar, tab: fake.set.Current()}
}

// look is a named look of the bar and how to give the open tab that look.
type look struct {
	name  string
	setUp func(world *world)
}

func (world *world) point(protocol request.Protocol, method, url string) {
	world.tab.Req.Protocol, world.tab.Req.Method, world.tab.Req.URL = protocol, method, url
}

// looks put the open tab in each look the bar has.
var looks = []look{
	{"rest-get", func(world *world) { world.point("rest", "GET", "https://api.example.test/users") }},
	{"rest-post-vars", func(world *world) { world.point("rest", "POST", "{{base}}/users/{{id}}") }},
	{"websocket", func(world *world) { world.point("websocket", "", "ws://127.0.0.1:1/") }},
	{"websocket-connected", func(world *world) {
		world.point("websocket", "", "ws://127.0.0.1:1/")
		world.tab.Begin()
		world.tab.Opened(fakeSession{})
	}},
	{"sse", func(world *world) { world.point("sse", "", "http://127.0.0.1:1/events") }},
	{"mcp", func(world *world) { world.point("mcp", "", "http://127.0.0.1:1/mcp") }},
	{"grpc-no-method", func(world *world) { world.point("grpc", "", "grpc://127.0.0.1:1") }},
	{"grpc-method", func(world *world) { world.point("grpc", grpcMethod, "grpc://127.0.0.1:1") }},
	{"grpc-stream", func(world *world) {
		world.point("grpc", grpcMethod, "grpc://127.0.0.1:1")
		world.fake.streaming[world.tab] = true
	}},
	{"sending", func(world *world) {
		world.point("rest", "GET", "http://127.0.0.1:1/")
		world.fake.sending[world.tab] = true
	}},
}

// The bar is pinned as text (element kinds, options, handlers, rects) at two
// widths for each look, so a change of its view cannot change it unseen.
func TestTheURLBarLaysOutAsPinned(t *testing.T) {
	sizesToPin := []struct {
		name  string
		width int
	}{
		{"wide", wideW},
		{"narrow", narrowW},
	}
	for _, state := range looks {
		for _, size := range sizesToPin {
			name := "urlbar-" + state.name + "-" + size.name
			t.Run(name, func(t *testing.T) {
				world := newWorld(t, &request.Request{Name: "R"})
				state.setUp(world)
				root := world.bar.View(world.ctx)
				Layout(world.ctx, root, size.width, sizes.URLBarOf(world.ctx.Sizes))
				want, err := os.ReadFile(filepath.Join("testdata", name+".dump"))
				if err != nil {
					t.Fatal(err)
				}
				if got := Dump(root); got != string(want) {
					t.Fatalf("got:\n%s\nwant:\n%s", got, want)
				}
			})
		}
	}
}

// frame lays the bar and its open lists out and delivers one frame of input,
// as the window does: the lists sit after the bar in one stack.
func (world *world) frame(in core.Input) {
	world.ctx.In = in
	root := Stack(world.bar.View(world.ctx), world.bar.Lists(world.ctx))
	Layout(world.ctx, root, wideW, sizes.URLBarOf(world.ctx.Sizes))
	Update(world.ctx, root)
}

// clickProtocolChip clicks where the protocol chip is: the first control of
// the field, one gutter in from the left edge of the bar.
func (world *world) clickProtocolChip() {
	world.frame(core.Input{})
	world.frame(core.Input{X: world.ctx.Sizes.Gutter + world.ctx.Sizes.ButtonPadX, Y: sizes.URLBarOf(world.ctx.Sizes) / 2, Click: true, Clicks: 1})
}

func TestChoosingAMethodEditsTheRequest(t *testing.T) {
	world := newWorld(t, &request.Request{Name: "R", Protocol: "rest", Method: "GET", URL: "http://x"})
	for _, want := range []string{"POST", "PUT", "PATCH", "DELETE", "GET"} {
		world.bar.ChooseMethod(world.tab, want)
		if world.tab.Req.Method != want {
			t.Fatalf("method %q, want %q", world.tab.Req.Method, want)
		}
	}
}

func TestTheMethodListOffersTheMethodsAndAnImportedOneToo(t *testing.T) {
	tests := []struct {
		name, current string
		want          []string
		selected      int
	}{
		{"listed", "PUT", []string{"GET", "POST", "PUT", "PATCH", "DELETE"}, 2},
		{"imported", "PROPFIND", []string{"GET", "POST", "PUT", "PATCH", "DELETE", "PROPFIND"}, 5},
		{"none yet", "", []string{"GET", "POST", "PUT", "PATCH", "DELETE"}, -1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			items, selected := methodItems(test.current)
			if strings.Join(items, " ") != strings.Join(test.want, " ") || selected != test.selected {
				t.Fatalf("methodItems(%q) = %v, %d; want %v, %d", test.current, items, selected, test.want, test.selected)
			}
		})
	}
}

func TestPickingAProtocolRewritesTheSchemeAsOneUndoStep(t *testing.T) {
	world := newWorld(t, &request.Request{Name: "R", Protocol: request.ProtocolREST, Method: "GET", URL: "https://api.test:8443/x?y=1"})
	world.bar.ChooseProtocol(world.tab, request.ProtocolWebSocket)
	field := world.bar.Field(world.tab)
	if world.tab.Req.Protocol != request.ProtocolWebSocket || field.Text != "wss://api.test:8443/x?y=1" || world.tab.Req.URL != field.Text {
		t.Fatalf("protocol %q, field %q, request %q", world.tab.Req.Protocol, field.Text, world.tab.Req.URL)
	}
	if !field.Undo() || field.Text != "https://api.test:8443/x?y=1" || field.CanUndo() {
		t.Fatalf("one Undo must give back the old URL: field %q", field.Text)
	}
}

func TestPickingAProtocolKeepsAURLTheSchemeDoesNotApplyTo(t *testing.T) {
	world := newWorld(t, &request.Request{Name: "R", Protocol: request.ProtocolMCP, URL: "stdio:/bin/server"})
	world.bar.ChooseProtocol(world.tab, request.ProtocolWebSocket)
	field := world.bar.Field(world.tab)
	if world.tab.Req.Protocol != request.ProtocolWebSocket || field.Text != "stdio:/bin/server" || field.CanUndo() {
		t.Fatalf("protocol %q, field %q, undo %v", world.tab.Req.Protocol, field.Text, field.CanUndo())
	}
}

func TestPickingTheCurrentProtocolChangesNothing(t *testing.T) {
	world := newWorld(t, &request.Request{Name: "R", Protocol: request.ProtocolWebSocket, URL: "wss://h"})
	world.tab.Begin()
	world.tab.Opened(fakeSession{})
	world.bar.ChooseProtocol(world.tab, request.ProtocolWebSocket)
	if len(world.fake.confirms) != 0 || world.bar.Field(world.tab).CanUndo() {
		t.Fatalf("asked %v, undo %v: nothing changes, so nothing is asked", world.fake.confirms, world.bar.Field(world.tab).CanUndo())
	}
}

func TestPickingAProtocolOnAnOpenConnectionAsksFirst(t *testing.T) {
	world := newWorld(t, &request.Request{Name: "R", Protocol: request.ProtocolWebSocket, URL: "wss://h/x"})
	world.tab.Begin()
	world.tab.Opened(fakeSession{})
	world.bar.ChooseProtocol(world.tab, request.ProtocolREST)
	if len(world.fake.confirms) != 1 {
		t.Fatalf("asked %v, want one question", world.fake.confirms)
	}
	if world.tab.Req.Protocol != request.ProtocolWebSocket || world.bar.Field(world.tab).Text != "wss://h/x" {
		t.Fatal("nothing changes until the user says yes")
	}
	world.fake.confirmed()
	if world.tab.Req.Protocol != request.ProtocolREST || world.bar.Field(world.tab).Text != "https://h/x" {
		t.Fatalf("after yes: protocol %q, field %q", world.tab.Req.Protocol, world.bar.Field(world.tab).Text)
	}
}

func TestPickingAProtocolOfATabClosedMeanwhileDoesNothing(t *testing.T) {
	world := newWorld(t, &request.Request{Name: "first", Protocol: request.ProtocolWebSocket, URL: "wss://h"})
	first := world.tab
	first.Begin()
	first.Opened(fakeSession{})
	world.fake.set.Open(&request.Request{Name: "second", URL: "http://b"})
	world.bar.ChooseProtocol(first, request.ProtocolREST)
	world.fake.set.Apply(tabs.Close{Index: 0})
	world.fake.confirmed()
	if first.Req.Protocol != request.ProtocolWebSocket {
		t.Fatalf("a closed tab changed to %q", first.Req.Protocol)
	}
}

// Before, a click on the chip moved to the next protocol. Now it opens a list,
// which holds the keyboard and the Escape of the window until it closes.
func TestClickingTheProtocolChipOpensAListAndDoesNotCycle(t *testing.T) {
	world := newWorld(t, &request.Request{Name: "R", Protocol: request.ProtocolREST, Method: "GET", URL: "https://h"})
	if world.bar.MenuOpen() || world.bar.Lists(world.ctx) != nil {
		t.Fatal("no list is open at first")
	}
	world.clickProtocolChip()
	if world.tab.Req.Protocol != request.ProtocolREST {
		t.Fatalf("a click changed the protocol to %q", world.tab.Req.Protocol)
	}
	if !world.bar.MenuOpen() || !world.bar.Typing() || world.bar.Lists(world.ctx) == nil {
		t.Fatalf("open %v, typing %v", world.bar.MenuOpen(), world.bar.Typing())
	}
	if !world.bar.Keys(core.Input{Enter: true, Keys: []render.Key{render.KeyEnter}}) || !world.bar.Keys(core.Input{Edits: []core.Edit{core.EditDown}}) {
		t.Fatal("an open list claims Enter and the arrows, so the window neither sends nor moves the tree")
	}
	if world.bar.Keys(core.Input{Escape: true, Keys: []render.Key{render.KeyEscape}}) {
		t.Fatal("Escape is the window's: it closes the list through CloseMenus")
	}
	world.bar.CloseMenus()
	if world.bar.MenuOpen() {
		t.Fatal("CloseMenus closes the list")
	}
}

func TestPickingFromTheOpenListChoosesThatProtocol(t *testing.T) {
	world := newWorld(t, &request.Request{Name: "R", Protocol: request.ProtocolREST, Method: "GET", URL: "https://h/x"})
	world.clickProtocolChip()
	world.frame(core.Input{Edits: []core.Edit{core.EditDown}})
	world.frame(core.Input{Enter: true, Keys: []render.Key{render.KeyEnter}})
	if world.tab.Req.Protocol != request.ProtocolWebSocket || world.bar.Field(world.tab).Text != "wss://h/x" {
		t.Fatalf("protocol %q, URL %q", world.tab.Req.Protocol, world.bar.Field(world.tab).Text)
	}
	if world.bar.MenuOpen() {
		t.Fatal("a pick closes the list")
	}
}

// What the bar claims of a frame while its field has the keyboard: Undo
// and Redo are the field's, and so is a frame of typing keys, which no
// shortcut may take (a binding with no Ctrl or Alt waits for the keyboard).
// Escape is never claimed: it still cancels a running request. A shortcut
// such as Ctrl+Enter or Ctrl+Space is the application's.
func TestURLFieldClaimsUndoAndTypedKeysWhileFocused(t *testing.T) {
	tests := []struct {
		name    string
		focused bool
		hidden  bool // the focused field belongs to a tab that is not shown
		input   core.Input
		want    bool
	}{
		{"focused and Undo", true, false, core.Input{Undo: true, Ctrl: true, Keys: []render.Key{render.KeyZ}}, true},
		{"focused and Redo", true, false, core.Input{Redo: true, Ctrl: true, Keys: []render.Key{render.KeyY}}, true},
		{"focused and a letter", true, false, core.Input{Keys: []render.Key{render.KeyA}}, true},
		{"focused and an arrow", true, false, core.Input{Keys: []render.Key{render.KeyArrowLeft}}, true},
		{"focused and Escape", true, false, core.Input{Escape: true, Keys: []render.Key{render.KeyEscape}}, false},
		{"focused and Ctrl+Enter", true, false, core.Input{Ctrl: true, Keys: []render.Key{render.KeyEnter}}, false},
		{"focused and Ctrl+Space", true, false, core.Input{Ctrl: true, Keys: []render.Key{render.KeySpace}}, false},
		{"focused and a function key", true, false, core.Input{Keys: []render.Key{render.KeyF5}}, false},
		{"focused and no key", true, false, core.Input{}, false},
		{"not focused and Undo", false, false, core.Input{Undo: true, Ctrl: true, Keys: []render.Key{render.KeyZ}}, false},
		{"not focused and a letter", false, false, core.Input{Keys: []render.Key{render.KeyA}}, false},
		{"focused field of a hidden tab", true, true, core.Input{Keys: []render.Key{render.KeyA}}, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			world := newWorld(t, &request.Request{Name: "first", URL: "http://a"})
			first := world.tab
			world.fake.set.Open(&request.Request{Name: "second", URL: "http://b"})
			focus := first
			if !test.hidden {
				world.fake.set.Apply(tabs.Activate{Index: 0})
			}
			world.bar.Field(focus).Focused = test.focused
			if got := world.bar.Keys(test.input); got != test.want {
				t.Fatalf("Keys = %v, want %v", got, test.want)
			}
			if typing := world.bar.Typing(); typing != (test.focused && !test.hidden) {
				t.Fatalf("Typing = %v", typing)
			}
		})
	}
}

// The Params table rewrites the URL; the field then starts over with the
// request's URL, caret and undo history included.
func TestReloadTakesTheRequestURL(t *testing.T) {
	world := newWorld(t, &request.Request{Name: "R", URL: "http://x/"})
	field := world.bar.Field(world.tab)
	if field.Text != "http://x/" {
		t.Fatalf("a new field holds %q", field.Text)
	}
	world.tab.Req.URL = "http://x/?a=1"
	world.bar.Reload(world.tab)
	if world.bar.Field(world.tab) != field || field.Text != "http://x/?a=1" {
		t.Fatalf("the field keeps its place and takes the new URL: %q", field.Text)
	}
}

func TestTickDropsTheFieldOfAClosedTab(t *testing.T) {
	world := newWorld(t, &request.Request{Name: "first", URL: "http://a"})
	first := world.tab
	world.fake.set.Open(&request.Request{Name: "second", URL: "http://b"})
	firstField := world.bar.Field(first)
	firstField.Text = "typed and not saved"
	world.fake.set.Apply(tabs.Close{Index: 0})
	world.bar.Tick()
	if reopened := world.bar.Field(first); reopened.Text != "http://a" {
		t.Fatalf("the field of a closed tab was kept: %q", reopened.Text)
	}
}

func TestTypingIntoTheFieldEditsTheRequest(t *testing.T) {
	world := newWorld(t, &request.Request{Name: "R", Protocol: "rest", Method: "GET", URL: "http://x/"})
	world.bar.Type(world.tab, "y")
	if world.tab.Req.URL != "http://x/y" || world.bar.Field(world.tab).Text != "http://x/y" {
		t.Fatalf("request %q, field %q", world.tab.Req.URL, world.bar.Field(world.tab).Text)
	}
}

func TestAddDefaultSchemeEditsTheFieldAndRequestAsOneUndoStep(t *testing.T) {
	world := newWorld(t, &request.Request{Name: "R", Protocol: request.ProtocolREST, Method: "GET", URL: "example.com/a"})
	world.bar.AddDefaultScheme(world.tab)
	field := world.bar.Field(world.tab)
	if field.Text != "https://example.com/a" || world.tab.Req.URL != "https://example.com/a" {
		t.Fatalf("field %q, request %q, want both https://example.com/a", field.Text, world.tab.Req.URL)
	}
	if !field.Undo() || field.Text != "example.com/a" || field.CanUndo() {
		t.Fatalf("one Undo must give back the bare URL: field %q, more undo %v", field.Text, field.CanUndo())
	}
}

func TestAddDefaultSchemeLeavesAURLWithASchemeAlone(t *testing.T) {
	world := newWorld(t, &request.Request{Name: "R", Protocol: request.ProtocolWebSocket, URL: "ws://localhost:8080"})
	world.bar.AddDefaultScheme(world.tab)
	field := world.bar.Field(world.tab)
	if field.Text != "ws://localhost:8080" || world.tab.Req.URL != "ws://localhost:8080" || field.CanUndo() {
		t.Fatalf("field %q, request %q, undo %v", field.Text, world.tab.Req.URL, field.CanUndo())
	}
}

func TestSendAndFocusURLActOnTheCurrentTab(t *testing.T) {
	world := newWorld(t, &request.Request{Name: "R", URL: "http://x/"})
	world.bar.Send()
	if len(world.fake.asked) != 1 || world.fake.asked[0] != "send" {
		t.Fatalf("asked %v", world.fake.asked)
	}
	world.bar.FocusURL()
	if !world.bar.Typing() || !world.bar.Field(world.tab).HasSel {
		t.Fatal("FocusURL puts the keyboard in the field with its text selected")
	}
}

// The drop-downs sit flat in the URL field: the field row already has the
// fill and the outline, so a Select of its own would look like a field inside
// a field.
func TestTheDropdownsHaveNoOutlineAndNoFillOfTheirOwn(t *testing.T) {
	world := newWorld(t, &request.Request{Name: "R", Protocol: request.ProtocolREST, Method: "GET", URL: "https://h"})
	root := world.bar.View(world.ctx)
	Layout(world.ctx, root, wideW, sizes.URLBarOf(world.ctx.Sizes))
	selects := 0
	for _, line := range strings.Split(Dump(root), "\n") {
		if !strings.Contains(line, "selectB") {
			continue
		}
		selects++
		if strings.Contains(line, "bg=") || strings.Contains(line, "control=field") || strings.Contains(line, "border=") {
			t.Errorf("a drop-down draws its own fill or outline: %s", strings.TrimSpace(line))
		}
	}
	if selects != 2 {
		t.Fatalf("%d drop-downs, want protocol and method", selects)
	}
}

// An open drop-down shows no fill of its own either: the list under it is the
// signal, and a lit square beside the list looked wrong.
func TestAnOpenDropdownKeepsItsFlatLook(t *testing.T) {
	world := newWorld(t, &request.Request{Name: "R", Protocol: request.ProtocolREST, Method: "GET", URL: "https://h"})
	world.clickProtocolChip()
	if !world.bar.MenuOpen() {
		t.Fatal("the click did not open the list")
	}
	root := world.bar.View(world.ctx)
	Layout(world.ctx, root, wideW, sizes.URLBarOf(world.ctx.Sizes))
	for _, line := range strings.Split(Dump(root), "\n") {
		if strings.Contains(line, "selectB") && strings.Contains(line, "bg=") {
			t.Errorf("an open drop-down is filled: %s", strings.TrimSpace(line))
		}
	}
}

// The lists are short and fixed, so they have no search field; the method in
// the closed control keeps its color.
func TestTheListsHaveNoSearchAndTheMethodKeepsItsColor(t *testing.T) {
	world := newWorld(t, &request.Request{Name: "R", Protocol: request.ProtocolREST, Method: "GET", URL: "https://h"})
	world.clickProtocolChip()
	list := world.bar.Lists(world.ctx)
	Layout(world.ctx, list, wideW, 400)
	if strings.Contains(Dump(list), "fieldB") {
		t.Errorf("the list has a search field:\n%s", Dump(list))
	}
	root := world.bar.View(world.ctx)
	Layout(world.ctx, root, wideW, sizes.URLBarOf(world.ctx.Sizes))
	if !strings.Contains(Dump(root), "fg=method.GET") {
		t.Errorf("the method select lost its color:\n%s", Dump(root))
	}
}
