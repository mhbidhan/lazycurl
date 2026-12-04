package keybind

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestIsEnterAcceptsBubbleTeaEnterRepresentations(t *testing.T) {
	tests := []struct {
		name string
		msg  tea.KeyMsg
		want bool
	}{
		{name: "key enter", msg: tea.KeyMsg{Type: tea.KeyEnter}, want: true},
		{name: "key ctrl m alias", msg: tea.KeyMsg{Type: tea.KeyCtrlM}, want: true},
		{name: "line feed", msg: tea.KeyMsg{Type: tea.KeyCtrlJ}, want: true},
		{name: "string form", msg: tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("enter")}, want: true},
		{name: "alt enter", msg: tea.KeyMsg{Type: tea.KeyEnter, Alt: true}, want: false},
		{name: "plain j", msg: tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")}, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsEnter(tt.msg); got != tt.want {
				t.Fatalf("IsEnter(%q) = %v, want %v", tt.msg.String(), got, tt.want)
			}
		})
	}
}
