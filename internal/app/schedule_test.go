package app

import (
	"testing"
	"time"

	ebitenrender "github.com/gascoigne-ai/uitoolkit/backend/ebiten"
	"github.com/gascoigne-ai/uitoolkit/core"
)

// The renderer runs a Host that is not a Scheduler at every tick of its own,
// at the full rate. The app asks for a turn at its pacer's rate and for a draw
// only when something changed.
func TestTheAppAsksForTurnsAtThePacersRateAndDrawsOnlyWhenChanged(t *testing.T) {
	app, err := NewApp(Options{Device: ebitenrender.NewDevice()})
	if err != nil {
		t.Fatal(err)
	}
	app.Layout(1280, 800, 1)
	app.window.Step(core.Input{})
	screen := ebitenrender.NewDevice().NewOffscreen(1280, 800)
	app.Draw(screen)
	if app.WantsDraw() {
		t.Error("WantsDraw after a draw with no change, want false")
	}
	wait := time.Until(app.NextFrame())
	if wait <= 0 || wait > time.Second/10 {
		t.Errorf("NextFrame is %v away, want within one idle tick", wait)
	}
	app.window.Step(core.Input{Click: true, X: 600, Y: 300})
	if !app.WantsDraw() {
		t.Error("WantsDraw after a click, want true")
	}
}
