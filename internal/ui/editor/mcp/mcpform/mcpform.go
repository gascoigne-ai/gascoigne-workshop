// Package mcpform is the dialog form of an MCP tool call: one input per
// property of the tool's schema, composing the call for the message box.
package mcpform

import (
	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/request"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/ui/sizes"
	w "github.com/gascoigne-ai/uitoolkit/core"
	. "github.com/gascoigne-ai/uitoolkit/view"
	. "github.com/gascoigne-ai/uitoolkit/widget"
	"maps"
)

// Form is the dialog content of a tool call: one input per property.
type Form struct {
	Tool    request.MCPTool
	Inputs  map[string]*TextField // text, number and JSON fields
	Choices map[string]string     // boolean and enum fields: the chosen value, "" for unset
	Problem string                // why the last attempt was refused
	fields  []request.ToolField
	scroll  ScrollState
}

// Host is what the form asks of the application.
type Host interface {
	// Submit is called when Enter is pressed in a field.
	Submit()
}

// New is the form of tool, with each field at its default.
func New(tool request.MCPTool) *Form {
	form := &Form{Tool: tool, fields: request.ToolFields(tool.Schema), Inputs: map[string]*TextField{}, Choices: map[string]string{}}
	for _, field := range form.fields {
		switch field.Kind {
		case request.FieldBoolean, request.FieldEnum:
			form.Choices[field.Name] = initialChoice(field)
		default:
			input := NewTextField(field.Initial())
			form.Inputs[field.Name] = &input
		}
	}
	return form
}

// Empty reports a tool with no properties: it needs no form.
func (form *Form) Empty() bool { return len(form.fields) == 0 }

// initialChoice is where a boolean or enum starts: its default, else the
// first option when the argument is required, else unset (so it is left
// out of the call).
func initialChoice(field request.ToolField) string {
	switch {
	case len(field.Default) > 0:
		return field.Initial()
	case field.Required && field.Kind == request.FieldBoolean:
		return "false"
	case field.Required && len(field.Enum) > 0:
		return request.ToolField{Kind: request.FieldEnum, Default: field.Enum[0]}.Initial()
	}
	return ""
}

// values are the form's entries by field name, as typed or chosen.
func (form *Form) values() map[string]string {
	out := map[string]string{}
	for name, input := range form.Inputs {
		out[name] = input.Text
	}
	maps.Copy(out, form.Choices)
	return out
}

// Arguments is the JSON object of the entries, or the error saying which
// value is wrong.
func (form *Form) Arguments() (string, error) {
	return request.Arguments(form.fields, form.values())
}

// Command is the composer text of the call the form describes, or the
// error saying which value is wrong.
func (form *Form) Command() (string, error) {
	args, err := form.Arguments()
	if err != nil {
		return "", err
	}
	return "call " + form.Tool.Name + " " + args, nil
}

// View is the fields of the form, scrolling when there are many.
func (form *Form) View(ctx *w.Ctx, host Host) Node {
	looseGap := ctx.Sizes.LooseGap
	fieldView := func(_ int, field request.ToolField) Node { return form.fieldView(ctx, field, host) }
	return Col(Gap(looseGap),
		If(form.Tool.Description != "", Lines(form.Tool.Description, w.Muted)),
		Scroll(&form.scroll, MaxH(sizes.FormMaxHOf(ctx.Sizes)), Gap(looseGap),
			For(form.fields, fieldView),
		),
		If(form.Problem != "", Text(form.Problem, Small(), Color(w.Error))),
	)
}

// fieldView is one field: its name (starred when required) with its
// description, then the input of its kind.
func (form *Form) fieldView(ctx *w.Ctx, field request.ToolField, host Host) Node {
	name := field.Name
	if field.Required {
		name += " *"
	}
	return Col(Gap(ctx.Sizes.Steps.Hair), // the gap between the name row of a field and its input
		Row(H(ctx.Sizes.Label), Gap(ctx.Sizes.LooseGap),
			Text(name, Small(), Bold()),
			If(field.Description != "", Text(field.Description, Small(), Muted(), Ellipsis(), Grow(1))),
		),
		form.input(ctx, field, host),
	)
}

// input is the input of a field's kind: a ticked row for a boolean, a row
// of choices for an enum, a text field for the rest.
func (form *Form) input(ctx *w.Ctx, field request.ToolField, host Host) Node {
	rowH := ctx.Sizes.Row
	switch field.Kind {
	case request.FieldBoolean:
		on := form.Choices[field.Name] == "true"
		toggle := func() { form.Choices[field.Name] = boolText(!on) }
		return CheckRow(on, OnClick(toggle),
			Text(form.boolHint(field), Small(), Muted()),
		)
	case request.FieldEnum:
		choice := func(_ int, option string) Node {
			label := option
			if option == "" {
				label = "none"
			}
			pick := func() { form.Choices[field.Name] = option }
			return SegmentChip(label, form.Choices[field.Name] == option, H(rowH), OnClick(pick))
		}
		return Row(H(rowH), Gap(ctx.Sizes.TightGap),
			For(form.enumOptions(field), choice),
		)
	}
	input := form.Inputs[field.Name]
	if input == nil {
		return nil
	}
	return Field(input, H(rowH), Bg(w.Sunken), OnEnter(host.Submit), TextMenu(input))
}

func boolText(on bool) string {
	if on {
		return "true"
	}
	return "false"
}

// boolHint says whether an untouched optional boolean is sent.
func (form *Form) boolHint(field request.ToolField) string {
	if form.Choices[field.Name] == "" {
		return "not sent"
	}
	return "sent as " + form.Choices[field.Name]
}

// enumOptions are the values of an enum's buttons, one per option; an
// optional field also has "" (the "none" button) that leaves it out.
func (form *Form) enumOptions(field request.ToolField) []string {
	options := []string{}
	if !field.Required {
		options = append(options, "")
	}
	for _, option := range field.Enum {
		options = append(options, request.ToolField{Kind: request.FieldEnum, Default: option}.Initial())
	}
	return options
}
