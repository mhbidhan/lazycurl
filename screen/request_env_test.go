package screen

import (
	"io"
	"os"
	"strings"
	"testing"

	"github.com/mhbidhan/lazycurl/chrome"
	"github.com/mhbidhan/lazycurl/store"
)

func TestBuildRequestResolvesVariables(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.environment = &store.Environment{Variables: `{"baseUrl":"https://api.example.com","token":"abc","q":"hello world","name":"john"}`}
	s.temp["url"] = "{{baseUrl}}/users"
	s.temp["headers"] = `[{"key":"Authorization","value":"Bearer {{token}}","type":"text","enabled":true}]`
	s.temp["query"] = `[{"key":"q","value":"{{q}}","type":"text","enabled":true}]`
	s.temp["bodyType"] = "raw"
	s.temp["body"] = `{"name":"{{name}}"}`

	req, err := s.buildRequest()
	if err != nil {
		t.Fatal(err)
	}
	if req.URL.String() != "https://api.example.com/users?q=hello+world" {
		t.Fatalf("url=%q", req.URL.String())
	}
	if got := req.Header.Get("Authorization"); got != "Bearer abc" {
		t.Fatalf("auth=%q", got)
	}
	body, _ := io.ReadAll(req.Body)
	if string(body) != `{"name":"john"}` {
		t.Fatalf("body=%q", string(body))
	}
}

func TestBuildRequestUndefinedVariablesBlocks(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.environment = &store.Environment{Variables: `{"a":"1"}`}
	s.temp["url"] = "https://{{host}}/{{a}}/{{b}}"
	s.temp["headers"] = `[{"key":"X-{{b}}","value":"{{c}}","type":"text","enabled":true}]`

	_, err := s.buildRequest()
	if err == nil {
		t.Fatal("expected error")
	}
	if err.Error() != "undefined variables: host, b, c" {
		t.Fatalf("err=%q", err.Error())
	}
}

func TestBuildRequestNoEnvironmentBlocksPlaceholders(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.environment = nil
	s.temp["url"] = "https://example.com/{{path}}"
	_, err := s.buildRequest()
	if err == nil || err.Error() != "undefined variables: path" {
		t.Fatalf("err=%v", err)
	}
}

func TestBuildRequestDisabledRowsSkipped(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.environment = &store.Environment{Variables: `{}`}
	s.temp["url"] = "https://example.com"
	s.temp["headers"] = `[{"key":"X","value":"{{missing}}","type":"text","enabled":false}]`
	s.temp["query"] = `[{"key":"q","value":"{{missing}}","type":"text","enabled":false}]`
	req, err := s.buildRequest()
	if err != nil {
		t.Fatal(err)
	}
	if req.Header.Get("X") != "" {
		t.Fatalf("header should be absent")
	}
	if req.URL.RawQuery != "" {
		t.Fatalf("query=%q", req.URL.RawQuery)
	}
}

func TestBuildRequestFormBodiesResolve(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.environment = &store.Environment{Variables: `{"name":"john","file":"/tmp/lazycurl-env-test.txt"}`}
	if err := os.WriteFile("/tmp/lazycurl-env-test.txt", []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Remove("/tmp/lazycurl-env-test.txt") })

	s.temp["url"] = "https://example.com"
	s.temp["bodyType"] = "x-www-form-urlencoded"
	s.temp["bodyURLEncoded"] = `[{"key":"name","value":"{{name}}","type":"text","enabled":true}]`
	req, err := s.buildRequest()
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(req.Body)
	if string(body) != "name=john" {
		t.Fatalf("body=%q", string(body))
	}

	s.temp["bodyType"] = "form-data"
	s.temp["bodyFormData"] = `[{"key":"file","value":"{{file}}","type":"file","enabled":true},{"key":"name","value":"{{name}}","type":"text","enabled":true}]`
	req, err = s.buildRequest()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(req.Header.Get("Content-Type"), "multipart/form-data") {
		t.Fatalf("content type=%q", req.Header.Get("Content-Type"))
	}
	body, _ = io.ReadAll(req.Body)
	if !strings.Contains(string(body), "hello") || !strings.Contains(string(body), "john") {
		t.Fatalf("multipart body=%q", string(body))
	}
}

func TestBuildRequestBinaryPathResolves(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	path := "/tmp/lazycurl-env-bin.txt"
	if err := os.WriteFile(path, []byte("bin"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Remove(path) })
	s.environment = &store.Environment{Variables: `{"p":"` + path + `"}`}
	s.temp["url"] = "https://example.com"
	s.temp["bodyType"] = "binary"
	s.temp["body"] = "{{p}}"
	req, err := s.buildRequest()
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(req.Body)
	if string(body) != "bin" {
		t.Fatalf("body=%q", string(body))
	}
}

func TestExecuteRequestBlocksUndefinedVariables(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.environment = nil
	s.temp["url"] = "https://example.com/{{missing}}"
	cmd := s.executeRequest()
	if cmd != nil {
		t.Fatal("expected no command")
	}
	if s.running {
		t.Fatal("should not be running")
	}
	if s.err == nil || s.err.Error() != "undefined variables: missing" {
		t.Fatalf("err=%v", s.err)
	}
	if s.message != "Error: undefined variables: missing" {
		t.Fatalf("message=%q", s.message)
	}
}

func TestEffectiveRequestKeepsRawPlaceholders(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.environment = &store.Environment{Variables: `{"x":"1"}`}
	s.temp["url"] = "https://{{host}}/{{x}}"
	s.temp["headers"] = `[{"key":"Authorization","value":"Bearer {{token}}","type":"text","enabled":true}]`
	req := s.effectiveRequest()
	if req.URL != "https://{{host}}/{{x}}" {
		t.Fatalf("url=%q", req.URL)
	}
	if !strings.Contains(req.Headers, "{{token}}") {
		t.Fatalf("headers=%q", req.Headers)
	}
}

func TestRequestScreenActiveEnvironmentMessage(t *testing.T) {
	s, coll, _ := newRequestScreen(t)
	env := store.NewEnvironment("dev", coll.ID)
	env.Variables = `{"base":"https://example.com"}`
	if err := s.store.SaveEnvironment(env); err != nil {
		t.Fatal(err)
	}
	if err := s.store.SetActiveEnvironment(coll.ID, &env.ID); err != nil {
		t.Fatal(err)
	}
	// simulate message
	colls, _ := s.store.GetCollections()
	coll = colls[0]
	s.Update(chrome.ActiveEnvironmentChangedMsg{Collection: coll, Environment: coll.ActiveEnvironment})
	if s.environment == nil || s.environment.Name != "dev" {
		t.Fatalf("env=%+v", s.environment)
	}
}

func TestRequestScreenForwardsEToExplorer(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.focus.SetPane(PaneExplorer)
	s.Update(keyMsg("e"))
	if !s.explorer.pm.IsOpen() {
		t.Fatal("expected explorer env popup to open")
	}
}

func TestEffectiveRequestIncludesScripts(t *testing.T) {
	s, _, _ := newRequestScreen(t)
	s.temp["preScript"] = "console.log('pre')"
	s.temp["postScript"] = "console.log('post')"
	req := s.effectiveRequest()
	if req.PreRequestScript != "console.log('pre')" || req.PostRequestScript != "console.log('post')" {
		t.Fatalf("scripts=%q %q", req.PreRequestScript, req.PostRequestScript)
	}
}
