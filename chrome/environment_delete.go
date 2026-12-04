package chrome

import (
	"errors"
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
)

func (p *EnvironmentPopup) askDelete() {
	env, ok := p.list.currentEnvironment()
	if !ok {
		return
	}
	p.target = env
	p.state = envStateDelete
	p.pm.Register(envConfirmPopup, NewConfirmPopup(fmt.Sprintf("Delete %q?", env.Name)))
	p.pm.Open(envConfirmPopup)
}

func (p *EnvironmentPopup) updateDelete(msg tea.Msg) tea.Cmd {
	ev, ok := msg.(ConfirmEvent)
	if !ok {
		return p.pm.Update(msg)
	}
	p.pm.Close(envConfirmPopup)
	wasActive := p.collection.ActiveEnvironmentID != nil && p.target != nil && *p.collection.ActiveEnvironmentID == p.target.ID
	var err error
	if ev.Confirmed && p.target != nil {
		err = p.store.DeleteEnvironment(p.target.ID)
	}
	err = errors.Join(err, p.reload())
	p.target = nil
	p.state = envStateList
	if err != nil {
		return p.report(err)
	}
	if wasActive && p.collection.ActiveEnvironmentID == nil {
		coll := p.collection
		return func() tea.Msg { return ActiveEnvironmentChangedMsg{Collection: coll, Environment: nil} }
	}
	return nil
}
