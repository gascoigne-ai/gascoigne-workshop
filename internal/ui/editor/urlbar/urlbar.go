// Package urlbar is the bar above the request pane: [protocol | method |
// URL field ........] [Send]. It owns the URL field of every open tab and the
// two drop-downs, protocol and method (widget.Select; their open lists are
// Lists, mounted by the window over the panes), and claims the keys its field
// is typed with or an open list takes (Undo and Redo, and the plain keys no
// shortcut may take). A protocol pick also moves the URL's scheme. The button is one
// of three: Send, Connect or Disconnect on a socket, and Cancel while a
// request runs. What a send, a connection, a gRPC method pick or a protocol
// change does, and how the URL is colored and explained, is asked of the
// application through Deps.
//
// State is one field per tab, in a map pruned by Tick, not one field for the
// current tab: switching tabs must keep each caret, selection and undo
// history. A field is made on first use from the request's URL, as a tab
// opens with it. The Params table also changes the URL; it calls Reload,
// which starts the field over with the request's URL, undo included, as it
// did before the bar was a component. Resyncing the field in Tick whenever
// its text differs from the request was rejected: any other edit of the URL
// would then reset the field, which is a change of behavior. Revisit the map
// when tabs get stable ids, since it keys the widget state by tab pointer.
//
// Whether a tab streams (gRPC) and the pane indexes stay in the window with
// the other state of the protocol panes, and are asked through Deps.
package urlbar

import (
	"slices"

	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/request"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/send/requestedit"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/workspace/tabs"
	w "github.com/gascoigne-ai/uitoolkit/core"
	. "github.com/gascoigne-ai/uitoolkit/view"
	"github.com/gascoigne-ai/uitoolkit/widget"
)

// methodOrder is the list the method control opens; the protocol control
// lists the protocols the application offers.
var methodOrder = []string{"GET", "POST", "PUT", "PATCH", "DELETE"}

// Component is the URL bar and the URL fields of the open tabs. The two
// drop-downs, protocol and method, are one each for the bar, not per tab: only
// one list is open at a time and it belongs to the tab shown.
type Component struct {
	deps                     Deps
	fields                   map[*tabs.Tab]*widget.TextField
	protocolMenu, methodMenu widget.SelectState
}

// New returns a bar asking deps.
func New(deps Deps) *Component {
	// both lists are short and fixed, so they have no search field
	return &Component{deps: deps, fields: map[*tabs.Tab]*widget.TextField{},
		protocolMenu: widget.SelectState{NoSearch: true}, methodMenu: widget.SelectState{NoSearch: true}}
}

// Field is the URL field of tab, made from the request's URL on first use.
// The window reads it for the variable completion and its tests set it up.
func (c *Component) Field(tab *tabs.Tab) *widget.TextField {
	field, ok := c.fields[tab]
	if !ok {
		made := widget.NewTextField(tab.Req.URL)
		field = &made
		c.fields[tab] = field
	}
	return field
}

// Reload starts the field of tab over with the request's URL, undo history
// included. It keeps the field in place, so the view's pointer stays valid.
func (c *Component) Reload(tab *tabs.Tab) { *c.Field(tab) = widget.NewTextField(tab.Req.URL) }

// Edited keeps the request and its Params table in step with the field.
func (c *Component) Edited(tab *tabs.Tab) {
	c.edit(tab, requestedit.URLTyped{Text: c.Field(tab).Text})
}

// AddDefaultScheme gives the URL of tab its protocol's default scheme when it
// has none, as one edit of the field that Undo takes back. It edits the field,
// not only the request: the next keystroke copies the field over the request.
func (c *Component) AddDefaultScheme(tab *tabs.Tab) {
	field := c.Field(tab)
	fixed := request.WithDefaultScheme(field.Text, tab.Req.Protocol.Info().DefaultScheme)
	if fixed == field.Text {
		return
	}
	field.SelectAll()
	field.Insert(fixed)
	c.Edited(tab)
}

// Type inserts text at the caret of the field of tab, as typing would.
func (c *Component) Type(tab *tabs.Tab, text string) {
	c.Field(tab).Insert(text)
	c.Edited(tab)
}

// ChooseProtocol gives tab the protocol picked from the protocol list, and
// moves the scheme of its URL along (request.SwitchScheme: https becomes wss
// for a WebSocket, host, port and path stay) as one edit of the field that
// Undo takes back. An open connection belongs to the protocol that opened it
// and the change closes it, so the user is asked first; picking the protocol
// the tab already has changes nothing and asks nothing. A request in flight
// is not asked about: it is a one-shot call and the change does not touch it.
func (c *Component) ChooseProtocol(tab *tabs.Tab, protocol request.Protocol) {
	if protocol == tab.Req.Protocol {
		return
	}
	apply := func() {
		if !c.deps.Tabs.IsOpen(tab) {
			return
		}
		c.deps.Protocols.Choose(tab, protocol)
		c.replaceText(tab, request.SwitchScheme(c.Field(tab).Text, protocol.Info().Schemes))
	}
	if tab.Active() {
		c.deps.Dialogs.Confirm("Change protocol?", "Switching to "+protocol.Info().Label+" closes the open connection.", "Change", apply)
		return
	}
	apply()
}

// ChooseMethod gives tab the HTTP method picked from the method list.
func (c *Component) ChooseMethod(tab *tabs.Tab, method string) {
	c.edit(tab, requestedit.MethodChosen{Method: method})
}

// replaceText makes text the URL of tab as one edit of its field, unless it
// already is.
func (c *Component) replaceText(tab *tabs.Tab, text string) {
	field := c.Field(tab)
	if text == field.Text {
		return
	}
	field.SelectAll()
	field.Insert(text)
	c.Edited(tab)
}

// MenuOpen reports whether the protocol list or the method list is open.
func (c *Component) MenuOpen() bool { return c.protocolMenu.IsOpen() || c.methodMenu.IsOpen() }

// CloseMenus closes the open list without picking; the window's Escape calls it.
func (c *Component) CloseMenus() {
	c.protocolMenu.Close()
	c.methodMenu.Close()
}

// Lists is the open list, nil when both are closed. The window mounts it
// after the panes, so it covers whatever lies under the bar.
func (c *Component) Lists(ctx *w.Ctx) Node {
	tab := c.deps.Tabs.Current()
	if tab == nil {
		return nil
	}
	if list := c.protocolList(ctx, tab); list != nil {
		return list
	}
	return c.methodList(ctx, tab)
}

// protocolMenuItems are the labels of the protocols the application offers
// for tab, those protocols and the index of the tab's own.
func (c *Component) protocolMenuItems(tab *tabs.Tab) (labels []string, offered []request.Protocol, selected int) {
	offered = c.deps.Protocols.Offered(tab.Req.Protocol)
	selected = slices.Index(offered, tab.Req.Protocol)
	for _, protocol := range offered {
		labels = append(labels, protocol.Info().Label)
	}
	return labels, offered, selected
}

func (c *Component) protocolList(ctx *w.Ctx, tab *tabs.Tab) Node {
	labels, offered, _ := c.protocolMenuItems(tab)
	return widget.SelectList(ctx, &c.protocolMenu, labels, OnSelect(func(index int) { c.ChooseProtocol(tab, offered[index]) }))
}

func (c *Component) methodList(ctx *w.Ctx, tab *tabs.Tab) Node {
	items, _ := methodItems(tab.Req.Method)
	return widget.SelectList(ctx, &c.methodMenu, items, OnSelect(func(index int) { c.ChooseMethod(tab, items[index]) }))
}

// methodItems are the methods of the list and the index of current. A method
// an import brought that is not in methodOrder is listed last, so the control
// still shows what the request sends.
func methodItems(current string) (items []string, selected int) {
	items = slices.Clone(methodOrder)
	if current != "" && !slices.Contains(items, current) {
		items = append(items, current)
	}
	return items, slices.Index(items, current)
}

// edit applies an edit to the request of tab, which is the collection's.
func (c *Component) edit(tab *tabs.Tab, msg requestedit.Msg) {
	*tab.Req = requestedit.Update(*tab.Req, msg)
}
