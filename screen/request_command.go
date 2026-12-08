package screen

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/mhbidhan/lazycurl/chrome"
	"github.com/mhbidhan/lazycurl/store"
)

func (s *RequestScreen) executeCommand() tea.Cmd {
	cmdLine := strings.TrimSpace(s.command)
	s.command = ""
	s.mode = modeNormal

	name, _, _ := parseFileCommand(cmdLine)
	switch name {
	case "w", ":w":
		if s.temporary {
			ps, msg := s.pendingSaveForWrite()
			if ps == nil {
				s.message = msg
				return nil
			}
			s.pendingSave = ps
			s.pm.Open(chrome.PopupSaveCollection)
			return nil
		}
		req := s.effectiveRequest()
		if err := s.store.SaveRequest(&req); err != nil {
			s.message = "Error: " + err.Error()
			return nil
		}
		s.request = req
		s.temp = make(map[string]string)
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
	case "import":
		return runImportCommand(s.persist, cmdLine)
	case "export":
		msg, err := runExportCommand(s.store, &s.collection, cmdLine)
		if err != nil {
			if err.Error() == "unknown command" {
				s.message = "Unknown command"
			} else if err.Error() == "No collection is open" {
				s.message = "No collection is open"
			} else {
				s.message = "Export failed: " + err.Error()
			}
			return nil
		}
		s.message = msg
		return nil
	default:
		s.message = "Unknown command"
		return nil
	}
}

func (s *RequestScreen) pendingSaveForWrite() (*pendingSave, string) {
	if s.focus.ExplorerFocused() {
		return s.explorer.selectedPendingSave()
	}
	if s.node.ID == 0 || s.node.Type != store.NodeTypeRequest {
		return nil, "Select a request"
	}
	req := s.effectiveRequest()
	name := s.node.Name
	if strings.TrimSpace(name) == "" {
		name = "New request"
	}
	return &pendingSave{Name: name, Request: req, SourceNode: s.node.ID, Source: s.store}, ""
}
