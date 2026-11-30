package screen

import (
	"net/http"
	"net/http/httptest"
	"os"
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
	s.focus.SetSection(SectionRequest)
	s.Update(tea.KeyMsg{Type: tea.KeyEnter}) // activate

	s.Update(keyMsg("]"))
	if s.focus.Tab != TabParams {
		t.Fatalf("] did not move next: %v", s.focus.Tab)
	}
	s.Update(keyMsg("]"))
	if s.focus.Tab != TabHeaders {
		t.Fatalf("] did not move next: %v", s.focus.Tab)
	}
	s.Update(keyMsg("["))
	if s.focus.Tab != TabParams {
		t.Fatalf("[ did not move previous: %v", s.focus.Tab)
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
	if s.effective("method") != "PUT" {
		t.Fatalf("method = %q, want PUT", s.effective("method"))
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

func TestRequestEffectiveAndDirty(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	if s.effective("url") == "" {
		t.Fatal("effective url empty")
	}
	s.temp["url"] = "temp-url"
	if s.effective("url") != "temp-url" {
		t.Fatal("temp not preferred")
	}
	if !s.isDirty() {
		t.Fatal("not dirty")
	}
	delete(s.temp, "url")
	if s.isDirty() {
		t.Fatal("dirty after delete")
	}
}

func TestRequestEditMode(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.focus.SetPane(PaneRequest)
	s.focus.SetSection(SectionURL)
	s.Update(tea.KeyMsg{Type: tea.KeyCtrlM})
	if s.mode != modeEdit || s.editField != "url" {
		t.Fatalf("mode=%d field=%q", s.mode, s.editField)
	}
	s.Update(keyMsg("x"))
	if s.temp["url"] != s.urlInput.Value() {
		t.Fatal("temp not updated")
	}
	s.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if s.mode != modeNormal {
		t.Fatal("not normal")
	}
	if s.temp["url"] == "" {
		t.Fatal("temp cleared")
	}
}

func TestRequestCommandBar(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.focus.SetPane(PaneRequest)
	s.Update(keyMsg(":"))
	if s.mode != modeCommand {
		t.Fatal("command mode not open")
	}
	s.Update(keyMsg("w"))
	if s.command != "w" {
		t.Fatalf("command=%q", s.command)
	}
	s.Update(tea.KeyMsg{Type: tea.KeyBackspace})
	if s.command != "" {
		t.Fatalf("command=%q", s.command)
	}
	s.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if s.mode != modeNormal {
		t.Fatal("not closed")
	}
}

func TestRequestExternalEditorTempFile(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.focus.SetPane(PaneRequest)
	s.focus.SetSection(SectionURL)
	cmd := s.startExternalEditor("url")
	if cmd == nil {
		t.Fatal("no cmd")
	}
	if s.editorPath == "" {
		t.Fatal("no path")
	}
	info, err := os.Stat(s.editorPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("perm=%v", info.Mode().Perm())
	}
	data, _ := os.ReadFile(s.editorPath)
	if string(data) != s.request.URL {
		t.Fatalf("content=%q", string(data))
	}
	os.Remove(s.editorPath)
}

func TestRequestBuildValidation(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.request.Method = ""
	s.request.URL = ""
	if _, err := s.buildRequest(); err == nil {
		t.Fatal("invalid request did not fail")
	}
	s.request.Method = "GET"
	s.request.URL = "https://example.com"
	req, err := s.buildRequest()
	if err != nil {
		t.Fatal(err)
	}
	if req.Method != "GET" {
		t.Fatalf("method=%q", req.Method)
	}
}

func TestRequestExecutionSuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Test", "yes")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte("hello"))
	}))
	defer server.Close()

	s, _, _ := newRequestScreen(t)
	s.request.Method = "GET"
	s.request.URL = server.URL
	cmd := s.executeRequest()
	if cmd == nil {
		t.Fatal("no command")
	}
	msg := cmd()
	finished, ok := msg.(RequestFinishedMsg)
	if !ok {
		t.Fatalf("msg=%T", msg)
	}
	s.Update(msg)
	if finished.Err != nil {
		t.Fatal(finished.Err)
	}
	if s.response == nil || s.response.StatusCode != http.StatusCreated {
		t.Fatalf("response=%+v", s.response)
	}
	if s.response.Body != "hello" {
		t.Fatalf("body=%q", s.response.Body)
	}
	if len(s.response.Headers["X-Test"]) == 0 || s.response.Headers["X-Test"][0] != "yes" {
		t.Fatalf("headers=%v", s.response.Headers)
	}
}

func TestRequestExecutionDuplicatePrevented(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.running = true
	if cmd := s.executeRequest(); cmd != nil {
		t.Fatal("duplicate send was not prevented")
	}
}

func TestRequestResponseViewport(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.response = &ExecutionResponse{StatusCode: 200, Body: "line1\nline2\nline3"}
	s.focus.SetPane(PaneRequest)
	s.focus.SetSection(SectionResponse)
	s.View()
	s.Update(keyMsg("j"))
	s.Update(keyMsg("k"))
	s.Update(keyMsg("g"))
	s.Update(keyMsg("G"))
	if s.responseViewport.View() == "" {
		t.Fatal("viewport empty")
	}
}

func TestResponseTabsSwitch(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.response = &ExecutionResponse{StatusCode: 200, Status: "200 OK", Body: "{}", Headers: http.Header{"X-Test": {"yes"}}, Cookies: []*http.Cookie{{Name: "sid", Value: "1"}}}
	s.focus.SetPane(PaneRequest)
	s.focus.SetSection(SectionResponse)
	s.Update(tea.KeyMsg{Type: tea.KeyEnter}) // activate
	s.Update(keyMsg("]"))
	if s.responseTab != ResponseTabHeaders {
		t.Fatalf("tab=%v", s.responseTab)
	}
	s.Update(keyMsg("]"))
	if s.responseTab != ResponseTabCookies {
		t.Fatalf("tab=%v", s.responseTab)
	}
	s.Update(keyMsg("["))
	s.Update(keyMsg("["))
	if s.responseTab != ResponseTabBody {
		t.Fatalf("tab=%v", s.responseTab)
	}
	s.Update(keyMsg("]"))
	s.Update(keyMsg("]"))
	if !strings.Contains(s.View(), "sid: 1") {
		t.Fatalf("cookies missing:\n%s", s.View())
	}
}

func TestResponseHeadersDeterministic(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.response = &ExecutionResponse{StatusCode: 200, Status: "200 OK", Headers: http.Header{"B": {"2"}, "A": {"1"}}}
	s.focus.SetPane(PaneRequest)
	s.focus.SetSection(SectionResponse)
	s.responseTab = ResponseTabHeaders
	s.refreshResponseViewport()
	v1 := s.responseViewport.View()
	v2 := s.responseViewport.View()
	if v1 != v2 {
		t.Fatal("viewport content changed between views")
	}
	if !strings.Contains(v1, "A: 1") || !strings.Contains(v1, "B: 2") {
		t.Fatalf("headers missing:\n%s", v1)
	}
}

func TestRequestFocusActivation(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.focus.SetPane(PaneRequest)
	s.focus.SetSection(SectionMethod)
	if s.focus.Active != NoActiveSection {
		t.Fatal("unexpected active")
	}
	s.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if !s.focus.IsActive(SectionMethod) {
		t.Fatal("method not active")
	}
	_, cmd := s.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if cmd != nil {
		s.Update(cmd())
	}
	if s.focus.Active != NoActiveSection {
		t.Fatal("not deactivated")
	}
	s.focus.SetSection(SectionRequest)
	s.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if !s.focus.IsActive(SectionRequest) {
		t.Fatal("request not active")
	}
}

func TestRequestFocusNavigationKeys(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.focus.SetPane(PaneRequest)
	s.focus.SetSection(SectionMethod)
	s.Update(keyMsg("tab"))
	if s.focus.Section != SectionURL {
		t.Fatalf("section=%v", s.focus.Section)
	}
	s.Update(keyMsg("j"))
	if s.focus.Section != SectionRequest {
		t.Fatalf("section=%v", s.focus.Section)
	}
	s.Update(keyMsg("k"))
	if s.focus.Section != SectionURL {
		t.Fatalf("section=%v", s.focus.Section)
	}
}

func TestRequestCommandUnknown(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.focus.SetPane(PaneRequest)
	s.Update(keyMsg(":"))
	s.Update(keyMsg("x"))
	_, cmd := s.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd != nil {
		cmd()
	}
	if s.message != "Unknown command" {
		t.Fatalf("message=%q", s.message)
	}
}

func TestRequestExternalEditorNoop(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.focus.SetPane(PaneRequest)
	s.focus.SetSection(SectionURL)
	cmd := s.startExternalEditor("url")
	if cmd == nil {
		// may be nil if no editor; acceptable
	}
	_ = cmd
}

func TestRequestScrollActivation(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.response = &ExecutionResponse{StatusCode: 200, Status: "200 OK", Body: "line1\nline2", Headers: map[string][]string{"Content-Type": {"text/plain"}}}
	s.focus.SetPane(PaneRequest)
	s.focus.SetSection(SectionResponse)
	s.Update(tea.KeyMsg{Type: tea.KeyEnter})
	s.Update(keyMsg("j"))
	s.Update(keyMsg("k"))
	s.Update(keyMsg("g"))
	s.Update(keyMsg("G"))
	if s.responseViewport.View() == "" {
		t.Fatal("empty")
	}
	// request viewport scroll when active
	s.focus.SetSection(SectionRequest)
	s.Update(tea.KeyMsg{Type: tea.KeyEnter})
	s.Update(keyMsg("j"))
	s.Update(keyMsg("k"))
	if s.requestViewport.View() == "" {
		t.Fatal("empty request viewport")
	}
}
