package screen

import (
	"os"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/mhbidhan/lazycurl/chrome"
	"github.com/mhbidhan/lazycurl/store"
	"github.com/mhbidhan/lazycurl/ui"
)

func (s *RequestScreen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if size, ok := msg.(tea.WindowSizeMsg); ok {
		s.SetSize(size.Width, size.Height)
		s.explorer.SetSize(s.explorerWidth, s.paneHeight)
		return s, nil
	}

	if ev, ok := msg.(chrome.OperationError); ok {
		s.err = ev.Err
		return s, nil
	}

	if _, ok := msg.(chrome.DismissPopup); ok {
		if id, _ := s.pm.Active(); id != "" {
			s.pm.Close(id)
		}
		if s.focus.Active != NoActiveSection {
			s.focus.Deactivate()
		}
		return s, nil
	}

	if ev, ok := msg.(chrome.MethodSelectedMsg); ok {
		s.temp["method"] = ev.Method
		if id, _ := s.pm.Active(); id != "" {
			s.pm.Close(id)
		}
		return s, nil
	}

	if ev, ok := msg.(EditorFinishedMsg); ok {
		if ev.Err != nil {
			os.Remove(ev.Path)
			s.message = "Editor failed"
			return s, nil
		}
		data, err := os.ReadFile(ev.Path)
		os.Remove(ev.Path)
		if err != nil {
			s.message = "Editor failed"
			return s, nil
		}
		content := string(data)
		if ev.Field == "url" {
			content = strings.TrimRight(content, "\n")
		}
		original := s.effective(ev.Field)
		if content != original {
			s.temp[ev.Field] = content
			s.message = "Edited"
		} else {
			delete(s.temp, ev.Field)
			s.message = "No changes"
		}
		return s, nil
	}

	if ev, ok := msg.(RequestFinishedMsg); ok {
		s.running = false
		if s.cancel != nil {
			s.cancel()
			s.cancel = nil
		}
		if ev.Err != nil {
			s.err = ev.Err
			s.response = nil
			s.responseContent = ""
			s.message = "Error: " + ev.Err.Error()
		} else {
			s.err = nil
			s.response = &ExecutionResponse{
				StatusCode: ev.StatusCode,
				Status:     ev.Status,
				Headers:    ev.Headers,
				Cookies:    ev.Cookies,
				Body:       ev.Body,
				Duration:   ev.Duration,
			}
			s.responseTab = 0
			s.responseContent = ""
			s.refreshResponseViewport()
			s.message = "Request completed"
		}
		return s, nil
	}

	if s.focus.ExplorerFocused() && s.explorer.pm.IsOpen() {
		model, cmd := s.explorer.Update(msg)
		s.explorer = model.(*ExplorerScreen)
		return s, wrapCmd(cmd, s.convertBack)
	}

	if s.pm.IsOpen() {
		return s, s.pm.Update(msg)
	}

	keyMsg, isKey := msg.(tea.KeyMsg)
	if !isKey {
		if s.mode == modeEdit {
			var cmd tea.Cmd
			if s.editField == "url" {
				s.urlInput, cmd = s.urlInput.Update(msg)
				s.temp["url"] = s.urlInput.Value()
			} else {
				s.bodyArea, cmd = s.bodyArea.Update(msg)
				s.temp["body"] = s.bodyArea.Value()
			}
			return s, cmd
		}
		if s.focus.ExplorerFocused() {
			model, cmd := s.explorer.Update(msg)
			s.explorer = model.(*ExplorerScreen)
			return s, wrapCmd(cmd, s.convertBack)
		}
		return s, nil
	}

	// Mode priority: command > edit > normal.
	if s.mode == modeCommand {
		switch {
		case keyMsg.Type == tea.KeyEsc || keyMsg.Type == tea.KeyCtrlC:
			s.mode = modeNormal
			s.command = ""
			return s, nil
		case keyMsg.Type == tea.KeyBackspace:
			if len(s.command) > 0 {
				s.command = s.command[:len(s.command)-1]
			}
			return s, nil
		case keyMsg.Type == tea.KeyEnter:
			return s, s.executeCommand()
		case len(keyMsg.Runes) > 0:
			s.command += string(keyMsg.Runes)
			return s, nil
		}
		return s, nil
	}

	if s.mode == modeEdit {
		if keyMsg.Type == tea.KeyEsc || keyMsg.Type == tea.KeyCtrlC {
			s.exitEdit()
			return s, nil
		}
		var cmd tea.Cmd
		if s.editField == "url" {
			s.urlInput, cmd = s.urlInput.Update(msg)
			s.temp["url"] = s.urlInput.Value()
		} else {
			s.bodyArea, cmd = s.bodyArea.Update(msg)
			s.temp["body"] = s.bodyArea.Value()
		}
		return s, cmd
	}

	kb := s.keybind

	if s.focus.RequestFocused() && (keyMsg.String() == "ctrl+enter" || keyMsg.Type == tea.KeyCtrlJ) {
		if !s.running {
			if cmd := s.executeRequest(); cmd != nil {
				return s, cmd
			}
		}
		return s, nil
	}

	if s.focus.RequestFocused() {
		if keyMsg.Type == tea.KeyCtrlC && s.running {
			if s.cancel != nil {
				s.cancel()
			}
			s.running = false
			s.message = "Canceled"
			return s, nil
		}
		if !s.running && (keyMsg.Alt && keyMsg.Type == tea.KeyEnter) {
			if cmd := s.executeRequest(); cmd != nil {
				return s, cmd
			}
			return s, nil
		}
	}

	// ctrl+m is reported as KeyCtrlM by Bubble Tea, but its string form is
	// "enter", so match the key type directly. In the explorer this opens the
	// selected request; in the request panel it focuses or activates the
	// method picker.
	if keyMsg.Type == tea.KeyCtrlM {
		if s.focus.ExplorerFocused() {
			model, cmd := s.explorer.Update(msg)
			s.explorer = model.(*ExplorerScreen)
			return s, wrapCmd(cmd, s.convertBack)
		}
		if s.focus.Section == SectionURL {
			s.focus.Activate()
			s.enterEdit("url")
			return s, nil
		}
		if s.focus.Section == SectionRequest {
			if !s.focus.IsActive(SectionRequest) {
				s.focus.Activate()
				s.refreshRequestViewport()
				return s, nil
			}
			if s.focus.Tab == TabBody {
				s.enterEdit("body")
			}
			return s, nil
		}
		if s.focus.Section == SectionResponse {
			s.focus.Activate()
			s.refreshResponseViewport()
			return s, nil
		}
		if s.focus.Section == SectionMethod {
			s.focus.Activate()
			s.pm.Open(requestMethodPopup)
		} else {
			s.focus.SetSection(SectionMethod)
		}
		return s, nil
	}

	if s.focus.RequestFocused() && s.focus.Section == SectionResponse && s.focus.IsActive(SectionResponse) {
		switch keyMsg.String() {
		case "j":
			s.responseViewport.ScrollDown(1)
			return s, nil
		case "k":
			s.responseViewport.ScrollUp(1)
			return s, nil
		case "g":
			s.responseViewport.GotoTop()
			return s, nil
		case "G":
			s.responseViewport.GotoBottom()
			return s, nil
		}
	}
	if s.focus.RequestFocused() && s.focus.Section == SectionRequest && s.focus.IsActive(SectionRequest) {
		switch keyMsg.String() {
		case "j":
			s.requestViewport.ScrollDown(1)
			return s, nil
		case "k":
			s.requestViewport.ScrollUp(1)
			return s, nil
		case "g":
			s.requestViewport.GotoTop()
			return s, nil
		case "G":
			s.requestViewport.GotoBottom()
			return s, nil
		}
	}

	s.message = ""

	switch {
	case keyMsg.String() == ":":
		if s.focus.RequestFocused() {
			s.mode = modeCommand
			s.command = ""
		}
		return s, nil
	case key.Matches(keyMsg, kb.Help):
		s.pm.Open(requestHelpPopup)
		return s, nil
	case key.Matches(keyMsg, kb.NextFocus):
		if s.focus.RequestFocused() {
			s.focus.Next()
			return s, nil
		}
		model, cmd := s.explorer.Update(msg)
		s.explorer = model.(*ExplorerScreen)
		return s, wrapCmd(cmd, s.convertBack)
	case key.Matches(keyMsg, kb.PrevFocus):
		if s.focus.RequestFocused() {
			s.focus.Prev()
			return s, nil
		}
		model, cmd := s.explorer.Update(msg)
		s.explorer = model.(*ExplorerScreen)
		return s, wrapCmd(cmd, s.convertBack)
	case key.Matches(keyMsg, kb.Escape) || keyMsg.String() == "q":
		isQ := keyMsg.String() == "q"
		if isQ {
			if s.focus.RequestFocused() && s.node.ID != 0 {
				s.focus.SetPane(PaneExplorer)
				return s, nil
			}
			return s, func() tea.Msg { return BackToHomeMsg{} }
		}
		if s.focus.RequestFocused() && s.focus.Active != NoActiveSection {
			s.focus.Deactivate()
			return s, nil
		}
		if s.focus.RequestFocused() {
			if s.node.ID != 0 {
				s.node = store.Node{}
				s.request = store.Request{}
			}
			s.focus.SetPane(PaneExplorer)
			return s, nil
		}
		return s, func() tea.Msg { return BackToHomeMsg{} }
	case key.Matches(keyMsg, kb.ResponseFocus):
		s.focus.SetPane(PaneRequest)
		s.focus.SetSection(SectionResponse)
		return s, nil
	case key.Matches(keyMsg, kb.ExternalEditor):
		if s.focus.RequestFocused() {
			if s.focus.Section == SectionURL {
				return s, s.startExternalEditor("url")
			}
			if s.focus.Section == SectionRequest && s.focus.Tab == TabBody {
				return s, s.startExternalEditor("body")
			}
		}
		return s, nil
	case key.Matches(keyMsg, kb.Execute):
		if s.focus.RequestFocused() && s.mode == modeNormal {
			if cmd := s.executeRequest(); cmd != nil {
				return s, cmd
			}
		}
		return s, nil
	case key.Matches(keyMsg, kb.Yank):
		if !s.focus.RequestFocused() {
			return s, nil
		}
		text := ""
		switch s.focus.Section {
		case SectionURL:
			text = s.request.URL
		case SectionRequest:
			if s.focus.Tab == TabBody {
				text = s.request.Body
			}
		case SectionResponse:
			text = "No response yet."
		}
		if text == "" {
			s.message = "Nothing to copy"
			return s, nil
		}
		if err := ui.CopyToClipboard(text); err != nil {
			s.message = "Clipboard unavailable"
			return s, nil
		}
		s.message = "Copied to clipboard"
		return s, nil
	case key.Matches(keyMsg, kb.TabBody):
		if s.focus.RequestFocused() {
			s.focus.SetSection(SectionMethod)
			s.focus.Deactivate()
		}
		return s, nil
	case key.Matches(keyMsg, kb.TabParams):
		if s.focus.RequestFocused() {
			s.focus.SetSection(SectionURL)
			s.focus.Deactivate()
		}
		return s, nil
	case key.Matches(keyMsg, kb.TabHeaders):
		if s.focus.RequestFocused() {
			s.focus.SetSection(SectionRequest)
			s.focus.Deactivate()
		}
		return s, nil
	case key.Matches(keyMsg, kb.PrevTab):
		if s.focus.RequestFocused() && s.focus.Section == SectionRequest {
			s.focus.SetTab(s.prevRequestTab())
			s.refreshRequestViewport()
		} else if s.focus.RequestFocused() && s.focus.Section == SectionResponse {
			s.responseTab = ResponseTab((int(s.responseTab) + 2) % 3)
			s.refreshResponseViewport()
		}
		return s, nil
	case key.Matches(keyMsg, kb.NextTab):
		if s.focus.RequestFocused() && s.focus.Section == SectionRequest {
			s.focus.SetTab(s.nextRequestTab())
			s.refreshRequestViewport()
		} else if s.focus.RequestFocused() && s.focus.Section == SectionResponse {
			s.responseTab = ResponseTab((int(s.responseTab) + 1) % 3)
			s.refreshResponseViewport()
		}
		return s, nil
	}

	if s.focus.ExplorerFocused() {
		model, cmd := s.explorer.Update(msg)
		s.explorer = model.(*ExplorerScreen)
		return s, wrapCmd(cmd, s.convertBack)
	}

	return s, nil
}

func (s *RequestScreen) convertBack(msg tea.Msg) tea.Msg {
	if _, ok := msg.(BackToHomeMsg); ok {
		return BackToExplorerMsg{Collection: s.collection, Explorer: s.explorer}
	}
	return msg
}

func wrapCmd(cmd tea.Cmd, fn func(tea.Msg) tea.Msg) tea.Cmd {
	if cmd == nil {
		return nil
	}
	return func() tea.Msg {
		return fn(cmd())
	}
}
