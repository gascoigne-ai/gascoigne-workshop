package assertions

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/send/requestedit"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/workspace/tabs"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/ui/sizes"
	. "github.com/gascoigne-ai/uitoolkit/view"
	"github.com/gascoigne-ai/uitoolkit/widget"

	// The view DSL is dot-imported so views read as a tree: Row(...), Text(...).
	w "github.com/gascoigne-ai/uitoolkit/core"
)

// timeoutText is a timeout as shown in its field; 0 (the default) is blank.
func timeoutText(sec int) string {
	if sec <= 0 {
		return ""
	}
	return strconv.Itoa(sec)
}

// SettingsView is the request's Settings pane of tab: the per-request
// options: timeout, redirects and certificate checks.
func (c *Component) SettingsView(ctx *w.Ctx, tab *tabs.Tab, scroll *widget.ScrollState) Node {
	timeout := &c.state(tab).timeout
	timeoutHint := fmt.Sprintf("blank = default (%d s)", c.deps.Defaults.DefaultTimeout()/time.Second)
	toggleRedirects := func() { c.edit(tab, requestedit.NoRedirectsToggled{}) }
	toggleVerify := func() { c.edit(tab, requestedit.InsecureTLSToggled{}) }
	const timeoutLabel = "Timeout (seconds)"
	return widget.Scroll(scroll, Pad(ctx.Sizes.Gutter), Gap(ctx.Sizes.LooseGap),
		widget.FormRow(timeoutLabel, sizes.LabelColumnW(ctx, timeoutLabel),
			widget.Field(timeout, WOf(sizes.ActionWOf), Bg(w.Sunken), OnChange(func() { c.timeoutEdited(tab) }), widget.TextMenu(timeout)),
			Text(timeoutHint, Small(), Muted()),
		),
		widget.CheckRow(!tab.Req.NoRedirects, OnClick(toggleRedirects),
			Text("Follow redirects"),
		),
		widget.CheckRow(!tab.Req.InsecureTLS, OnClick(toggleVerify),
			Text("Verify the server certificate"),
			Text("off accepts self-signed certificates", Small(), Muted()),
		),
	)
}

// timeoutEdited applies the typed timeout; text that is not a whole
// number of seconds is undone in the same field, which keeps its address
// because the view holds the pointer across the frame.
func (c *Component) timeoutEdited(tab *tabs.Tab) {
	field := &c.state(tab).timeout
	text := strings.TrimSpace(field.Text)
	if text == "" {
		c.edit(tab, requestedit.TimeoutSet{Seconds: 0})
		return
	}
	n, err := strconv.Atoi(text)
	if err != nil || n < 0 {
		*field = widget.NewTextField(timeoutText(tab.Req.TimeoutSec))
		field.Focused = true
		return
	}
	c.edit(tab, requestedit.TimeoutSet{Seconds: n})
}
