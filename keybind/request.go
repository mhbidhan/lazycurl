package keybind

import (
	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
)

// RequestKeys are the bindings for the request workspace.
type RequestKeys struct {
	helpModel help.Model

	Help          key.Binding
	Enter         key.Binding
	NextFocus     key.Binding
	PrevFocus     key.Binding
	FocusLeft     key.Binding
	FocusRight    key.Binding
	FocusExplorer key.Binding
	FocusRequest  key.Binding
	Escape        key.Binding
	Cancel        key.Binding
	Quit          key.Binding
	Collections   key.Binding

	ResponseFocus key.Binding
	Execute       key.Binding
	Yank          key.Binding

	TabBody    key.Binding
	TabParams  key.Binding
	TabHeaders key.Binding
	TabScripts key.Binding
	PrevTab    key.Binding
	NextTab    key.Binding

	ExportCurl key.Binding
	Command    key.Binding

	Send key.Binding

	// Explorer-side bindings are reused from ExplorerKeys when the explorer
	// pane is focused, so they are not duplicated here.
}

// NewRequestKeys builds the request workspace bindings.
func NewRequestKeys() *RequestKeys {
	return &RequestKeys{
		helpModel: help.New(),

		Help:          key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "keybinds")),
		Enter:         key.NewBinding(key.WithKeys("enter", "ctrl+j"), key.WithHelp("enter", "activate section/edit body")),
		NextFocus:     key.NewBinding(key.WithKeys("tab", "j"), key.WithHelp("tab/j", "next focus")),
		PrevFocus:     key.NewBinding(key.WithKeys("shift+tab", "k"), key.WithHelp("shift+tab/k", "previous focus")),
		FocusLeft:     key.NewBinding(key.WithKeys("h"), key.WithHelp("h", "focus left")),
		FocusRight:    key.NewBinding(key.WithKeys("l"), key.WithHelp("l", "focus right")),
		FocusExplorer: key.NewBinding(key.WithKeys("ctrl+h"), key.WithHelp("ctrl+h", "focus explorer")),
		FocusRequest:  key.NewBinding(key.WithKeys("ctrl+l"), key.WithHelp("ctrl+l", "focus request")),
		Escape:        key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "deactivate/back")),
		Cancel:        key.NewBinding(key.WithKeys("ctrl+c"), key.WithHelp("ctrl+c", "cancel in-flight request; stay in request")),
		Quit:          key.NewBinding(key.WithKeys("q"), key.WithHelp("q", "back to home")),
		Collections:   key.NewBinding(key.WithKeys("C"), key.WithHelp("C", "collections")),

		ResponseFocus: key.NewBinding(key.WithKeys("4"), key.WithHelp("4", "response")),
		Execute:       key.NewBinding(key.WithKeys("ctrl+enter"), key.WithHelp("ctrl+enter", "execute request")),
		Yank:          key.NewBinding(key.WithKeys("y"), key.WithHelp("y", "yank")),

		TabBody:    key.NewBinding(key.WithKeys("1"), key.WithHelp("1", "body tab")),
		TabParams:  key.NewBinding(key.WithKeys("2"), key.WithHelp("2", "params tab")),
		TabHeaders: key.NewBinding(key.WithKeys("3"), key.WithHelp("3", "headers tab")),
		TabScripts: key.NewBinding(key.WithKeys("5"), key.WithHelp("5", "scripts tab")),
		PrevTab:    key.NewBinding(key.WithKeys("["), key.WithHelp("[", "previous tab")),
		NextTab:    key.NewBinding(key.WithKeys("]"), key.WithHelp("]", "next tab")),

		ExportCurl: key.NewBinding(key.WithKeys("X"), key.WithHelp("X", "export curl")),
		Command:    key.NewBinding(key.WithKeys(":"), key.WithHelp(":", "command")),

		Send: key.NewBinding(key.WithKeys("enter", "ctrl+j"), key.WithHelp("enter", "send request")),
	}
}

func (k *RequestKeys) ShortHelp() string {
	return k.helpModel.ShortHelpView([]key.Binding{k.Enter, k.NextFocus, k.PrevFocus, k.FocusLeft, k.FocusRight, k.FocusExplorer, k.FocusRequest, k.ExportCurl, k.Command, k.Help, k.Escape, k.Quit, k.Collections, k.Cancel, GlobalImport})
}

func (k *RequestKeys) GetKeybinds() []KeyInfo {
	return []KeyInfo{
		{Key: "?", Help: "keybinds"},
		{Key: "enter", Help: "activate section; again edits body"},
		{Key: "tab/j", Help: "cycle sections when inactive"},
		{Key: "shift+tab/k", Help: "cycle sections when inactive"},
		{Key: "h/l", Help: "focus left/right in request"},
		{Key: "ctrl+h", Help: "focus explorer"},
		{Key: "ctrl+l", Help: "focus request panel"},
		{Key: "j/k", Help: "scroll active section"},
		{Key: "esc", Help: "deactivate or clear request"},
		{Key: "q", Help: "back to home"},
		{Key: "ctrl+c", Help: "cancel in-flight request; stay in request"},
		{Key: "X", Help: "export curl"},
		{Key: ":", Help: "command (import/export, :w/:q in request)"},
		{Key: "e", Help: "edit body, headers, params, or script in $EDITOR"},

		{Key: "4", Help: "focus response"},
		{Key: "y", Help: "yank focused value"},
		{Key: "ctrl+enter", Help: "execute request"},
		{Key: "1", Help: "body tab"},
		{Key: "2", Help: "params tab"},
		{Key: "3", Help: "headers tab"},
		{Key: "5", Help: "scripts tab"},
		{Key: "[", Help: "previous tab / pre-post script"},
		{Key: "]", Help: "next tab / pre-post script"},
		{Key: "g/G", Help: "active section top/bottom"},
		{Key: "C", Help: "collections"},
		{Key: "I", Help: "import curl"},
	}
}
