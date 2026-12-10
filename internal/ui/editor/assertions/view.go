package assertions

import (
	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/send/assert"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/send/requestedit"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/workspace/tabs"
	. "github.com/gascoigne-ai/uitoolkit/view"
	"github.com/gascoigne-ai/uitoolkit/widget"

	// The view DSL is dot-imported so views read as a tree: Row(...), Text(...).
	w "github.com/gascoigne-ai/uitoolkit/core"
)

// assertionsHelp says how assertions are written. Text does not wrap by
// itself, so the lines are broken to fit the narrowest pane
// (396 px inside 420) in the small font.
const assertionsHelp = "One assertion per line: status == 200, time < 500ms, header\n" +
	"Content-Type contains json, body contains \"ok\", json items.length > 0,\n" +
	"json items[0].name == \"a\". set token = json access_token keeps a value\n" +
	"as {{token}} for later requests. Lines starting with # are notes."

// View is the request's Tests pane of tab: how assertions are written, and
// the area they are typed in.
func (c *Component) View(ctx *w.Ctx, tab *tabs.Tab, _ *widget.ScrollState) Node {
	state := c.state(tab)
	sync := func() {
		c.edit(tab, requestedit.TestsTyped{Text: state.tests.Text})
		state.results = assert.Run(tab.Req.Tests, tab.Resp) // live, against the response on screen
	}
	return Col(Grow(1), Pad(ctx.Sizes.Gutter), Gap(ctx.Sizes.LooseGap),
		Lines(assertionsHelp, w.Muted, Small()),
		widget.Area(&state.tests, Grow(1), Bg(w.Sunken), OnChange(sync), widget.TextMenu(&state.tests.TextField)),
	)
}

// ResultsView is the response's Tests pane of tab: what the assertions
// found, scrolled with scroll.
func (c *Component) ResultsView(ctx *w.Ctx, tab *tabs.Tab, scroll *widget.ScrollState) Node {
	results := c.Results(tab)
	if len(results) == 0 {
		return Col(Grow(1), Pad(ctx.Sizes.Gutter),
			Text("No assertions. Write them in the request's Tests tab.", Muted()),
		)
	}
	return widget.Scroll(scroll, Pad(ctx.Sizes.Gutter), Gap(ctx.Sizes.NearGap),
		Text(assert.Summary(results), Bold()),
		For(results, resultRow),
	)
}

// resultRow is one assertion of the response's Tests pane, marked and
// colored by whether it passed.
func resultRow(_ int, result assert.Result) Node {
	mark, color := "\u2713 ", w.OK
	text := result.Line
	if !result.OK {
		mark, color = "\u2717 ", w.Error
		if result.Detail != "" {
			text += "  \u2014  " + result.Detail
		}
	}
	return Text(mark+text, Color(color), Mono())
}
