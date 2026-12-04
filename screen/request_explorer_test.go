package screen

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestRequestExplorerAddChildOpensNamePopup(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.focus.SetPane(PaneExplorer)

	s.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("a")})

	id, _ := s.explorer.pm.Active()
	if s.explorer.state != stateName || !s.explorer.pm.IsOpen() || id != explorerNamePopup {
		t.Fatalf("add-child did not open name prompt: state=%v open=%v active=%q", s.explorer.state, s.explorer.pm.IsOpen(), id)
	}
}

func TestRequestExplorerNamePromptCtrlCAndEnter(t *testing.T) {
	for _, openKey := range []string{"a", "A"} {
		t.Run(openKey+" ctrl+c", func(t *testing.T) {
			s, _, _ := newRequestScreen(t)
			s.focus.SetPane(PaneExplorer)
			s.Update(keyMsg(openKey))

			_, cmd := s.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
			if cmd == nil {
				t.Fatal("ctrl+c returned no cancellation event")
			}
			s.Update(cmd())

			if s.explorer.pm.IsOpen() || s.explorer.state != stateTree {
				t.Fatalf("ctrl+c did not close name prompt: open=%v state=%v", s.explorer.pm.IsOpen(), s.explorer.state)
			}
		})

		t.Run(openKey+" enter", func(t *testing.T) {
			s, _, _ := newRequestScreen(t)
			s.focus.SetPane(PaneExplorer)
			s.Update(keyMsg(openKey))
			s.Update(keyMsg("new-node"))
			_, cmd := s.Update(tea.KeyMsg{Type: tea.KeyEnter})
			if cmd == nil {
				t.Fatal("enter returned no name-prompt event")
			}
			s.Update(cmd())

			if s.explorer.pm.IsOpen() || s.explorer.state != stateTree {
				t.Fatalf("enter did not close name prompt: open=%v state=%v", s.explorer.pm.IsOpen(), s.explorer.state)
			}
		})
	}
}

func TestRequestExplorerRenameAndDeleteBindings(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.focus.SetPane(PaneExplorer)

	s.Update(keyMsg("r"))
	if s.explorer.state != stateName || s.explorer.pendingID == 0 {
		t.Fatalf("rename did not open name prompt: state=%v pendingID=%d", s.explorer.state, s.explorer.pendingID)
	}

	_, cmd := s.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	if cmd == nil {
		t.Fatal("ctrl+c returned no cancellation event")
	}
	s.Update(cmd())

	s.Update(keyMsg("d"))
	if s.explorer.state != stateDelete || !s.explorer.pm.IsOpen() {
		t.Fatalf("delete did not open confirmation: state=%v open=%v", s.explorer.state, s.explorer.pm.IsOpen())
	}
}

func TestRequestExplorerCopyDoesNotOpenCollections(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.focus.SetPane(PaneExplorer)

	s.Update(keyMsg("c"))

	if s.pm.IsOpen() {
		id, _ := s.pm.Active()
		t.Fatalf("copy opened request popup %q", id)
	}
	if s.explorer.markMode != markCopy || s.explorer.marked == 0 {
		t.Fatalf("copy was not forwarded to explorer: mode=%v marked=%d", s.explorer.markMode, s.explorer.marked)
	}
}
