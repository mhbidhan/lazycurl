package chrome

import (
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/mhbidhan/lazycurl/store"
)

func keyRunesFor(s string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }

func TestCurlImportPopupSubmitAndCancel(t *testing.T) {
	p := NewCurlImportPopup(80, 20)
	p.input.SetValue("curl https://example.com")
	// This version of Bubble Tea has no KeyCtrlEnter type; ctrl+enter arrives
	// as a key whose string is ctrl+enter (or, on LF terminals, KeyCtrlJ).
	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("ctrl+enter")}
	if msg.String() != "ctrl+enter" {
		t.Fatalf("test key string=%q", msg.String())
	}
	model, cmd := p.Update(msg)
	p = model.(*CurlImportPopup)
	if cmd == nil {
		t.Fatal("ctrl+enter returned no command")
	}
	if msg, ok := cmd().(CurlImportedMsg); !ok || msg.Request.URL != "https://example.com" {
		t.Fatalf("cmd=%T", cmd())
	}

	p.input.SetValue("curl https://example.com")
	model, cmd = p.Update(tea.KeyMsg{Type: tea.KeyCtrlJ})
	p = model.(*CurlImportPopup)
	if cmd == nil {
		t.Fatal("KeyCtrlJ submit returned no command")
	}

	model, cmd = p.Update(tea.KeyMsg{Type: tea.KeyEsc})
	_ = model
	if cmd == nil {
		t.Fatal("esc returned no command")
	}
	if _, ok := cmd().(DismissPopup); !ok {
		t.Fatalf("esc returned %T", cmd())
	}
}

func TestCurlImportPopupInvalidKeepsBufferAndShowsError(t *testing.T) {
	p := NewCurlImportPopup(80, 20)
	p.input.SetValue("not a curl command")
	model, cmd := p.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("ctrl+enter")})
	p = model.(*CurlImportPopup)
	if cmd != nil {
		t.Fatalf("invalid import returned %T", cmd())
	}
	if p.err == "" || !strings.Contains(p.View(), p.err) {
		t.Fatalf("error=%q view=%s", p.err, p.View())
	}
	if p.input.Value() != "not a curl command" {
		t.Fatalf("buffer=%q", p.input.Value())
	}
}

func TestCurlExportPopupCopyAndClose(t *testing.T) {
	var copied string
	p := NewCurlExportPopup("curl https://example.com", 80, 20, func(s string) error {
		copied = s
		return nil
	})
	model, _ := p.Update(keyRunesFor("y"))
	p = model.(*CurlExportPopup)
	if copied != "curl https://example.com" || p.status != "Copied" {
		t.Fatalf("copied=%q status=%q", copied, p.status)
	}
	if !strings.Contains(p.View(), "Copied") {
		t.Fatal(p.View())
	}

	p = NewCurlExportPopup("curl https://example.com", 80, 20, func(string) error { return errors.New("no clipboard") })
	model, _ = p.Update(keyRunesFor("y"))
	p = model.(*CurlExportPopup)
	if p.status != "Clipboard unavailable" {
		t.Fatalf("status=%q", p.status)
	}

	model, cmd := p.Update(tea.KeyMsg{Type: tea.KeyEsc})
	_ = model
	if cmd == nil {
		t.Fatal("esc returned no command")
	}
	if _, ok := cmd().(DismissPopup); !ok {
		t.Fatalf("esc returned %T", cmd())
	}
}

func TestRenderKeyValueLines(t *testing.T) {
	out := RenderKeyValueLines([]store.KeyValueField{
		{Key: "X-B", Value: "2", Enabled: true},
		{Key: "X-A", Value: "1", Enabled: true},
		{Key: "X-Off", Value: "x", Enabled: false},
	}, "(no rows)")
	if !strings.Contains(out, "X-B: 2") || !strings.Contains(out, "X-A: 1") || !strings.Contains(out, "X-Off: x (disabled)") {
		t.Fatal(out)
	}
	if strings.Index(out, "X-B") > strings.Index(out, "X-A") {
		t.Fatalf("order changed: %s", out)
	}
	if got := RenderKeyValueLines(nil, "(no headers)"); got != "(no headers)" {
		t.Fatalf("empty=%q", got)
	}
}

func TestRequestParamsHeadersReadOnly(t *testing.T) {
	c := NewRequestChrome()
	c.SetTab(1)
	if c.KVField() != "" {
		t.Fatal("params KVField should be empty")
	}
	c.SetTab(2)
	if c.KVField() != "" {
		t.Fatal("headers KVField should be empty")
	}
}

func TestCurlPopupsCloseOnCtrlC(t *testing.T) {
	imp := NewCurlImportPopup(80, 20)
	imp.input.SetValue("curl https://example.com")
	model, cmd := imp.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	_ = model
	if cmd == nil {
		t.Fatal("import ctrl+c returned no command")
	}
	if _, ok := cmd().(DismissPopup); !ok {
		t.Fatalf("import ctrl+c returned %T", cmd())
	}

	exp := NewCurlExportPopup("curl https://example.com", 80, 20, nil)
	model, cmd = exp.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	_ = model
	if cmd == nil {
		t.Fatal("export ctrl+c returned no command")
	}
	if _, ok := cmd().(DismissPopup); !ok {
		t.Fatalf("export ctrl+c returned %T", cmd())
	}
}
