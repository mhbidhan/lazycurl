package screen

import (
	"context"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mhbidhan/lazycurl/chrome"
	"github.com/mhbidhan/lazycurl/keybind"
	"github.com/mhbidhan/lazycurl/script"
	"github.com/mhbidhan/lazycurl/store"
	"github.com/mhbidhan/lazycurl/ui"
)

const (
	requestHelpPopup       chrome.PopupID = "request_help"
	requestMethodPopup     chrome.PopupID = "request_method"
	requestBodyTypePopup   chrome.PopupID = "request_body_type"
	requestRawTypePopup    chrome.PopupID = "request_raw_type"
	requestNamePopup       chrome.PopupID = "request_name"
	requestCurlExportPopup chrome.PopupID = "request_curl_export"
	requestScriptHelpPopup chrome.PopupID = "request_script_help"
)

// RequestScreen hosts the explorer pane and request panel side by side. It owns
// coordination and state; the four chromes own their own layout and rendering.
type pendingSave struct {
	Name       string
	Request    store.Request
	SourceNode uint
	Source     store.Store
}

type RequestScreen struct {
	store       store.Store
	persist     store.Store
	collection  store.Collection
	environment *store.Environment
	node        store.Node
	request     store.Request
	temporary   bool
	pendingSave *pendingSave

	width  int
	height int

	explorerWidth int
	requestWidth  int
	paneHeight    int
	layout        requestLayout

	explorer *ExplorerScreen
	focus    *FocusManager
	keybind  *keybind.RequestKeys
	pm       *chrome.PopupManager

	err     error
	message string

	running        bool
	cancel         context.CancelFunc
	runCtx         context.Context
	response       *ExecutionResponse
	scriptRunner   script.Runner
	preScriptLogs  []string
	preScriptErr   error
	postScriptLogs []string
	postScriptErr  error
	runID          int

	mode      int
	editField string
	temp      map[string]string
	command   string

	pendingKV  string
	pendingRow int
	pendingCol int

	methodChrome   *chrome.MethodChrome
	urlChrome      *chrome.URLChrome
	requestChrome  *chrome.RequestChrome
	responseChrome *chrome.ResponseChrome
}

// NewRequestScreen builds the request workspace for a collection node.
func NewRequestScreen(storeImpl store.Store, coll store.Collection, node store.Node, w, h int) *RequestScreen {
	return NewRequestScreenWithExplorer(storeImpl, coll, node, w, h, nil)
}

// NewRequestScreenWithExplorer builds the request workspace, reusing an existing
// explorer when provided to preserve expansion/selection state.
func NewRequestScreenWithExplorer(storeImpl store.Store, coll store.Collection, node store.Node, w, h int, explorer *ExplorerScreen) *RequestScreen {
	req := store.Request{}
	if node.RequestID != nil {
		if loaded, err := storeImpl.GetRequest(*node.RequestID); err == nil && loaded != nil {
			req = *loaded
		}
	}

	keys := keybind.NewRequestKeys()
	if explorer == nil {
		explorer = NewExplorerScreen(storeImpl, coll, w, h)
	} else {
		explorer.SetSize(w, h)
		explorer.collection = coll
		explorer.store = storeImpl
	}
	explorer.SetShowHelp(false)
	explorer.FocusNode(node.ID)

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
	pm.Register(requestScriptHelpPopup, chrome.NewScriptHelpPopup(50, 16))
	pm.Register(chrome.PopupCollections, chrome.NewCollectionsPopup(storeImpl, 30, 8))
	pm.Register(chrome.PopupSaveCollection, chrome.NewCollectionPicker(storeImpl, 30, 8))

	s := &RequestScreen{
		store:          storeImpl,
		persist:        storeImpl,
		collection:     coll,
		environment:    coll.ActiveEnvironment,
		node:           node,
		request:        req,
		explorer:       explorer,
		focus:          NewFocusManager(),
		keybind:        keys,
		pm:             pm,
		temp:           make(map[string]string),
		mode:           modeNormal,
		methodChrome:   chrome.NewMethodChrome(),
		urlChrome:      chrome.NewURLChrome(),
		requestChrome:  chrome.NewRequestChrome(),
		responseChrome: chrome.NewResponseChrome(),
		scriptRunner:   script.NewNodeRunner(),
	}
	if node.ID == 0 {
		s.focus.SetPane(PaneExplorer)
	} else {
		s.focus.SetPane(PaneRequest)
		s.focus.SetSection(SectionMethod)
	}
	s.SetSize(w, h)
	s.syncChromes()
	return s
}

// SetSize lays out the explorer split and gives every request chrome a rectangle.
// SetPersistStore sets the persistent store used for collection imports.
func (s *RequestScreen) SetPersistStore(st store.Store) {
	s.persist = st
	if s.explorer != nil {
		s.explorer.SetPersistStore(st)
	}
	for _, id := range []chrome.PopupID{chrome.PopupCollections, chrome.PopupSaveCollection} {
		if p, ok := s.pm.Model(id); ok {
			if c, ok := p.(*chrome.CollectionsPopup); ok {
				c.SetStore(st)
			}
		}
	}
}

// SetTemporary marks this request workspace as operating on the session temp store.
func (s *RequestScreen) SetTemporary(v bool) {
	s.temporary = v
	if s.explorer != nil {
		s.explorer.SetTemporary(v)
	}
}

func (s *RequestScreen) SetSize(w, h int) {
	s.width, s.height = max(w, 1), max(h, 1)
	s.explorerWidth = max(s.width*20/100, 20)
	s.requestWidth = max(s.width-s.explorerWidth, 1)
	s.paneHeight = max(s.height-1, 1)

	s.syncChromes()

	contentW, contentH := ui.PopupContentSize(s.width, s.height, 40, 12)
	s.pm.SetSize(contentW, contentH)
	scriptW, scriptH := ui.PopupContentSize(s.width, s.height, 80, 24)
	if p, ok := s.pm.Model(requestScriptHelpPopup); ok {
		if sz, ok := p.(chrome.Sizer); ok {
			sz.SetSize(scriptW, scriptH)
		}
	}
}

// OpenRequest populates the request panel with a selected request.
func (s *RequestScreen) OpenRequest(msg chrome.OpenRequestMsg) {
	s.collection = msg.Collection
	s.environment = msg.Collection.ActiveEnvironment
	s.node = msg.Node
	s.request = msg.Request

	s.explorer.collection = msg.Collection
	s.explorer.SetEnvironment(msg.Collection.ActiveEnvironment)
	_ = s.explorer.reload()
	s.explorer.FocusNode(msg.Node.ID)

	s.focus.SetPane(PaneRequest)
	s.focus.SetSection(SectionMethod)
	s.temp = make(map[string]string)
	s.mode = modeNormal
	s.command = ""
	s.pendingKV = ""
	s.requestChrome.Reset()
	s.responseChrome.Reset()
	s.urlChrome.EndEdit()

	s.response = nil
	s.err = nil
	s.running = false
	s.preScriptLogs = nil
	s.preScriptErr = nil
	s.postScriptLogs = nil
	s.postScriptErr = nil
	s.syncChromes()
}

// SetEnvironment updates the active environment for request interpolation.
func (s *RequestScreen) SetEnvironment(env *store.Environment) {
	s.environment = env
	s.collection.ActiveEnvironment = env
	s.collection.ActiveEnvironmentID = nil
	if env != nil {
		id := env.ID
		s.collection.ActiveEnvironmentID = &id
	}
	s.explorer.SetEnvironment(env)
}

// deactivate clears scroll mode and refreshes the chrome views immediately.
func (s *RequestScreen) deactivate() {
	s.focus.Deactivate()
	s.syncChromes()
}

// syncFocus updates chrome focus without rebuilding their content.
func (s *RequestScreen) syncFocus() {
	s.methodChrome.SetFocus(s.focus.SectionFocused(SectionMethod), s.focus.IsActive(SectionMethod))
	s.urlChrome.SetFocus(s.focus.SectionFocused(SectionURL), s.focus.IsActive(SectionURL))
	s.requestChrome.SetFocus(s.focus.SectionFocused(SectionRequest), s.focus.IsActive(SectionRequest))
	s.responseChrome.SetFocus(s.focus.SectionFocused(SectionResponse), s.focus.IsActive(SectionResponse))
}

// applyLayout recomputes the four chrome rectangles. It runs in update/resize
// paths, never from View.
func (s *RequestScreen) applyLayout() {
	s.explorer.SetSize(chrome.PanelContentWidth(s.explorerWidth), chrome.PanelContentHeight(s.paneHeight))
	s.layout = computeRequestLayout(s.requestWidth, s.paneHeight, s.layoutFocus())
	s.methodChrome.SetSize(s.layout.Method.W, s.layout.Method.H)
	s.urlChrome.SetSize(s.layout.URL.W, s.layout.URL.H)
	s.requestChrome.SetSize(s.layout.Request.W, s.layout.Request.H)
	s.responseChrome.SetSize(s.layout.Response.W, s.layout.Response.H)
}

func (s *RequestScreen) layoutFocus() RequestSection {
	if !s.focus.RequestFocused() {
		return NoActiveSection
	}
	return s.focus.Section
}

// syncChromes pushes the current screen state into the four chromes. It is
// called from Update and resize paths, never from View.
func (s *RequestScreen) syncChromes() {
	s.applyLayout()
	s.syncFocus()
	s.methodChrome.SetValue(s.effective("method"))
	if !s.urlChrome.Editing() {
		s.urlChrome.SetValue(s.effective("url"))
	}
	s.requestChrome.Sync(s.requestData())
	s.responseChrome.Sync(s.responseData())
}

func (s *RequestScreen) requestData() chrome.RequestData {
	return chrome.RequestData{
		BodyType:       s.effective("bodyType"),
		BodyRawType:    s.effective("bodyRawType"),
		Body:           s.effective("body"),
		Headers:        s.kvRows("headers"),
		Query:          s.kvRows("query"),
		FormData:       s.kvRows("bodyFormData"),
		URLEncoded:     s.kvRows("bodyURLEncoded"),
		PreScript:      s.effective("preScript"),
		PostScript:     s.effective("postScript"),
		PreScriptLogs:  s.preScriptLogs,
		PreScriptErr:   s.preScriptErr,
		PostScriptLogs: s.postScriptLogs,
		PostScriptErr:  s.postScriptErr,
	}
}

func (s *RequestScreen) kvRows(field string) []store.KeyValueField {
	rows, _ := store.ParseKeyValueFields(s.effective(field))
	return rows
}

func (s *RequestScreen) responseData() chrome.ResponseData {
	data := chrome.ResponseData{Running: s.running, Err: s.err}
	if s.response != nil {
		data.Status = s.response.Status
		data.StatusCode = s.response.StatusCode
		data.Duration = s.response.Duration
		data.Headers = s.response.Headers
		data.Cookies = s.response.Cookies
		data.Body = s.response.Body
	}
	return data
}

func (s *RequestScreen) Init() tea.Cmd { return nil }

// focusLeft and focusRight move between the horizontal method and URL boxes.
func (s *RequestScreen) focusLeft() {
	if s.focus.RequestFocused() && s.focus.Section == SectionURL {
		s.focus.SetSection(SectionMethod)
	}
}

func (s *RequestScreen) focusRight() {
	if s.focus.RequestFocused() && s.focus.Section == SectionMethod {
		s.focus.SetSection(SectionURL)
	}
}

func (s *RequestScreen) View() string {
	if _, m := s.pm.Active(); m != nil {
		return overlay(s.width, s.height, m.View())
	}

	explorerView := chrome.RenderPanel(
		"",
		s.explorer.View(),
		s.focus.ExplorerFocused(),
		false,
		s.explorerWidth,
		s.paneHeight,
	)
	content := lipgloss.JoinHorizontal(
		lipgloss.Top,
		explorerView,
		s.requestPanelView(),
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

func (s *RequestScreen) requestPanelView() string {
	if s.node.ID == 0 {
		return lipgloss.NewStyle().
			Width(s.requestWidth).
			Height(s.paneHeight).
			Align(lipgloss.Center, lipgloss.Center).
			Render(ui.Logo)
	}

	l := s.layout
	top := lipgloss.JoinHorizontal(
		lipgloss.Top,
		s.methodChrome.View(),
		strings.Repeat(" ", max(l.URL.X-(l.Method.X+l.Method.W), 0)),
		s.urlChrome.View(),
	)
	if l.TopStacked {
		top = lipgloss.JoinVertical(lipgloss.Top, s.methodChrome.View(), s.urlChrome.View())
	}

	var bottom string
	if l.BottomStacked {
		bottom = lipgloss.JoinVertical(lipgloss.Top, s.requestChrome.View(), s.responseChrome.View())
	} else {
		bottom = lipgloss.JoinHorizontal(lipgloss.Top, s.requestChrome.View(), s.responseChrome.View())
	}

	return lipgloss.NewStyle().
		Width(s.requestWidth).
		Height(s.paneHeight).
		Render(lipgloss.JoinVertical(lipgloss.Top, top, bottom))
}

// AllowsGlobalKeys reports whether a root-level key may open.
func (s *RequestScreen) AllowsGlobalKeys() bool {
	if s.mode != modeNormal || s.pm.IsOpen() {
		return false
	}
	if s.focus.ExplorerFocused() {
		return s.explorer.AllowsGlobalKeys()
	}
	return !s.explorer.pm.IsOpen()
}
