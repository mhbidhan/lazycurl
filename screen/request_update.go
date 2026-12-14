package screen

import (
	"context"
	"errors"
	"os"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/mhbidhan/lazycurl/chrome"
	"github.com/mhbidhan/lazycurl/curl"
	"github.com/mhbidhan/lazycurl/keybind"
	"github.com/mhbidhan/lazycurl/store"
	"github.com/mhbidhan/lazycurl/ui"
)

func (s *RequestScreen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if size, ok := msg.(tea.WindowSizeMsg); ok {
		s.SetSize(size.Width, size.Height)
		return s, nil
	}

	if ev, ok := msg.(chrome.OperationError); ok {
		if s.focus.ExplorerFocused() && s.explorer.pm.IsOpen() {
			return s, s.updateEmbeddedExplorer(msg)
		}
		if s.pm.IsOpen() {
			return s, s.pm.Update(msg)
		}
		s.err = ev.Err
		s.syncChromes()
		return s, nil
	}

	if ev, ok := msg.(commandStatusMsg); ok {
		s.message = ev.Text
		s.syncChromes()
		return s, nil
	}
	if ev, ok := msg.(chrome.CollectionPickedMsg); ok {
		if s.focus.ExplorerFocused() && s.explorer.pm.IsOpen() {
			return s, s.updateEmbeddedExplorer(msg)
		}
		if id, _ := s.pm.Active(); id == chrome.PopupSaveCollection {
			s.pm.Close(chrome.PopupSaveCollection)
		}
		ps := s.pendingSave
		s.pendingSave = nil
		if ps == nil {
			s.message = "Select a request"
			return s, nil
		}
		node, err := s.persist.SaveRequestCopy(ev.Collection.ID, ps.Name, &ps.Request)
		if err != nil {
			s.message = "Save failed: " + err.Error()
			return s, nil
		}
		warning := ""
		if err := ps.Source.DeleteNode(ps.SourceNode); err != nil {
			warning = "Saved, but failed to remove temp request: " + err.Error()
		}
		savedReq, err := s.persist.GetRequest(*node.RequestID)
		if err != nil || savedReq == nil {
			if err != nil {
				s.message = "Save failed: " + err.Error()
			} else {
				s.message = "Save failed: request not found"
			}
			return s, nil
		}
		msgText := "Saved to " + ev.Collection.Name
		if warning != "" {
			msgText = warning
		}
		return s, func() tea.Msg {
			return chrome.OpenRequestMsg{Collection: ev.Collection, Node: node, Request: *savedReq, Store: s.persist, Message: msgText}
		}
	}
	if _, ok := msg.(chrome.DismissPopup); ok {
		// A popup inside the embedded explorer owns the message; do not let
		// the request panel close only its own popup manager.
		if s.focus.ExplorerFocused() && s.explorer.pm.IsOpen() {
			return s, s.updateEmbeddedExplorer(msg)
		}
		if id, _ := s.pm.Active(); id != "" {
			if id == chrome.PopupSaveCollection {
				s.pendingSave = nil
			}
			s.pm.Close(id)
		}
		if s.focus.Active != NoActiveSection {
			s.deactivate()
		}
		return s, nil
	}

	if ev, ok := msg.(chrome.MethodSelectedMsg); ok {
		s.temp["method"] = ev.Method
		if id, _ := s.pm.Active(); id != "" {
			s.pm.Close(id)
		}
		s.syncChromes()
		return s, nil
	}

	if ev, ok := msg.(chrome.PickerSelectedMsg); ok {
		id, _ := s.pm.Active()
		if id != "" {
			s.pm.Close(id)
		}
		switch id {
		case requestBodyTypePopup:
			s.temp["bodyType"] = ev.Value
			if ev.Value == "raw" && s.effective("bodyRawType") == "" {
				s.temp["bodyRawType"] = "json"
			}
		case requestRawTypePopup:
			s.temp["bodyRawType"] = ev.Value
		}
		s.syncChromes()
		return s, nil
	}

	if ev, ok := msg.(chrome.NamePromptEvent); ok {
		// NamePromptPopup reports back to its owner. When the owner is the
		// embedded explorer, forward the event instead of consuming it as a
		// request key/value edit.
		if s.focus.ExplorerFocused() && s.explorer.pm.IsOpen() {
			return s, s.updateEmbeddedExplorer(msg)
		}
		if id, _ := s.pm.Active(); id != requestNamePopup {
			if s.pm.IsOpen() {
				return s, s.pm.Update(msg)
			}
			return s, nil
		}
		s.pm.Close(requestNamePopup)
		if ev.Cancel {
			s.pendingKV = ""
			s.syncChromes()
			return s, nil
		}
		if s.pendingKV == "body" {
			s.temp["body"] = ev.Value
			s.pendingKV = ""
		} else if s.pendingKV != "" {
			rows, _ := store.ParseKeyValueFields(s.effective(s.pendingKV))
			if s.pendingRow >= 0 && s.pendingRow < len(rows) {
				if s.pendingCol == 0 {
					rows[s.pendingRow].Key = ev.Value
				} else {
					rows[s.pendingRow].Value = ev.Value
				}
				s.setKVRows(s.pendingKV, rows)
			}
			s.pendingKV = ""
		}
		s.syncChromes()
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
		switch ev.Field {
		case "headers", "query":
			rows, err := parseHeaderParamJSON(content)
			if err != nil {
				s.message = "Invalid JSON: " + err.Error()
				return s, nil
			}
			normalized := store.MarshalKeyValueFields(rows)
			originalRows, _ := store.ParseKeyValueFields(s.effective(ev.Field))
			original := store.MarshalKeyValueFields(originalRows)
			if normalized != original {
				s.temp[ev.Field] = normalized
				s.message = "Edited"
			} else {
				delete(s.temp, ev.Field)
				s.message = "No changes"
			}
		case "url":
			content = strings.TrimRight(content, "\n")
			if content != s.effective(ev.Field) {
				s.temp[ev.Field] = content
				s.message = "Edited"
			} else {
				delete(s.temp, ev.Field)
				s.message = "No changes"
			}
		default:
			if content != s.effective(ev.Field) {
				s.temp[ev.Field] = content
				s.message = "Edited"
			} else {
				delete(s.temp, ev.Field)
				s.message = "No changes"
			}
		}
		s.syncChromes()
		return s, nil
	}

	if ev, ok := msg.(PreScriptFinishedMsg); ok {
		if ev.RunID != s.runID {
			return s, nil
		}
		if s.runCtx != nil && s.runCtx.Err() != nil {
			return s, nil
		}
		if ev.Err != nil {
			s.running = false
			s.preScriptErr = ev.Err
			s.preScriptLogs = append([]string{}, ev.Result.Logs...)
			s.err = ev.Err
			s.response = nil
			s.message = "Pre script error: " + ev.Err.Error()
			s.syncChromes()
			return s, nil
		}
		if s.environment != nil {
			if err := s.applyScriptEnv(ev.Result.Env); err != nil {
				s.running = false
				s.err = err
				s.preScriptErr = err
				s.preScriptLogs = append([]string{}, ev.Result.Logs...)
				s.message = "Error: " + err.Error()
				s.syncChromes()
				return s, nil
			}
		}
		prepared := ev.Result.Request
		if prepared == nil {
			s.running = false
			s.err = errors.New("pre script returned no request")
			s.preScriptErr = s.err
			s.preScriptLogs = append([]string{}, ev.Result.Logs...)
			s.message = "Pre script error: " + s.err.Error()
			s.syncChromes()
			return s, nil
		}
		s.preScriptLogs = append([]string{}, ev.Result.Logs...)
		s.preScriptErr = nil
		s.message = "Running..."
		s.syncChromes()
		postScript := s.effective("postScript")
		httpCtx, _ := context.WithTimeout(s.runCtx, 30*time.Second)
		return s, s.httpRequestCmd(ev.RunID, httpCtx, *prepared, postScript, s.scriptEnv())
	}

	if ev, ok := msg.(RequestFinishedMsg); ok {
		if ev.RunID != 0 && ev.RunID != s.runID {
			return s, nil
		}
		s.running = false
		if s.cancel != nil {
			s.cancel()
			s.cancel = nil
		}
		if ev.Err != nil {
			s.err = ev.Err
			s.response = nil
			s.responseChrome.Reset()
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
			if ev.PostResponse != nil && ev.PostScriptErr == nil {
				applyScriptResponse(s.response, ev.PostResponse)
			}
			s.responseChrome.Reset()
			if ev.PostLogs != nil || ev.PostScriptErr != nil || ev.PostResponse != nil || ev.PostEnv != nil {
				s.postScriptLogs = append([]string{}, ev.PostLogs...)
				s.postScriptErr = ev.PostScriptErr
			}
			if ev.PostScriptErr != nil {
				s.message = "Post script error: " + ev.PostScriptErr.Error()
			} else {
				s.message = "Request completed"
			}
			if ev.PostScriptErr == nil && s.environment != nil && ev.PostEnv != nil {
				if err := s.applyScriptEnv(ev.PostEnv); err != nil {
					s.postScriptErr = err
					s.message = "Error: " + err.Error()
				}
			}
		}
		s.syncChromes()
		return s, nil
	}

	if ev, ok := msg.(chrome.ActiveEnvironmentChangedMsg); ok {
		if s.collection.ID == ev.Collection.ID {
			s.collection = ev.Collection
			s.SetEnvironment(ev.Environment)
		}
		if s.focus.ExplorerFocused() && s.explorer.pm.IsOpen() {
			model, cmd := s.explorer.Update(msg)
			s.explorer = model.(*ExplorerScreen)
			return s, wrapCmd(cmd, s.convertBack)
		}
		if s.explorer.collection.ID == ev.Collection.ID {
			s.explorer.collection = ev.Collection
			s.explorer.SetEnvironment(ev.Environment)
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
				cmd = s.urlChrome.Update(msg)
				s.temp["url"] = s.urlChrome.Value()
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
		case keybind.IsEnter(keyMsg):
			return s, s.executeCommand()
		case len(keyMsg.Runes) > 0:
			s.command += string(keyMsg.Runes)
			return s, nil
		}
		return s, nil
	}

	if s.mode == modeEdit {
		if keyMsg.Type == tea.KeyEsc {
			s.exitEdit()
			return s, nil
		}
		if keybind.IsEnter(keyMsg) {
			s.exitEdit()
			return s, nil
		}
		if key.Matches(keyMsg, s.keybind.Cancel) {
			s.exitEdit()
			s.cancelInFlight()
			return s, nil
		}
		var cmd tea.Cmd
		if s.editField == "url" {
			cmd = s.urlChrome.Update(msg)
			s.temp["url"] = s.urlChrome.Value()
		}
		return s, cmd
	}

	kb := s.keybind

	// Pane navigation is separate from section navigation: ctrl+h/l move focus
	// between explorer and request panels without changing h/l section focus.
	if key.Matches(keyMsg, kb.FocusExplorer) {
		s.focus.SetPane(PaneExplorer)
		s.focus.Deactivate()
		s.syncChromes()
		return s, nil
	}
	if key.Matches(keyMsg, kb.FocusRequest) {
		s.focus.SetPane(PaneRequest)
		s.focus.Deactivate()
		s.syncChromes()
		return s, nil
	}

	if s.focus.RequestFocused() && (keyMsg.String() == "ctrl+enter" || keyMsg.Type == tea.KeyCtrlJ) {
		if !s.running {
			if cmd := s.executeRequest(); cmd != nil {
				return s, cmd
			}
		}
		return s, nil
	}

	if s.focus.RequestFocused() {
		if !s.running && (keyMsg.Alt && keyMsg.Type == tea.KeyEnter) {
			if cmd := s.executeRequest(); cmd != nil {
				return s, cmd
			}
			return s, nil
		}
	}

	// Bubble Tea reports carriage return as KeyEnter/KeyCtrlM and line feed as
	// KeyCtrlJ on terminals configured for LF. keybind.IsEnter accepts every
	// representation. In the explorer this opens the selected request; in the
	// request panel it focuses sections and opens the raw body editor.
	if keybind.IsEnter(keyMsg) {
		if s.focus.ExplorerFocused() {
			model, cmd := s.explorer.Update(msg)
			s.explorer = model.(*ExplorerScreen)
			return s, wrapCmd(cmd, s.convertBack)
		}
		if s.focus.Section == SectionURL {
			s.focus.Activate()
			s.enterEdit("url")
			s.syncChromes()
			return s, nil
		}
		if s.focus.Section == SectionRequest {
			// First enter activates scrolling; enter again edits the active
			// section's content.
			if !s.focus.IsActive(SectionRequest) {
				s.requestChrome.ResetCursor()
				s.focus.Activate()
				s.syncChromes()
				return s, nil
			}
			if s.requestChrome.Tab() == int(TabBody) && s.effective("bodyType") == "raw" {
				return s, s.startExternalEditor("body")
			}
			return s, nil
		}
		if s.focus.Section == SectionResponse {
			s.focus.Activate()
			s.responseChrome.SetCursor(0)
			s.syncChromes()
			return s, nil
		}
		if s.focus.Section == SectionMethod {
			s.focus.Activate()
			s.pm.Open(requestMethodPopup)
		} else {
			s.focus.SetSection(SectionMethod)
		}
		s.syncChromes()
		return s, nil
	}

	if s.focus.RequestFocused() && s.focus.Section == SectionResponse && s.focus.IsActive(SectionResponse) {
		switch keyMsg.String() {
		case "j":
			s.responseChrome.MoveCursor(1)
			return s, nil
		case "k":
			s.responseChrome.MoveCursor(-1)
			return s, nil
		case "g":
			s.responseChrome.SetCursor(0)
			return s, nil
		case "G":
			_, end := s.responseChrome.CursorBounds()
			s.responseChrome.SetCursor(end)
			return s, nil
		}
	}
	if s.focus.RequestFocused() && s.focus.Section == SectionRequest && s.focus.IsActive(SectionRequest) {
		field := s.requestChrome.KVField()
		switch keyMsg.String() {
		case "j":
			if field != "" {
				rows := s.currentKVRows()
				idx := s.requestChrome.KVSelected(field)
				if idx < len(rows)-1 {
					s.requestChrome.SetKVSelected(field, idx+1)
					s.syncChromes()
				}
				return s, nil
			}
			s.requestChrome.MoveCursor(1)
			return s, nil
		case "k":
			if field != "" {
				idx := s.requestChrome.KVSelected(field)
				if idx > 0 {
					s.requestChrome.SetKVSelected(field, idx-1)
					s.syncChromes()
				}
				return s, nil
			}
			s.requestChrome.MoveCursor(-1)
			return s, nil
		case "g":
			start, _ := s.requestChrome.CursorBounds()
			s.requestChrome.SetCursor(start)
			return s, nil
		case "G":
			_, end := s.requestChrome.CursorBounds()
			s.requestChrome.SetCursor(end)
			return s, nil
		}
	}

	s.message = ""

	switch {
	case keyMsg.String() == ":":
		if s.focus.ExplorerFocused() && s.explorer.state != stateTree {
			model, cmd := s.explorer.Update(msg)
			s.explorer = model.(*ExplorerScreen)
			return s, wrapCmd(cmd, s.convertBack)
		}
		s.mode = modeCommand
		s.command = ""
		return s, nil
	case key.Matches(keyMsg, kb.Help):
		if s.focus.RequestFocused() && s.focus.Section == SectionRequest && s.requestChrome.Tab() == int(TabScripts) {
			s.pm.Open(requestScriptHelpPopup)
			return s, nil
		}
		s.pm.Open(requestHelpPopup)
		return s, nil
	case key.Matches(keyMsg, kb.NextFocus):
		if s.focus.RequestFocused() {
			s.focus.Next()
			s.syncChromes()
			return s, nil
		}
		model, cmd := s.explorer.Update(msg)
		s.explorer = model.(*ExplorerScreen)
		return s, wrapCmd(cmd, s.convertBack)
	case key.Matches(keyMsg, kb.PrevFocus):
		if s.focus.RequestFocused() {
			s.focus.Prev()
			s.syncChromes()
			return s, nil
		}
		model, cmd := s.explorer.Update(msg)
		s.explorer = model.(*ExplorerScreen)
		return s, wrapCmd(cmd, s.convertBack)
	case key.Matches(keyMsg, kb.FocusLeft):
		if s.focus.RequestFocused() {
			s.focusLeft()
			s.syncChromes()
			return s, nil
		}
		return s, nil
	case key.Matches(keyMsg, kb.FocusRight):
		if s.focus.RequestFocused() {
			s.focusRight()
			s.syncChromes()
			return s, nil
		}
		return s, nil
	case key.Matches(keyMsg, kb.Quit):
		return s, s.backHome()
	case key.Matches(keyMsg, kb.Collections):
		if s.mode == modeNormal {
			s.pm.Open(chrome.PopupCollections)
		}
		return s, nil
	case key.Matches(keyMsg, kb.Cancel):
		if s.running {
			s.cancelInFlight()
			return s, nil
		}
		if s.focus.RequestFocused() && s.focus.Section == SectionRequest && s.focus.IsActive(SectionRequest) && s.requestChrome.Tab() == int(TabScripts) {
			s.deactivate()
			return s, nil
		}
		s.cancelInFlight()
		return s, nil
	case key.Matches(keyMsg, kb.Escape):
		if s.focus.RequestFocused() && s.focus.Active != NoActiveSection {
			s.deactivate()
			return s, nil
		}
		if s.focus.RequestFocused() {
			if s.node.ID != 0 {
				s.node = store.Node{}
				s.request = store.Request{}
			}
			s.focus.SetPane(PaneExplorer)
			s.syncChromes()
			return s, nil
		}
		return s, func() tea.Msg { return BackToHomeMsg{} }
	case key.Matches(keyMsg, kb.ResponseFocus):
		s.focus.SetPane(PaneRequest)
		s.focus.SetSection(SectionResponse)
		s.syncChromes()
		return s, nil
	case keyMsg.String() == "t":
		if s.focus.RequestFocused() && s.focus.Section == SectionRequest && s.requestChrome.Tab() == int(TabBody) {
			s.pm.Open(requestBodyTypePopup)
		}
		return s, nil
	case s.focus.RequestFocused() && keyMsg.String() == "r":
		if s.focus.Section == SectionRequest && s.requestChrome.Tab() == int(TabBody) && s.effective("bodyType") == "raw" {
			s.pm.Open(requestRawTypePopup)
		}
		return s, nil
	case s.focus.RequestFocused() && keyMsg.String() == "a":
		if s.focus.Section == SectionRequest && s.requestChrome.KVField() != "" {
			field := s.requestChrome.KVField()
			rows := s.currentKVRows()
			rows = append(rows, store.KeyValueField{Key: "", Value: "", Type: "text", Enabled: true})
			s.setKVRows(field, rows)
			s.requestChrome.SetKVSelected(field, len(rows)-1)
			s.syncChromes()
		}
		return s, nil
	case s.focus.RequestFocused() && keyMsg.String() == "d":
		if s.focus.Section == SectionRequest && s.requestChrome.KVField() != "" {
			field := s.requestChrome.KVField()
			rows := s.currentKVRows()
			idx := s.requestChrome.KVSelected(field)
			if idx >= 0 && idx < len(rows) {
				rows = append(rows[:idx], rows[idx+1:]...)
				if idx >= len(rows) && len(rows) > 0 {
					idx = len(rows) - 1
				}
				if len(rows) == 0 {
					idx = 0
				}
				s.setKVRows(field, rows)
				s.requestChrome.SetKVSelected(field, idx)
				s.syncChromes()
			}
		}
		return s, nil
	case keyMsg.String() == " ":
		if s.focus.RequestFocused() && s.focus.Section == SectionRequest && s.requestChrome.KVField() != "" {
			field := s.requestChrome.KVField()
			rows := s.currentKVRows()
			idx := s.requestChrome.KVSelected(field)
			if idx >= 0 && idx < len(rows) {
				rows[idx].Enabled = !rows[idx].Enabled
				s.setKVRows(field, rows)
				s.syncChromes()
			}
		}
		return s, nil
	case keyMsg.String() == "e":
		if s.focus.ExplorerFocused() {
			return s, s.updateEmbeddedExplorer(msg)
		}
		if !s.focus.RequestFocused() {
			return s, nil
		}
		if s.focus.Section == SectionURL {
			return s, s.startExternalEditor("url")
		}
		if s.focus.Section == SectionRequest {
			switch RequestTab(s.requestChrome.Tab()) {
			case TabParams:
				return s, s.startExternalEditor("query")
			case TabHeaders:
				return s, s.startExternalEditor("headers")
			case TabScripts:
				field := "preScript"
				if s.requestChrome.ScriptTab() == 1 {
					field = "postScript"
				}
				return s, s.startExternalEditor(field)
			case TabBody:
				if s.effective("bodyType") == "raw" {
					return s, s.startExternalEditor("body")
				}
				if s.effective("bodyType") == "binary" {
					s.pendingKV = "body"
					prompt := chrome.NewNamePromptPopup("Path: ", s.effective("body"))
					prompt.SetSize(s.width, s.height)
					s.pm.Register(requestNamePopup, prompt)
					s.pm.Open(requestNamePopup)
					return s, nil
				}
				// Only form-data and urlencoded body rows retain prompt editing.
				field := s.requestChrome.KVField()
				rows := s.currentKVRows()
				idx := s.requestChrome.KVSelected(field)
				if field != "" && idx >= 0 && idx < len(rows) {
					s.pendingKV = field
					s.pendingRow = idx
					s.pendingCol = 1
					prompt := chrome.NewNamePromptPopup("Value: ", rows[idx].Value)
					prompt.SetSize(s.width, s.height)
					s.pm.Register(requestNamePopup, prompt)
					s.pm.Open(requestNamePopup)
				}
			}
		}
		return s, nil
	case key.Matches(keyMsg, kb.ExportCurl):
		if s.focus.RequestFocused() && s.mode == modeNormal && s.node.ID != 0 {
			resolved, err := s.resolvedRequest()
			if err != nil {
				s.message = "Error: " + err.Error()
				s.syncChromes()
				return s, nil
			}
			s.pm.Register(requestCurlExportPopup, chrome.NewCurlExportPopup(curl.Format(resolved), s.width, s.height, nil))
			s.pm.Open(requestCurlExportPopup)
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
			text = s.effective("url")
		case SectionRequest:
			if s.requestChrome.Tab() == int(TabBody) {
				text = s.effective("body")
			}
		case SectionResponse:
			if s.response != nil {
				text = s.response.Body
			} else {
				text = "No response yet."
			}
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
			s.deactivate()
		}
		return s, nil
	case key.Matches(keyMsg, kb.TabParams):
		if s.focus.RequestFocused() {
			s.focus.SetSection(SectionURL)
			s.deactivate()
		}
		return s, nil
	case key.Matches(keyMsg, kb.TabHeaders):
		if s.focus.RequestFocused() {
			s.focus.SetSection(SectionRequest)
			s.deactivate()
		}
		return s, nil
	case key.Matches(keyMsg, kb.TabScripts):
		if s.focus.RequestFocused() {
			s.focus.SetSection(SectionRequest)
			s.requestChrome.SetTab(int(TabScripts))
			s.focus.Activate()
			s.syncChromes()
		}
		return s, nil
	case key.Matches(keyMsg, kb.PrevTab):
		if s.focus.RequestFocused() && s.focus.Section == SectionRequest {
			if s.requestChrome.Tab() == int(TabScripts) && s.focus.IsActive(SectionRequest) {
				s.requestChrome.SetScriptTab(chrome.CycleTab(s.requestChrome.ScriptTab(), -1, 2))
			} else {
				s.requestChrome.SetTab(chrome.CycleTab(s.requestChrome.Tab(), -1, 4))
			}
			s.syncChromes()
		} else if s.focus.RequestFocused() && s.focus.Section == SectionResponse {
			s.responseChrome.SetTab(chrome.CycleTab(s.responseChrome.Tab(), -1, 3))
			s.syncChromes()
		}
		return s, nil
	case key.Matches(keyMsg, kb.NextTab):
		if s.focus.RequestFocused() && s.focus.Section == SectionRequest {
			if s.requestChrome.Tab() == int(TabScripts) && s.focus.IsActive(SectionRequest) {
				s.requestChrome.SetScriptTab(chrome.CycleTab(s.requestChrome.ScriptTab(), 1, 2))
			} else {
				s.requestChrome.SetTab(chrome.CycleTab(s.requestChrome.Tab(), 1, 4))
			}
			s.syncChromes()
		} else if s.focus.RequestFocused() && s.focus.Section == SectionResponse {
			s.responseChrome.SetTab(chrome.CycleTab(s.responseChrome.Tab(), 1, 3))
			s.syncChromes()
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

func (s *RequestScreen) updateEmbeddedExplorer(msg tea.Msg) tea.Cmd {
	model, cmd := s.explorer.Update(msg)
	s.explorer = model.(*ExplorerScreen)
	return wrapCmd(cmd, s.convertBack)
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

// cancelInFlight cancels a running request without leaving request overview.
func (s *RequestScreen) cancelInFlight() {
	if !s.running {
		return
	}
	s.runID++
	if s.cancel != nil {
		s.cancel()
	}
	s.cancel = nil
	s.runCtx = nil
	s.running = false
	s.message = "Canceled"
	s.syncChromes()
}

// backHome leaves the request workspace from any request section, cancelling
// any in-flight request first.
func (s *RequestScreen) backHome() tea.Cmd {
	s.cancelInFlight()
	s.mode = modeNormal
	s.command = ""
	s.editField = ""
	s.focus.Deactivate()
	if s.urlChrome.Editing() {
		s.urlChrome.EndEdit()
	}
	return func() tea.Msg { return BackToHomeMsg{} }
}
