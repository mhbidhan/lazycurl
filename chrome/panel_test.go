package chrome

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestPanelContentSize(t *testing.T) {
	if got := PanelContentWidth(20); got != 16 {
		t.Fatalf("width=%d", got)
	}
	if got := PanelContentHeight(8); got != 6 {
		t.Fatalf("height=%d", got)
	}
	if got := PanelContentWidth(1); got != 1 {
		t.Fatalf("tiny width=%d", got)
	}
	if got := PanelContentHeight(1); got != 1 {
		t.Fatalf("tiny height=%d", got)
	}
}

func TestRenderPanelWideShowsTitleAndBody(t *testing.T) {
	view := RenderPanel("Method", "GET", true, false, 20, 6)
	if !strings.Contains(view, "Method") || !strings.Contains(view, "GET") {
		t.Fatalf("panel missing content:\n%s", view)
	}
	if strings.Count(view, "\n")+1 > 6 {
		t.Fatalf("panel exceeded height:\n%s", view)
	}
}

func TestRenderPanelShortPutsTitleInBorder(t *testing.T) {
	view := RenderPanel("URL", "https://example.com", false, false, 30, 3)
	if !strings.Contains(view, "URL") || !strings.Contains(view, "https://example.com") {
		t.Fatalf("short panel missing content:\n%s", view)
	}
	if strings.Contains(view, "│ URL") {
		t.Fatalf("short panel used a content title row:\n%s", view)
	}
}

func TestRenderPanelTinyWidthDoesNotPanic(t *testing.T) {
	for _, size := range [][2]int{{1, 1}, {3, 3}, {4, 2}} {
		if view := RenderPanel("Request", "body", false, false, size[0], size[1]); view == "" {
			t.Fatalf("empty panel for %v", size)
		}
	}
}

func TestRenderPanelFocusedBorder(t *testing.T) {
	lipgloss.SetColorProfile(termenv.ANSI256)
	t.Cleanup(func() { lipgloss.SetColorProfile(termenv.Ascii) })
	unfocused := RenderPanel("X", "body", false, false, 20, 5)
	focused := RenderPanel("X", "body", true, false, 20, 5)
	if unfocused == focused {
		t.Fatal("focus did not change rendered border")
	}
	if !strings.Contains(focused, "38;5;212") {
		t.Fatalf("focused border not highlighted:\n%s", focused)
	}
}
