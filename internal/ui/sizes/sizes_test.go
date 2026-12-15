// An internal test package: as sizes_test, make release-packages would list it
// as a package of its own, which go test cannot load.
package sizes

import (
	"testing"

	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/settings"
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
	at := sizesFor(t, settings.DefaultFontSize, 0)
	cases := []struct {
		name      string
		got, want int
	}{
		{"row", at.Row, 28},
		{"compact", at.Compact, 24},
		{"primary control", PrimaryHOf(at), 36},
		{"URL bar", URLBarOf(at), 52},
		{"tab row", TabsOf(at), 40},
		{"status bar", StatusBarOf(at), 28},
		{"header", HeaderOf(at), 44},
		{"sidebar", SidebarOf(at), 256},
		{"action button", ActionWOf(at), 80},
		{"count slot", CountWOf(at), 64},
		{"gRPC method chip", GRPCMethodWOf(at), 200},
		{"tree badge slot", TreeBadgeWOf(at), 40},
		{"tab badge slot", TabBadgeWOf(at), 48},
		{"collection stripe", StripeWOf(at), 3},
		{"new tab slot", NewTabWOf(at), 40},
		{"header title, least", TitleMinWOf(at), 48},
		{"environment chip, most", EnvMaxWOf(at), 200},
		{"message composer bar", ComposerOf(at), 44},
		{"log dialog", LogWOf(at), 820},
		{"MCP list", MCPListWOf(at), 256},
		{"log dialog height in an 800 window", LogHOf(at, 800), 560},
		{"log dialog height in a low window", LogHOf(at, 400), 320},
		{"nested field indent", IndentOf(at), 16},
		{"icon slot", IconWOf(at), 16},
		{"tool form, tallest", FormMaxHOf(at), 360},
		{"tool answer", ResultHOf(at), 240},
		{"destination picker", PickerWOf(at), 440},
		{"destination picker, tallest", PickerMaxHOf(at), 480},
		{"collection stripe on a picker row", StripeHOf(at), 14},
		{"file browser", BrowserWOf(at), 640},
		{"file browser, tallest", BrowserMaxHOf(at), 520},
		{"destination picker in a low window", PickerHOf(at, 400), 320},
		{"file browser in an 800 window", BrowserHOf(at, 800), 520},
		{"room for a dialog in an 800 window", DialogRoomOf(at, 800), 720},
		{"room for a dialog in a window all margin", DialogRoomOf(at, 10), 1},
		{"font control chevron", ChevronWOf(at), 12},
		{"font list", FontListWOf(at), 320},
		{"font list, scrolling part", FontListHOf(at), 240},
		{"font name, least", FontMinWOf(at), 120},
		{"slider value", SliderValueWOf(at), 40},
		{"stepped number field", StepFieldWOf(at), 56},
		{"color swatch", SwatchWOf(at), 20},
		{"hex color field", HexFieldWOf(at), 70},
		{"settings dialog", SettingsDialogWOf(at), 760},
		{"settings dialog, least width", SettingsMinWOf(at), 520},
		{"settings dialog, least height", SettingsMinHOf(at), 360},
		{"settings page list", SettingsNavWOf(at), 170},
		{"sidebar, least", MinSidebarOf(at), 160},
		{"main area, least", MinMainOf(at), 420},
		{"split pane, least", MinPaneOf(at), 220},
		{"completion list indent", CompletionIndentOf(at), 120},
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
		{"13, compact", 13, 0},
		{"13, comfortable", 13, 2},
		{"default text, compact", settings.DefaultFontSize, 0},
		{"default text, comfortable", settings.DefaultFontSize, 2},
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
				{"primary control", PrimaryHOf(at), at.Line},
				{"status bar", StatusBarOf(at), at.Compact},
				{"URL bar", URLBarOf(at), PrimaryHOf(at)},
				{"tab row", TabsOf(at), at.Row},
				{"header", HeaderOf(at), at.Row},
			} {
				if control.height < control.content {
					t.Errorf("%s is %d high, its content %d", control.name, control.height, control.content)
				}
			}
			// The toolkit's compact class has no minimum yet, so only the
			// sizes the app makes are held to the target size.
			for name, height := range map[string]int{
				"primary control": PrimaryHOf(at), "status bar": StatusBarOf(at), "tab row": TabsOf(at),
			} {
				if height < minTarget {
					t.Errorf("%s is %d high, want at least %d", name, height, minTarget)
				}
			}
		})
	}
}

// The label columns were fixed, so at font size 24 "Timeout (seconds)" did not
// fit its column.
func TestALabelColumnHoldsItsWidestLabel(t *testing.T) {
	for _, fontSize := range []int{10, settings.DefaultFontSize, 24} {
		ctx := ctxFor(t, fontSize, 0)
		widest := ctx.Width(ctx.F.UI, "Timeout (seconds)")
		got := LabelColumnW(ctx, "Name", "Timeout (seconds)", "Add to")
		if got < widest || got > widest+2*ctx.Sizes.ButtonPadX {
			t.Errorf("at %d the column is %d wide, its widest label %d", fontSize, got, widest)
		}
	}
}

func TestAChipIsItsLabelAndPaddingAndAGroupTakesTheWidest(t *testing.T) {
	ctx := ctxFor(t, settings.DefaultFontSize, 0)
	pad := 2 * ctx.Sizes.ButtonPadX
	if got, want := ChipW(ctx, "Raw"), ctx.Width(ctx.F.UI, "Raw")+pad; got != want {
		t.Errorf("one label: %d, want %d", got, want)
	}
	if got, want := ChipW(ctx, "Raw", "Compact", "Pretty"), ctx.Width(ctx.F.UI, "Compact")+pad; got != want {
		t.Errorf("a group: %d, want %d", got, want)
	}
}

// The collection tag's slot is one width for every pair of Latin capitals at
// every text size, so renaming a collection moves no tab.
func TestCollectionTagSlotFitsEveryPairOfCapitalsAtEveryTextSize(t *testing.T) {
	for size := settings.MinFontSize; size <= settings.MaxFontSize; size++ {
		ctx, err := core.NewCtx(theme.ThemeFor("dark", theme.FontSizes{UI: size, Small: max(size-2, 9), Code: size - 1}), ebitenrender.NewDevice())
		if err != nil {
			t.Fatal(err)
		}
		slot := CollectionTagW(ctx, "AB")
		for first := 'A'; first <= 'Z'; first++ {
			for second := 'A'; second <= 'Z'; second++ {
				pair := string(first) + string(second)
				if got := CollectionTagW(ctx, pair); got != slot {
					t.Fatalf("%d: slot of %q is %d, of AB %d", size, pair, got, slot)
				}
				if got := ctx.Width(ctx.F.Small, pair) + 2*ctx.Sizes.NearGap; got > slot {
					t.Fatalf("%d: %q needs %d, the slot is %d", size, pair, got, slot)
				}
			}
		}
	}
}
