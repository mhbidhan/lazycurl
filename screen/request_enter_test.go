package screen

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestRequestEnterAcceptsBubbleTeaKeyRepresentations(t *testing.T) {
	tests := []struct {
		name string
		msg  tea.KeyMsg
	}{
		{name: "key enter", msg: tea.KeyMsg{Type: tea.KeyEnter}},
		{name: "key ctrl m alias", msg: tea.KeyMsg{Type: tea.KeyCtrlM}},
		{name: "string form", msg: tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("enter")}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _, _ := newRequestScreen(t)
			s.focus.SetPane(PaneRequest)
			s.focus.SetSection(SectionRequest)

			s.Update(tt.msg)

			if !s.focus.IsActive(SectionRequest) {
				t.Fatalf("enter did not activate request section; msg=%q focus=%+v", tt.msg.String(), s.focus)
			}
		})
	}
}

func TestRequestEnterCommitsURLInput(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.focus.SetPane(PaneRequest)
	s.focus.SetSection(SectionURL)

	s.Update(tea.KeyMsg{Type: tea.KeyEnter}) // enter URL editing
	if s.mode != modeEdit || s.editField != "url" {
		t.Fatalf("URL editing did not start: mode=%d field=%q", s.mode, s.editField)
	}

	s.urlChrome.EndEdit()
	s.urlChrome.SetValue("https://changed.example")
	s.urlChrome.BeginEdit()
	s.Update(tea.KeyMsg{Type: tea.KeyEnter}) // commit URL input

	if s.mode != modeNormal || s.editField != "" || s.urlChrome.Editing() {
		t.Fatalf("URL editing did not commit: mode=%d field=%q editing=%v", s.mode, s.editField, s.urlChrome.Editing())
	}
	if got := s.effective("url"); got != "https://changed.example" {
		t.Fatalf("committed URL = %q", got)
	}
}
