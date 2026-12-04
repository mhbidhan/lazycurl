package screen

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

func (s *RequestScreen) executeCommand() tea.Cmd {
	cmd := strings.TrimSpace(s.command)
	s.command = ""
	switch cmd {
	case "w", ":w":
		req := s.effectiveRequest()
		if err := s.store.SaveRequest(&req); err != nil {
			s.mode = modeNormal
			s.message = "Error: " + err.Error()
			return nil
		}
		s.request = req
		s.temp = make(map[string]string)
		s.mode = modeNormal
		s.message = "Saved"
		s.syncChromes()
		if s.node.ID != 0 {
			s.explorer.collection = s.collection
			_ = s.explorer.reload()
			s.explorer.FocusNode(s.node.ID)
		}
		return nil
	case "q", ":q":
		return s.backHome()
	default:
		s.mode = modeNormal
		s.message = "Unknown command"
		return nil
	}
}
