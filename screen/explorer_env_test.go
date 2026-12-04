package screen

import (
	"strings"
	"testing"

	"github.com/mhbidhan/lazycurl/chrome"
	"github.com/mhbidhan/lazycurl/store"
)

func TestExplorerEnvironmentRowAndSelection(t *testing.T) {
	s, coll := newExplorer(t)
	env := store.NewEnvironment("dev", coll.ID)
	env.Variables = `{"baseUrl":"http://localhost"}`
	if err := s.store.SaveEnvironment(env); err != nil {
		t.Fatal(err)
	}

	view := s.View()
	if !strings.Contains(view, "env: none") {
		t.Fatalf("view missing env row:\n%s", view)
	}

	s.Update(keyMsg("e"))
	if !s.pm.IsOpen() {
		t.Fatal("env popup did not open")
	}

	s.Update(keyMsg("j")) // move to dev
	_, cmd := s.Update(enterKey())
	if cmd == nil {
		t.Fatal("expected selection command")
	}
	msg := cmd()
	ev, ok := msg.(chrome.ActiveEnvironmentChangedMsg)
	if !ok {
		t.Fatalf("msg=%T", msg)
	}
	if ev.Environment == nil || ev.Environment.Name != "dev" {
		t.Fatalf("env=%+v", ev.Environment)
	}
	s.Update(msg)
	if s.environment == nil || s.environment.Name != "dev" {
		t.Fatalf("screen env=%+v", s.environment)
	}
	// close popup
	_, cmd = s.Update(keyMsg("esc"))
	if cmd != nil {
		if m := cmd(); m != nil {
			s.Update(m)
		}
	}
	view = s.View()
	if !strings.Contains(view, "env: dev") {
		t.Fatalf("view missing active env:\n%s", view)
	}

	// reopen and clear
	s.Update(keyMsg("e"))
	s.Update(keyMsg("k")) // back to (none)
	_, cmd = s.Update(enterKey())
	if cmd == nil {
		t.Fatal("expected clear command")
	}
	msg = cmd()
	s.Update(msg)
	if s.environment != nil {
		t.Fatalf("expected cleared env: %+v", s.environment)
	}
}
