package auth

import (
	"slices"

	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/request"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/send/requestedit"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/workspace/tabs"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/ui/sizes"
	. "github.com/gascoigne-ai/uitoolkit/view"
	"github.com/gascoigne-ai/uitoolkit/widget"

	// The view DSL is dot-imported so views read as a tree: Row(...), Text(...).
	w "github.com/gascoigne-ai/uitoolkit/core"
)

// authChoice is one option of the key location chooser.
type authChoice struct {
	id    request.KeyIn
	label string
}

// authField is one input of an auth type: a text field, or the key
// location chooser when choices are given (it has no id: it is not text).
// id names the text field's place in the request's Auth, which the editor
// package knows.
type authField struct {
	id      requestedit.AuthField
	label   string
	secret  bool
	choices []authChoice
}

// authType is a way to authenticate and the fields it needs. The table
// is the whole definition: the pane and the stored values follow it.
type authType struct {
	id     request.AuthType
	label  string
	fields []authField
}

var authTypes = []authType{
	{id: request.AuthNone, label: "None"},
	{id: request.AuthBearer, label: "Bearer", fields: []authField{
		{id: requestedit.AuthToken, label: "Token", secret: true},
	}},
	{id: request.AuthBasic, label: "Basic", fields: []authField{
		{id: requestedit.AuthUser, label: "User"},
		{id: requestedit.AuthPassword, label: "Password", secret: true},
	}},
	{id: request.AuthAPIKey, label: "API key", fields: []authField{
		{id: requestedit.AuthKeyName, label: "Name"},
		{id: requestedit.AuthKeyValue, label: "Value", secret: true},
		{label: "Add to",
			choices: []authChoice{{request.KeyInHeader, "Header"}, {request.KeyInQuery, "Query"}}},
	}},
}

// authTypeOf is the table entry for an auth type id ("" is none).
func authTypeOf(id request.AuthType) authType {
	for _, described := range authTypes {
		if described.id == id {
			return described
		}
	}
	return authTypes[0]
}

// typeLabels are the labels of the type chooser, one segmented group.
func typeLabels() []string {
	labels := make([]string, len(authTypes))
	for i, described := range authTypes {
		labels[i] = described.label
	}
	return labels
}

// authFieldByID finds a field in any type.
func authFieldByID(id requestedit.AuthField) (authField, bool) {
	for _, described := range authTypes {
		for _, field := range described.fields {
			if field.id == id {
				return field, true
			}
		}
	}
	return authField{}, false
}

// View is the Auth pane of tab: a type chooser and the fields of that type.
// scroll is the pane's scroll state.
func (c *Component) View(ctx *w.Ctx, tab *tabs.Tab, scroll *widget.ScrollState) Node {
	current := authTypeOf(tab.Req.Auth.Type)
	hasSecret := slices.ContainsFunc(current.fields, func(field authField) bool { return field.secret })
	typeW := sizes.ChipW(ctx, typeLabels()...)
	typeChip := func(_ int, at authType) Node {
		pick := func() { c.edit(tab, requestedit.AuthTypeChosen{Type: at.id}) }
		return widget.SegmentChip(at.label, at.id == current.id, W(typeW), OnClick(pick))
	}
	fieldRow := func(_ int, field authField) Node { return c.authFieldRow(ctx, tab, field) }
	return widget.Scroll(scroll, Pad(ctx.Sizes.Gutter), Gap(ctx.Sizes.LooseGap),
		Row(H(ctx.Sizes.Row), Gap(ctx.Sizes.TightGap),
			For(authTypes, typeChip),
		),
		If(len(current.fields) == 0, Lines("No authentication", w.Muted)),
		For(current.fields, fieldRow),
		If(hasSecret, widget.CheckRow(c.state(tab).showSecrets, OnClick(func() { c.toggleSecrets(tab) }),
			Text("Show secrets"),
		)),
	)
}

// authFieldRow is the row of one field: a chooser lights the stored
// choice, or its first one while nothing is stored; a text field is masked
// while it is secret and the secrets are hidden.
func (c *Component) authFieldRow(ctx *w.Ctx, tab *tabs.Tab, field authField) Node {
	if field.choices != nil {
		stored := tab.Req.Auth.KeyIn
		var labels []string
		for _, choice := range field.choices {
			labels = append(labels, choice.label)
		}
		chipW := sizes.ChipW(ctx, labels...)
		choiceChip := func(_ int, choice authChoice) Node {
			pick := func() { c.edit(tab, requestedit.AuthKeyInChosen{In: choice.id}) }
			lit := stored == choice.id || (stored == "" && choice.id == request.KeyInHeader)
			return widget.SegmentChip(choice.label, lit, W(chipW), OnClick(pick))
		}
		return widget.FormRow(field.label, sizes.LabelColumnOf(ctx.Sizes),
			Row(Gap(ctx.Sizes.TightGap),
				For(field.choices, choiceChip),
			),
		)
	}
	input := c.Field(tab, field.id)
	input.Masked = field.secret && !c.state(tab).showSecrets
	sync := func() { c.edit(tab, requestedit.AuthFieldSet{Field: field.id, Value: input.Text}) }
	return widget.FormRow(field.label, sizes.LabelColumnOf(ctx.Sizes),
		widget.Field(input, Grow(1), Bg(w.Sunken), OnChange(sync), widget.TextMenu(input)),
	)
}
