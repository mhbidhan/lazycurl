package screen

import (
	"fmt"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/mhbidhan/lazycurl/chrome"
	"github.com/mhbidhan/lazycurl/keybind"
	"github.com/mhbidhan/lazycurl/store"
	"github.com/mhbidhan/lazycurl/ui"
)

// Root is the Bubble Tea model that hosts the current screen. It owns screen
// changes so neither HomeScreen nor ExplorerScreen needs a reference to the
// other. Persisted data and session-only temp requests use separate stores.
type Root struct {
	persist store.Store
	temp    store.Store

	home     *HomeScreen
	explorer *ExplorerScreen
	request  *RequestScreen
	current  tea.Model

	globalPM *chrome.PopupManager

	tempCollection *store.Collection

	width, height int
}

// NewRoot builds the root model with the home screen active.
func NewRoot(persist, temp store.Store) *Root {
	home := NewHomeScreen(persist, 0, 0)
	globalPM := chrome.NewPopupManager()
	globalPM.Register(chrome.PopupCurlImport, chrome.NewCurlImportPopup(0, 0))
	return &Root{
		persist:  persist,
		temp:     temp,
		home:     home,
		current:  home,
		globalPM: globalPM,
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
	contentW, contentH := ui.PopupContentSize(w, h, 70, 20)
	r.globalPM.SetSize(contentW, contentH)
}

func (r *Root) Init() tea.Cmd { return nil }

func (r *Root) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if size, ok := msg.(tea.WindowSizeMsg); ok {
		r.SetSize(size.Width, size.Height)
	}

	if r.globalPM.IsOpen() {
		switch m := msg.(type) {
		case chrome.DismissPopup:
			if id, _ := r.globalPM.Active(); id != "" {
				r.globalPM.Close(id)
			}
			return r, nil
		case chrome.CurlImportedMsg:
			if id, _ := r.globalPM.Active(); id != "" {
				r.globalPM.Close(id)
			}
			return r, r.openCurlImported(m.Request)
		}
		return r, r.globalPM.Update(msg)
	}

	if keyMsg, ok := msg.(tea.KeyMsg); ok && key.Matches(keyMsg, keybind.GlobalImport) {
		if r.allowsGlobalKeys() {
			r.globalPM.Open(chrome.PopupCurlImport)
			return r, nil
		}
	}

	if m, ok := msg.(chrome.ActiveEnvironmentChangedMsg); ok {
		if r.request != nil && r.request.collection.ID == m.Collection.ID {
			r.request.collection = m.Collection
			r.request.SetEnvironment(m.Environment)
		}
		if r.explorer != nil && r.explorer.collection.ID == m.Collection.ID {
			r.explorer.collection = m.Collection
			r.explorer.SetEnvironment(m.Environment)
		}
	}

	switch m := msg.(type) {
	case chrome.OpenCollectionMsg:
		// The popup is about to be replaced, but closing it keeps the home
		// screen clean for the next visit.
		r.home.pm.Close(chrome.PopupCollections)
		r.openRequest(r.storeForCollection(m.Collection), m.Collection, store.Node{}, store.Request{})
		return r, nil
	case chrome.OpenRequestMsg:
		st := m.Store
		if st == nil {
			st = r.storeForCollection(m.Collection)
		}
		r.openRequest(st, m.Collection, m.Node, m.Request)
		if m.Message != "" && r.request != nil {
			r.request.message = m.Message
		}
		return r, nil
	case BackToHomeMsg:
		r.current = r.home
		return r, nil
	case BackToExplorerMsg:
		if m.Explorer != nil {
			r.explorer = m.Explorer
		} else {
			st := r.storeForCollection(m.Collection)
			r.explorer = NewExplorerScreen(st, m.Collection, r.width, r.height)
			r.explorer.SetPersistStore(r.persist)
			r.explorer.SetTemporary(r.temp != nil && st == r.temp)
		}
		r.explorer.SetShowHelp(true)
		r.current = r.explorer
		return r, nil
	case OpenImportedCollectionMsg:
		r.explorer = NewExplorerScreen(r.persist, m.Collection, r.width, r.height)
		r.explorer.message = m.Summary
		r.current = r.explorer
		return r, nil
	case QuickRequestMsg:
		return r, r.openQuickRequest()
	case OpenTempCollectionMsg:
		coll, err := r.ensureTempCollection()
		if err != nil {
			return r, func() tea.Msg { return chrome.OperationError{Err: err} }
		}
		r.explorer = NewExplorerScreen(r.temp, coll, r.width, r.height)
		r.explorer.SetPersistStore(r.persist)
		r.explorer.SetTemporary(true)
		nodes, _ := r.temp.GetNodes(coll.ID)
		if len(nodes) == 0 {
			r.explorer.message = "No temporary requests yet"
		}
		r.current = r.explorer
		return r, nil
	case chrome.CurlImportedMsg:
		return r, r.openCurlImported(m.Request)
	}

	var cmd tea.Cmd
	r.current, cmd = r.current.Update(msg)
	return r, cmd
}

func (r *Root) View() string {
	if _, m := r.globalPM.Active(); m != nil {
		return overlay(r.width, r.height, m.View())
	}
	return r.current.View()
}

func (r *Root) allowsGlobalKeys() bool {
	if allows, ok := r.current.(interface{ AllowsGlobalKeys() bool }); ok {
		return allows.AllowsGlobalKeys()
	}
	return false
}

func (r *Root) storeForCollection(coll store.Collection) store.Store {
	if r.temp != nil && r.tempCollection != nil && coll.Name == "tmp" && coll.ID == r.tempCollection.ID {
		return r.temp
	}
	return r.persist
}

func (r *Root) openRequest(st store.Store, coll store.Collection, node store.Node, req store.Request) {
	ex := r.existingExplorerFor(coll)
	r.request = NewRequestScreenWithExplorer(st, coll, node, r.width, r.height, ex)
	r.request.SetPersistStore(r.persist)
	temp := st == r.temp && r.temp != nil
	r.request.SetTemporary(temp)
	if temp {
		r.request.explorer.SetTemporary(true)
	}
	r.current = r.request
}

func (r *Root) existingExplorerFor(coll store.Collection) *ExplorerScreen {
	if r.current == r.request && r.request != nil && r.request.explorer != nil && r.request.collection.ID == coll.ID {
		return r.request.explorer
	}
	if r.explorer != nil && r.explorer.collection.ID == coll.ID {
		return r.explorer
	}
	return nil
}

func (r *Root) openQuickRequest() tea.Cmd {
	node, req, err := r.createTempRequest("New request")
	if err != nil {
		return func() tea.Msg { return chrome.OperationError{Err: err} }
	}
	r.openRequest(r.temp, r.tempCollectionValue(), node, req)
	return nil
}

func (r *Root) openCurlImported(req store.Request) tea.Cmd {
	node, saved, err := r.createTempRequest("Imported request")
	if err != nil {
		return func() tea.Msg { return chrome.OperationError{Err: err} }
	}
	saved.Method = req.Method
	saved.URL = req.URL
	saved.Headers = req.Headers
	saved.Query = req.Query
	saved.BodyType = req.BodyType
	saved.BodyRawType = req.BodyRawType
	saved.Body = req.Body
	saved.BodyFormData = req.BodyFormData
	saved.BodyURLEncoded = req.BodyURLEncoded
	if err := r.temp.SaveRequest(&saved); err != nil {
		return func() tea.Msg { return chrome.OperationError{Err: err} }
	}
	r.openRequest(r.temp, r.tempCollectionValue(), node, saved)
	return nil
}

func (r *Root) tempCollectionValue() store.Collection {
	if r.tempCollection == nil {
		return store.Collection{}
	}
	return *r.tempCollection
}

// ensureTempCollection finds or creates session-only tmp collection.
func (r *Root) ensureTempCollection() (store.Collection, error) {
	if r.tempCollection != nil {
		return *r.tempCollection, nil
	}
	if r.temp == nil {
		mem, err := store.NewMemoryStore()
		if err != nil {
			return store.Collection{}, err
		}
		r.temp = mem
	}
	colls, err := r.temp.GetCollections()
	if err != nil {
		return store.Collection{}, err
	}
	for _, coll := range colls {
		if coll.Name == "tmp" {
			r.tempCollection = &coll
			return coll, nil
		}
	}
	coll := store.NewCollection("tmp")
	if err := r.temp.SaveCollection(coll); err != nil {
		return store.Collection{}, err
	}
	r.tempCollection = coll
	return *coll, nil
}

// createTempRequest creates a request node in tmp and returns its request.
func (r *Root) createTempRequest(name string) (store.Node, store.Request, error) {
	coll, err := r.ensureTempCollection()
	if err != nil {
		return store.Node{}, store.Request{}, err
	}
	nodes, err := r.temp.GetNodes(coll.ID)
	if err != nil {
		return store.Node{}, store.Request{}, err
	}
	node, err := r.temp.CreateNode(coll.ID, nil, 0, uniqueNodeName(nodes, name), store.NodeTypeRequest)
	if err != nil {
		return store.Node{}, store.Request{}, err
	}
	if node.RequestID == nil {
		return store.Node{}, store.Request{}, fmt.Errorf("request node has no request")
	}
	req, err := r.temp.GetRequest(*node.RequestID)
	if err != nil {
		return store.Node{}, store.Request{}, err
	}
	req.Method = "GET"
	req.BodyType = "none"
	req.URL = ""
	if err := r.temp.SaveRequest(req); err != nil {
		return store.Node{}, store.Request{}, err
	}
	return node, *req, nil
}

func uniqueNodeName(nodes []store.Node, base string) string {
	name := base
	for i := 2; ; i++ {
		taken := false
		for _, node := range nodes {
			if node.Name == name {
				taken = true
				break
			}
		}
		if !taken {
			return name
		}
		name = fmt.Sprintf("%s %d", base, i)
	}
}
