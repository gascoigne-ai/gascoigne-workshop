package graphql

import (
	"fmt"

	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/request"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/send"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/send/requestedit"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/workspace/tabs"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/ui/format"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/ui/sizes"
	"github.com/gascoigne-ai/uitoolkit/core"
	. "github.com/gascoigne-ai/uitoolkit/view"
	"github.com/gascoigne-ai/uitoolkit/widget"
)

// View is the editor of the GraphQL body of tab: the query, the variables as
// JSON, and a button that asks the server for its schema.
func (c *Component) View(ctx *core.Ctx, tab *tabs.Tab) Node {
	st := c.state(tab)
	query := c.deps.Query.Area(tab)
	syncQuery := func() { editRequest(tab, requestedit.BodyTyped{Text: query.Text}) }
	syncVars := func() { editRequest(tab, requestedit.VarsTyped{Text: st.vars.Text}) }
	status, valid := format.JSONStatus(st.vars.Text)
	statusColor := core.Error
	if valid {
		statusColor = core.OK
	}
	query.Styler = nil
	operations := 0
	if st.schema != nil {
		operations = len(st.schema.Operations)
	}
	openSchema := func(posX, posY int) { c.deps.Window.Open(posX, posY, c.schemaMenu(tab, st)) }
	tightGap := ctx.Sizes.TightGap
	return Col(Grow(1), Gap(tightGap),
		Row(H(ctx.Sizes.Row), Gap(tightGap),
			Caption("Query"),
			Spacer(),
			If(operations > 0, widget.Button(fmt.Sprintf("Schema (%d)", operations), MinWOf(sizes.ActionWOf), OnClickAt(openSchema),
				Tooltip("Pick an operation: the query and variables are replaced by a starter for it"))),
			widget.Button("Load schema", MinWOf(sizes.ActionWOf), OnClick(func() { c.loadSchema(tab) }),
				Tooltip("Ask the server for its types; the answer opens in the response")),
		),
		widget.Area(query, Grow(3), Bg(core.Sunken), OnChange(syncQuery), widget.TextMenu(&query.TextField)),
		Row(H(ctx.Sizes.Label), Gap(tightGap),
			Caption("Variables (JSON)"),
			Spacer(),
			If(st.vars.Text != "", Text(status, Small(), Color(statusColor))),
		),
		widget.Area(&st.vars, Grow(1), Bg(core.Sunken), OnChange(syncVars), widget.TextMenu(&st.vars.TextField)),
	)
}

// loadSchema sends the introspection query to the tab's URL, with its
// headers and credentials, and shows the answer as the response.
func (c *Component) loadSchema(tab *tabs.Tab) {
	src := tab.Req.Clone()
	src.Method, src.BodyType = "POST", request.BodyGraphQL
	src.Body, src.GraphQLVars = send.IntrospectionQuery, ""
	c.deps.Sends.Dispatch(tab, src)
}

// schemaMenu lists the operations of the loaded schema; picking one
// replaces the tab's query and variables with a starter for it.
func (c *Component) schemaMenu(tab *tabs.Tab, st *state) []widget.MenuItem {
	if st.schema == nil {
		return nil
	}
	items := make([]widget.MenuItem, 0, len(st.schema.Operations))
	for _, op := range st.schema.Operations {
		items = append(items, widget.MenuItem{Label: op.Label, Run: func() { c.useOperation(tab, st, op) }})
	}
	return items
}

// useOperation puts the starter query and variables of op into the tab.
func (c *Component) useOperation(tab *tabs.Tab, st *state, op send.Operation) {
	*c.deps.Query.Area(tab) = widget.NewTextArea(op.Query)
	st.vars = widget.NewTextArea(op.Variables)
	editRequest(tab, requestedit.OperationChosen{Query: op.Query, Variables: op.Variables})
}
