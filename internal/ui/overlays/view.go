package overlays

import (
	"cmp"

	"github.com/gascoigne-ai/gascoigne-workshop/internal/ui/overlays/menus"
	w "github.com/gascoigne-ai/uitoolkit/core"
	. "github.com/gascoigne-ai/uitoolkit/view"
	"github.com/gascoigne-ai/uitoolkit/widget"
)

// Views are the overlays of the window, one node per slot of its view.
// A slot of a closed overlay is nil, which the window leaves out.
type Views struct {
	Settings, Picker, Browser, Popup, Dialog, CallLog, Toasts Node
}

// Views builds the overlays, in the order the window stacks them. Each
// slot is its own node, not one fragment: the window keeps its slot names.
func (c *Component) Views(ctx *w.Ctx) Views {
	return Views{
		Settings: c.Settings.View(ctx),
		Picker:   c.pickerView(ctx),
		Browser:  c.Browser.View(ctx),
		Popup:    menus.View(ctx),
		Dialog:   c.dialogView(ctx),
		CallLog:  c.calls.View(ctx, windowSize{c}),
		Toasts:   c.Toasts.View(ctx.Sizes),
	}
}

// windowSize is the window as the call trace asks for it.
type windowSize struct{ *Component }

// Size is the window's size in logical pixels.
func (host windowSize) Size() (int, int) { return host.deps.Window.Size() }

// pickerView is the destination picker while it is open, nothing otherwise.
func (c *Component) pickerView(ctx *w.Ctx) Node {
	if c.picker == nil {
		return nil
	}
	return c.picker.View(ctx, c.pickerHost)
}

// dialogView is the open dialog, nothing when none is open. A dialog's own
// content, an MCP tool's typed form for one, sits between its body and its
// input.
func (c *Component) dialogView(ctx *w.Ctx) Node {
	open := c.dialog
	if open == nil {
		return nil
	}
	form := dialogForm(ctx, open)
	return widget.MessageDialog(&open.DialogState, W(cmp.Or(open.width, ctx.Sizes.DialogW)), Moved(&open.move), OnDismiss(c.CloseDialog),
		If(form != nil, form),
	)
}

// dialogForm is the content of a dialog, nothing for the others.
func dialogForm(ctx *w.Ctx, open *dialog) Node {
	if open.content == nil {
		return nil
	}
	return open.content(ctx)
}
