package window

import (
	"github.com/gascoigne-ai/gascoigne-workshop/internal/ui/header/envchip"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/ui/sizes"
	"testing"

	w "github.com/gascoigne-ai/uitoolkit/core"
	. "github.com/gascoigne-ai/uitoolkit/view"
	. "github.com/gascoigne-ai/uitoolkit/widget"
)

// The inline status bar template renders exactly what the Go view it replaced did.
func TestStatusBarTemplateMatchesTheGoView(t *testing.T) {
	a := testApp(t)
	a.notices.SetStatus("Sent 200 OK in 120ms")
	goView := Row(H(sizes.StatusH), PadXOf(w.GutterOf), GapOf(w.GutterOf), Bg(w.Frame), Control("statusbar"), BorderT(w.Border),
		Text(a.notices.Status(), Small(), Muted(), Ellipsis(), Grow(1)),
		Button("Log", W(44), H(20), OnClick(a.over.Calls().Open), Tooltip("Show the log of calls")),
		Row(OnClick(a.OpenWelcome), Tooltip("What is in this version"),
			Text(version, Small(), Muted()),
		),
	)
	tplView := a.statusBar()
	Layout(a.ctx, goView, 900, sizes.StatusH)
	Layout(a.ctx, tplView, 900, sizes.StatusH)
	if got, want := Dump(tplView), Dump(goView); got != want {
		t.Fatalf("template:\n%s\nGo:\n%s", got, want)
	}
}

// The header template renders exactly what the Go view it replaced did.
func TestHeaderTemplateMatchesTheGoView(t *testing.T) {
	a := testApp(t)
	toggle := OnClick(func() { a.over.Settings.Toggle() })
	goView := Row(H(headerH), PadXOf(w.GutterOf), Bg(w.Hero), Control("hero"),
		Text(a.col().Name, Bold(), Ellipsis(), Shrink(), MinW(48), Color(w.HeroText)),
		Spacer(),
		envchip.New(envchip.Deps{Envs: envchipHost{a}, Menus: envchipHost{a}, Dialogs: envchipHost{a}}).View(a.ctx),
		Spacer(WOf(w.GutterOf)),
		Row(W(headerH), toggle, Tooltip(a.hint("Settings", "settings")),
			GearIcon(Grow(1), Color(w.HeroMuted), HoverColor(w.HeroText)),
		),
	)
	tplView := a.header.View(a.ctx)
	Layout(a.ctx, goView, 900, headerH)
	Layout(a.ctx, tplView, 900, headerH)
	if got, want := Dump(tplView), Dump(goView); got != want {
		t.Fatalf("template:\n%s\nGo:\n%s", got, want)
	}
}
