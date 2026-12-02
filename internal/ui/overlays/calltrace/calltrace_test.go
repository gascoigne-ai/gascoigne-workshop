package calltrace

import (
	"fmt"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/request/severity"
	ebitenrender "github.com/gascoigne-ai/uitoolkit/backend/ebiten"
	"image/color"
	"strings"
	"testing"
	"time"

	"github.com/gascoigne-ai/uitoolkit/core"
	. "github.com/gascoigne-ai/uitoolkit/view"
)

// fakeHost is a window of 1000x800.
type fakeHost struct{}

func (fakeHost) Size() (int, int) { return 1000, 800 }

var clock = time.Date(2026, 11, 7, 12, 0, 0, 0, time.UTC)

func TestTheLogKeepsOnlyTheNewestEntries(t *testing.T) {
	var log Log
	for i := range Limit + 50 {
		log.Info(clock, fmt.Sprintf("entry %d", i))
	}
	lines := log.Lines()
	if len(lines) != Limit {
		t.Fatalf("%d lines, want %d", len(lines), Limit)
	}
	if !strings.HasSuffix(lines[len(lines)-1], fmt.Sprintf("entry %d", Limit+49)) {
		t.Fatalf("the newest entry is missing, last line %q", lines[len(lines)-1])
	}
}

func TestTheFilterNarrowsAndClearEmpties(t *testing.T) {
	var log Log
	log.Info(clock, "→ GET https://one.test")
	log.Info(clock, "→ GET https://two.test")
	log.SetFilter("TWO")
	if lines := log.Lines(); len(lines) != 1 || !strings.Contains(lines[0], "two.test") {
		t.Fatalf("filtered = %q", lines)
	}
	log.SetFilter("")
	log.Clear()
	if len(log.Lines()) != 0 {
		t.Fatal("clear left entries")
	}
}

func TestErrorsAreMarkedAsFailures(t *testing.T) {
	var log Log
	log.Info(clock, "fine")
	log.Error(clock, "broken")
	entries := log.Entries()
	if entries[0].Level == severity.Error || entries[1].Level != severity.Error {
		t.Fatalf("entries = %+v", entries)
	}
}

func TestTheDialogShowsOnlyWhileOpenAndListsTheEntries(t *testing.T) {
	var log Log
	ctx, err := core.NewCtx(testTheme(), ebitenrender.NewDevice())
	if err != nil {
		t.Fatal(err)
	}
	log.Info(clock, "→ GET https://one.test")
	if log.View(ctx, fakeHost{}) != nil {
		t.Fatal("the dialog is shown while closed")
	}
	log.Open()
	root := log.View(ctx, fakeHost{})
	Layout(ctx, root, 1000, 800)
	if dump := Dump(root); !strings.Contains(dump, "Log") || !strings.Contains(dump, "Clear") {
		t.Fatalf("dialog:\n%s", dump)
	}
	if !log.Shown() {
		t.Fatal("Shown is false while open")
	}
	log.Close()
	if log.View(ctx, fakeHost{}) != nil || log.Shown() {
		t.Fatal("the dialog stayed after Close")
	}
}

func testTheme() core.Theme {
	return core.Theme{
		Colors:   map[core.Token]color.RGBA{core.Text: core.RGB(0xffffff), core.Bg: core.RGB(0x101010)},
		FontSize: 14, SmallSize: 12, MonoSize: 13,
	}
}

// The title bar names the dialog and its close button closes the log; the
// filter and Clear are in the toolbar under it.
func TestTitleBarClosesTheLog(t *testing.T) {
	var log Log
	log.Open()
	ctx, err := core.NewCtx(testTheme(), ebitenrender.NewDevice())
	if err != nil {
		t.Fatal(err)
	}
	bar := log.titleBar()
	titleH := ctx.Sizes.DialogTitle
	root := Col(W(800), H(titleH), bar)
	Layout(ctx, root, 800, titleH)
	dump := Dump(bar)
	if !strings.Contains(dump, "Log") || strings.Contains(dump, "fieldB") {
		t.Errorf("title bar should name the dialog and hold no filter:\n%s", dump)
	}
	tools := Dump(log.toolbar(ctx))
	for _, want := range []string{"fieldB", "Clear"} {
		if !strings.Contains(tools, want) {
			t.Errorf("toolbar has no %q:\n%s", want, tools)
		}
	}
	ctx.In = core.Input{X: 800 - 16 - 16, Y: titleH / 2, Click: true} // the close button: 16 px bar padding, 32 px wide
	Update(ctx, root)
	if log.Shown() {
		t.Fatal("the close button leaves the log open")
	}
}
