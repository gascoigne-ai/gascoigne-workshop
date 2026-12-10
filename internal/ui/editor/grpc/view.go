package grpc

import (
	"reflect"

	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/request"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/send/requestedit"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/workspace/tabs"
	"github.com/gascoigne-ai/uitoolkit/core"
	. "github.com/gascoigne-ai/uitoolkit/view"
	"github.com/gascoigne-ai/uitoolkit/widget"
)

// source is one choice of where the methods come from: Reflection or
// Proto files.
type source struct {
	label  string
	width  int
	chosen bool
	pick   func()
}

// protoList is one list of paths, files or import paths.
type protoList struct {
	list     requestedit.ProtoList
	caption  string
	addLabel string
	addWidth int
	add      func()
}

// Widths of the pane's chips and buttons, sized to their labels.
const (
	reflectionChipW = 92
	protoFilesChipW = 96
	addFileButtonW  = 96
	addPathButtonW  = 84
)

// View is the Proto tab of a gRPC request: where its methods come from, the
// server's reflection or .proto files (the user's choice of a tab of its
// own). Files are picked with the file dialog; import paths are typed, since
// the dialogs pick files only and a folder mode would touch every dialog
// program. Drawing the pane while files show starts the read of them, so a
// problem shows while the user edits; there is no other frame work.
func (c *Component) View(ctx *core.Ctx, tab *tabs.Tab, scroll *widget.ScrollState) Node {
	st := c.state(tab)
	st.dir = c.deps.Vars.Folder(tab.Req)
	shown := st.filesShown(tab.Req)
	if shown {
		c.startCheck(st, tab)
	}
	chooseReflection := func() {
		st.filesChosen = false
		if !reflect.DeepEqual(tab.Req.Proto, request.ProtoSource{}) {
			editRequest(tab, requestedit.ReflectionChosen{})
		}
	}
	sources := []source{
		{label: "Reflection", width: reflectionChipW, chosen: !shown, pick: chooseReflection},
		{label: "Proto files", width: protoFilesChipW, chosen: shown, pick: func() { st.filesChosen = true }},
	}
	lists := []protoList{
		{list: requestedit.ProtoFiles, caption: "Files", addLabel: "Add file...", addWidth: addFileButtonW,
			add: func() { c.addFile(st, tab) }},
		{list: requestedit.ImportPaths, caption: "Import paths", addLabel: "Add path", addWidth: addPathButtonW,
			add: func() { editRequest(tab, requestedit.ProtoPathAdded{List: requestedit.ImportPaths}) }},
	}
	sourceChip := func(_ int, chip source) Node {
		return widget.SegmentChip(chip.label, chip.chosen, W(chip.width), OnClick(chip.pick))
	}
	listView := func(_ int, list protoList) Node { return c.listView(ctx, st, tab, list) }
	problem := func(_ int, problem string) Node { return Text(problem, Small(), Color(core.Error)) }
	looseGap := ctx.Sizes.LooseGap
	return widget.Scroll(scroll, Pad(ctx.Sizes.Gutter), Gap(looseGap),
		Row(H(ctx.Sizes.Row), Gap(ctx.Sizes.TightGap),
			For(sources, sourceChip),
		),
		If(!shown, Lines("Methods come from the server's reflection", core.Muted)),
		If(shown, Col(Gap(looseGap),
			For(lists, listView),
			For(st.problems(tab.Req.Proto), problem),
		)),
	)
}

// listView is one list of paths: its caption, a field and a remove button
// per path, and the button that adds one.
func (c *Component) listView(ctx *core.Ctx, st *state, tab *tabs.Tab, list protoList) Node {
	rowH, tightGap := ctx.Sizes.Row, ctx.Sizes.TightGap
	pathRow := func(index int, _ string) Node {
		field := input(st, tab.Req.Proto, list.list, index)
		sync := func() {
			editRequest(tab, requestedit.ProtoPathSet{List: list.list, Index: index, Path: pathFromText(st.dir, field.Text)})
		}
		remove := func() { editRequest(tab, requestedit.ProtoPathRemoved{List: list.list, Index: index}) }
		return Row(H(rowH), Gap(tightGap), AlignItems(AlignCenter),
			widget.Field(field, Grow(1), H(rowH), Bg(core.Sunken), OnChange(sync), widget.TextMenu(field)),
			widget.IconButton(widget.Icon("trash", Grow(1)), W(ctx.Sizes.IconBtnW), H(ctx.Sizes.Compact), OnClick(remove), Tooltip("Remove")),
		)
	}
	return Col(Gap(tightGap),
		Row(H(rowH),
			Caption(list.caption),
		),
		For(protoPaths(tab.Req.Proto, list.list), pathRow),
		Row(H(rowH),
			widget.Button(list.addLabel, W(list.addWidth), OnClick(list.add)),
		),
	)
}
