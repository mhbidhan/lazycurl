package chrome

import (
	"errors"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

func (p *EnvironmentPopup) askRename() {
	env, ok := p.list.currentEnvironment()
	if !ok {
		return
	}
	p.target = env
	p.state = envStateRename
	p.pm.Register(envRenamePopup, NewNamePromptPopup(fmt.Sprintf("Rename %q to: ", env.Name), env.Name))
	p.pm.Open(envRenamePopup)
}

func (p *EnvironmentPopup) updateRename(msg tea.Msg) tea.Cmd {
	if ev, ok := msg.(NamePromptEvent); ok {
		p.askRenameConfirm(ev)
		return nil
	}
	if ev, ok := msg.(ConfirmEvent); ok {
		p.pm.Close(envConfirmPopup)
		return p.finishRename(ev.Confirmed)
	}
	return p.pm.Update(msg)
}

func (p *EnvironmentPopup) askRenameConfirm(ev NamePromptEvent) {
	p.pm.Close(envRenamePopup)
	name := strings.TrimSpace(ev.Value)
	if ev.Cancel || p.target == nil || name == "" || name == p.target.Name {
		p.target = nil
		p.state = envStateList
		p.list.syncView()
		return
	}
	p.pendingName = name
	p.pm.Register(envConfirmPopup, NewConfirmPopup(fmt.Sprintf("Rename %q to %q?", p.target.Name, name)))
	p.pm.Open(envConfirmPopup)
}

func (p *EnvironmentPopup) finishRename(confirmed bool) tea.Cmd {
	var err error
	if confirmed && p.target != nil {
		env := *p.target
		env.Name = p.pendingName
		err = p.store.SaveEnvironment(&env)
	}
	err = errors.Join(err, p.reload())
	p.target = nil
	p.pendingName = ""
	p.state = envStateList
	return p.report(err)
}
