// Package sizes holds the sizes of the app's chrome.
//
// A height or a bar is a rule over the toolkit's core.Sizes, so it follows the
// text size and the theme's metrics; each is a func(core.Sizes) int, the form
// view.HOf takes. u in the rules is the grid unit, Steps.Hair. The variables
// the rules start from are in ui/theme (design.go).
package sizes

import "github.com/gascoigne-ai/uitoolkit/core"

// PrimaryHOf is the height of the URL field and Send, the one control that
// stands out: a row plus 4u.
func PrimaryHOf(at core.Sizes) int { return at.Row + 2*at.Steps.Near }

// URLBarOf is the URL bar: its controls with room above and below.
func URLBarOf(at core.Sizes) int { return PrimaryHOf(at) + 2*at.LooseGap }

// TabsOf is the request tab row: a tab's height plus the room above it.
func TabsOf(at core.Sizes) int { return at.Row + 2*at.TightGap }

// StatusBarOf is the status bar: its compact controls plus a hair above and
// below. The toasts stack above it, and may not import the statusbar package.
func StatusBarOf(at core.Sizes) int { return at.Compact + 2*at.Steps.Hair }

// HeaderOf is the banner; the sidebar's header row is as high.
func HeaderOf(at core.Sizes) int { return at.DialogTitle }

// SidebarOf is the width the sidebar starts with: 16 dialog steps.
func SidebarOf(at core.Sizes) int { return 16 * at.Steps.Dialog }

// ActionWOf is the least width of a button that runs an action, so that
// neighbours match.
func ActionWOf(at core.Sizes) int { return at.DialogButtonMinW }

// Widths of the slots whose content changes. A button or chip has no width
// here: it is its label and padding. A button in a pane or a dialog is at least
// ActionWOf wide, one in a toolbar of compact controls is not; a chip or button
// whose label changes in place takes ChipW of all its labels.

// CountWOf is the item count beside the response chips.
func CountWOf(at core.Sizes) int { return 4 * at.Steps.Dialog }

// GRPCMethodWOf is the method chip of a gRPC call: wide, as method names are
// long, and fixed, so picking a method moves nothing.
func GRPCMethodWOf(at core.Sizes) int { return 25 * at.Steps.Loose }

// TreeBadgeWOf is the slot of a method or protocol badge in a tree row, before
// BadgeSlot widens it for large text.
func TreeBadgeWOf(at core.Sizes) int { return 5 * at.Steps.Loose }

// TabBadgeWOf is the badge slot of a request tab, so that editing never
// changes the tab's width.
func TabBadgeWOf(at core.Sizes) int { return 6 * at.Steps.Loose }

// StripeWOf is the collection color stripe of a tab and of a tree row: a
// hair and a half.
func StripeWOf(at core.Sizes) int { return at.Steps.Hair + at.Steps.Hair/2 }

// NewTabWOf is the new-request slot after the tabs.
func NewTabWOf(at core.Sizes) int { return 5 * at.Steps.Loose }

// TitleMinWOf is the least width of the header's title.
func TitleMinWOf(at core.Sizes) int { return 6 * at.Steps.Loose }

// EnvMaxWOf is where the environment chip stops and cuts a long name.
func EnvMaxWOf(at core.Sizes) int { return 25 * at.Steps.Loose }

// ComposerOf is the bar over the message composer: a row with room around it.
func ComposerOf(at core.Sizes) int { return at.Row + 2*at.LooseGap }

// LabelColumnW is the label column of a form's rows: the widest of labels, so
// no text size clips one. A form passes every label it can show, so the column
// does not move when its rows change.
func LabelColumnW(ctx *core.Ctx, labels ...string) int { return ChipW(ctx, labels...) }

// MCPListWOf is the list of tools, resources and prompts beside the open one,
// as wide as the sidebar.
func MCPListWOf(at core.Sizes) int { return SidebarOf(at) }

// LogWOf is the width of the log dialog, wide enough for a URL per line.
func LogWOf(at core.Sizes) int { return 205 * at.Steps.Near }

// LogHOf is the height of the log dialog in a window height high: as tall as a
// dialog gets, keeping its margin off the window's edges.
func LogHOf(at core.Sizes, height int) int {
	return min(at.DialogMaxH, height-2*at.DialogMargin)
}

// IndentOf is how far a nested message's fields move right.
func IndentOf(at core.Sizes) int { return at.Steps.Dialog }

// IconWOf is the slot of an icon beside a name or a label.
func IconWOf(at core.Sizes) int { return at.Steps.Dialog }

// ChevronWOf is the chevron of a drop-down control.
func ChevronWOf(at core.Sizes) int { return at.Steps.Gutter }

// FormMaxHOf is the tallest the fields of an MCP form grow before they
// scroll.
func FormMaxHOf(at core.Sizes) int { return 45 * at.Steps.Loose }

// ResultHOf is the height of the view of an MCP answer.
func ResultHOf(at core.Sizes) int { return 15 * at.Steps.Dialog }

// PickerWOf is the width of the destination picker.
func PickerWOf(at core.Sizes) int { return 55 * at.Steps.Loose }

// PickerMaxHOf is the tallest the destination picker grows.
func PickerMaxHOf(at core.Sizes) int { return 30 * at.Steps.Dialog }

// DialogRoomOf is the most a dialog may take of a window side that long,
// keeping its margin off both edges, and at least a pixel.
func DialogRoomOf(at core.Sizes, window int) int { return max(window-2*at.DialogMargin, 1) }

// PickerHOf is the height of the destination picker in a window windowH high,
// keeping a dialog's margin off the window's edges.
func PickerHOf(at core.Sizes, windowH int) int {
	return min(PickerMaxHOf(at), windowH-2*at.DialogMargin)
}

// BrowserHOf is the height of the file browser in a window windowH high.
func BrowserHOf(at core.Sizes, windowH int) int {
	return min(BrowserMaxHOf(at), windowH-2*at.DialogMargin)
}

// StripeHOf is the collection color stripe of a picker row; StripeWOf is its
// width.
func StripeHOf(at core.Sizes) int { return at.Steps.Gutter + at.Steps.Hair }

// BrowserWOf is the width of the file browser.
func BrowserWOf(at core.Sizes) int { return 40 * at.Steps.Dialog }

// BrowserMaxHOf is the tallest the file browser grows.
func BrowserMaxHOf(at core.Sizes) int { return 65 * at.Steps.Loose }

// FontListWOf is the width of the list of installed fonts.
func FontListWOf(at core.Sizes) int { return 20 * at.Steps.Dialog }

// FontListHOf is the height of the scrolling part of that list.
func FontListHOf(at core.Sizes) int { return 15 * at.Steps.Dialog }

// FontMinWOf is the least width the font drop-down keeps beside its size
// stepper: it elides its name before it gives up more room (the toolkit has no
// wrapping, and a font that shrank to nothing could not be read).
func FontMinWOf(at core.Sizes) int { return 15 * at.Steps.Loose }

// SliderValueWOf is the percent beside the interface scale slider.
func SliderValueWOf(at core.Sizes) int { return 4 * at.Steps.Label }

// StepFieldWOf is the number between the buttons of a stepped setting.
func StepFieldWOf(at core.Sizes) int { return 7 * at.Steps.Loose }

// SwatchWOf is the color swatch of a color setting.
func SwatchWOf(at core.Sizes) int { return 2 * at.Steps.Label }

// HexFieldWOf is the field of a color's hex code.
func HexFieldWOf(at core.Sizes) int { return 7 * at.Steps.Label }

// SettingsDialogWOf is the width the settings dialog starts with.
func SettingsDialogWOf(at core.Sizes) int { return 95 * at.Steps.Loose }

// SettingsMinWOf is the least width the user can make the settings dialog.
func SettingsMinWOf(at core.Sizes) int { return 65 * at.Steps.Loose }

// SettingsMinHOf is the least height the user can make the settings dialog.
func SettingsMinHOf(at core.Sizes) int { return 45 * at.Steps.Loose }

// SettingsNavWOf is the list of pages of the settings dialog.
func SettingsNavWOf(at core.Sizes) int { return 17 * at.Steps.Label }

// MinSidebarOf is the narrowest the divider leaves the sidebar.
func MinSidebarOf(at core.Sizes) int { return 10 * at.Steps.Dialog }

// MinMainOf is the narrowest the divider leaves the area beside the sidebar.
func MinMainOf(at core.Sizes) int { return 35 * at.Steps.Gutter }

// MinPaneOf is the least size of the request or the response pane.
func MinPaneOf(at core.Sizes) int { return 22 * at.Steps.Label }

// CompletionIndentOf is how far right of the sidebar the completion list of
// the environment editor opens.
func CompletionIndentOf(at core.Sizes) int { return 15 * at.Steps.Loose }

// FileButtonW is the width of the button that asks for a file: its icon, the
// gap and its label.
func FileButtonW(ctx *core.Ctx, label string) int {
	return max(ActionWOf(ctx.Sizes), ChipW(ctx, label)+IconWOf(ctx.Sizes)+ctx.Sizes.LooseGap)
}

// ChipW is the width of a chip or button that holds the longest of labels, for
// one whose label changes in place: it passes every label, so a change moves
// nothing beside it.
func ChipW(ctx *core.Ctx, labels ...string) int {
	widest := 0
	for _, label := range labels {
		widest = max(widest, ctx.Width(ctx.F.UI, label))
	}
	return widest + 2*ctx.Sizes.ButtonPadX
}

// SelectW is the width of a drop-down control that holds the longest of
// labels: the field inset on both sides, the gap and the chevron after the
// label. Like ChipW, it passes every label so a pick moves nothing beside it.
func SelectW(ctx *core.Ctx, labels ...string) int {
	widest := 0
	for _, label := range labels {
		widest = max(widest, ctx.Width(ctx.F.UI, label))
	}
	return widest + 2*core.FieldPadXOf(ctx.Sizes) + core.TightGapOf(ctx.Sizes) + core.MenuIconWOf(ctx.Sizes)
}

// BadgeLabels are the method and protocol badges the tree and the tabs show.
var BadgeLabels = []string{"GET", "POST", "PUT", "PATCH", "DEL", "WS", "SSE", "MCP", "gRPC"}

// BadgeOverhang is how far a badge may stick out of its slot.
const BadgeOverhang = 1

// BadgeSlot is the width of a badge slot: base, or the widest badge in the
// small face when a large text size makes that wider, so no size clips a
// badge. It is one width for every row, so a changed method moves nothing.
// A badge may overhang its slot by BadgeOverhang px, as PATCH does in the
// tree at the default size, where the gap to the name absorbs it; that keeps
// the default size as it was.
func BadgeSlot(ctx *core.Ctx, base int) int {
	widest := base
	for _, label := range BadgeLabels {
		widest = max(widest, ctx.Width(ctx.F.Small, label)-BadgeOverhang)
	}
	return widest
}

// CollectionTagW is the slot of the collection tag on a tab: twice the widest
// capital of the small face, or the tag itself where a script is wider, and a
// NearGap on each side. One width for every pair of Latin capitals, so
// renaming a collection or switching it moves no tab, and every text size
// fits. Revisit when a collection name is read as more than two letters.
func CollectionTagW(ctx *core.Ctx, tag string) int {
	widest, pair := 0, ""
	for capital := 'A'; capital <= 'Z'; capital++ {
		if width := ctx.Width(ctx.F.Small, string(capital)); width > widest {
			widest, pair = width, string(capital)+string(capital)
		}
	}
	return max(ctx.Width(ctx.F.Small, pair), ctx.Width(ctx.F.Small, tag)) + 2*ctx.Sizes.NearGap
}
