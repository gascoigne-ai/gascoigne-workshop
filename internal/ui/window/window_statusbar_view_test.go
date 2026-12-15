package window

import (
	"github.com/gascoigne-ai/gascoigne-workshop/internal/ui/sizes"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/ui/uitest"
	"os"
	"path/filepath"
	"testing"

	. "github.com/gascoigne-ai/uitoolkit/view"
)

// Widths the status bar is pinned at: the test window and a narrow one
// where a long status line runs out of room.
const (
	statusWideW   = winW
	statusNarrowW = 280
)

// The status bar with a status line too long for the narrow width is
// pinned at both widths.
func TestTheStatusBarLaysOutAsPinned(t *testing.T) {
	widths := []struct {
		name  string
		width int
	}{
		{"wide", statusWideW},
		{"narrow", statusNarrowW},
	}
	for _, size := range widths {
		name := "statusbar-long-" + size.name
		t.Run(name, func(t *testing.T) {
			a := testApp(t)
			t.Cleanup(a.WaitWrites)
			a.notices.SetStatus("Sent 200 OK in 120ms to https://api.github.com/repos/golang/go/issues")
			root := a.statusBar()
			Layout(a.ctx, root, size.width, sizes.StatusBarOf(uitest.Sizes))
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

// Clicking Log in the status bar opens the log of calls.
func TestClickingLogInTheStatusBarOpensTheCallLog(t *testing.T) {
	a := testApp(t)
	if a.over.Calls().Shown() {
		t.Fatal("the call log is open before the click")
	}
	clickText(t, a, "Log", 0)
	if !a.over.Calls().Shown() {
		t.Fatal("clicking Log left the call log closed")
	}
}
