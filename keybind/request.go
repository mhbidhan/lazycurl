package keybind

import (
	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
)

// RequestKeys are the bindings for the request workspace.
type RequestKeys struct {
	helpModel help.Model

	Help      key.Binding
	NextFocus key.Binding
	PrevFocus key.Binding
	Escape    key.Binding
	Cancel    key.Binding

	MethodFocus    key.Binding
	URLFocus       key.Binding
	ResponseFocus  key.Binding
	ExternalEditor key.Binding
	Execute        key.Binding
	Yank           key.Binding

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

		Help:      key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "keybinds")),
		NextFocus: key.NewBinding(key.WithKeys("tab", "j"), key.WithHelp("tab/j", "next focus")),
		PrevFocus: key.NewBinding(key.WithKeys("shift+tab", "k"), key.WithHelp("shift+tab/k", "previous focus")),
		Escape:    key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "back")),
		Cancel:    key.NewBinding(key.WithKeys("ctrl+c"), key.WithHelp("ctrl+c", "cancel")),

		MethodFocus:    key.NewBinding(key.WithKeys("ctrl+m"), key.WithHelp("ctrl+m", "method")),
		URLFocus:       key.NewBinding(key.WithKeys("ctrl+l"), key.WithHelp("ctrl+l", "url")),
		ResponseFocus:  key.NewBinding(key.WithKeys("4"), key.WithHelp("4", "response")),
		ExternalEditor: key.NewBinding(key.WithKeys("alt+e", "ctrl+o"), key.WithHelp("alt+e/ctrl+o", "external editor")),
		Execute:        key.NewBinding(key.WithKeys("ctrl+enter"), key.WithHelp("ctrl+enter", "execute request")),
		Yank:           key.NewBinding(key.WithKeys("y"), key.WithHelp("y", "yank")),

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
		{Key: "tab/j", Help: "next focusable section"},
		{Key: "shift+tab/k", Help: "previous focusable section"},
		{Key: "esc", Help: "back/clear request"},
		{Key: "q", Help: "switch to collection or home"},
		{Key: "ctrl+c", Help: "cancel in-flight request"},
		{Key: "ctrl+m", Help: "focus method"},
		{Key: "ctrl+l", Help: "focus url"},
		{Key: "4", Help: "focus response"},
		{Key: "y", Help: "yank focused value"},
		{Key: "alt+e/ctrl+o", Help: "external editor"},
		{Key: "ctrl+enter", Help: "execute request"},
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
