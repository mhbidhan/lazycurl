package keybind

import (
	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
)

// EnvironmentKeys drives the collection environment popup.
type EnvironmentKeys struct {
	helpModel help.Model

	CursorDown key.Binding
	CursorUp   key.Binding
	Submit     key.Binding
	New        key.Binding
	Rename     key.Binding
	Delete     key.Binding
	Edit       key.Binding
	Escape     key.Binding
}

// NewEnvironmentKeys builds environment popup bindings.
func NewEnvironmentKeys() *EnvironmentKeys {
	return &EnvironmentKeys{
		helpModel:  help.New(),
		CursorDown: key.NewBinding(key.WithKeys("j", "down"), key.WithHelp("j/down", "cursor down")),
		CursorUp:   key.NewBinding(key.WithKeys("k", "up"), key.WithHelp("k/up", "cursor up")),
		Submit:     key.NewBinding(key.WithKeys("enter", "ctrl+j"), key.WithHelp("enter", "select")),
		New:        key.NewBinding(key.WithKeys("a"), key.WithHelp("a", "new environment")),
		Rename:     key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "rename environment")),
		Delete:     key.NewBinding(key.WithKeys("d"), key.WithHelp("d", "delete environment")),
		Edit:       key.NewBinding(key.WithKeys("e"), key.WithHelp("e", "edit variables")),
		Escape:     key.NewBinding(key.WithKeys("esc", "ctrl+c"), key.WithHelp("esc", "close")),
	}
}

// ShortHelp renders environment popup key hints.
func (k *EnvironmentKeys) ShortHelp() string {
	return k.helpModel.ShortHelpView([]key.Binding{k.CursorDown, k.CursorUp, k.Submit, k.New, k.Rename, k.Delete, k.Edit, k.Escape})
}

// GetKeybinds lists every environment popup binding.
func (k *EnvironmentKeys) GetKeybinds() []KeyInfo {
	return []KeyInfo{
		{Key: "j/down", Help: "cursor down"},
		{Key: "k/up", Help: "cursor up"},
		{Key: "enter", Help: "select"},
		{Key: "a", Help: "new environment"},
		{Key: "r", Help: "rename environment"},
		{Key: "d", Help: "delete environment"},
		{Key: "e", Help: "edit variables"},
		{Key: "esc", Help: "close"},
	}
}
