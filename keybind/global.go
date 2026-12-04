package keybind

import "github.com/charmbracelet/bubbles/key"

// GlobalImport opens the root-level curl import popup.
var GlobalImport = key.NewBinding(key.WithKeys("I"), key.WithHelp("I", "import curl"))

// GlobalKeybinds lists keybindings handled by Root for every screen.
func GlobalKeybinds() []KeyInfo {
	return []KeyInfo{{Key: "I", Help: "import curl"}}
}
