package app

import (
	"time"

	"github.com/gascoigne-ai/uitoolkit/render"
)

var _ render.Host = (*App)(nil)

// UseInput sets where a frame's raw input comes from: the window the app
// runs in (its ReadInput).
func (a *App) UseInput(read func() render.InputState) { a.readInput = read }

// Layout implements render.Host. The UI is laid out in logical pixels; the
// canvas is the window size times the display's scale factor so text and
// lines stay sharp on HiDPI displays.
func (a *App) Layout(width, height int, scale float64) (int, int) {
	f := frameSize(width, height, scale, a.displayScale(scale), a.uiScale())
	a.window.Resize(f.LW, f.LH, f.Scale, f.WindowScale)
	return f.SW, f.SH
}

// Update implements render.Host: it samples input and runs one frame. The
// window's title is fixed at its start: the renderer's window has no call to
// change it later.
func (a *App) Update() error {
	var raw render.InputState
	if a.readInput != nil {
		raw = a.readInput()
	}
	a.window.Step(a.sampler.Sample(raw, a.window.Feel()).Scaled(a.window.Scale()))
	return nil
}

// Draw implements render.Host. It paints the tree of the last step, built
// again only when something changed after that tree was built, and reports
// whether it painted.
func (a *App) Draw(screen render.Canvas) bool { return a.window.Draw(screen) }

// Cursor implements render.Host: the shape the widgets of the last frame
// asked for.
func (a *App) Cursor() render.Cursor { return a.window.Cursor() }

var _ render.Scheduler = (*App)(nil)

// NextFrame implements render.Scheduler: the next turn is due after one tick of
// the pacer's rate, which drops once the window has been idle for a while.
// Without it the renderer would run a turn at every tick of its own, at the
// full rate, whatever the window shows.
func (a *App) NextFrame() time.Time {
	return time.Now().Add(time.Second / time.Duration(a.window.TPS()))
}

// SetWaker implements render.Scheduler. The app does not use it: messages from
// goroutines wait for the next turn, at most one idle tick away.
func (a *App) SetWaker(render.Waker) {}

// WantsDraw implements render.Scheduler: whether Draw would paint now.
func (a *App) WantsDraw() bool { return a.window.WantsDraw() }
