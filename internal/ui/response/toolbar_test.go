package response

import (
	"strconv"
	"strings"
	"testing"

	. "github.com/gascoigne-ai/uitoolkit/view"
)

// defaultPaneW is the width of the response pane in a 1280x800 window.
const defaultPaneW = 512

// With earlier responses the toolbar also holds History; at the default window
// size it still holds every control, with no label cut.
func TestTheToolbarWithHistoryFitsTheDefaultPane(t *testing.T) {
	world := responseIn(t, "history")
	root := world.body()
	Layout(world.ctx, root, defaultPaneW, paneH)
	edge := defaultPaneW - world.ctx.Sizes.Gutter
	seen := 0
	for _, line := range strings.Split(Dump(root), "\n") {
		x, width, ok := dumpSpan(line)
		if !ok || !strings.HasPrefix(line, "    ") {
			continue // the pane, its bar and the code view
		}
		if strings.Contains(line, "control=") && x+width > edge {
			t.Errorf("a control ends at %d, past the pane's inset at %d: %s", x+width, edge, strings.TrimSpace(line))
		}
		if _, after, isText := strings.Cut(line, `textB text="`); isText {
			label, _, _ := strings.Cut(after, `"`)
			seen++
			if need := world.ctx.Width(world.ctx.F.UI, label); width < need {
				t.Errorf("%q has %d of the %d pixels it needs", label, width, need)
			}
		}
	}
	if seen != 5 {
		t.Fatalf("saw %d labels, want Compact, Pretty, Raw, Wrap and History", seen)
	}
}

// dumpSpan is the left edge and width of the rect of a Dump line.
func dumpSpan(line string) (x, width int, ok bool) {
	_, rect, found := strings.Cut(line, "rect=")
	parts := strings.Split(rect, ",")
	if !found || len(parts) != 4 {
		return 0, 0, false
	}
	x, errX := strconv.Atoi(parts[0])
	width, errW := strconv.Atoi(parts[2])
	return x, width, errX == nil && errW == nil
}
