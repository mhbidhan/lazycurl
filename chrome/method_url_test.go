package chrome

import (
	"strings"
	"testing"
)

func TestMethodChrome(t *testing.T) {
	c := NewMethodChrome()
	c.SetSize(20, 3)
	c.SetValue("POST")
	c.SetFocus(true, true)
	if c.Value() != "POST" {
		t.Fatalf("value=%q", c.Value())
	}
	if view := c.View(); !strings.Contains(view, "POST") || !strings.Contains(view, "Method") {
		t.Fatalf("view:\n%s", view)
	}
}

func TestURLChromeEditFlow(t *testing.T) {
	c := NewURLChrome()
	c.SetSize(40, 3)
	c.SetValue("https://example.com")
	if c.Value() != "https://example.com" {
		t.Fatalf("value=%q", c.Value())
	}
	if view := c.View(); !strings.Contains(view, "https://example.com") {
		t.Fatalf("view:\n%s", view)
	}

	c.BeginEdit()
	if !c.Editing() {
		t.Fatal("not editing")
	}
	c.Update(keyMsg("x"))
	if got := c.Value(); !strings.HasSuffix(got, "x") {
		t.Fatalf("edited value=%q", got)
	}
	c.EndEdit()
	if c.Editing() {
		t.Fatal("still editing")
	}
	if !strings.HasSuffix(c.Value(), "x") {
		t.Fatalf("committed value=%q", c.Value())
	}
}

func TestURLChromeSetValueDuringEditKeepsBuffer(t *testing.T) {
	c := NewURLChrome()
	c.SetValue("a")
	c.BeginEdit()
	c.Update(keyMsg("b"))
	c.SetValue("ignored")
	if got := c.Value(); !strings.HasSuffix(got, "b") {
		t.Fatalf("buffer=%q", got)
	}
}
