// Package uitest holds what the tests of the ui packages share: the sizes of
// the default theme, which the toolkit derives from the measured line heights
// and no longer exports as constants.
package uitest

import (
	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/settings"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/ui/theme"
	ebitenrender "github.com/gascoigne-ai/uitoolkit/backend/ebiten"
	"github.com/gascoigne-ai/uitoolkit/core"
)

// Sizes are the sizes of the default theme at scale 1, the ones a test
// context built from settings.Default has.
var Sizes = defaultSizes()

func defaultSizes() core.Sizes {
	ctx, err := core.NewCtx(theme.ThemeWith(settings.Default()), ebitenrender.NewDevice())
	if err != nil {
		panic("uitest: " + err.Error())
	}
	return ctx.Sizes
}
