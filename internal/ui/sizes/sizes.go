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
