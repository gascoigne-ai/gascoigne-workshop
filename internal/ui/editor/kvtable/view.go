package kvtable

import (
	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/request"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/ui/editor/kvtable/logic"
	. "github.com/gascoigne-ai/uitoolkit/view"
	"github.com/gascoigne-ai/uitoolkit/widget"
	// The view DSL is dot-imported so views read as a tree: Row(...), Text(...).
	w "github.com/gascoigne-ai/uitoolkit/core"
)

// Look is what the pane around a table decides about it.
type Look struct {
	Caption        string // the title above the rows, "" leaves the row out
	FlagDuplicates bool   // mark rows that repeat a name
}

// View is the table with the given padding around it, or its rows as text
// while it is in bulk-edit mode.
func (c *Component) View(ctx *w.Ctx, table logic.Table, look Look, scroll *widget.ScrollState, pad int) Node {
	if c.bulk != nil && c.bulk.Table == table {
		return c.bulkView(ctx, table, look, pad)
	}
	spec := widget.TableSpec{
		Styler: c.deps.Styles.CellStyler(table.Tab.Req),
		State:  c.Widths(table.Kind),
	}
	c.editable(ctx, &spec, table, look)
	return widget.Scroll(scroll, Pad(pad), Gap(ctx.Sizes.TightGap),
		c.captionRow(ctx, table, look),
		widget.Table(spec),
	)
}

// editable fills in the table: checkboxes, the cell edit, the drag handles
// and the row menu.
func (c *Component) editable(ctx *w.Ctx, spec *widget.TableSpec, table logic.Table, look Look) {
	rows := c.rows(table)
	spec.Editable = true
	spec.Columns = []string{"Name", "Value", "Description"}
	spec.Weights = []float64{28, 40, 32}
	spec.Rows = kvRows(*rows, look.FlagDuplicates)
	spec.Placeholder = spec.Columns
	spec.AllChecked = request.AllEnabled(*rows)
	spec.OnToggleAll = func() {
		c.Commit()
		c.applyRows(table, func(rows []request.KV) []request.KV { return request.SetAll(rows, !request.AllEnabled(rows)) })
	}
	spec.OnToggle = func(index int) {
		c.Commit()
		c.applyRows(table, func(rows []request.KV) []request.KV {
			rows[index].Enabled = !rows[index].Enabled
			return rows
		})
	}
	spec.OnDelete = func(index int) {
		c.Commit()
		c.applyRows(table, func(rows []request.KV) []request.KV { return request.DeleteRow(rows, index) })
	}
	spec.OnGrabRow = func(row int) { c.GrabRow(table, row) }
	spec.OnDragOverRow = c.dragRowOver
	spec.OnEditCell = func(row, col int) { c.BeginEdit(table, row, col) }
	spec.OnRowMenu = func(row, posX, posY int) { c.deps.Menus.Open(posX, posY, c.rowMenuItems(ctx, table, row)) }
	if edit := c.edit; edit != nil && edit.Table == table {
		spec.Editing = &widget.TableEdit{Row: edit.Row, Col: edit.Col, Field: &edit.field, OnEnter: func() { c.Commit() }, OnTab: c.tabEdit, Options: widget.TextMenu(&edit.field)}
	}
	if sel := c.selected; sel != nil && sel.Table == table && sel.Row < len(*rows) {
		spec.Selected = &sel.Row
	}
}

// captionRow is what both views show above the rows: the pane's title,
// and for editable tables the switch to bulk editing. An empty title
// leaves the row out. Switching to text keeps the caption in place.
func (c *Component) captionRow(ctx *w.Ctx, table logic.Table, look Look) Node {
	return If(look.Caption != "", Row(H(ctx.Sizes.Row),
		Caption(look.Caption),
		Spacer(),
		widget.LinkButton(logic.BulkLabel(c.bulk != nil), Tooltip("Edit all rows as text, one per line"), OnClick(func() { c.ToggleBulk(table) })),
	))
}

// bulkView shows the rows as text under the same caption.
func (c *Component) bulkView(ctx *w.Ctx, table logic.Table, look Look, pad int) Node {
	return Col(Grow(1), Pad(pad), Gap(ctx.Sizes.TightGap),
		c.captionRow(ctx, table, look),
		widget.Area(&c.bulk.area, Grow(1), Bg(w.Sunken), widget.TextMenu(&c.bulk.area.TextField)),
	)
}
