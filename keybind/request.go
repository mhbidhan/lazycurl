package keybind

import (
	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
)

// RequestKeys are the bindings for the request workspace.
type RequestKeys struct {
	helpModel help.Model

	Help       key.Binding
	NextFocus  key.Binding
	PrevFocus  key.Binding
	SwitchPane key.Binding
	Escape     key.Binding
	Cancel     key.Binding

	MethodFocus   key.Binding
	URLFocus      key.Binding
	BodyFocus     key.Binding
	ParamsFocus   key.Binding
	HeadersFocus  key.Binding
	ResponseFocus key.Binding

	TabBody    key.Binding
	TabParams  key.Binding
	TabHeaders key.Binding
	PrevTab    key.Binding
	NextTab    key.Binding

	Send      key.Binding
	SendAlt   key.Binding
	Save      key.Binding
	CancelReq key.Binding

	// Explorer-side bindings are reused from ExplorerKeys when the explorer
	// pane is focused, so they are not duplicated here.
}

// NewRequestKeys builds the request workspace bindings.
func NewRequestKeys() *RequestKeys {
	return &RequestKeys{
		helpModel: help.New(),

		Help:       key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "keybinds")),
		NextFocus:  key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "next focus")),
		PrevFocus:  key.NewBinding(key.WithKeys("shift+tab"), key.WithHelp("shift+tab", "previous focus")),
		SwitchPane: key.NewBinding(key.WithKeys("ctrl+w"), key.WithHelp("ctrl+w", "switch pane")),
		Escape:     key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "back")),
		Cancel:     key.NewBinding(key.WithKeys("ctrl+c"), key.WithHelp("ctrl+c", "cancel")),

		MethodFocus:   key.NewBinding(key.WithKeys("ctrl+m"), key.WithHelp("ctrl+m", "method")),
		URLFocus:      key.NewBinding(key.WithKeys("ctrl+l"), key.WithHelp("ctrl+l", "url")),
		BodyFocus:     key.NewBinding(key.WithKeys("ctrl+b"), key.WithHelp("ctrl+b", "body")),
		ParamsFocus:   key.NewBinding(key.WithKeys("ctrl+p"), key.WithHelp("ctrl+p", "params")),
		HeadersFocus:  key.NewBinding(key.WithKeys("ctrl+g"), key.WithHelp("ctrl+g", "headers")),
		ResponseFocus: key.NewBinding(key.WithKeys("ctrl+r"), key.WithHelp("ctrl+r", "response")),

		TabBody:    key.NewBinding(key.WithKeys("1"), key.WithHelp("1", "body tab")),
		TabParams:  key.NewBinding(key.WithKeys("2"), key.WithHelp("2", "params tab")),
		TabHeaders: key.NewBinding(key.WithKeys("3"), key.WithHelp("3", "headers tab")),
		PrevTab:    key.NewBinding(key.WithKeys("["), key.WithHelp("[", "previous tab")),
		NextTab:    key.NewBinding(key.WithKeys("]"), key.WithHelp("]", "next tab")),

		Send:      key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "send request")),
		SendAlt:   key.NewBinding(key.WithKeys("ctrl+s"), key.WithHelp("ctrl+s", "send request")),
		Save:      key.NewBinding(key.WithKeys("w"), key.WithHelp("w", "save request")),
		CancelReq: key.NewBinding(key.WithKeys("ctrl+x"), key.WithHelp("ctrl+x", "cancel request")),
	}
}

func (k *RequestKeys) ShortHelp() string {
	return k.helpModel.ShortHelpView([]key.Binding{k.NextFocus, k.PrevFocus, k.Help, k.Escape})
}

func (k *RequestKeys) GetKeybinds() []KeyInfo {
	return []KeyInfo{
		{Key: "?", Help: "keybinds"},
		{Key: "tab", Help: "next focusable section"},
		{Key: "shift+tab", Help: "previous focusable section"},
		{Key: "ctrl+w", Help: "switch pane (then h/l)"},
		{Key: "esc", Help: "back to explorer"},
		{Key: "ctrl+c", Help: "cancel in-flight request"},
		{Key: "ctrl+m", Help: "open method picker"},
		{Key: "ctrl+l", Help: "focus url"},
		{Key: "ctrl+b", Help: "focus body"},
		{Key: "ctrl+p", Help: "focus params"},
		{Key: "ctrl+g", Help: "focus headers"},
		{Key: "ctrl+r", Help: "focus response"},
		{Key: "1", Help: "body tab"},
		{Key: "2", Help: "params tab"},
		{Key: "3", Help: "headers tab"},
		{Key: "[", Help: "previous tab"},
		{Key: "]", Help: "next tab"},
		{Key: "enter", Help: "send request"},
		{Key: "ctrl+s", Help: "send request"},
		{Key: "s", Help: "send request when no input focused"},
		{Key: "w", Help: "save request"},
		{Key: "ctrl+x", Help: "cancel request"},
		{Key: "j/k", Help: "scroll response"},
		{Key: "g/G", Help: "response top/bottom"},
		{Key: "p", Help: "toggle pretty/raw response"},
	}
}
