package screen

import (
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mhbidhan/lazycurl/chrome"
	"github.com/mhbidhan/lazycurl/keybind"
	"github.com/mhbidhan/lazycurl/store"
	"github.com/mhbidhan/lazycurl/ui"
)

// HomeScreen renders the landing view and owns the top-level popups.
type HomeScreen struct {
	width  int
	height int

	store   store.Store
	keybind *keybind.HomeKeys
	pm      *chrome.PopupManager

	commandMode bool
	command     string
	message     string
}

// How big a popup is allowed to get. Both are caps rather than sizes: a popup
// shrinks below them whenever the terminal is too small to hold them. The
// height leaves room for four two-line collection rows, the title, the search
// field and the footer.
const (
	popupMaxWidth  = 40
	popupMaxHeight = 14
)

// NewHomeScreen builds the home screen and registers its popups.
func NewHomeScreen(store store.Store, w, h int) *HomeScreen {
	kb := keybind.NewHomeKeys()
	pm := chrome.NewPopupManager()

	pm.Register(chrome.PopupHelp, chrome.NewHelpPopup(kb.GetKeybinds(), 30, 8))
	pm.Register(chrome.PopupCollections, chrome.NewCollectionsPopup(store, 30, 8))

	s := &HomeScreen{
		store:   store,
		keybind: kb,
		pm:      pm,
	}
	s.SetSize(w, h)

	return s
}

// SetSize records the container and hands every popup the largest content area
// that still fits inside it. This is the only place popups are sized: the
// window-size handler below goes through here, so a resize and a direct call
// cannot disagree.
func (s *HomeScreen) SetSize(w, h int) {
	s.width = w
	s.height = h
	contentW, contentH := ui.PopupContentSize(w, h, popupMaxWidth, popupMaxHeight)
	s.pm.SetSize(contentW, contentH)
}

func (s *HomeScreen) Init() tea.Cmd {
	return nil
}

func (s *HomeScreen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Screen-owned messages first: they must be handled even while a popup is
	// open, otherwise the popup can never ask to be closed.
	if size, ok := msg.(tea.WindowSizeMsg); ok {
		s.SetSize(size.Width, size.Height)
	}

	if _, ok := msg.(chrome.DismissPopup); ok {
		if id, m := s.pm.Active(); m != nil {
			s.pm.Close(id)
		}
		return s, nil
	}
	if ev, ok := msg.(commandStatusMsg); ok {
		s.message = ev.Text
		return s, nil
	}

	// A popup owns every other key while it is open, so the bindings below
	// never fire underneath it.
	if s.pm.IsOpen() {
		return s, s.pm.Update(msg)
	}

	if keyMsg, ok := msg.(tea.KeyMsg); ok {
		if s.commandMode {
			switch {
			case keyMsg.Type == tea.KeyEsc || keyMsg.Type == tea.KeyCtrlC:
				s.commandMode = false
				s.command = ""
				return s, nil
			case keyMsg.Type == tea.KeyBackspace:
				if len(s.command) > 0 {
					s.command = s.command[:len(s.command)-1]
				}
				return s, nil
			case keybind.IsEnter(keyMsg):
				cmdLine := s.command
				s.commandMode = false
				s.command = ""
				name, _, _ := parseFileCommand(cmdLine)
				switch name {
				case "import":
					return s, runImportCommand(s.store, cmdLine)
				case "export":
					s.message = "No collection is open"
					return s, nil
				default:
					s.message = "Unknown command"
					return s, nil
				}
			case len(keyMsg.Runes) > 0:
				s.command += string(keyMsg.Runes)
				return s, nil
			}
			return s, nil
		}

		s.message = ""
		switch {
		case keyMsg.String() == ":":
			s.commandMode = true
			s.command = ""
			return s, nil
		case key.Matches(keyMsg, s.keybind.Keybind):
			s.pm.Open(chrome.PopupHelp)
			return s, nil
		case key.Matches(keyMsg, s.keybind.Collections):
			s.pm.Open(chrome.PopupCollections)
			return s, nil
		case key.Matches(keyMsg, s.keybind.QuickRequest):
			return s, func() tea.Msg { return QuickRequestMsg{} }
		case key.Matches(keyMsg, s.keybind.TempCollection):
			return s, func() tea.Msg { return OpenTempCollectionMsg{} }
		case key.Matches(keyMsg, s.keybind.Quit):
			return s, tea.Quit
		}
	}

	return s, nil
}

func (s *HomeScreen) View() string {
	if _, m := s.pm.Active(); m != nil {
		return overlay(s.width, s.height, m.View())
	}

	parts := []string{ui.Logo, ui.GapVertical(1), s.keybind.ShortHelp()}
	if s.commandMode {
		parts = append(parts, "", "[COMMAND] :"+s.command)
	} else if s.message != "" {
		parts = append(parts, "", s.message)
	}
	content := lipgloss.JoinVertical(lipgloss.Center, parts...)
	return overlay(s.width, s.height, content)
}

// overlay centers content in the full screen area. Popups return their own
// bordered box, so the screen is what aligns them.
//
// The content is cropped before it is centered. Width alone would wrap anything
// larger than the container instead, and wrapping tears a box frame apart rather
// than clipping it, so a popup one column too wide would shred instead of just
// being cut off.
func overlay(w, h int, content string) string {
	cropped := lipgloss.NewStyle().MaxWidth(w).MaxHeight(h).Render(content)

	return lipgloss.NewStyle().
		Align(lipgloss.Center, lipgloss.Center).
		Width(w).
		Height(h).
		Render(cropped)
}

// AllowsGlobalKeys reports whether a root-level key may open.
func (s *HomeScreen) AllowsGlobalKeys() bool { return !s.pm.IsOpen() && !s.commandMode }
