package chrome

import (
	"errors"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/mhbidhan/lazycurl/store"
)

// openCreate shows the name prompt for a brand new collection.
func (c *CollectionsPopup) openCreate() {
	c.state = stateCreate
	// Open now rather than on the next message, so the sub-popup is already
	// active when View runs for this transition.
	c.pm.Open(newCollectionPopup)
}

// updateCreate consumes the name prompt's answer. Creating needs no
// confirmation: nothing existing is overwritten.
func (c *CollectionsPopup) updateCreate(msg tea.Msg) tea.Cmd {
	ev, ok := msg.(NamePromptEvent)
	if !ok {
		return c.pm.Update(msg)
	}

	var err error
	var created *store.Collection
	if name := strings.TrimSpace(ev.Value); !ev.Cancel && name != "" {
		created = store.NewCollection(name)
		err = c.store.SaveCollection(created)
	}
	err = errors.Join(err, c.reload())

	c.state = stateList
	c.pm.Close(newCollectionPopup)
	c.list.syncView()

	if err == nil && c.picker && created != nil && created.ID != 0 {
		coll := *created
		return func() tea.Msg { return CollectionPickedMsg{Collection: coll} }
	}
	return c.report(err)
}
