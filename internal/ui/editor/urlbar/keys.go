package urlbar

import (
	"github.com/gascoigne-ai/uitoolkit/core"
	"github.com/gascoigne-ai/uitoolkit/engine"
)

// Typing reports whether the URL field of the current tab has the keyboard,
// or an open list does (its search box is a text field). A hidden tab's field
// may keep a stale Focused, so only the current one counts.
func (c *Component) Typing() bool {
	current := c.deps.Tabs.Current()
	return c.MenuOpen() || (current != nil && c.Field(current).Focused)
}

// HoldsKeyboard reports whether a drop-down has the keyboard: its list is
// open, or the closed control was focused with Tab and takes Enter and Space.
// The window asks it together with core.Ctx.KeyboardHeld, which also says
// yes for text fields the window's shortcuts have always run beside.
func (c *Component) HoldsKeyboard() bool {
	return c.MenuOpen() || c.protocolMenu.Focused || c.methodMenu.Focused
}

// FocusedControl names the closed drop-down Tab has focused, "protocol" or
// "method", and is empty when neither is.
func (c *Component) FocusedControl() string {
	switch {
	case c.protocolMenu.Focused:
		return "protocol"
	case c.methodMenu.Focused:
		return "method"
	}
	return ""
}

// Keys reports whether the frame's keys are the URL field's, which it
// handles itself: Undo and Redo, and a frame of keys that type text (a binding
// with no Ctrl or Alt, no function key, not Delete waits until no text
// field has the keyboard, engine.Binding.TypesText). It claims nothing while
// the field is not the current tab's focused one. Escape is never claimed: it
// still cancels a running request. Ctrl+Enter, Ctrl+L and Ctrl+Space are the
// application's. The application offers the keys when no overlay is open.
func (c *Component) Keys(in core.Input) bool {
	if c.MenuOpen() {
		// an open list takes the whole frame (Enter picks, the arrows move its
		// highlight); Escape stays the window's, which closes it
		return !in.Escape
	}
	if !c.Typing() {
		return false
	}
	return in.Undo || in.Redo || typesOnly(in)
}

// typesOnly reports whether every key of the frame is one a text field is
// typed with, under the modifiers held. ui/editor/body and ui/response have a
// copy each (siblings may not import each other); the toolkit would own it as
// engine.TypesOnly, which waits for the user's approval of a change to
// uitoolkit.
func typesOnly(in core.Input) bool {
	if in.Escape || len(in.Keys) == 0 {
		return false
	}
	for _, key := range in.Keys {
		binding := engine.Binding{Key: key, Ctrl: in.Ctrl, Shift: in.Shift, Alt: in.Alt, Bound: true}
		if !binding.TypesText() {
			return false
		}
	}
	return true
}
