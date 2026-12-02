package chrome

import (
	"errors"
	"net/http"
	"strings"
	"testing"
)

func TestResponseChromeEmptyRunningAndError(t *testing.T) {
	c := NewResponseChrome()
	c.SetSize(50, 12)

	c.Sync(ResponseData{})
	if c.status() != "No response" || !strings.Contains(c.content, "No response yet.") {
		t.Fatalf("status=%q content=%q", c.status(), c.content)
	}

	c.Sync(ResponseData{Running: true})
	if c.status() != "Running..." || !strings.Contains(c.content, "Running...") {
		t.Fatalf("status=%q content=%q", c.status(), c.content)
	}

	c.Sync(ResponseData{Err: errors.New("boom")})
	if c.status() != "Error" || !strings.Contains(c.content, "boom") {
		t.Fatalf("status=%q content=%q", c.status(), c.content)
	}
}

func TestResponseChromeTabsAndSortedHeaders(t *testing.T) {
	c := NewResponseChrome()
	c.SetSize(50, 12)
	data := ResponseData{
		Status:     "200 OK",
		StatusCode: 200,
		Duration:   "12ms",
		Headers: http.Header{
			"B":       {"2"},
			"A":       {"1", "3"},
			"Cookies": {"ignored"},
		},
		Cookies: []*http.Cookie{{Name: "sid", Value: "1"}},
		Body:    `{"ok":true}`,
	}
	c.Sync(data)
	if c.status() != "200 OK · 12ms" {
		t.Fatalf("status=%q", c.status())
	}
	if !strings.Contains(c.View(), "body") || !strings.Contains(c.View(), "headers") || !strings.Contains(c.View(), "cookies") {
		t.Fatalf("tabs missing:\n%s", c.View())
	}

	c.SetTab(1)
	c.Sync(data)
	if strings.Index(c.content, "A: 1") > strings.Index(c.content, "B: 2") {
		t.Fatalf("headers not sorted:\n%s", c.content)
	}
	if !strings.Contains(c.content, "A: 3") {
		t.Fatalf("repeated header missing:\n%s", c.content)
	}

	c.SetTab(2)
	c.Sync(data)
	if !strings.Contains(c.content, "sid: 1") {
		t.Fatalf("cookies=%q", c.content)
	}
}

func TestResponseChromeCursor(t *testing.T) {
	c := NewResponseChrome()
	c.SetSize(50, 12)
	data := ResponseData{Status: "200 OK", Body: "a\nb\nc"}
	c.SetFocus(false, true)
	c.Sync(data)
	_, end := c.CursorBounds()
	if end != 2 {
		t.Fatalf("end=%d", end)
	}
	if !strings.Contains(c.content, "▌") {
		t.Fatalf("cursor missing:\n%s", c.content)
	}
	c.MoveCursor(1)
	if c.Cursor() != 1 {
		t.Fatalf("cursor=%d", c.Cursor())
	}
	c.SetCursor(99)
	if c.Cursor() != end {
		t.Fatalf("cursor=%d", c.Cursor())
	}
	c.Reset()
	if c.Tab() != 0 || c.Cursor() != 0 || c.content != "" {
		t.Fatalf("reset left state: tab=%d cursor=%d content=%q", c.Tab(), c.Cursor(), c.content)
	}
}
