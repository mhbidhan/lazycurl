package chrome

import (
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mhbidhan/lazycurl/keybind"
	"github.com/mhbidhan/lazycurl/store"
	"github.com/mhbidhan/lazycurl/theme"
	"github.com/mhbidhan/lazycurl/ui"
)

type environmentState int

const (
	envStateList environmentState = iota
	envStateCreate
	envStateRename
	envStateDelete
	envStateEdit
)

const (
	envNewPopup     PopupID = "env_new"
	envRenamePopup  PopupID = "env_rename"
	envConfirmPopup PopupID = "env_confirm"
)

// EnvironmentPopup manages collection-scoped environments.
type EnvironmentPopup struct {
	store      store.Store
	collection store.Collection
	keybind    *keybind.EnvironmentKeys
	pm         *PopupManager

	width, height int
	state         environmentState
	list          *environmentList

	target      *store.Environment
	pendingName string
	err         error
}

// NewEnvironmentPopup builds an environment popup for a collection.
func NewEnvironmentPopup(store store.Store, collection store.Collection, w, h int) *EnvironmentPopup {
	pm := NewPopupManager()
	namePrompt := NewNamePromptPopup("New environment: ", "")
	namePrompt.SetSize(w, h)
	pm.Register(envNewPopup, namePrompt)

	p := &EnvironmentPopup{
		store:      store,
		collection: collection,
		keybind:    keybind.NewEnvironmentKeys(),
		pm:         pm,
		state:      envStateList,
		list:       newEnvironmentList(w, h),
	}
	p.SetSize(w, h)
	p.err = p.reload()
	return p
}

func (p *EnvironmentPopup) SetCollection(collection store.Collection) {
	p.collection = collection
	p.err = p.reload()
}

func (p *EnvironmentPopup) reload() error {
	if p.collection.ID == 0 {
		p.list.setRows(nil, nil)
		p.list.syncView()
		return nil
	}
	colls, err := p.store.GetCollections()
	if err != nil {
		p.list.setRows(nil, p.collection.ActiveEnvironmentID)
		p.list.syncView()
		return err
	}
	for _, coll := range colls {
		if coll.ID == p.collection.ID {
			p.collection = coll
			break
		}
	}
	envs, err := p.store.GetEnvironments(p.collection.ID)
	if err != nil {
		p.list.setRows(nil, p.collection.ActiveEnvironmentID)
		p.list.syncView()
		return err
	}
	p.list.setRows(envs, p.collection.ActiveEnvironmentID)
	p.list.syncView()
	return nil
}

func (p *EnvironmentPopup) Init() tea.Cmd { return nil }

func (p *EnvironmentPopup) OnOpen() {
	p.state = envStateList
	p.target = nil
	p.pendingName = ""
	p.err = nil
	p.pm.Close(envNewPopup)
	p.pm.Close(envRenamePopup)
	p.pm.Close(envConfirmPopup)
	p.err = p.reload()
}

func (p *EnvironmentPopup) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if ev, ok := msg.(OperationError); ok {
		p.err = ev.Err
		return p, nil
	}
	if keyMsg, ok := msg.(tea.KeyMsg); ok && keyMsg.Type == tea.KeyCtrlC {
		return p, func() tea.Msg { return DismissPopup{} }
	}

	switch p.state {
	case envStateList:
		return p, p.updateList(msg)
	case envStateCreate:
		return p, p.updateCreate(msg)
	case envStateRename:
		return p, p.updateRename(msg)
	case envStateDelete:
		return p, p.updateDelete(msg)
	case envStateEdit:
		return p, p.updateVariables(msg)
	}
	return p, nil
}

func (p *EnvironmentPopup) updateList(msg tea.Msg) tea.Cmd {
	keyMsg, ok := msg.(tea.KeyMsg)
	if !ok {
		return p.list.update(msg)
	}

	switch {
	case key.Matches(keyMsg, p.keybind.Escape):
		return func() tea.Msg { return DismissPopup{} }
	case key.Matches(keyMsg, p.keybind.CursorDown):
		p.list.moveDown()
		return nil
	case key.Matches(keyMsg, p.keybind.CursorUp):
		p.list.moveUp()
		return nil
	case key.Matches(keyMsg, p.keybind.Submit):
		return p.selectCurrent()
	case key.Matches(keyMsg, p.keybind.New):
		p.openCreate()
		return textinput.Blink
	case key.Matches(keyMsg, p.keybind.Rename):
		p.askRename()
		return nil
	case key.Matches(keyMsg, p.keybind.Delete):
		p.askDelete()
		return nil
	case key.Matches(keyMsg, p.keybind.Edit):
		return p.openEditVariables()
	}
	return p.list.update(msg)
}

func (p *EnvironmentPopup) selectCurrent() tea.Cmd {
	if p.collection.ID == 0 {
		return nil
	}
	var envID *uint
	var selected *store.Environment
	if env, ok := p.list.currentEnvironment(); ok {
		id := env.ID
		envID = &id
		copy := *env
		selected = &copy
	}
	if err := p.store.SetActiveEnvironment(p.collection.ID, envID); err != nil {
		return p.report(err)
	}
	if err := p.reload(); err != nil {
		return p.report(err)
	}
	// reload refreshed p.collection.ActiveEnvironment from DB; prefer it.
	if selected != nil && p.collection.ActiveEnvironment != nil && p.collection.ActiveEnvironment.ID == selected.ID {
		selected = p.collection.ActiveEnvironment
	}
	if envID == nil {
		selected = nil
	}
	coll := p.collection
	return func() tea.Msg {
		return ActiveEnvironmentChangedMsg{Collection: coll, Environment: selected}
	}
}

func (p *EnvironmentPopup) SetSize(w, h int) {
	p.width, p.height = max(w, 1), max(h, 1)
	p.list.SetSize(p.width, max(p.height-footerRows, 1))
	p.pm.SetSize(max(p.width-ui.PopupFrameWidth, 1), max(p.height-ui.PopupFrameHeight, 1))
}

func (p *EnvironmentPopup) statusView() string {
	msg := ""
	if p.err != nil {
		msg = "Error: " + p.err.Error()
	}
	return lipgloss.NewStyle().MaxWidth(p.width).Height(1).Foreground(lipgloss.Color(theme.Error)).Render(msg)
}

func (p *EnvironmentPopup) fit(s string) string {
	return lipgloss.NewStyle().MaxWidth(p.width).MaxHeight(p.height).Render(s)
}

func (p *EnvironmentPopup) View() string {
	help := p.keybind.ShortHelp()
	status := p.statusView()
	if _, m := p.pm.Active(); m != nil {
		sub := lipgloss.NewStyle().MaxWidth(p.width).MaxHeight(p.height).Render(m.View())
		content := p.fit(lipgloss.JoinVertical(lipgloss.Top, sub, status, help))
		return lipgloss.NewStyle().Align(lipgloss.Center, lipgloss.Center).Width(p.width).Height(p.height - 2).Render(content)
	}
	return ui.PopupBox(p.fit(lipgloss.JoinVertical(lipgloss.Top, p.list.view(), status, help)))
}

func (p *EnvironmentPopup) report(err error) tea.Cmd {
	if err == nil {
		p.err = nil
		return nil
	}
	return func() tea.Msg { return OperationError{Err: err} }
}
