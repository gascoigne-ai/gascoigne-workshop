package tabstrip

import (
	"fmt"
	"strings"
	"testing"

	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/request"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/workspace/tabs"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/ui/sizes"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/ui/theme"
	ebitenrender "github.com/gascoigne-ai/uitoolkit/backend/ebiten"
	"github.com/gascoigne-ai/uitoolkit/core"
	. "github.com/gascoigne-ai/uitoolkit/view"
)

// An inactive name is muted text on the strip, and a folder suffix is muted
// text on the strip or on the open tab: all of it stays readable.
func TestMutedTabTextIsReadableInEveryTheme(t *testing.T) {
	for _, choice := range theme.ThemeChoices {
		th := theme.ThemeFor(choice.ID, theme.FontSizes{})
		for _, surface := range []core.Token{core.Frame, core.Bg} {
			if ratio := core.ContrastRatio(th.Color(core.Muted), th.Color(surface)); ratio < theme.NormalRatio {
				t.Errorf("%s: muted on %s has contrast %.2f, want at least %.1f", choice.ID, surface, ratio, theme.NormalRatio)
			}
		}
	}
}

// dumpLine is the line of the strip's dump that shows the text label.
func dumpLine(t *testing.T, world *world, label string) string {
	t.Helper()
	root := world.strip.View(world.ctx)
	Layout(world.ctx, root, world.width, 40)
	for line := range strings.Lines(Dump(root)) {
		if strings.Contains(line, `"`+label+`"`) {
			return line
		}
	}
	t.Fatalf("no %q in the strip:\n%s", label, Dump(root))
	return ""
}

func TestOnlyTheActiveTabNameIsInTheTextColor(t *testing.T) {
	world := twoTabs(t) // active: the second
	if line := dumpLine(t, world, "Search Repos"); !strings.Contains(line, string(core.Muted)) {
		t.Errorf("inactive name is not muted: %s", line)
	}
	if line := dumpLine(t, world, "Repository Info"); strings.Contains(line, string(core.Muted)) {
		t.Errorf("active name is muted: %s", line)
	}
}

// suffixes are the folders the tabs show, in order.
func suffixes(world *world) []string {
	var found []string
	for _, item := range world.strip.items() {
		found = append(found, item.Folder)
	}
	return found
}

func TestOnlyTabsWithAClashingNameShowTheirFolder(t *testing.T) {
	admin, root, other := rest("Login", "GET"), rest("Login", "POST"), rest("Logout", "GET")
	world := newWorld(t, wideW, 0, admin, root, other)
	world.fake.paths = map[*request.Request][]string{
		admin: {"Shop", "users", "admin"},
		root:  {"Shop"},
		other: {"Shop", "users"},
	}
	if got, want := strings.Join(suffixes(world), "|"), "admin|Shop|"; got != want {
		t.Fatalf("folders %q, want %q", got, want)
	}
	if line := dumpLine(t, world, "· admin"); !strings.Contains(line, string(core.Muted)) {
		t.Errorf("the folder is not muted: %s", line)
	}
	world.fake.set.Apply(tabs.Close{Index: 1})
	if got, want := strings.Join(suffixes(world), "|"), "|"; got != want {
		t.Fatalf("folders %q after the clash is gone, want %q", got, want)
	}
}

func TestAClashingRequestOutsideACollectionShowsNoFolder(t *testing.T) {
	world := newWorld(t, wideW, 0, rest("Login", "GET"), rest("Login", "GET"))
	if got := strings.Join(suffixes(world), "|"); got != "|" {
		t.Fatalf("folders %q", got)
	}
}

func TestTheTooltipSaysPathMethodAndURLAsWritten(t *testing.T) {
	long := "https://example.test/" + strings.Repeat("a", 400)
	for _, tc := range []struct {
		name string
		req  request.Request
		path []string
		want string
	}{
		{"rest", request.Request{Name: "Login", Protocol: request.ProtocolREST, Method: "DELETE", URL: "https://{{host}}/login"}, []string{"Shop", "admin"},
			"Shop / admin / Login · DELETE · https://{{host}}/login"},
		{"socket", request.Request{Name: "Echo", Protocol: request.ProtocolWebSocket, URL: "wss://{{host}}"}, []string{"Shop"},
			"Shop / Echo · " + request.ProtocolWebSocket.Info().Label + " · wss://{{host}}"},
		{"no collection, no URL", request.Request{Name: "New", Protocol: request.ProtocolREST, Method: "GET"}, nil, "New · GET"},
		{"control characters", request.Request{Name: "a\nb", Protocol: request.ProtocolREST, Method: "GET", URL: "x\ty"}, nil, "a b · GET · x y"},
		{"long", request.Request{Name: "L", Protocol: request.ProtocolREST, Method: "GET", URL: long}, nil, ""},
	} {
		req := tc.req
		world := newWorld(t, wideW, 0, &req)
		world.fake.paths = map[*request.Request][]string{&req: tc.path}
		got := world.strip.items()[0].Tip
		if tc.name == "long" {
			if runes := []rune(got); len(runes) != maxTip || !strings.HasSuffix(got, "…") {
				t.Errorf("long: %d runes, %q", len(runes), got)
			}
			continue
		}
		if got != tc.want {
			t.Errorf("%s: tooltip %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestHoveringATabShowsItsTooltipAndTheCrossKeepsItsOwn(t *testing.T) {
	world := twoTabs(t)
	left, width := world.tabX(0)
	hover := func(posX int) string {
		world.ctx.TipText = ""
		world.ctx.In = core.Input{X: posX, Y: stripY}
		root := world.strip.View(world.ctx)
		Layout(world.ctx, root, world.width, 40)
		Update(world.ctx, root)
		Draw(world.ctx, root, ebitenrender.NewDevice().NewOffscreen(world.width, 40))
		return world.ctx.TipText
	}
	if got := hover(left + 30); got != "Search Repos · GET" {
		t.Errorf("over the label: %q", got)
	}
	if got := hover(left + width - 12); got != "Close tab (Ctrl+W)" {
		t.Errorf("over the cross: %q", got)
	}
}

func TestInitialsAreOfTheFirstTwoWordsOrTheFirstTwoLetters(t *testing.T) {
	for _, tc := range []struct{ name, want string }{
		{"GitHub API", "GA"},
		{"github", "GI"},
		{"x", "X"},
		{"", ""},
		{"  -- ", ""},
		{"my-api_v2", "MA"},
		{"🚀 Launch", "LA"},
		{"ölçek test", "ÖT"},
		{"éclair", "EC"},
		{"日本語", "日本"},
		{"2024 plan", "2P"},
		{"straße", "ST"},
		{"a b c", "AB"},
		{"\xff\xfe", ""}, // not text: no word
	} {
		if got := initials(tc.name); got != tc.want {
			t.Errorf("initials(%q) = %q, want %q", tc.name, got, tc.want)
		}
	}
}

// rectOf is the x, y of the rect= a dump line ends in.
func rectOf(t *testing.T, line string) (posX, posY int) {
	t.Helper()
	_, rect, _ := strings.Cut(line, "rect=")
	if _, err := fmt.Sscanf(rect, "%d,%d", &posX, &posY); err != nil {
		t.Fatalf("no rect in %q: %v", line, err)
	}
	return posX, posY
}

func TestATabInACollectionHasATagBeforeItsBadge(t *testing.T) {
	req := rest("Login", "GET")
	world := newWorld(t, wideW, 0, req)
	world.fake.paths = map[*request.Request][]string{req: {"GitHub API", "users"}}
	tag := dumpLine(t, world, "GA")
	for _, want := range []string{"bg=collection.0", "fg=collection.0.text", "small=true", "center=true"} {
		if !strings.Contains(tag, want) {
			t.Errorf("the tag lacks %s: %s", want, tag)
		}
	}
	tagX, tagY := rectOf(t, tag)
	badgeX, badgeY := rectOf(t, dumpLine(t, world, "GET"))
	if tagX >= badgeX {
		t.Errorf("the tag is at x=%d, the badge at x=%d: it comes first", tagX, badgeX)
	}
	if tagY != badgeY {
		t.Errorf("the tag is at y=%d, the badge at y=%d: they share a baseline", tagY, badgeY)
	}
}

func TestATabOutsideACollectionHasNoTag(t *testing.T) {
	world := newWorld(t, wideW, 0, rest("Login", "GET"))
	root := world.strip.View(world.ctx)
	Layout(world.ctx, root, world.width, 40)
	if strings.Contains(Dump(root), "collection.0.text") {
		t.Fatalf("a tag on a request in no collection:\n%s", Dump(root))
	}
}

// Every tag has one width, so a tab's width does not depend on its initials.
func TestTagsOfDifferentInitialsTakeTheSameWidth(t *testing.T) {
	first, second := rest("Login", "GET"), rest("Login", "GET")
	world := newWorld(t, wideW, 0, first, second)
	world.fake.paths = map[*request.Request][]string{first: {"WW"}, second: {"II"}}
	items := world.strip.items()
	if items[0].Tag != "WW" || items[1].Tag != "II" {
		t.Fatalf("tags %q %q", items[0].Tag, items[1].Tag)
	}
	if a, b := sizes.CollectionTagW(world.ctx, "WW"), sizes.CollectionTagW(world.ctx, "II"); a != b {
		t.Fatalf("WW is %dpx, II is %dpx", a, b)
	}
}

// With a tag the cross is still at the tab's end, where tabX puts it.
func TestTheCrossOfATaggedTabClosesIt(t *testing.T) {
	first, second := rest("Login", "GET"), rest("Echo", "GET")
	world := newWorld(t, wideW, 1, first, second)
	world.fake.paths = map[*request.Request][]string{first: {"GitHub API"}}
	left, width := world.tabX(0)
	world.click(left+width-12, stripY)
	if got := world.names(); len(got) != 1 || got[0] != "Echo" {
		t.Fatalf("tabs %q", got)
	}
}
