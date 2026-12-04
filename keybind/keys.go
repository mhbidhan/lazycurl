package keybind

import tea "github.com/charmbracelet/bubbletea"

// KeyInfo represents a single keybinding entry for display purposes.
type KeyInfo struct {
	Key  string
	Help string
}

// IsEnter reports whether msg is an Enter key in any representation produced
// by Bubble Tea. Terminals normally emit carriage return (KeyEnter/KeyCtrlM),
// but a terminal configured for line feeds emits KeyCtrlJ. Matching the string
// form as well keeps the binding correct for programmatically constructed key
// messages without treating alt+enter as plain Enter.
func IsEnter(msg tea.KeyMsg) bool {
	key := msg.String()
	return key == "enter" || key == "ctrl+j"
}
