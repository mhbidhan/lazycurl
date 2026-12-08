package keybind

import (
	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
)

// HomeKeys are the bindings available when no popup is open.
type HomeKeys struct {
	helpModel     help.Model
	Keybind       key.Binding
	Collections   key.Binding
	QuickRequest  key.Binding
	TempCollection key.Binding
	Command       key.Binding
	Quit          key.Binding
}

// NewHomeKeys builds the home screen bindings with their help labels.
func NewHomeKeys() *HomeKeys {
	return &HomeKeys{
		helpModel: help.New(),
		Keybind: key.NewBinding(
			key.WithKeys("?"),
			key.WithHelp("?", "keybinds"),
		),
		Collections: key.NewBinding(
			key.WithKeys("C"),
			key.WithHelp("C", "collections"),
		),
		QuickRequest: key.NewBinding(
			key.WithKeys("n"),
			key.WithHelp("n", "quick request"),
		),
		TempCollection: key.NewBinding(
			key.WithKeys("T"),
			key.WithHelp("T", "temp collection"),
		),
		Command: key.NewBinding(
			key.WithKeys(":"),
			key.WithHelp(":", "command"),
		),
		Quit: key.NewBinding(
			key.WithKeys("q", "ctrl+c"),
			key.WithHelp("q/ctrl+c", "quit"),
		),
	}
}

// ShortHelp renders the bindings shown on the home screen itself.
func (k *HomeKeys) ShortHelp() string {
	return k.helpModel.ShortHelpView([]key.Binding{k.Keybind, k.Collections, k.QuickRequest, k.TempCollection, k.Command, k.Quit, GlobalImport})
}

// GetKeybinds lists every home binding for the keybinds popup.
func (k *HomeKeys) GetKeybinds() []KeyInfo {
return []KeyInfo{
		{Key: "?", Help: "keybinds"},
		{Key: "C", Help: "collections"},
		{Key: "n", Help: "quick request"},
		{Key: "T", Help: "temp collection"},
		{Key: ":", Help: "command (import/export)"},
		{Key: "q/ctrl+c", Help: "quit"},
		{Key: "I", Help: "import curl"},
	}
}
