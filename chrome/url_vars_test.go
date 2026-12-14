package chrome

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
)

func TestURLChromeHighlightsVarsInDisplay(t *testing.T) {
	prev := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.ANSI256)
	t.Cleanup(func() { lipgloss.SetColorProfile(prev) })

	c := NewURLChrome()
	c.SetSize(60, 3)
	c.SetValue("https://{{host}}/path")
	view := c.View()
	if !strings.Contains(view, "\x1b[38;5;168m{{host}}") {
		t.Fatalf("url view missing highlighted placeholder: %q", view)
	}
	if stripped := ansi.Strip(view); !strings.Contains(stripped, "https://{{host}}/path") {
		t.Fatalf("url view changed text: %q", stripped)
	}
}

func TestURLChromeEditModeSkipsVarHighlight(t *testing.T) {
	prev := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.ANSI256)
	t.Cleanup(func() { lipgloss.SetColorProfile(prev) })

	c := NewURLChrome()
	c.SetSize(60, 3)
	c.SetValue("https://{{host}}/path")
	c.BeginEdit()

	if view := c.View(); strings.Contains(view, "\x1b[38;5;168m{{host}}") {
		t.Fatalf("edit view applied display highlighting: %q", view)
	}
	if got := ansi.Strip(c.input.View()); !strings.Contains(got, "{{host}}") {
		t.Fatalf("edit buffer missing value: %q", got)
	}
}
