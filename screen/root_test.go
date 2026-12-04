package screen

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/mhbidhan/lazycurl/chrome"
	"github.com/mhbidhan/lazycurl/store"
)

func newRootForTest(t *testing.T) *Root {
	t.Helper()
	db := testDB(t)
	persist := store.NewDBStore(db)
	temp, err := store.NewMemoryStore()
	if err != nil {
		t.Fatal(err)
	}
	root := NewRoot(persist, temp)
	root.SetSize(100, 30)
	return root
}

func keyRunes(s string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }

func TestHomeQuickRequestCreatesTempGet(t *testing.T) {
	root := newRootForTest(t)
	model, cmd := root.Update(keyRunes("n"))
	root = model.(*Root)
	if cmd == nil {
		t.Fatal("home n returned no command")
	}
	model, _ = root.Update(cmd())
	root = model.(*Root)
	if root.current != root.request || root.request == nil {
		t.Fatal("quick request did not open request screen")
	}
	if root.request.collection.Name != "tmp" {
		t.Fatalf("collection=%+v", root.request.collection)
	}
	if root.request.node.Name != "New request" {
		t.Fatalf("node=%+v", root.request.node)
	}
	if root.request.node.Type != store.NodeTypeRequest || root.request.request.Method != "GET" || root.request.request.BodyType != "none" {
		t.Fatalf("request=%+v", root.request.request)
	}
	if root.request.store != root.temp || root.request.explorer.store != root.temp {
		t.Fatal("quick request not bound to temp store")
	}
	if root.tempCollection == nil || root.tempCollection.Name != "tmp" {
		t.Fatalf("temp collection=%+v", root.tempCollection)
	}

	model, _ = root.Update(BackToHomeMsg{})
	root = model.(*Root)
	model, cmd = root.Update(keyRunes("n"))
	root = model.(*Root)
	if cmd == nil {
		t.Fatal("second home n returned no command")
	}
	model, _ = root.Update(cmd())
	root = model.(*Root)
	if root.request.node.Name != "New request 2" {
		t.Fatalf("second node=%+v", root.request.node)
	}
	nodes, err := root.temp.GetNodes(root.tempCollection.ID)
	if err != nil {
		t.Fatal(err)
	}
	requests := 0
	for _, node := range nodes {
		if node.Type == store.NodeTypeRequest {
			requests++
		}
	}
	if requests != 2 {
		t.Fatalf("requests=%d", requests)
	}
}

func TestGlobalCurlImportKeyAndTempFlow(t *testing.T) {
	root := newRootForTest(t)
	model, _ := root.Update(keyRunes("I"))
	root = model.(*Root)
	if !root.globalPM.IsOpen() {
		t.Fatal("I did not open global curl import")
	}

	req := store.Request{Method: "POST", URL: "https://example.com", BodyType: "raw", BodyRawType: "json", Body: `{"ok":true}`}
	model, _ = root.Update(chrome.CurlImportedMsg{Request: req})
	root = model.(*Root)
	if root.globalPM.IsOpen() {
		t.Fatal("global popup not closed")
	}
	if root.current != root.request || root.request.node.Name != "Imported request" {
		t.Fatalf("request=%+v", root.request.node)
	}
	if root.request.request.Method != "POST" || root.request.request.URL != "https://example.com" || root.request.request.Body != `{"ok":true}` {
		t.Fatalf("request=%+v", root.request.request)
	}
	if root.request.store != root.temp {
		t.Fatal("import not temp-bound")
	}
	nodes, err := root.temp.GetNodes(root.request.collection.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(nodes) != 1 {
		t.Fatalf("nodes=%d", len(nodes))
	}
}

func TestGlobalImportGuard(t *testing.T) {
	root := newRootForTest(t)
	model, _ := root.Update(keyRunes("I"))
	root = model.(*Root)
	if !root.globalPM.IsOpen() {
		t.Fatal("I did not open")
	}
	// While global popup is open, keys go to it, not the current screen.
	model, _ = root.Update(keyRunes("n"))
	root = model.(*Root)
	if root.current != root.home {
		t.Fatal("global popup delegated to current screen")
	}
}
