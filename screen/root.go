package screen

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/mhbidhan/lazycurl/chrome"
	"github.com/mhbidhan/lazycurl/store"
	"gorm.io/gorm"
)

// Root is the Bubble Tea model that hosts the current screen. It owns screen
// changes so neither HomeScreen nor ExplorerScreen needs a reference to the
// other.
type Root struct {
	db *gorm.DB

	home     *HomeScreen
	explorer *ExplorerScreen
	request  *RequestScreen
	current  tea.Model

	width, height int
}

// NewRoot builds the root model with the home screen active.
func NewRoot(db *gorm.DB) *Root {
	home := NewHomeScreen(db, 0, 0)
	return &Root{
		db:      db,
		home:    home,
		current: home,
	}
}

// SetSize resizes every screen that exists, including inactive ones, so a
// resize is not lost when the user switches screens.
func (r *Root) SetSize(w, h int) {
	r.width, r.height = w, h
	r.home.SetSize(w, h)
	if r.explorer != nil {
		r.explorer.SetSize(w, h)
	}
	if r.request != nil {
		r.request.SetSize(w, h)
	}
}

func (r *Root) Init() tea.Cmd {
	return nil
}

func (r *Root) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch m := msg.(type) {
	case chrome.OpenCollectionMsg:
		// The popup is about to be replaced, but closing it keeps the home
		// screen clean for the next visit.
		r.home.pm.Close(chrome.PopupCollections)
		r.request = NewRequestScreen(r.db, m.Collection, store.Node{}, r.width, r.height)
		r.current = r.request
		return r, nil
	case chrome.OpenRequestMsg:
		if r.request == nil {
			r.request = NewRequestScreen(r.db, m.Collection, m.Node, r.width, r.height)
		} else {
			r.request.OpenRequest(m)
		}
		r.current = r.request
		return r, nil
	case BackToHomeMsg:
		r.current = r.home
		return r, nil
	case BackToExplorerMsg:
		if m.Explorer != nil {
			r.explorer = m.Explorer
		} else {
			r.explorer = NewExplorerScreen(r.db, m.Collection, r.width, r.height)
		}
		r.current = r.explorer
		return r, nil
	case tea.WindowSizeMsg:
		r.SetSize(m.Width, m.Height)
	}

	var cmd tea.Cmd
	r.current, cmd = r.current.Update(msg)
	return r, cmd
}

func (r *Root) View() string {
	return r.current.View()
}
