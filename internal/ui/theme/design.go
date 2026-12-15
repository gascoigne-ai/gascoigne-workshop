package theme

import "github.com/gascoigne-ai/uitoolkit/core"

// The size variables of the app: every size the toolkit derives, and every
// size in ui/sizes, follows these and the three font sizes of the settings.
// Colors and the per-control radii stay in the theme files (the button radius
// there is the design's base, 4; the Corners setting scales it).
const (
	gridUnit = 2 // pixels
	leading  = 0 // extra pixels of line height: 0 is compact, 2 comfortable
)

// spacingSteps are the gaps and paddings, in grid units.
var spacingSteps = core.Steps{Hair: 1, Near: 2, Tight: 3, Loose: 4, Label: 5, Gutter: 6, Dialog: 8}

// designMetrics states the variables on a built-in theme. It is set on the
// theme a user's file is parsed over, so the file's own metrics block wins.
// Rejected: setting it in ThemeWith, which would overwrite that block.
func designMetrics() core.Metrics {
	return core.Metrics{Unit: gridUnit, Leading: leading, Steps: spacingSteps}
}
