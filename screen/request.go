package screen

import (
	"context"
	"fmt"
	"sort"
	"strings"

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
	requestHelpPopup     chrome.PopupID = "request_help"
	requestMethodPopup   chrome.PopupID = "request_method"
	requestBodyTypePopup chrome.PopupID = "request_body_type"
	requestRawTypePopup  chrome.PopupID = "request_raw_type"
	requestNamePopup     chrome.PopupID = "request_name"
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

	editorPath string

	running  bool
	cancel   context.CancelFunc
	response *ExecutionResponse

	mode      int
	editField string
	urlInput  textinput.Model
	temp      map[string]string
	command   string

	kvSelected map[string]int
	kvField    int
	pendingKV  string
	pendingRow int
	pendingCol int

	requestViewport viewport.Model
	requestContent  string
	requestCursor   int
	requestTab      RequestTab

	responseViewport viewport.Model
	responseContent  string
	responseCursor   int
	responseTab      ResponseTab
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

	pm := chrome.NewPopupManager()
	helpPopup := chrome.NewHelpPopup(keys.GetKeybinds(), 40, 12)
	methodPicker := chrome.NewMethodPicker()
	bodyTypePicker := chrome.NewPicker("Body type", []string{"none", "form-data", "x-www-form-urlencoded", "raw", "binary"})
	rawTypePicker := chrome.NewPicker("Raw type", []string{"json", "text", "html"})
	namePrompt := chrome.NewNamePromptPopup("Value: ", "")
	pm.Register(requestHelpPopup, helpPopup)
	pm.Register(requestMethodPopup, methodPicker)
	pm.Register(requestBodyTypePopup, bodyTypePicker)
	pm.Register(requestRawTypePopup, rawTypePicker)
	pm.Register(requestNamePopup, namePrompt)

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
		temp:             make(map[string]string),
		mode:             modeNormal,
		kvSelected:       make(map[string]int),
		requestViewport:  viewport.New(10, 5),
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

	s.refreshRequestViewport()
	s.refreshResponseViewport()

	s.urlInput.Width = max(s.requestWidth-4, 1)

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
	s.kvSelected = make(map[string]int)
	s.responseTab = ResponseTabBody
	s.responseContent = ""
	s.responseCursor = 0
	s.requestTab = TabBody
	s.requestContent = ""
	s.requestCursor = 0
	s.refreshRequestViewport()
	s.refreshResponseViewport()
	s.urlInput.Blur()
}

// deactivate clears scroll mode and refreshes both viewports so their cursor
// markers disappear immediately.
func (s *RequestScreen) deactivate() {
	s.focus.Deactivate()
	s.refreshRequestViewport()
	s.refreshResponseViewport()
}

func (s *RequestScreen) resetRequestCursor() {
	start, _ := requestCursorBounds(s.buildRequestTabContent())
	s.requestCursor = start
	s.requestViewport.SetYOffset(start)
}

func (s *RequestScreen) moveRequestCursor(delta int) {
	start, end := requestCursorBounds(s.buildRequestTabContent())
	s.setRequestCursor(min(max(s.requestCursor+delta, start), end))
}

func (s *RequestScreen) setRequestCursor(cursor int) {
	start, end := requestCursorBounds(s.buildRequestTabContent())
	s.requestCursor = min(max(cursor, start), end)
	s.refreshRequestViewport()
	s.ensureRequestCursorVisible()
}

func (s *RequestScreen) ensureRequestCursorVisible() {
	h := s.requestViewport.Height
	if h <= 0 {
		return
	}
	offset := s.requestViewport.YOffset
	if s.requestCursor < offset {
		s.requestViewport.SetYOffset(s.requestCursor)
	} else if s.requestCursor >= offset+h {
		s.requestViewport.SetYOffset(s.requestCursor - h + 1)
	}
}

func (s *RequestScreen) moveResponseCursor(delta int) {
	end := max(len(strings.Split(s.buildResponseTabContent(), "\n"))-1, 0)
	s.setResponseCursor(min(max(s.responseCursor+delta, 0), end))
}

func (s *RequestScreen) setResponseCursor(cursor int) {
	end := max(len(strings.Split(s.buildResponseTabContent(), "\n"))-1, 0)
	s.responseCursor = min(max(cursor, 0), end)
	s.refreshResponseViewport()
	h := s.responseViewport.Height
	if h <= 0 {
		return
	}
	offset := s.responseViewport.YOffset
	if s.responseCursor < offset {
		s.responseViewport.SetYOffset(s.responseCursor)
	} else if s.responseCursor >= offset+h {
		s.responseViewport.SetYOffset(s.responseCursor - h + 1)
	}
}

func (s *RequestScreen) Init() tea.Cmd { return nil }

func (s *RequestScreen) nextRequestTab() RequestTab {
	return RequestTab((int(s.focus.Tab) + 1) % 3)
}

func (s *RequestScreen) prevRequestTab() RequestTab {
	return RequestTab((int(s.focus.Tab) + 2) % 3)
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

// withCursorAt marks one content line while a viewport is in scroll mode. The
// marker lives inside the content, not in the pane title.
func withCursorAt(content string, cursor int) string {
	if content == "" {
		return "▌"
	}
	lines := strings.Split(content, "\n")
	if cursor < 0 {
		cursor = 0
	}
	if cursor >= len(lines) {
		cursor = len(lines) - 1
	}
	lines[cursor] = "▌" + lines[cursor]
	return strings.Join(lines, "\n")
}

func requestCursorBounds(content string) (int, int) {
	lines := strings.Split(content, "\n")
	start := 0
	for start < len(lines) {
		line := lines[start]
		if strings.HasPrefix(line, "Type: ") || strings.HasPrefix(line, "Raw: ") || strings.HasPrefix(line, "-----") {
			start++
			continue
		}
		break
	}
	return start, max(len(lines)-1, start)
}

func (s *RequestScreen) refreshRequestViewport() {
	topHeight := 12
	remaining := max(s.paneHeight-topHeight, 1)
	// request section is side-by-side with response only in horizontal layout;
	// use full request width for vertical.
	rw := s.requestWidth
	rh := remaining
	if s.requestWidth >= 82 {
		cw := 40
		rw = cw
		rh = remaining
	}
	width := max(rw-4, 1)
	if s.focus.IsActive(SectionRequest) {
		width = max(width-1, 1)
	}
	s.requestViewport.Width = width
	s.requestViewport.Height = max(rh-3, 1)

	content := s.buildRequestTabContent()
	start, end := requestCursorBounds(content)
	s.requestCursor = min(max(s.requestCursor, start), end)
	if s.focus.IsActive(SectionRequest) {
		content = withCursorAt(content, s.requestCursor)
	}
	if s.requestContent != content {
		s.requestViewport.SetContent(content)
		s.requestContent = content
	}
}

func (s *RequestScreen) buildRequestTabContent() string {
	switch s.focus.Tab {
	case TabBody:
		bodyType := s.effective("bodyType")
		if bodyType == "" {
			bodyType = "none"
		}
		var b strings.Builder
		b.WriteString("Type: " + bodyType + "\n")
		if bodyType == "raw" {
			rawType := s.effective("bodyRawType")
			if rawType == "" {
				rawType = "json"
			}
			b.WriteString("Raw: " + rawType + "\n")
			b.WriteString(strings.Repeat("-", 40) + "\n")
			if s.effective("body") == "" {
				b.WriteString("(empty body)")
			} else {
				ct := ""
				if raw := strings.TrimSpace(s.effective("headers")); raw != "" {
					rows, _ := store.ParseKeyValueFields(raw)
					for _, row := range rows {
						if row.Enabled && strings.EqualFold(row.Key, "Content-Type") {
							ct = row.Value
						}
					}
				}
				if ct == "" {
					switch rawType {
					case "json":
						ct = "application/json"
					case "text":
						ct = "text/plain; charset=utf-8"
					case "html":
						ct = "text/html; charset=utf-8"
					}
				}
				b.WriteString(ui.Highlight(s.effective("body"), ct))
			}
		} else if bodyType == "none" {
			b.WriteString("This request has no body")
		} else if bodyType == "binary" {
			b.WriteString("File: " + s.effective("body"))
		} else {
			field := "bodyFormData"
			if bodyType == "x-www-form-urlencoded" {
				field = "bodyURLEncoded"
			}
			b.WriteString(s.renderKVRows(field))
		}
		return b.String()
	case TabParams:
		return s.renderKVRows("query")
	case TabHeaders:
		return s.renderKVRows("headers")
	}
	return ""
}

func (s *RequestScreen) renderKVRows(field string) string {
	rows, _ := store.ParseKeyValueFields(s.effective(field))
	if len(rows) == 0 {
		return "(no rows)"
	}
	selected := s.kvSelectedIndex()
	var b strings.Builder
	for i, row := range rows {
		marker := "[ ]"
		if row.Enabled {
			marker = "[x]"
		}
		prefix := "  "
		if i == selected {
			prefix = "> "
		}
		fmt.Fprintf(&b, "%s%s %s  %s", prefix, marker, row.Key, row.Value)
		if row.Type != "" && row.Type != "text" {
			b.WriteString("  (" + row.Type + ")")
		}
		b.WriteString("\n")
	}
	return strings.TrimRight(b.String(), "\n")
}

func (s *RequestScreen) refreshResponseViewport() {
	topHeight := 12
	remaining := max(s.paneHeight-topHeight, 1)
	var rw, rh int
	if s.requestWidth >= 82 {
		cw := 40
		rw = max(s.requestWidth-cw-2, 1)
		rh = remaining
	} else {
		rw = s.requestWidth
		ch := max(remaining/2, 1)
		rh = max(remaining-ch, 1)
	}
	width := max(rw-4, 1)
	if s.focus.IsActive(SectionResponse) {
		width = max(width-1, 1)
	}
	s.responseViewport.Width = width
	s.responseViewport.Height = max(rh-4, 1)

	content := s.buildResponseTabContent()
	s.responseCursor = min(max(s.responseCursor, 0), max(len(strings.Split(content, "\n"))-1, 0))
	if s.focus.IsActive(SectionResponse) {
		content = withCursorAt(content, s.responseCursor)
	}
	if s.responseContent != content {
		s.responseViewport.SetContent(content)
		s.responseContent = content
	}
}

func (s *RequestScreen) buildResponseTabContent() string {
	if s.running {
		return "Running..."
	}
	if s.err != nil {
		return "Error: " + s.err.Error()
	}
	if s.response == nil {
		return "No response yet."
	}
	switch s.responseTab {
	case ResponseTabHeaders:
		if len(s.response.Headers) == 0 {
			return "(no headers)"
		}
		keys := make([]string, 0, len(s.response.Headers))
		for k := range s.response.Headers {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		keyStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("12")).Bold(true)
		var b strings.Builder
		for _, k := range keys {
			for _, v := range s.response.Headers.Values(k) {
				b.WriteString(keyStyle.Render(k) + ": " + v + "\n")
			}
		}
		return strings.TrimRight(b.String(), "\n")
	case ResponseTabCookies:
		if len(s.response.Cookies) == 0 {
			return "(no cookies)"
		}
		keyStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("12")).Bold(true)
		var b strings.Builder
		for _, c := range s.response.Cookies {
			b.WriteString(keyStyle.Render(c.Name) + ": " + c.Value + "\n")
		}
		return strings.TrimRight(b.String(), "\n")
	default:
		if s.response.Body == "" {
			return "(empty body)"
		}
		ct := ""
		if s.response.Headers != nil {
			ct = s.response.Headers.Get("Content-Type")
		}
		return ui.Highlight(s.response.Body, ct)
	}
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

	reqTabNames := []string{"body", "params", "headers"}
	reqTabViews := make([]string, len(reqTabNames))
	for i, t := range reqTabNames {
		style := lipgloss.NewStyle().Padding(0, 1)
		if int(s.focus.Tab) == i {
			style = style.Background(lipgloss.Color(theme.Primary)).Foreground(lipgloss.Color(theme.OnPrimary))
		}
		reqTabViews[i] = style.Render(t)
	}
	reqTabs := lipgloss.JoinHorizontal(lipgloss.Top, reqTabViews...)

	reqContent := s.requestViewport.View()
	requestValue := reqTabs + "\n" + reqContent

	respTabNames := []string{"body", "headers", "cookies"}
	respTabViews := make([]string, len(respTabNames))
	for i, t := range respTabNames {
		style := lipgloss.NewStyle().Padding(0, 1)
		if s.responseTab == ResponseTab(i) {
			style = style.Background(lipgloss.Color(theme.Primary)).Foreground(lipgloss.Color(theme.OnPrimary))
		}
		respTabViews[i] = style.Render(t)
	}
	status := "No response"
	if s.running {
		status = "Running..."
	} else if s.err != nil {
		status = "Error"
	} else if s.response != nil {
		status = s.response.Status
		if s.response.Duration != "" {
			status += " · " + s.response.Duration
		}
	}
	responseTabs := lipgloss.JoinHorizontal(lipgloss.Top, respTabViews...)
	responseView := lipgloss.JoinVertical(lipgloss.Top, responseTabs+"  "+status, s.responseViewport.View())

	top := lipgloss.JoinVertical(lipgloss.Top, methodBox, urlBox)
	topHeight := lipgloss.Height(top)
	remaining := max(h-topHeight, 1)

	var bottom string
	if w >= 82 {
		cw := 40
		rw := max(w-cw-2, 1)
		requestBox := box("Request", requestValue, SectionRequest, cw, remaining)
		responseBox := box("Response", responseView, SectionResponse, rw, remaining)
		bottom = lipgloss.JoinHorizontal(lipgloss.Top, requestBox, responseBox)
	} else {
		ch := max(remaining/2, 1)
		rh := max(remaining-ch, 1)
		requestBox := box("Request", requestValue, SectionRequest, w, ch)
		responseBox := box("Response", responseView, SectionResponse, w, rh)
		bottom = lipgloss.JoinVertical(lipgloss.Top, requestBox, responseBox)
	}

	return lipgloss.NewStyle().Width(w).Height(h).Render(lipgloss.JoinVertical(lipgloss.Top, top, bottom))
}
