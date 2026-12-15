package window

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/request"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/ui/sizes"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/ui/uitest"
	"github.com/gascoigne-ai/uitoolkit/core"
	. "github.com/gascoigne-ai/uitoolkit/view"
)

// sidebarPinH is the height the sidebar is pinned at: room for every row
// of the sample collection.
const sidebarPinH = 480

// The sidebar is pinned as text (element kinds, options, rectangles) at
// its default and its smallest width in its key states: the tree as it
// opens (a selected request, open and closed folders), a selected
// folder, a filter that matches
// names and one that matches only URLs, a drag over another row and over
// itself, the log of sent requests, and the prompt left when no collection
// is open.
func TestTheSidebarLaysOutAsPinned(t *testing.T) {
	cases := []struct {
		name  string
		setup func(app *Component)
	}{
		{"tree", func(app *Component) {}},
		{"folder-selected", func(app *Component) { click(app, 100, treeRowY(rowRealtime)) }},
		{"filter-name", func(app *Component) {
			click(app, 180, headerH/2)
			app.typeText("tags")
		}},
		{"filter-url", func(app *Component) {
			click(app, 180, headerH/2)
			app.typeText("search/repos")
		}},
		{"drop", func(app *Component) {
			holdDrag(app, request.Of(findReq(app, "Repository Info")), request.Of(app.col().Folders[1]))
		}},
		{"drop-self", func(app *Component) {
			info := findReq(app, "Repository Info")
			holdDrag(app, request.Of(info), request.Of(info))
		}},
		{"sent", func(app *Component) { app.side.SetShowSent(true) }},
		{"empty", func(app *Component) { app.closeCollection(app.col()) }},
	}
	widths := []struct {
		name  string
		width int
	}{
		{"wide", sidebarW - 1},
		{"narrow", sizes.MinSidebarOf(uitest.Sizes)},
	}
	for _, tc := range cases {
		for _, size := range widths {
			name := "sidebar-" + tc.name + "-" + size.name
			t.Run(name, func(t *testing.T) {
				a := testApp(t)
				t.Cleanup(a.WaitWrites)
				tc.setup(a)
				root := a.side.View(a.ctx, a.h)
				Layout(a.ctx, root, size.width, sidebarPinH)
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

// The sidebar's header shows both modes, Collections and History, as two icon
// chips; one click reaches either, and clicking the lit one changes nothing.
// It was one chip named after the mode shown, so the other mode was not
// visible and a click only toggled.
func TestTheSidebarSwitchShowsBothModesAndOneClickReachesEither(t *testing.T) {
	a := testApp(t)
	t.Cleanup(a.WaitWrites)
	for _, tip := range []string{"tip=Collections", "tip=History"} {
		if len(dumpedLines(a, tip)) == 0 {
			t.Fatalf("no chip with %q", tip)
		}
	}
	clickDumped(t, a, "tip=History", 0)
	if !a.side.ShowSent() {
		t.Fatal("clicking History did not show the sent log")
	}
	clickDumped(t, a, "tip=History", 0)
	if !a.side.ShowSent() {
		t.Fatal("clicking the lit History chip left the sent log")
	}
	clickDumped(t, a, "tip=Collections", 0)
	if a.side.ShowSent() {
		t.Fatal("clicking Collections did not show the tree")
	}
}

// The part of a folder or request name the filter matched is drawn in the
// accent meant for lines and marks on a plain background. It was drawn in
// the text color meant for an accent fill, which on the sunken sidebar is
// nearly the background color, so the match was invisible.
func TestTheFilterMatchInATreeRowIsDrawnInTheAccentLine(t *testing.T) {
	cases := []struct {
		name   string
		filter string
		match  string
	}{
		{"folder", "user", "User"},
		{"request", "tags", "Tags"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a := testApp(t)
			t.Cleanup(a.WaitWrites)
			clickDumped(t, a, "control=field", 0) // the filter field, the first field of the window
			a.typeText(tc.filter)
			root := a.side.View(a.ctx, a.h)
			Layout(a.ctx, root, sidebarW-1, sidebarPinH)
			line := dumpLineWithText(t, Dump(root), tc.match)
			if want := "fg=" + string(core.AccentLine); !strings.Contains(line, want) {
				t.Fatalf("matched part drawn as %q, want %s", line, want)
			}
		})
	}
}

// With several roots in one tree, a collection's name must stand out from
// its folders: the root row's name is bold, with or without the filter
// splitting it, and a folder's is not.
func TestARootRowNameIsBoldAndAFolderNameIsNot(t *testing.T) {
	cases := []struct {
		name   string
		filter string
		text   string
		bold   bool
	}{
		{"root", "", "Alpha", true},
		{"second root", "", "Beta", true},
		{"folder", "", "Nested", false},
		{"root matched by the filter", "Alph", "Alph", true},
		{"root after the filtered part", "Alph", "a", true},
		{"folder matched by the filter", "Nest", "Nest", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a, _, _ := twoCollectionsApp(t)
			t.Cleanup(a.WaitWrites)
			a.side.Filter().Text = tc.filter
			root := a.side.View(a.ctx, a.h)
			Layout(a.ctx, root, sidebarW-1, sidebarPinH)
			line := dumpLineWithText(t, Dump(root), tc.text)
			if got := strings.Contains(line, "bold=true"); got != tc.bold {
				t.Fatalf("bold %v, want %v: %s", got, tc.bold, line)
			}
		})
	}
}

// dumpLineWithText is the first line of a dump whose element shows text
// exactly.
func dumpLineWithText(t *testing.T, dump, text string) string {
	t.Helper()
	needle := fmt.Sprintf("text=%q", text)
	for _, line := range strings.Split(dump, "\n") {
		if strings.Contains(line, needle) {
			return line
		}
	}
	t.Fatalf("no element with text %q in:\n%s", text, dump)
	return ""
}

// While a row is dragged, the row under the pointer, folder or request,
// is where it would land.
func TestDraggingOverATreeRowMakesItTheDropTarget(t *testing.T) {
	cases := []struct {
		name   string
		row    int
		target func(app *Component) any
	}{
		{"request", rowSearch, func(app *Component) any { return findReq(app, "Search Repos") }},
		{"folder", rowUser, func(app *Component) any { return app.col().Folders[0] }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a := testApp(t)
			t.Cleanup(a.WaitWrites)
			a.Step(core.Input{X: 100, Y: treeRowY(rowInfo), Click: true, Held: true})
			a.Step(core.Input{X: 100, Y: treeRowY(tc.row), Held: true})
			drag := a.side.Tree().Drag()
			if drag.Node != request.Of(findReq(a, "Repository Info")) {
				t.Fatalf("dragging %v, want Repository Info", drag.Node)
			}
			if want := tc.target(a); drag.Target != request.Of(want) {
				t.Fatalf("drop target %v, want %v", drag.Target, want)
			}
		})
	}
}
