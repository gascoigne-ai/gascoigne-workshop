package urlbar

import (
	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/request"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/ui/sizes"
	. "github.com/gascoigne-ai/uitoolkit/view"
	"github.com/gascoigne-ai/uitoolkit/widget"
	// The view DSL is dot-imported so views read as a tree: Row(...), Text(...).
	w "github.com/gascoigne-ai/uitoolkit/core"
)

// MethodLabel is what the method chip of a gRPC tab shows, and in which
// color: the method, or a muted prompt to pick one.
func MethodLabel(req *request.Request) (string, w.Token) {
	if req.Method == "" {
		return "Pick method...", w.Muted
	}
	return req.Method, w.Accent
}

// protocolW is the width of the protocol control: the widest label it can
// show, so changing the protocol moves nothing.
func (c *Component) protocolW(ctx *w.Ctx, labels []string) int {
	return sizes.SelectW(ctx, labels...)
}

// methodW is the width of the method control: the widest method it lists, the
// current one included, which an import may make longer.
func methodW(ctx *w.Ctx, methods []string) int { return sizes.SelectW(ctx, methods...) }

// dropdownControl is the control name of the bar's drop-downs. No theme lists
// it, so they draw no outline, and the options of flat set their fill to none:
// the field row around them already has both, and a Select's own would look
// like a field inside a field.
const dropdownControl = "dropdown"

// flat makes a widget.Select sit in the URL field without an outline or a fill
// (later options win over the toolkit's Sunken and field control). While its
// list is open it is lit with the Hover fill, since the toolkit draws no cue
// for an open list and the outline is gone.
func flat(state *widget.SelectState) Option {
	return func(element *El) {
		Control(dropdownControl)(element)
		Bg("")(element)
		When(state.IsOpen(), Bg(w.Hover))(element)
	}
}

// View is the bar of the current tab.
func (c *Component) View(ctx *w.Ctx) Node {
	tab := c.deps.Tabs.Current()
	info, socket := tab.Req.Protocol.Info(), c.deps.Connections.Socket(tab)
	httpMethod, rpcMethod := info.Method == request.MethodHTTP, info.Method == request.MethodRPC
	sending := !socket && c.deps.Sends.Sending(tab)
	connectionLabel, connectionHint := "Connect", "Open the connection"
	if tab.Active() {
		connectionLabel, connectionHint = "Disconnect", "Close the connection"
	}
	grpcMethod, grpcMethodColor := MethodLabel(tab.Req)
	streaming := c.deps.GRPC.Streaming(tab)
	looseGap, gutter := ctx.Sizes.LooseGap, ctx.Sizes.Gutter
	segments := func(raw string) []widget.Span { return c.deps.Styles.Segments(tab.Req, raw) }
	send := func() { c.deps.Sends.Send(tab) }
	url := c.Field(tab)
	chipBg := streamBg(streaming)
	protocolLabels, _, protocolSelected := c.protocolMenuItems(tab)
	methods, methodSelected := methodItems(tab.Req.Method)
	return Row(HOf(sizes.URLBarOf), PadX(gutter), PadY(looseGap), Gap(looseGap), Bg(w.Bg),
		Row(Grow(1), Bg(w.Sunken), Control("field"), Tooltip(c.deps.Styles.Tip(tab)),
			widget.Select(&c.protocolMenu, protocolLabels, protocolSelected, W(c.protocolW(ctx, protocolLabels)), flat(&c.protocolMenu),
				Tooltip("Protocol: click to choose")),
			// a divider between the controls, none after the last one
			If(httpMethod || rpcMethod, VRuleInset(looseGap)),
			If(httpMethod, widget.Select(&c.methodMenu, methods, methodSelected, W(methodW(ctx, methods)), flat(&c.methodMenu),
				Tooltip("Method: click to choose"))),
			If(rpcMethod, Row(WOf(sizes.GRPCMethodWOf), PadXOf(w.LabelPadOf), OnClick(func() { c.deps.GRPC.PickMethod(tab) }),
				Tooltip("Method: click to list the server's methods"),
				Text(grpcMethod, Ellipsis(), Grow(1), Color(grpcMethodColor)),
			)),
			If(info.Connection == request.OnStream, VRuleInset(looseGap)),
			If(info.Connection == request.OnStream, Row(PadXOf(w.ButtonPadXOf), When(chipBg != "", Bg(chipBg)),
				OnClick(func() { c.deps.GRPC.ToggleStream(tab) }),
				Tooltip("Stream: keep the call open and show every message in the Messages pane"),
				Text("Stream", TextCenter(), Grow(1), Color(streamColor(streaming))),
			)),
			// breathing room between the divider and the URL text
			Spacer(W(gutter-ctx.Sizes.NearGap)),
			widget.Field(url, Grow(1), widget.Placeholder("Enter URL"), widget.Styled(segments), OnChange(func() { c.Edited(tab) }),
				widget.OnEnter(send), widget.TextMenu(url)),
		),
		If(!socket && !sending, widget.PrimaryButton("Send", MinWOf(sizes.ActionWOf), OnClick(send),
			Tooltip(c.deps.Hints.Hint("Send the request", "send")))),
		If(socket, widget.PrimaryButton(connectionLabel, MinW(sizes.ChipW(ctx, "Connect", "Disconnect")), OnClick(func() { c.deps.Connections.ToggleConnection(tab) }),
			Tooltip(c.deps.Hints.Hint(connectionHint, "send")))),
		If(sending, widget.PrimaryButton("Cancel", WOf(sizes.ActionWOf), OnClick(func() { c.deps.Sends.Cancel(tab) }),
			Tooltip("Cancel the running request"))),
	)
}

// streamColor shows the Stream chip lit while the tab streams.
func streamColor(streaming bool) w.Token {
	if streaming {
		return w.Accent
	}
	return w.Muted
}

// streamBg tints the Stream chip while the tab streams; an empty token
// applies no background.
func streamBg(streaming bool) w.Token {
	if streaming {
		return w.Selected
	}
	return ""
}
