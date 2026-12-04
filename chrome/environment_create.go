package chrome

import (
	"errors"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/mhbidhan/lazycurl/store"
)

func (p *EnvironmentPopup) openCreate() {
	p.state = envStateCreate
	p.pm.Open(envNewPopup)
}

func (p *EnvironmentPopup) updateCreate(msg tea.Msg) tea.Cmd {
	ev, ok := msg.(NamePromptEvent)
	if !ok {
		return p.pm.Update(msg)
	}
	var err error
	if name := strings.TrimSpace(ev.Value); !ev.Cancel && name != "" {
		err = p.store.SaveEnvironment(store.NewEnvironment(name, p.collection.ID))
	}
	err = errors.Join(err, p.reload())
	p.state = envStateList
	p.pm.Close(envNewPopup)
	p.list.syncView()
	return p.report(err)
}
