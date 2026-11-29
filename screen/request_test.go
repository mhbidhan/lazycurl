package screen

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/mhbidhan/lazycurl/chrome"
	"github.com/mhbidhan/lazycurl/store"
)

func newRequestScreen(t *testing.T) (*RequestScreen, store.Collection, store.Node) {
	t.Helper()
	db := testDB(t)
	coll := store.NewCollection("work")
	if err := store.SaveCollection(db, coll); err != nil {
		t.Fatal(err)
	}
	node, err := store.CreateNode(db, coll.ID, nil, 0, "call", store.NodeTypeRequest)
	if err != nil {
		t.Fatal(err)
	}
	if node.RequestID != nil {
		if err := db.Model(&store.Request{}).Where("id = ?", *node.RequestID).Updates(map[string]any{
			"method": "POST", "url": "https://example.com", "body": "hello", "headers": `{"X":"y"}`, "query": `{"q":"1"}`,
		}).Error; err != nil {
			t.Fatal(err)
		}
	}
	s := NewRequestScreen(db, *coll, node, 80, 24)
	return s, *coll, node
}

func TestRequestScreenShowsRequestData(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	view := s.View()
	for _, want := range []string{"Method", "POST", "URL", "https://example.com", "body", "params", "headers"} {
		if !strings.Contains(view, want) {
			t.Fatalf("view missing %q:\n%s", want, view)
		}
	}
}

func TestRequestFocusNavigation(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.focus.SetPane(PaneRequest)
	s.focus.SetSection(SectionMethod)

	s.Update(tea.KeyMsg{Type: tea.KeyTab})
	if s.focus.Section != SectionURL {
		t.Fatalf("tab did not move to URL: %v", s.focus.Section)
	}
	s.Update(tea.KeyMsg{Type: tea.KeyShiftTab})
	if s.focus.Section != SectionMethod {
		t.Fatalf("shift+tab did not move back: %v", s.focus.Section)
	}
}

func TestRequestTabSwitching(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.focus.SetPane(PaneRequest)
	s.focus.SetSection(SectionContent)

	for _, tc := range []struct {
		key string
		tab RequestTab
	}{
		{"2", TabParams},
		{"3", TabHeaders},
		{"1", TabBody},
	} {
		s.Update(keyMsg(tc.key))
		if s.focus.Tab != tc.tab {
			t.Fatalf("key %s left tab at %v, want %v", tc.key, s.focus.Tab, tc.tab)
		}
	}
	s.focus.SetTab(TabBody)
	s.Update(keyMsg("]"))
	if s.focus.Tab != TabParams {
		t.Fatalf("] did not move next: %v", s.focus.Tab)
	}
	s.Update(keyMsg("["))
	if s.focus.Tab != TabBody {
		t.Fatalf("[ did not move previous: %v", s.focus.Tab)
	}
}

func TestRequestMethodPicker(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.focus.SetPane(PaneRequest)
	s.focus.SetSection(SectionMethod)

	s.Update(tea.KeyMsg{Type: tea.KeyCtrlM})
	if !s.pm.IsOpen() {
		t.Fatal("method picker did not open")
	}
	s.Update(keyMsg("j"))
	s.Update(keyMsg("j"))
	_, cmd := s.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd != nil {
		s.Update(cmd())
	}

	if s.pm.IsOpen() {
		t.Fatal("method picker did not close")
	}
	if s.request.Method != "PUT" {
		t.Fatalf("method = %q, want PUT", s.request.Method)
	}
}

func TestRequestBackToExplorer(t *testing.T) {
	s, coll, _ := newRequestScreen(t)
	s.focus.SetPane(PaneExplorer)
	_, cmd := s.Update(keyMsg("esc"))
	if cmd == nil {
		t.Fatal("esc returned no command")
	}
	msg := cmd()
	if _, ok := msg.(BackToHomeMsg); !ok {
		t.Fatalf("esc returned %T", msg)
	}
	_ = coll
}

func TestExplorerOpenRequestMessage(t *testing.T) {
	s, coll := newExplorer(t)
	reqNode := addNode(t, s, coll, nil, "call", store.NodeTypeRequest)

	s.Update(keyMsg("j")) // request
	_, cmd := s.Update(keyMsg("enter"))
	if cmd == nil {
		t.Fatal("enter returned no command")
	}
	msg := cmd()
	open, ok := msg.(chrome.OpenRequestMsg)
	if !ok {
		t.Fatalf("enter returned %T", msg)
	}
	if open.Collection.ID != coll.ID || open.Node.ID != reqNode.ID {
		t.Fatalf("open = %+v", open)
	}
}
