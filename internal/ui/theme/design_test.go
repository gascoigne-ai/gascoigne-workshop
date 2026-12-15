package theme

import (
	"testing"

	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/settings"
	"github.com/gascoigne-ai/uitoolkit/core"
)

func TestBuiltInThemesStateTheSizeVariables(t *testing.T) {
	want := core.Steps{Hair: 1, Near: 2, Tight: 3, Loose: 4, Label: 5, Gutter: 6, Dialog: 8}
	for _, choice := range ThemeChoices {
		prefs := settings.Default()
		prefs.Theme = choice.ID
		got := ThemeWith(prefs).Metrics
		if got.Unit != 2 || got.Leading != 0 || got.Steps != want {
			t.Errorf("%s: metrics %+v", choice.ID, got)
		}
	}
}

func TestAUserThemesMetricsWinOverTheSizeVariables(t *testing.T) {
	dir := t.TempDir()
	writeTheme(t, dir, "airy.json", `{"metrics": {"leading": 3, "steps": {"gutter": 7}}}`)
	themes, problems := LoadUserThemes(dir)
	if len(problems) != 0 {
		t.Fatal(problems)
	}
	SetUserThemes(themes)
	t.Cleanup(func() { SetUserThemes(nil) })
	prefs := settings.Default()
	prefs.Theme = "airy"
	got := ThemeWith(prefs).Metrics
	if got.Unit != 2 || got.Leading != 3 || got.Steps.Gutter != 7 || got.Steps.Near != 2 {
		t.Errorf("metrics %+v", got)
	}
}
