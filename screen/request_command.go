package screen

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/mhbidhan/lazycurl/store"
)

func (s *RequestScreen) executeCommand() tea.Cmd {
	cmd := strings.TrimSpace(s.command)
	s.command = ""
	switch cmd {
	case "w", ":w":
		req := s.request
		req.Method = s.effective("method")
		req.URL = s.effective("url")
		req.Body = s.effective("body")
		req.Headers = s.effective("headers")
		req.Query = s.effective("query")
		if err := store.SaveRequest(s.db, &req); err != nil {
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
		s.temp = make(map[string]string)
		s.mode = modeNormal
		return func() tea.Msg { return BackToHomeMsg{} }
	default:
		s.mode = modeNormal
		s.message = "Unknown command"
		return nil
	}
}
