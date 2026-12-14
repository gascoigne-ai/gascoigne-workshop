package urlbar

import (
	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/request"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/workspace/tabs"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/ui/sizes"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/ui/theme"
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

// protocolW is the width of the protocol chip: the widest label it can cycle
// to, so changing the protocol moves nothing.
func (c *Component) protocolW(ctx *w.Ctx, tab *tabs.Tab) int {
	var labels []string
	for _, protocol := range c.deps.Protocols.Offered(tab.Req.Protocol) {
		labels = append(labels, protocol.Info().Label)
	}
	return sizes.ChipW(ctx, labels...)
}

// methodW is the width of the method chip: the widest method it can cycle to,
// or the current one, which an import may make longer.
func methodW(ctx *w.Ctx, current string) int {
	return sizes.ChipW(ctx, append([]string{current}, methodOrder...)...)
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
	return Row(HOf(sizes.URLBarOf), PadX(gutter), PadY(looseGap), Gap(looseGap), Bg(w.Bg),
		Row(Grow(1), Bg(w.Sunken), Control("field"), Tooltip(c.deps.Styles.Tip(tab)),
			Row(W(c.protocolW(ctx, tab)), OnClick(func() { c.CycleProtocol(tab) }), Tooltip("Protocol: click to change"),
				Text(info.Label, TextCenter(), Grow(1), Color(w.Muted)),
			),
			// a divider between the chips, none after the last one
			If(httpMethod || rpcMethod, VRuleInset(looseGap)),
			If(httpMethod, Row(W(methodW(ctx, tab.Req.Method)), OnClick(func() { c.CycleMethod(tab) }), Tooltip("Method: click to change"),
				Text(tab.Req.Method, TextCenter(), Grow(1), Color(theme.MethodToken(tab.Req.Method))),
			)),
			If(rpcMethod, Row(WOf(sizes.GRPCMethodWOf), PadXOf(w.LabelPadOf), OnClick(func() { c.deps.GRPC.PickMethod(tab) }),
				Tooltip("Method: click to list the server's methods"),
				Text(grpcMethod, Ellipsis(), Grow(1), Color(grpcMethodColor)),
			)),
			If(info.Connection == request.OnStream, VRuleInset(looseGap)),
			If(info.Connection == request.OnStream, Row(W(sizes.ChipW(ctx, "Stream")), When(chipBg != "", Bg(chipBg)),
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
