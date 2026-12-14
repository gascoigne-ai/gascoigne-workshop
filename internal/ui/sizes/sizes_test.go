package sizes_test

import (
	"testing"

	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/settings"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/ui/sizes"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/ui/theme"
	ebitenrender "github.com/gascoigne-ai/uitoolkit/backend/ebiten"
	"github.com/gascoigne-ai/uitoolkit/core"
)

// ctxFor is a window's context at the interface font size and leading.
func ctxFor(t *testing.T, fontSize, leading int) *core.Ctx {
	t.Helper()
	prefs := settings.Default()
	prefs.FontSize = fontSize
	chosen := theme.ThemeWith(prefs)
	chosen.Metrics.Leading = leading
	ctx, err := core.NewCtx(chosen, ebitenrender.NewDevice())
	if err != nil {
		t.Fatal(err)
	}
	return ctx
}

// sizesFor are the sizes of that context.
func sizesFor(t *testing.T, fontSize, leading int) core.Sizes {
	t.Helper()
	return ctxFor(t, fontSize, leading).Sizes
}

func TestSizesAtTheDefaultFontSize(t *testing.T) {
	at := sizesFor(t, settings.Default().FontSize, 0)
	cases := []struct {
		name      string
		got, want int
	}{
		{"row", at.Row, 28},
		{"compact", at.Compact, 24},
		{"primary control", sizes.PrimaryHOf(at), 36},
		{"URL bar", sizes.URLBarOf(at), 52},
		{"tab row", sizes.TabsOf(at), 40},
		{"status bar", sizes.StatusBarOf(at), 28},
		{"header", sizes.HeaderOf(at), 44},
		{"sidebar", sizes.SidebarOf(at), 256},
		{"action button", sizes.ActionWOf(at), 80},
		{"count slot", sizes.CountWOf(at), 64},
		{"gRPC method chip", sizes.GRPCMethodWOf(at), 200},
		{"tree badge slot", sizes.TreeBadgeWOf(at), 40},
		{"tab badge slot", sizes.TabBadgeWOf(at), 48},
		{"collection stripe", sizes.StripeWOf(at), 3},
		{"new tab slot", sizes.NewTabWOf(at), 40},
		{"header title, least", sizes.TitleMinWOf(at), 48},
		{"environment chip, most", sizes.EnvMaxWOf(at), 200},
		{"message composer bar", sizes.ComposerOf(at), 44},
		{"form label column", sizes.LabelColumnOf(at), 120},
		{"settings label column", sizes.SettingColumnOf(at), 160},
		{"log dialog", sizes.LogWOf(at), 820},
		{"MCP list", sizes.MCPListWOf(at), 256},
		{"log dialog height in an 800 window", sizes.LogHOf(at, 800), 560},
		{"log dialog height in a low window", sizes.LogHOf(at, 400), 320},
	}
	for _, tc := range cases {
		if tc.got != tc.want {
			t.Errorf("%s = %d, want %d", tc.name, tc.got, tc.want)
		}
	}
}

// minTarget is the least height of something to click.
const minTarget = 24

// The status bar was a fixed 28 px, so at font size 24 its Log button stuck
// out of it.
func TestBarsHoldTheirControlsAtEveryFontSizeAndDensity(t *testing.T) {
	cases := []struct {
		name              string
		fontSize, leading int
	}{
		{"small text, compact", 10, 0},
		{"small text, comfortable", 10, 2},
		{"default text, compact", 15, 0},
		{"default text, comfortable", 15, 2},
		{"large text, compact", 24, 0},
		{"large text, comfortable", 24, 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			at := sizesFor(t, tc.fontSize, tc.leading)
			for _, control := range []struct {
				name            string
				height, content int
			}{
				{"row", at.Row, at.Line},
				{"compact", at.Compact, at.Line},
				{"primary control", sizes.PrimaryHOf(at), at.Line},
				{"status bar", sizes.StatusBarOf(at), at.Compact},
				{"URL bar", sizes.URLBarOf(at), sizes.PrimaryHOf(at)},
				{"tab row", sizes.TabsOf(at), at.Row},
				{"header", sizes.HeaderOf(at), at.Row},
			} {
				if control.height < control.content {
					t.Errorf("%s is %d high, its content %d", control.name, control.height, control.content)
				}
			}
			// The toolkit's compact class has no minimum yet, so only the
			// sizes the app makes are held to the target size.
			for name, height := range map[string]int{
				"primary control": sizes.PrimaryHOf(at), "status bar": sizes.StatusBarOf(at), "tab row": sizes.TabsOf(at),
			} {
				if height < minTarget {
					t.Errorf("%s is %d high, want at least %d", name, height, minTarget)
				}
			}
		})
	}
}

func TestAChipIsItsLabelAndPaddingAndAGroupTakesTheWidest(t *testing.T) {
	ctx := ctxFor(t, settings.Default().FontSize, 0)
	pad := 2 * ctx.Sizes.ButtonPadX
	if got, want := sizes.ChipW(ctx, "Raw"), ctx.Width(ctx.F.UI, "Raw")+pad; got != want {
		t.Errorf("one label: %d, want %d", got, want)
	}
	if got, want := sizes.ChipW(ctx, "Raw", "Compact", "Pretty"), ctx.Width(ctx.F.UI, "Compact")+pad; got != want {
		t.Errorf("a group: %d, want %d", got, want)
	}
}
