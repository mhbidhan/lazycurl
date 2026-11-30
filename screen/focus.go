package screen

// FocusPane identifies which top-level pane owns the keyboard.
type FocusPane int

const (
	PaneExplorer FocusPane = iota
	PaneRequest
)

// RequestSection is one focusable section in the request panel.
type RequestSection int

const (
	SectionMethod RequestSection = iota
	SectionURL
	SectionRequest
	SectionResponse
)

// RequestTab identifies the active request tab.
type RequestTab int

const (
	TabBody RequestTab = iota
	TabParams
	TabHeaders
)

// FocusManager tracks the active pane, section, tab, and visual focus state.
type FocusManager struct {
	Pane        FocusPane
	Section     RequestSection
	Active      RequestSection
	Tab         RequestTab
	ResponseTab ResponseTab
}

const NoActiveSection RequestSection = -1

// NewFocusManager builds a focus manager starting in the explorer pane.
func NewFocusManager() *FocusManager {
	return &FocusManager{Pane: PaneExplorer, Section: SectionMethod, Active: NoActiveSection, Tab: TabBody, ResponseTab: ResponseTabBody}
}

// Next moves focus to the next section in request-panel order.
func (f *FocusManager) Next() {
	if f.Pane != PaneRequest {
		return
	}
	f.Section++
	if f.Section > SectionResponse {
		f.Section = SectionMethod
	}
}

// Prev moves focus to the previous section.
func (f *FocusManager) Prev() {
	if f.Pane != PaneRequest {
		return
	}
	f.Section--
	if f.Section < SectionMethod {
		f.Section = SectionResponse
	}
}

// Activate marks the currently focused section as active.
func (f *FocusManager) Activate() {
	if f.Pane == PaneRequest {
		f.Active = f.Section
	}
}

// Deactivate clears the active section.
func (f *FocusManager) Deactivate() {
	f.Active = NoActiveSection
}

// IsActive reports whether section is the active one.
func (f *FocusManager) IsActive(s RequestSection) bool {
	return f.RequestFocused() && f.Active == s
}

// SetPane changes the active pane.
func (f *FocusManager) SetPane(p FocusPane) {
	f.Pane = p
}

// SetSection changes the active request section.
func (f *FocusManager) SetSection(s RequestSection) {
	f.Section = s
}

// SetTab changes the active request tab.
func (f *FocusManager) SetTab(t RequestTab) {
	f.Tab = t
}

// RequestFocused reports whether the request panel owns focus.
func (f *FocusManager) RequestFocused() bool {
	return f.Pane == PaneRequest
}

// ExplorerFocused reports whether the explorer pane owns focus.
func (f *FocusManager) ExplorerFocused() bool {
	return f.Pane == PaneExplorer
}

// SectionFocused reports whether section is the active one.
func (f *FocusManager) SectionFocused(s RequestSection) bool {
	return f.RequestFocused() && f.Section == s
}

// ResponseTab identifies the active response tab.
type ResponseTab int

const (
	ResponseTabBody ResponseTab = iota
	ResponseTabHeaders
	ResponseTabCookies
)
