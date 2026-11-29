package screen

import (
	"errors"
	"os/exec"
	"strings"

	"github.com/charmbracelet/bubbles/key"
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
}

// NewRequestScreen builds the request workspace for a collection node.
func NewRequestScreen(db *gorm.DB, coll store.Collection, node store.Node, w, h int) *RequestScreen {
	req := store.Request{}
	if node.RequestID != nil {
		if loaded, err := store.GetRequest(db, *node.RequestID); err == nil {
			req = loaded
		}
	}

	keys := keybind.NewRequestKeys()
	explorer := NewExplorerScreen(db, coll, w, h)
	explorer.SetShowHelp(false)
	explorer.FocusNode(node.ID)

	pm := chrome.NewPopupManager()
	helpPopup := chrome.NewHelpPopup(keys.GetKeybinds(), 40, 12)
	methodPicker := chrome.NewMethodPicker()
	pm.Register(requestHelpPopup, helpPopup)
	pm.Register(requestMethodPopup, methodPicker)

	s := &RequestScreen{
		db:         db,
		collection: coll,
		node:       node,
		request:    req,
		explorer:   explorer,
		focus:      NewFocusManager(),
		keybind:    keys,
		pm:         pm,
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
		s.request.Method = ev.Method
		if s.node.RequestID != nil {
			s.request.ID = *s.node.RequestID
		}
		if id, _ := s.pm.Active(); id != "" {
			s.pm.Close(id)
		}
		return s, nil
	}

	if s.pm.IsOpen() {
		return s, s.pm.Update(msg)
	}

	keyMsg, isKey := msg.(tea.KeyMsg)
	if !isKey {
		if s.focus.ExplorerFocused() {
			model, cmd := s.explorer.Update(msg)
			s.explorer = model.(*ExplorerScreen)
			return s, wrapCmd(cmd, s.convertBack)
		}
		return s, nil
	}

	kb := s.keybind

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
		if s.focus.Section == SectionMethod {
			s.pm.Open(requestMethodPopup)
		} else {
			s.focus.SetSection(SectionMethod)
		}
		return s, nil
	}

	s.message = ""

	switch {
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
	if s.focus.RequestFocused() {
		help = s.keybind.ShortHelp()
	} else {
		help = s.explorer.keybind.ShortHelp()
	}
	if s.message != "" {
		help = s.message + "  " + help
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

	methodBox := box("Method", s.request.Method, SectionMethod, w, 3)
	urlBox := box("URL", s.request.URL, SectionURL, w, 3)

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

	top := lipgloss.JoinVertical(lipgloss.Top, methodBox, urlBox, tabsBox)
	topHeight := lipgloss.Height(top)
	remaining := max(h-topHeight, 1)

	var bottom string
	if w >= 82 {
		cw := 40
		rw := max(w-cw-2, 1)
		contentBox := box("Content", content, SectionContent, cw, remaining)
		responseBox := box("Response", response, SectionResponse, rw, remaining)
		bottom = lipgloss.JoinHorizontal(lipgloss.Top, contentBox, responseBox)
	} else {
		ch := max(remaining/2, 1)
		rh := max(remaining-ch, 1)
		contentBox := box("Content", content, SectionContent, w, ch)
		responseBox := box("Response", response, SectionResponse, w, rh)
		bottom = lipgloss.JoinVertical(lipgloss.Top, contentBox, responseBox)
	}

	return lipgloss.NewStyle().Width(w).Height(h).Render(lipgloss.JoinVertical(lipgloss.Top, top, bottom))
}

func (s *RequestScreen) tabContent() string {
	switch s.focus.Tab {
	case TabBody:
		if s.request.Body == "" {
			return "(empty body)"
		}
		return s.request.Body
	case TabParams:
		if s.request.Query == "" {
			return "(no params)"
		}
		return s.request.Query
	case TabHeaders:
		if s.request.Headers == "" {
			return "(no headers)"
		}
		return s.request.Headers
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
