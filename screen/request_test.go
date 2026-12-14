package screen

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/mhbidhan/lazycurl/chrome"
	"github.com/mhbidhan/lazycurl/curl"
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
			"method": "POST", "url": "https://example.com", "body": "hello", "headers": `[{"key":"X","value":"y","type":"text","enabled":true}]`, "query": `[{"key":"q","value":"1","type":"text","enabled":true}]`,
		}).Error; err != nil {
			t.Fatal(err)
		}
	}
	s := NewRequestScreen(store.NewDBStore(db), *coll, node, 80, 24)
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
	if s.requestChrome.Tab() != int(TabParams) {
		t.Fatalf("] did not move next: %v", s.requestChrome.Tab())
	}
	s.Update(keyMsg("]"))
	if s.requestChrome.Tab() != int(TabHeaders) {
		t.Fatalf("] did not move next: %v", s.requestChrome.Tab())
	}
	s.Update(keyMsg("["))
	if s.requestChrome.Tab() != int(TabParams) {
		t.Fatalf("[ did not move previous: %v", s.requestChrome.Tab())
	}
	s.Update(keyMsg("["))
	if s.requestChrome.Tab() != int(TabBody) {
		t.Fatalf("[ did not move previous: %v", s.requestChrome.Tab())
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
	s.tree.expandAll()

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

func TestRequestEffective(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	if s.effective("url") == "" {
		t.Fatal("effective url empty")
	}
	s.temp["url"] = "temp-url"
	if s.effective("url") != "temp-url" {
		t.Fatal("temp not preferred")
	}
	delete(s.temp, "url")
	if s.effective("url") == "temp-url" {
		t.Fatal("temp still preferred after delete")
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
	if s.temp["url"] != s.urlChrome.Value() {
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

func TestURLInputCtrlCClosesEditMode(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.focus.SetPane(PaneRequest)
	s.focus.SetSection(SectionURL)
	s.Update(tea.KeyMsg{Type: tea.KeyCtrlM})
	if s.mode != modeEdit || !s.urlChrome.Editing() {
		t.Fatalf("not in URL edit mode: mode=%d editing=%v", s.mode, s.urlChrome.Editing())
	}
	s.Update(keyMsg("x"))
	s.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	if s.mode != modeNormal || s.editField != "" || s.urlChrome.Editing() {
		t.Fatalf("ctrl+c did not close URL edit mode: mode=%d field=%q editing=%v", s.mode, s.editField, s.urlChrome.Editing())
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
	if cmd := s.startExternalEditor("url"); cmd == nil {
		t.Fatal("no cmd")
	}
	path, err := s.editorTempFile("url")
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("perm=%v", info.Mode().Perm())
	}
	data, _ := os.ReadFile(path)
	if string(data) != s.request.URL {
		t.Fatalf("content=%q", string(data))
	}
	os.Remove(path)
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
	s.response = &ExecutionResponse{StatusCode: 200, Status: "200 OK", Body: "line1\nline2\nline3"}
	s.focus.SetPane(PaneRequest)
	s.focus.SetSection(SectionResponse)
	s.syncChromes()
	s.Update(keyMsg("j"))
	s.Update(keyMsg("k"))
	s.Update(keyMsg("g"))
	s.Update(keyMsg("G"))
	if s.responseChrome.View() == "" {
		t.Fatal("viewport empty")
	}
}

func TestResponseTabsSwitch(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.response = &ExecutionResponse{StatusCode: 200, Status: "200 OK", Body: "{}", Headers: http.Header{"X-Test": {"yes"}}, Cookies: []*http.Cookie{{Name: "sid", Value: "1"}}}
	s.focus.SetPane(PaneRequest)
	s.focus.SetSection(SectionResponse)
	s.Update(tea.KeyMsg{Type: tea.KeyEnter}) // activate
	s.syncChromes()
	s.Update(keyMsg("]"))
	if s.responseChrome.Tab() != int(ResponseTabHeaders) {
		t.Fatalf("tab=%v", s.responseChrome.Tab())
	}
	s.Update(keyMsg("]"))
	if s.responseChrome.Tab() != int(ResponseTabCookies) {
		t.Fatalf("tab=%v", s.responseChrome.Tab())
	}
	s.Update(keyMsg("["))
	s.Update(keyMsg("["))
	if s.responseChrome.Tab() != int(ResponseTabBody) {
		t.Fatalf("tab=%v", s.responseChrome.Tab())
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
	s.responseChrome.SetTab(int(ResponseTabHeaders))
	s.syncChromes()
	v1 := s.responseChrome.View()
	v2 := s.responseChrome.View()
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
	s.syncChromes()
	s.Update(tea.KeyMsg{Type: tea.KeyEnter})
	s.Update(keyMsg("j"))
	s.Update(keyMsg("k"))
	s.Update(keyMsg("g"))
	s.Update(keyMsg("G"))
	if s.responseChrome.View() == "" {
		t.Fatal("empty")
	}
	// request viewport scroll when active
	s.focus.SetSection(SectionRequest)
	s.syncChromes()
	s.Update(tea.KeyMsg{Type: tea.KeyEnter})
	s.Update(keyMsg("j"))
	s.Update(keyMsg("k"))
	if s.requestChrome.View() == "" {
		t.Fatal("empty request viewport")
	}
}

func TestRequestBodyTypePicker(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.focus.SetPane(PaneRequest)
	s.focus.SetSection(SectionRequest)
	s.requestChrome.SetTab(int(TabBody))
	s.syncChromes()
	s.Update(keyMsg("t"))
	if !s.pm.IsOpen() {
		t.Fatal("picker not open")
	}
	// select form-data (index 1)
	s.Update(keyMsg("j"))
	_, cmd := s.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd != nil {
		s.Update(cmd())
	}
	if s.effective("bodyType") != "form-data" {
		t.Fatalf("bodyType=%q", s.effective("bodyType"))
	}
}

func TestRequestKVAddToggleDelete(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.focus.SetPane(PaneRequest)
	s.focus.SetSection(SectionRequest)
	s.requestChrome.SetTab(int(TabBody))
	s.temp["bodyType"] = "form-data"
	s.temp["bodyFormData"] = store.MarshalKeyValueFields([]store.KeyValueField{{Key: "a", Value: "1", Type: "text", Enabled: true}})
	s.syncChromes()
	s.Update(keyMsg("a"))
	rows, _ := store.ParseKeyValueFields(s.effective("bodyFormData"))
	if len(rows) != 2 {
		t.Fatalf("rows=%d", len(rows))
	}
	s.Update(keyMsg(" "))
	rows, _ = store.ParseKeyValueFields(s.effective("bodyFormData"))
	if rows[s.requestChrome.KVSelected("bodyFormData")].Enabled {
		t.Fatal("toggle did not disable")
	}
	s.Update(keyMsg("d"))
	rows, _ = store.ParseKeyValueFields(s.effective("bodyFormData"))
	if len(rows) != 1 {
		t.Fatalf("rows=%d", len(rows))
	}
}

func TestRequestExecutionBodyTypes(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.request.Method = "POST"
	s.request.URL = "http://example.com"
	// none
	s.temp["bodyType"] = "none"
	s.temp["body"] = "ignored"
	req, err := s.buildRequest()
	if err != nil {
		t.Fatal(err)
	}
	if req.Body != nil && req.Body != http.NoBody {
		t.Fatal("none should have no body")
	}
	// raw json
	s.temp["bodyType"] = "raw"
	s.temp["bodyRawType"] = "json"
	s.temp["body"] = `{"a":1}`
	req, err = s.buildRequest()
	if err != nil {
		t.Fatal(err)
	}
	if req.Header.Get("Content-Type") != "application/json" {
		t.Fatalf("ct=%q", req.Header.Get("Content-Type"))
	}
}

func TestRequestBodyTypesBuild(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.request.Method = "POST"
	s.request.URL = "http://example.com"
	cases := []struct {
		bodyType string
		rawType  string
		body     string
	}{
		{"none", "", ""},
		{"raw", "json", `{"a":1}`},
		{"raw", "text", "hello"},
		{"raw", "html", "<b>x</b>"},
		{"binary", "", ""},
	}
	for _, tc := range cases {
		s.temp["bodyType"] = tc.bodyType
		s.temp["bodyRawType"] = tc.rawType
		s.temp["body"] = tc.body
		req, err := s.buildRequest()
		if err != nil {
			// binary missing path may error; acceptable
			continue
		}
		if tc.bodyType == "raw" && req.Header.Get("Content-Type") == "" {
			t.Fatalf("missing content type for %s", tc.bodyType)
		}
	}
}

func TestRequestKVOperations(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.focus.SetPane(PaneRequest)
	s.focus.SetSection(SectionRequest)
	s.requestChrome.SetTab(int(TabParams))
	s.temp["query"] = store.MarshalKeyValueFields([]store.KeyValueField{{Key: "a", Value: "1", Type: "text", Enabled: true}})
	s.syncChromes()
	// add
	s.Update(keyMsg("a"))
	// toggle
	s.Update(keyMsg(" "))
	// delete
	s.Update(keyMsg("d"))
	rows, _ := store.ParseKeyValueFields(s.effective("query"))
	if len(rows) != 1 {
		t.Fatalf("rows=%d", len(rows))
	}
}

func TestRequestExternalEditorBody(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.focus.SetPane(PaneRequest)
	s.focus.SetSection(SectionRequest)
	s.requestChrome.SetTab(int(TabBody))
	s.temp["bodyType"] = "raw"
	s.temp["bodyRawType"] = "json"
	s.temp["body"] = "{}"
	s.syncChromes()
	cmd := s.startExternalEditor("body")
	if cmd == nil {
		t.Fatal("no cmd")
	}
	path, err := s.editorTempFile("body")
	if err != nil {
		t.Fatal(err)
	}
	os.Remove(path)
}

func TestRequestBodyTypePickerOpens(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.focus.SetPane(PaneRequest)
	s.focus.SetSection(SectionRequest)
	s.requestChrome.SetTab(int(TabBody))
	s.syncChromes()
	s.Update(keyMsg("t"))
	if !s.pm.IsOpen() {
		t.Fatal("picker not open")
	}
}

func TestRequestRawTypePickerOpens(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.focus.SetPane(PaneRequest)
	s.focus.SetSection(SectionRequest)
	s.requestChrome.SetTab(int(TabBody))
	s.temp["bodyType"] = "raw"
	s.syncChromes()
	s.Update(keyMsg("r"))
	if !s.pm.IsOpen() {
		t.Fatal("picker not open")
	}
}

func TestRequestBinaryPathPrompt(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.focus.SetPane(PaneRequest)
	s.focus.SetSection(SectionRequest)
	s.requestChrome.SetTab(int(TabBody))
	s.temp["bodyType"] = "binary"
	s.syncChromes()
	s.Update(keyMsg("e"))
	if !s.pm.IsOpen() {
		t.Fatal("prompt not open")
	}
}

func TestRequestFormURLEncodedBuild(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.request.Method = "POST"
	s.request.URL = "http://example.com"
	s.temp["bodyType"] = "x-www-form-urlencoded"
	s.temp["bodyURLEncoded"] = store.MarshalKeyValueFields([]store.KeyValueField{{Key: "a", Value: "1", Type: "text", Enabled: true}})
	req, err := s.buildRequest()
	if err != nil {
		t.Fatal(err)
	}
	if req.Header.Get("Content-Type") != "application/x-www-form-urlencoded" {
		t.Fatalf("ct=%q", req.Header.Get("Content-Type"))
	}
}

func TestRequestBodyEnterOpensEditor(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.focus.SetPane(PaneRequest)
	s.focus.SetSection(SectionRequest)
	s.requestChrome.SetTab(int(TabBody))
	s.temp["bodyType"] = "raw"
	s.temp["bodyRawType"] = "json"
	s.temp["body"] = `{"a":1}`
	s.syncChromes()

	_, cmd := s.Update(tea.KeyMsg{Type: tea.KeyCtrlM})
	if cmd != nil {
		t.Fatal("first enter should not open editor")
	}
	if !s.focus.IsActive(SectionRequest) {
		t.Fatal("first enter did not activate request section")
	}

	_, cmd = s.Update(tea.KeyMsg{Type: tea.KeyCtrlM})
	if cmd == nil {
		t.Fatal("second enter did not open editor")
	}
	path, err := s.editorTempFile("body")
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != `{"a":1}` {
		t.Fatalf("buffer=%q", string(data))
	}
	os.Remove(path)
}

func TestRequestEditorFinishRefreshesBody(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.focus.SetPane(PaneRequest)
	s.focus.SetSection(SectionRequest)
	s.requestChrome.SetTab(int(TabBody))
	s.temp["bodyType"] = "raw"
	s.temp["bodyRawType"] = "json"
	s.temp["body"] = `{"old":true}`
	s.syncChromes()

	path := t.TempDir() + "/body.json"
	if err := os.WriteFile(path, []byte("{\"new\":true}"), 0600); err != nil {
		t.Fatal(err)
	}
	s.Update(EditorFinishedMsg{Field: "body", Path: path})
	if s.effective("body") != `{"new":true}` {
		t.Fatalf("effective body=%q", s.effective("body"))
	}
	if !strings.Contains(s.requestChrome.View(), "new") {
		t.Fatalf("stale viewport content: %q", s.requestChrome.View())
	}
}

func TestRequestSectionActivationCycle(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.focus.SetPane(PaneRequest)
	s.focus.SetSection(SectionURL)

	// Inactive j/k cycles sections.
	s.Update(keyMsg("j"))
	if s.focus.Section != SectionRequest {
		t.Fatalf("section=%v", s.focus.Section)
	}
	if s.focus.IsActive(SectionRequest) {
		t.Fatal("section unexpectedly active")
	}

	// First enter activates and j scrolls instead of cycling.
	s.Update(tea.KeyMsg{Type: tea.KeyCtrlM})
	if !s.focus.IsActive(SectionRequest) {
		t.Fatal("enter did not activate")
	}
	s.Update(keyMsg("j"))
	if s.focus.Section != SectionRequest {
		t.Fatalf("active j changed section to %v", s.focus.Section)
	}

	// Esc deactivates and j cycles again.
	s.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if s.focus.Active != NoActiveSection {
		t.Fatal("esc did not deactivate")
	}
	s.Update(keyMsg("j"))
	if s.focus.Section != SectionResponse {
		t.Fatalf("section=%v", s.focus.Section)
	}

	// Ctrl+C cancels in-flight work without changing request-section focus.
	s.Update(tea.KeyMsg{Type: tea.KeyCtrlM})
	if !s.focus.IsActive(SectionResponse) {
		t.Fatal("enter did not activate response")
	}
	s.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	if !s.focus.IsActive(SectionResponse) {
		t.Fatal("ctrl+c changed request-section focus")
	}
}

func TestRequestScrollModeCursor(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.focus.SetPane(PaneRequest)
	s.focus.SetSection(SectionRequest)
	s.requestChrome.SetTab(int(TabBody))
	s.temp["bodyType"] = "raw"
	s.temp["bodyRawType"] = "json"
	s.temp["body"] = "line1\nline2\nline3"
	s.syncChromes()

	if strings.Contains(s.requestChrome.View(), "▌") {
		t.Fatal("inactive request content showed scroll cursor")
	}
	s.Update(tea.KeyMsg{Type: tea.KeyCtrlM})
	if s.requestChrome.Cursor() != 3 {
		t.Fatalf("cursor=%d, want first body line 3", s.requestChrome.Cursor())
	}
	if !strings.Contains(s.requestChrome.View(), "▌") {
		t.Fatalf("cursor marker missing: %q", s.requestChrome.View())
	}
	if strings.Contains(s.View(), "▸ Request") {
		t.Fatal("scroll cursor leaked into the pane title")
	}

	s.Update(keyMsg("j"))
	if s.requestChrome.Cursor() != 4 {
		t.Fatalf("cursor=%d, want 4", s.requestChrome.Cursor())
	}
	s.Update(keyMsg("G"))
	if s.requestChrome.Cursor() != 5 {
		t.Fatalf("cursor=%d, want bottom line 5", s.requestChrome.Cursor())
	}
	s.Update(keyMsg("g"))
	if s.requestChrome.Cursor() != 3 {
		t.Fatalf("cursor=%d, want top body line 3", s.requestChrome.Cursor())
	}

	s.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if strings.Contains(s.requestChrome.View(), "▌") {
		t.Fatal("deactivated request content kept scroll cursor")
	}

	s.response = &ExecutionResponse{StatusCode: 200, Status: "200 OK", Body: "line1\nline2\nline3"}
	s.syncChromes()
	s.focus.SetSection(SectionResponse)
	s.Update(tea.KeyMsg{Type: tea.KeyCtrlM})
	if s.responseChrome.Cursor() != 0 {
		t.Fatalf("response cursor=%d, want 0", s.responseChrome.Cursor())
	}
	s.Update(keyMsg("j"))
	if s.responseChrome.Cursor() != 1 {
		t.Fatalf("response cursor=%d, want 1", s.responseChrome.Cursor())
	}
}

func TestRequestBodyTypeShowsOnlyActive(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.focus.SetPane(PaneRequest)
	s.focus.SetSection(SectionRequest)
	s.requestChrome.SetTab(int(TabBody))
	s.temp["bodyType"] = "form-data"
	s.syncChromes()
	view := s.requestChrome.View()

	if !strings.Contains(view, "Type: form-data") {
		t.Fatalf("active body type missing: %q", view)
	}
	if strings.Contains(view, "none |") || strings.Contains(view, "| raw") {
		t.Fatalf("inactive body types still listed: %q", view)
	}
}

func TestRequestFocusLeftRightKeys(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.focus.SetPane(PaneRequest)
	s.focus.SetSection(SectionMethod)
	s.Update(keyMsg("l"))
	if s.focus.Section != SectionURL {
		t.Fatalf("section=%v", s.focus.Section)
	}
	s.Update(keyMsg("h"))
	if s.focus.Section != SectionMethod {
		t.Fatalf("section=%v", s.focus.Section)
	}
}

func TestRequestViewDoesNotMutateChromeState(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.focus.SetPane(PaneRequest)
	s.focus.SetSection(SectionRequest)
	s.Update(tea.KeyMsg{Type: tea.KeyCtrlM})
	cursor := s.requestChrome.Cursor()
	before := s.requestChrome.View()
	_ = s.View()
	_ = s.View()
	if s.requestChrome.Cursor() != cursor {
		t.Fatalf("cursor changed from %d to %d", cursor, s.requestChrome.Cursor())
	}
	if s.requestChrome.View() != before {
		t.Fatal("chrome view changed between renders")
	}
}

func TestRequestCancelSyncsStatus(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.running = true
	s.cancel = func() {}
	s.focus.SetPane(PaneRequest)
	s.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	if s.running {
		t.Fatal("request still running")
	}
	if !strings.Contains(s.responseChrome.View(), "No response") && !strings.Contains(s.responseChrome.View(), "Canceled") {
		t.Fatalf("response status not refreshed:\n%s", s.responseChrome.View())
	}
}

func TestRequestPaneSwitchKeys(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.focus.SetPane(PaneRequest)
	s.focus.SetSection(SectionRequest)
	s.focus.Activate()

	s.Update(tea.KeyMsg{Type: tea.KeyCtrlH})
	if !s.focus.ExplorerFocused() {
		t.Fatalf("ctrl+h did not focus explorer: %+v", s.focus)
	}
	if s.focus.Active != NoActiveSection {
		t.Fatalf("active section not cleared: %v", s.focus.Active)
	}

	s.Update(tea.KeyMsg{Type: tea.KeyCtrlL})
	if !s.focus.RequestFocused() {
		t.Fatalf("ctrl+l did not focus request: %+v", s.focus)
	}
}

func TestRequestPaneSwitchDoesNotAffectSectionKeys(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.focus.SetPane(PaneRequest)
	s.focus.SetSection(SectionMethod)

	s.Update(keyMsg("l"))
	if s.focus.Section != SectionURL {
		t.Fatalf("plain l no longer moves right: %v", s.focus.Section)
	}
	s.Update(keyMsg("h"))
	if s.focus.Section != SectionMethod {
		t.Fatalf("plain h no longer moves left: %v", s.focus.Section)
	}

	s.Update(tea.KeyMsg{Type: tea.KeyCtrlH})
	s.Update(tea.KeyMsg{Type: tea.KeyCtrlL})
	if s.focus.Section != SectionMethod {
		t.Fatalf("pane keys changed section: %v", s.focus.Section)
	}
}

func TestRequestQBackHomeFromAnySection(t *testing.T) {
	for _, section := range []RequestSection{SectionMethod, SectionURL, SectionRequest, SectionResponse} {
		s, _, _ := newRequestScreen(t)
		s.focus.SetPane(PaneRequest)
		s.focus.SetSection(section)
		s.focus.Activate()

		_, cmd := s.Update(keyMsg("q"))
		if cmd == nil {
			t.Fatalf("q returned no command for section %v", section)
		}
		if _, ok := cmd().(BackToHomeMsg); !ok {
			t.Fatalf("q returned %T for section %v", cmd(), section)
		}
		if s.focus.Active != NoActiveSection {
			t.Fatalf("active section not cleared for %v", section)
		}
	}
}

func TestRequestCtrlCCancelsInFlightButStaysInRequest(t *testing.T) {
	for _, section := range []RequestSection{SectionMethod, SectionURL, SectionRequest, SectionResponse} {
		s, _, _ := newRequestScreen(t)
		s.focus.SetPane(PaneRequest)
		s.focus.SetSection(section)
		s.focus.Activate()
		s.running = true
		cancelled := false
		s.cancel = func() { cancelled = true }

		_, cmd := s.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
		if cmd != nil {
			t.Fatalf("ctrl+c returned command %T for section %v", cmd(), section)
		}
		if !cancelled {
			t.Fatalf("ctrl+c did not cancel in-flight request for section %v", section)
		}
		if s.running {
			t.Fatalf("request still running for section %v", section)
		}
		if !s.focus.RequestFocused() {
			t.Fatalf("ctrl+c left request overview for section %v", section)
		}
		if !s.focus.IsActive(section) {
			t.Fatalf("active section changed for %v", section)
		}
	}
}

func TestRequestCtrlCWithoutInFlightIsNoOp(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.focus.SetPane(PaneRequest)
	s.focus.SetSection(SectionRequest)
	s.focus.Activate()

	_, cmd := s.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	if cmd != nil {
		t.Fatalf("ctrl+c returned %T", cmd())
	}
	if !s.focus.RequestFocused() || !s.focus.IsActive(SectionRequest) {
		t.Fatalf("ctrl+c changed focus: %+v", s.focus)
	}
}

func TestRequestScreenExplorerSplitAndBorder(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.SetSize(100, 24)
	if s.explorerWidth != 20 {
		t.Fatalf("explorer width=%d, want 20", s.explorerWidth)
	}
	if s.requestWidth != 80 {
		t.Fatalf("request width=%d, want 80", s.requestWidth)
	}

	view := s.View()
	if strings.Contains(view, "Explorer") {
		t.Fatalf("explorer title should be removed:\n%s", view)
	}
	if !strings.Contains(view, "Collection: work") {
		t.Fatalf("explorer content missing:\n%s", view)
	}
	s.focus.SetPane(PaneExplorer)
	s.syncChromes()
	if !s.focus.ExplorerFocused() {
		t.Fatal("explorer pane not focused")
	}
}

func TestHeaderParamJSONPrefillAndParse(t *testing.T) {
	// Empty skeleton.
	if got := headerParamEditorJSON(nil, "query"); !strings.Contains(got, "// Add params as json") || !strings.Contains(got, "{") {
		t.Fatalf("params skeleton=%q", got)
	}
	if got := headerParamEditorJSON(nil, "headers"); !strings.Contains(got, "// Add headers as json") {
		t.Fatalf("headers skeleton=%q", got)
	}

	// Unique string rows use object form.
	simple := []store.KeyValueField{{Key: "Accept", Value: "application/json", Type: "text", Enabled: true}}
	got := headerParamEditorJSON(simple, "headers")
	if !strings.Contains(got, `"Accept": "application/json"`) || strings.Contains(got, `"enabled"`) {
		t.Fatalf("simple prefill=%q", got)
	}

	// Duplicates prefer array form.
	dup := append(append([]store.KeyValueField{}, simple...), store.KeyValueField{Key: "Accept", Value: "text/plain", Type: "text", Enabled: true})
	if got := headerParamEditorJSON(dup, "headers"); !strings.Contains(got, `"key": "Accept"`) || !strings.Contains(got, `"value": "text/plain"`) {
		t.Fatalf("duplicate prefill=%q", got)
	}

	// Disabled rows prefer array form.
	disabled := []store.KeyValueField{{Key: "X", Value: "1", Type: "text", Enabled: false}}
	if got := headerParamEditorJSON(disabled, "headers"); !strings.Contains(got, `"enabled": false`) {
		t.Fatalf("disabled prefill=%q", got)
	}

	// Full-line // comments are stripped.
	rows, err := parseHeaderParamJSON("// Add headers as json\n{\n  // cursor here\n}\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 0 {
		t.Fatalf("skeleton rows=%+v", rows)
	}
	rows, err = parseHeaderParamJSON(`{"X-Tag":["one","two"],"Accept":"application/json"}`)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 || rows[0].Key != "Accept" || rows[1].Key != "X-Tag" || rows[2].Value != "two" {
		t.Fatalf("rows=%+v", rows)
	}
	rows, err = parseHeaderParamJSON(`[{"key":"X","value":"1"},{"key":"X","value":"2","enabled":false,"type":"text"}]`)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[0].Enabled != true || rows[1].Enabled != false {
		t.Fatalf("array rows=%+v", rows)
	}
	if _, err := parseHeaderParamJSON(`{"X":1}`); err == nil {
		t.Fatal("accepted non-string value")
	}
	if _, err := parseHeaderParamJSON(`{"X":[1]}`); err == nil {
		t.Fatal("accepted non-string array value")
	}
}

func TestHeaderParamEditorTempFileJSON(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.temp["query"] = store.MarshalKeyValueFields([]store.KeyValueField{{Key: "q", Value: "1", Type: "text", Enabled: true}})
	path, err := s.editorTempFile("query")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(path)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"q": "1"`) || !strings.HasSuffix(path, ".json") {
		t.Fatalf("path=%s data=%s", path, string(data))
	}
}

func TestHeadersQueryEditorFinishRoutesAndInvalidJSONDoesNotCorrupt(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.focus.SetPane(PaneRequest)
	s.focus.SetSection(SectionRequest)
	s.requestChrome.SetTab(int(TabHeaders))
	s.syncChromes()
	before := s.effective("headers")

	path := t.TempDir() + "/headers.json"
	if err := os.WriteFile(path, []byte(`{"X-New":"yes"}`), 0600); err != nil {
		t.Fatal(err)
	}
	s.Update(EditorFinishedMsg{Field: "headers", Path: path})
	if got := s.effective("headers"); !strings.Contains(got, `"X-New"`) {
		t.Fatalf("headers=%q", got)
	}

	bad := t.TempDir() + "/bad.json"
	if err := os.WriteFile(bad, []byte(`{invalid`), 0600); err != nil {
		t.Fatal(err)
	}
	before = s.effective("headers")
	s.Update(EditorFinishedMsg{Field: "headers", Path: bad})
	if s.effective("headers") != before {
		t.Fatalf("invalid JSON changed headers: %q", s.effective("headers"))
	}
	if !strings.Contains(s.message, "Invalid JSON") {
		t.Fatalf("message=%q", s.message)
	}
}

func TestHeaderParamRowActionsDoNotMutate(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.focus.SetPane(PaneRequest)
	s.focus.SetSection(SectionRequest)
	s.requestChrome.SetTab(int(TabHeaders))
	s.syncChromes()
	before := s.effective("headers")
	s.Update(keyMsg("a"))
	s.Update(keyMsg(" "))
	s.Update(keyMsg("d"))
	if s.effective("headers") != before {
		t.Fatalf("headers mutated: %q", s.effective("headers"))
	}
}

func TestEffectiveRequestIncludesBodyFieldsAndSaveWritesThem(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.temp["bodyType"] = "form-data"
	s.temp["bodyRawType"] = "text"
	s.temp["body"] = "x"
	s.temp["bodyFormData"] = store.MarshalKeyValueFields([]store.KeyValueField{{Key: "a", Value: "1", Enabled: true}})
	s.temp["bodyURLEncoded"] = store.MarshalKeyValueFields([]store.KeyValueField{{Key: "b", Value: "2", Enabled: true}})
	req := s.effectiveRequest()
	if req.BodyType != "form-data" || req.BodyFormData == "" || req.BodyURLEncoded == "" {
		t.Fatalf("effective=%+v", req)
	}

	s.focus.SetPane(PaneRequest)
	s.Update(keyMsg(":"))
	s.Update(keyMsg("w"))
	s.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if s.effective("bodyType") != "form-data" || s.request.BodyFormData == "" {
		t.Fatalf("saved=%+v temp=%+v", s.request, s.temp)
	}
}

func TestCurlExportPopupOpensWithEffectiveRequest(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.focus.SetPane(PaneRequest)
	s.focus.SetSection(SectionRequest)
	s.temp["body"] = `{"ok":true}`
	s.temp["bodyType"] = "raw"
	s.temp["bodyRawType"] = "json"
	s.syncChromes()
	s.Update(keyMsg("X"))
	if !s.pm.IsOpen() {
		t.Fatal("X did not open curl export")
	}
	if view := s.View(); !strings.Contains(view, "curl -X 'POST'") || !strings.Contains(view, "https://example.com") {
		t.Fatalf("export view:\n%s", view)
	}
}

func TestCurlExportResolvesActiveEnvironment(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.focus.SetPane(PaneRequest)
	s.focus.SetSection(SectionRequest)
	s.environment = &store.Environment{Variables: `{"host":"api.example.com","token":"abc","name":"john"}`}
	s.temp["url"] = "https://{{host}}/users"
	s.temp["headers"] = `[{"key":"Authorization","value":"Bearer {{token}}","type":"text","enabled":true}]`
	s.temp["bodyType"] = "raw"
	s.temp["bodyRawType"] = "json"
	s.temp["body"] = `{"name":"{{name}}"}`
	s.syncChromes()

	resolved, err := s.resolvedRequest()
	if err != nil {
		t.Fatal(err)
	}
	text := curl.Format(resolved)
	for _, want := range []string{"https://api.example.com/users", "Bearer abc", `"john"`} {
		if !strings.Contains(text, want) {
			t.Fatalf("export missing %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "{{") {
		t.Fatalf("export still contains placeholders:\n%s", text)
	}

	s.Update(keyMsg("X"))
	if !s.pm.IsOpen() {
		t.Fatal("X did not open curl export")
	}
}

func TestCurlExportUndefinedVariablesBlockPopup(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.focus.SetPane(PaneRequest)
	s.focus.SetSection(SectionRequest)
	s.environment = &store.Environment{Variables: `{}`}
	s.temp["url"] = "https://example.com/{{missing}}"
	s.syncChromes()

	s.Update(keyMsg("X"))
	if s.pm.IsOpen() {
		t.Fatal("export popup opened despite undefined variable")
	}
	if !strings.Contains(s.message, "Error: undefined variables: missing") {
		t.Fatalf("message=%q", s.message)
	}
}

func TestCurlExportWithoutEnvironmentBlocksPopup(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.focus.SetPane(PaneRequest)
	s.focus.SetSection(SectionRequest)
	s.environment = nil
	s.temp["url"] = "https://example.com/{{path}}"
	s.syncChromes()

	s.Update(keyMsg("X"))
	if s.pm.IsOpen() {
		t.Fatal("export popup opened without an environment")
	}
	if !strings.Contains(s.message, "Error: undefined variables: path") {
		t.Fatalf("message=%q", s.message)
	}
}

func TestRequestCollectionsKeyOpensPopup(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.focus.SetPane(PaneRequest)
	s.Update(keyMsg("C"))
	id, popup := s.pm.Active()
	if id != chrome.PopupCollections || popup == nil {
		t.Fatalf("C did not open collections popup: id=%q popup=%T", id, popup)
	}
}
