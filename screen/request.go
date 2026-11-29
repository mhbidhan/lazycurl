package screen

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mhbidhan/lazycurl/chrome"
	"github.com/mhbidhan/lazycurl/keybind"
	"github.com/mhbidhan/lazycurl/store"
	"github.com/mhbidhan/lazycurl/theme"
	"github.com/mhbidhan/lazycurl/ui"
	"gorm.io/gorm"
)

const (
	requestHelpPopup   chrome.PopupID = "request_help"
	requestMethodPopup chrome.PopupID = "request_method"
)

const (
	modeNormal = iota
	modeEdit
	modeCommand
)

// RequestScreen hosts the explorer pane and request panel side by side.
type RequestScreen struct {
	db         *gorm.DB
	collection store.Collection
	node       store.Node
	request    store.Request

	width  int
	height int

	explorerWidth int
	requestWidth  int
	paneHeight    int

	explorer *ExplorerScreen
	focus    *FocusManager
	keybind  *keybind.RequestKeys
	pm       *chrome.PopupManager

	err     error
	message string

	editorField string
	editorPath  string

	running  bool
	cancel   context.CancelFunc
	response *ExecutionResponse
	execErr  error

	mode      int
	editField string
	urlInput  textinput.Model
	bodyArea  textarea.Model
	temp      map[string]string
	command   string

	responseViewport viewport.Model
	responseContent  string

	responseScroll bool
}

// NewRequestScreen builds the request workspace for a collection node.
func NewRequestScreen(db *gorm.DB, coll store.Collection, node store.Node, w, h int) *RequestScreen {
	req := store.Request{}
	if node.RequestID != nil {
		if loaded, err := store.GetRequest(db, *node.RequestID); err == nil && loaded != nil {
			req = *loaded
		}
	}

	keys := keybind.NewRequestKeys()
	explorer := NewExplorerScreen(db, coll, w, h)
	explorer.SetShowHelp(false)
	explorer.FocusNode(node.ID)

	urlInput := textinput.New()
	urlInput.Placeholder = "https://example.com"
	bodyArea := textarea.New()
	bodyArea.Placeholder = "request body"

	pm := chrome.NewPopupManager()
	helpPopup := chrome.NewHelpPopup(keys.GetKeybinds(), 40, 12)
	methodPicker := chrome.NewMethodPicker()
	pm.Register(requestHelpPopup, helpPopup)
	pm.Register(requestMethodPopup, methodPicker)

	s := &RequestScreen{
		db:               db,
		collection:       coll,
		node:             node,
		request:          req,
		explorer:         explorer,
		focus:            NewFocusManager(),
		keybind:          keys,
		pm:               pm,
		urlInput:         urlInput,
		bodyArea:         bodyArea,
		temp:             make(map[string]string),
		mode:             modeNormal,
		responseViewport: viewport.New(10, 5),
	}
	if node.ID == 0 {
		s.focus.SetPane(PaneExplorer)
	} else {
		s.focus.SetPane(PaneRequest)
		s.focus.SetSection(SectionMethod)
	}
	s.SetSize(w, h)
	return s
}

// SetSize lays out the 30/70 split and propagates sizes to children.
func (s *RequestScreen) SetSize(w, h int) {
	s.width, s.height = max(w, 1), max(h, 1)
	s.explorerWidth = max(s.width*30/100, 1)
	s.requestWidth = max(s.width-s.explorerWidth-1, 1)
	s.paneHeight = max(s.height-1, 1)

	s.explorer.SetSize(s.explorerWidth, s.paneHeight)

	s.urlInput.Width = max(s.requestWidth-4, 1)
	s.bodyArea.SetWidth(max(s.requestWidth-4, 1))
	s.bodyArea.SetHeight(max(s.paneHeight-6, 1))

	contentW, contentH := ui.PopupContentSize(s.width, s.height, 40, 12)
	s.pm.SetSize(contentW, contentH)
}

// OpenRequest populates the request panel with a selected request.
func (s *RequestScreen) OpenRequest(msg chrome.OpenRequestMsg) {
	s.collection = msg.Collection
	s.node = msg.Node
	s.request = msg.Request

	s.explorer.collection = msg.Collection
	_ = s.explorer.reload()
	s.explorer.FocusNode(msg.Node.ID)

	s.focus.SetPane(PaneRequest)
	s.focus.SetSection(SectionMethod)
	s.temp = make(map[string]string)
	s.mode = modeNormal
	s.command = ""
	s.responseScroll = false
	s.urlInput.Blur()
	s.bodyArea.Blur()
}

func (s *RequestScreen) Init() tea.Cmd { return nil }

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
			s.execErr = ev.Err
			s.response = nil
			s.message = "Error: " + ev.Err.Error()
		} else {
			s.execErr = nil
			s.response = &ExecutionResponse{
				StatusCode: ev.StatusCode,
				Headers:    ev.Headers,
				Body:       ev.Body,
				Duration:   ev.Duration,
			}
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
			s.enterEdit("url")
			return s, nil
		}
		if s.focus.Section == SectionContent && s.focus.Tab == TabBody {
			s.enterEdit("body")
			return s, nil
		}
		if s.focus.Section == SectionResponse {
			s.responseScroll = true
			return s, nil
		}
		if s.focus.Section == SectionMethod {
			s.pm.Open(requestMethodPopup)
		} else {
			s.focus.SetSection(SectionMethod)
		}
		return s, nil
	}

	if s.focus.RequestFocused() && s.focus.Section == SectionResponse && s.responseScroll {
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
		if s.focus.RequestFocused() && s.responseScroll && !isQ {
			s.responseScroll = false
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
	case key.Matches(keyMsg, kb.MethodFocus):
		s.focus.SetPane(PaneRequest)
		s.focus.SetSection(SectionMethod)
		return s, nil
	case key.Matches(keyMsg, kb.URLFocus):
		s.focus.SetPane(PaneRequest)
		s.focus.SetSection(SectionURL)
		return s, nil
	case key.Matches(keyMsg, kb.ResponseFocus):
		s.focus.SetPane(PaneRequest)
		s.focus.SetSection(SectionResponse)
		return s, nil
	case key.Matches(keyMsg, kb.ExternalEditor):
		if s.focus.RequestFocused() {
			if s.focus.Section == SectionURL {
				return s, s.startExternalEditor("url")
			}
			if s.focus.Section == SectionContent && s.focus.Tab == TabBody {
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
		case SectionContent:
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
		if err := copyToClipboard(text); err != nil {
			s.message = "Clipboard unavailable"
			return s, nil
		}
		s.message = "Copied to clipboard"
		return s, nil
	case key.Matches(keyMsg, kb.TabBody):
		if s.focus.RequestFocused() {
			s.focus.SetTab(TabBody)
			s.focus.SetSection(SectionContent)
		}
		return s, nil
	case key.Matches(keyMsg, kb.TabParams):
		if s.focus.RequestFocused() {
			s.focus.SetTab(TabParams)
			s.focus.SetSection(SectionContent)
		}
		return s, nil
	case key.Matches(keyMsg, kb.TabHeaders):
		if s.focus.RequestFocused() {
			s.focus.SetTab(TabHeaders)
			s.focus.SetSection(SectionContent)
		}
		return s, nil
	case key.Matches(keyMsg, kb.PrevTab):
		if s.focus.RequestFocused() {
			s.cycleTab(-1)
		}
		return s, nil
	case key.Matches(keyMsg, kb.NextTab):
		if s.focus.RequestFocused() {
			s.cycleTab(1)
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

func (s *RequestScreen) cycleTab(delta int) {
	tab := int(s.focus.Tab) + delta
	if tab < 0 {
		tab = 2
	}
	if tab > 2 {
		tab = 0
	}
	s.focus.SetTab(RequestTab(tab))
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

func (s *RequestScreen) View() string {
	if _, m := s.pm.Active(); m != nil {
		return overlay(s.width, s.height, m.View())
	}

	divider := lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render(
		strings.Repeat("│\n", max(s.paneHeight-1, 0)) + "│",
	)
	content := lipgloss.JoinHorizontal(
		lipgloss.Top,
		s.explorer.View(),
		divider,
		s.renderPanel(),
	)

	var help string
	if s.mode == modeCommand {
		help = ":" + s.command
	} else if s.focus.RequestFocused() {
		help = s.keybind.ShortHelp()
	} else {
		help = s.explorer.keybind.ShortHelp()
	}
	if s.message != "" && s.mode != modeCommand {
		help = s.message + "  " + help
	}
	if s.mode == modeEdit {
		help = "[EDIT] " + help
	} else if s.mode == modeCommand {
		help = "[COMMAND] " + help
	}
	helpLine := lipgloss.NewStyle().Width(s.width).Render(help)
	return fillScreen(s.width, s.height, lipgloss.JoinVertical(lipgloss.Top, content, helpLine))
}

func (s *RequestScreen) renderPanel() string {
	w, h := s.requestWidth, s.paneHeight

	if s.node.ID == 0 {
		return lipgloss.NewStyle().
			Width(w).
			Height(h).
			Align(lipgloss.Center, lipgloss.Center).
			Render(ui.Logo)
	}
	focused := func(section RequestSection) bool {
		return s.focus.SectionFocused(section)
	}

	box := func(title, value string, section RequestSection, bw, bh int) string {
		style := lipgloss.NewStyle().
			Width(max(bw-2, 1)).
			Height(max(bh-2, 1)).
			Border(lipgloss.RoundedBorder()).
			Padding(0, 1)
		if focused(section) {
			style = style.BorderForeground(lipgloss.Color(theme.Primary))
		} else {
			style = style.BorderForeground(lipgloss.Color("240"))
		}
		body := title
		if value != "" {
			body += "\n" + value
		}
		return style.Render(body)
	}

	methodBox := box("Method", s.effective("method"), SectionMethod, w, 3)
	urlValue := s.effective("url")
	if s.mode == modeEdit && s.editField == "url" {
		urlValue = s.urlInput.View()
	}
	urlBox := box("URL", urlValue, SectionURL, w, 3)

	tabs := []string{"body", "params", "headers"}
	tabViews := make([]string, len(tabs))
	for i, t := range tabs {
		style := lipgloss.NewStyle().Padding(0, 1)
		if int(s.focus.Tab) == i {
			style = style.Background(lipgloss.Color(theme.Primary)).Foreground(lipgloss.Color(theme.OnPrimary))
		}
		tabViews[i] = style.Render(t)
	}
	tabsBox := box("Tabs", lipgloss.JoinHorizontal(lipgloss.Top, tabViews...), SectionTabs, w, 3)

	content := s.tabContent()
	response := "No response yet."
	if s.running {
		response = "Running..."
	} else if s.execErr != nil {
		response = "Error: " + s.execErr.Error()
	} else if s.response != nil {
		var b strings.Builder
		b.WriteString(fmt.Sprintf("Status: %d\n", s.response.StatusCode))
		b.WriteString("Duration: " + s.response.Duration + "\n")
		if len(s.response.Headers) > 0 {
			b.WriteString("Headers:\n")
			for k, v := range s.response.Headers {
				b.WriteString(k + ": " + v + "\n")
			}
		}
		if s.response.Body != "" {
			b.WriteString("\n" + s.response.Body)
		}
		response = strings.TrimSpace(b.String())
	}

	top := lipgloss.JoinVertical(lipgloss.Top, methodBox, urlBox, tabsBox)
	topHeight := lipgloss.Height(top)
	remaining := max(h-topHeight, 1)

	var bottom string
	if w >= 82 {
		cw := 40
		rw := max(w-cw-2, 1)
		content = truncateLines(content, max(remaining-3, 1))
		s.responseViewport.Width = max(rw-4, 1)
		s.responseViewport.Height = max(remaining-3, 1)
		if s.responseContent != response {
			s.responseViewport.SetContent(response)
			s.responseContent = response
		}
		responseView := s.responseViewport.View()
		contentBox := box("Content", content, SectionContent, cw, remaining)
		responseBox := box("Response", responseView, SectionResponse, rw, remaining)
		bottom = lipgloss.JoinHorizontal(lipgloss.Top, contentBox, responseBox)
	} else {
		ch := max(remaining/2, 1)
		rh := max(remaining-ch, 1)
		content = truncateLines(content, max(ch-3, 1))
		s.responseViewport.Width = max(w-4, 1)
		s.responseViewport.Height = max(rh-3, 1)
		if s.responseContent != response {
			s.responseViewport.SetContent(response)
			s.responseContent = response
		}
		responseView := s.responseViewport.View()
		contentBox := box("Content", content, SectionContent, w, ch)
		responseBox := box("Response", responseView, SectionResponse, w, rh)
		bottom = lipgloss.JoinVertical(lipgloss.Top, contentBox, responseBox)
	}

	return lipgloss.NewStyle().Width(w).Height(h).Render(lipgloss.JoinVertical(lipgloss.Top, top, bottom))
}

func (s *RequestScreen) tabContent() string {
	if s.mode == modeEdit && s.editField == "body" && s.focus.Tab == TabBody {
		return s.bodyArea.View()
	}
	switch s.focus.Tab {
	case TabBody:
		if s.effective("body") == "" {
			return "(empty body)"
		}
		return s.effective("body")
	case TabParams:
		if s.effective("query") == "" {
			return "(no params)"
		}
		return s.effective("query")
	case TabHeaders:
		if s.effective("headers") == "" {
			return "(no headers)"
		}
		return s.effective("headers")
	}
	return ""
}

func copyToClipboard(text string) error {
	for _, spec := range []struct {
		name string
		args []string
	}{
		{"wl-copy", nil},
		{"xclip", []string{"-selection", "clipboard"}},
		{"xsel", []string{"--clipboard", "--input"}},
		{"pbcopy", nil},
	} {
		path, err := exec.LookPath(spec.name)
		if err != nil {
			continue
		}
		cmd := exec.Command(path, spec.args...)
		cmd.Stdin = strings.NewReader(text)
		return cmd.Run()
	}
	return errors.New("no clipboard tool")
}

func (s *RequestScreen) enterEdit(field string) {
	s.mode = modeEdit
	s.editField = field
	if field == "url" {
		s.urlInput.SetValue(s.effective("url"))
		s.urlInput.Focus()
	} else {
		s.bodyArea.SetValue(s.effective("body"))
		s.bodyArea.Focus()
	}
}

func (s *RequestScreen) exitEdit() {
	s.mode = modeNormal
	s.editField = ""
	s.urlInput.Blur()
	s.bodyArea.Blur()
}

func (s *RequestScreen) effective(field string) string {
	if v, ok := s.temp[field]; ok {
		return v
	}
	switch field {
	case "method":
		return s.request.Method
	case "url":
		return s.request.URL
	case "body":
		return s.request.Body
	case "headers":
		return s.request.Headers
	case "query":
		return s.request.Query
	}
	return ""
}

func (s *RequestScreen) isDirty() bool {
	return len(s.temp) > 0
}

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

func (s *RequestScreen) startExternalEditor(field string) tea.Cmd {
	text := s.effective(field)
	ext := ".txt"
	if field == "body" {
		ext = ".http"
	}
	f, err := os.CreateTemp("", "lazycurl-*"+ext)
	if err != nil {
		s.message = "Editor failed"
		return nil
	}
	path := f.Name()
	if err := f.Chmod(0600); err != nil {
		f.Close()
		os.Remove(path)
		s.message = "Editor failed"
		return nil
	}
	if _, err := f.WriteString(text); err != nil {
		f.Close()
		os.Remove(path)
		s.message = "Editor failed"
		return nil
	}
	f.Close()

	s.editorField = field
	s.editorPath = path

	editor := strings.TrimSpace(os.Getenv("EDITOR"))
	if editor == "" {
		editor = "vi"
	}
	args := strings.Fields(editor)
	args = append(args, path)
	cmd := exec.Command(args[0], args[1:]...)
	return tea.ExecProcess(cmd, func(err error) tea.Msg {
		return EditorFinishedMsg{Field: field, Path: path, Err: err}
	})
}

func (s *RequestScreen) buildRequest() (*http.Request, error) {
	method := strings.ToUpper(strings.TrimSpace(s.effective("method")))
	if method == "" {
		return nil, errors.New("method is required")
	}
	rawURL := strings.TrimSpace(s.effective("url"))
	if rawURL == "" {
		return nil, errors.New("url is required")
	}
	parsed, err := url.Parse(rawURL)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return nil, errors.New("invalid url")
	}

	// Apply query params.
	q := parsed.Query()
	headers := map[string]string{}
	if raw := strings.TrimSpace(s.effective("headers")); raw != "" {
		if err := json.Unmarshal([]byte(raw), &headers); err != nil {
			return nil, errors.New("invalid headers")
		}
	}
	if raw := strings.TrimSpace(s.effective("query")); raw != "" {
		var params map[string]string
		if err := json.Unmarshal([]byte(raw), &params); err != nil {
			return nil, errors.New("invalid params")
		}
		for k, v := range params {
			q.Set(k, v)
		}
	}
	parsed.RawQuery = q.Encode()

	var body io.Reader
	if b := s.effective("body"); b != "" {
		body = bytes.NewBufferString(b)
	}
	req, err := http.NewRequest(method, parsed.String(), body)
	if err != nil {
		return nil, err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	return req, nil
}

func (s *RequestScreen) executeRequest() tea.Cmd {
	if s.running {
		return nil
	}
	req, err := s.buildRequest()
	if err != nil {
		s.message = "Error: " + err.Error()
		return nil
	}
	s.running = true
	s.execErr = nil
	s.response = nil
	s.message = "Running..."

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	s.cancel = cancel

	return func() tea.Msg {
		start := time.Now()
		resp, err := http.DefaultClient.Do(req.WithContext(ctx))
		duration := time.Since(start)
		if err != nil {
			return RequestFinishedMsg{Err: err, Duration: duration.String()}
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		headers := make(map[string]string)
		for k := range resp.Header {
			headers[k] = resp.Header.Get(k)
		}
		return RequestFinishedMsg{
			StatusCode: resp.StatusCode,
			Headers:    headers,
			Body:       string(body),
			Duration:   duration.String(),
		}
	}
}

func truncateLines(s string, n int) string {
	if n <= 0 {
		return ""
	}
	lines := strings.Split(s, "\n")
	if len(lines) <= n {
		return s
	}
	return strings.Join(lines[:n], "\n")
}
