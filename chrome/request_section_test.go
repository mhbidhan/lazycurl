package chrome

import (
	"strings"
	"testing"

	"github.com/mhbidhan/lazycurl/store"
)

func requestTestData() RequestData {
	return RequestData{
		BodyType:    "raw",
		BodyRawType: "json",
		Body:        "line1\nline2\nline3",
		Headers:     []store.KeyValueField{{Key: "Content-Type", Value: "application/json", Enabled: true}},
		Query:       []store.KeyValueField{{Key: "q", Value: "1", Enabled: true}},
		FormData:    []store.KeyValueField{{Key: "a", Value: "1", Enabled: true}},
		URLEncoded:  []store.KeyValueField{{Key: "b", Value: "2", Enabled: false}},
	}
}

func TestRequestChromeCursorAndMarker(t *testing.T) {
	c := NewRequestChrome()
	c.SetSize(40, 10)
	c.Sync(requestTestData())

	if strings.Contains(c.content, "▌") {
		t.Fatal("inactive chrome rendered a cursor")
	}
	start, end := c.CursorBounds()
	if start != 3 || end != 5 {
		t.Fatalf("bounds=%d,%d", start, end)
	}

	c.SetFocus(false, true)
	c.Sync(requestTestData())
	c.SetCursor(start)
	if c.Cursor() != 3 || !strings.Contains(c.content, "▌") {
		t.Fatalf("cursor=%d content=%q", c.Cursor(), c.content)
	}
	c.MoveCursor(1)
	if c.Cursor() != 4 {
		t.Fatalf("cursor=%d", c.Cursor())
	}
	c.SetCursor(99)
	if c.Cursor() != end {
		t.Fatalf("cursor=%d, want %d", c.Cursor(), end)
	}
	c.ResetCursor()
	if c.Cursor() != start {
		t.Fatalf("cursor=%d, want %d", c.Cursor(), start)
	}

	c.SetFocus(false, false)
	c.Sync(requestTestData())
	if strings.Contains(c.content, "▌") {
		t.Fatal("deactivated chrome kept cursor")
	}
}

func TestRequestChromeTabsAndKVField(t *testing.T) {
	c := NewRequestChrome()
	c.SetSize(40, 10)
	data := requestTestData()
	c.Sync(data)

	c.SetTab(1)
	c.Sync(data)
	if c.KVField() != "query" || !strings.Contains(c.content, "q  1") {
		t.Fatalf("field=%q content=%q", c.KVField(), c.content)
	}
	c.SetKVSelected("query", 0)
	if c.KVSelected("query") != 0 {
		t.Fatal("selection not stored")
	}

	data.BodyType = "form-data"
	c.SetTab(0)
	c.Sync(data)
	if c.KVField() != "bodyFormData" || !strings.Contains(c.content, "[x] a  1") {
		t.Fatalf("field=%q content=%q", c.KVField(), c.content)
	}

	data.BodyType = "x-www-form-urlencoded"
	c.Sync(data)
	if c.KVField() != "bodyURLEncoded" || !strings.Contains(c.content, "[ ] b  2") {
		t.Fatalf("field=%q content=%q", c.KVField(), c.content)
	}

	data.BodyType = "none"
	c.Sync(data)
	if c.KVField() != "" || !strings.Contains(c.content, "no body") {
		t.Fatalf("field=%q content=%q", c.KVField(), c.content)
	}
}

func TestRequestChromeBodyTypesAndView(t *testing.T) {
	c := NewRequestChrome()
	c.SetSize(40, 10)
	data := requestTestData()
	c.Sync(data)
	view := c.View()
	if !strings.Contains(view, "body") || !strings.Contains(view, "params") || !strings.Contains(view, "headers") {
		t.Fatalf("tabs missing:\n%s", view)
	}
	if !strings.Contains(view, "Type: raw") || !strings.Contains(view, "Raw: json") {
		t.Fatalf("raw metadata missing:\n%s", view)
	}

	data.BodyType = "none"
	data.Body = ""
	c.Sync(data)
	if !strings.Contains(c.content, "This request has no body") {
		t.Fatalf("none body content=%q", c.content)
	}

	data.BodyType = "binary"
	data.Body = "/tmp/file"
	c.Sync(data)
	if !strings.Contains(c.content, "File: /tmp/file") {
		t.Fatalf("binary content=%q", c.content)
	}
}

func TestRequestChromeReset(t *testing.T) {
	c := NewRequestChrome()
	c.SetSize(40, 10)
	c.SetTab(2)
	c.SetKVSelected("headers", 1)
	c.SetFocus(false, true)
	c.Sync(requestTestData())
	c.Reset()
	if c.Tab() != 0 || c.Cursor() != 0 || c.KVSelected("headers") != 0 || c.content != "" {
		t.Fatalf("reset left state: tab=%d cursor=%d content=%q", c.Tab(), c.Cursor(), c.content)
	}
}

func TestRenderKVRows(t *testing.T) {
	rows := []store.KeyValueField{
		{Key: "a", Value: "1", Type: "text", Enabled: true},
		{Key: "b", Value: "2", Type: "file", Enabled: false},
	}
	out := renderKVRows(rows, 1)
	if !strings.Contains(out, "> [ ] b  2  (file)") {
		t.Fatalf("rows=%q", out)
	}
	if got := renderKVRows(nil, 0); got != "(no rows)" {
		t.Fatalf("empty=%q", got)
	}
}

func TestCursorHelpers(t *testing.T) {
	if got := withCursorAt("a\nb", 1); got != "a\n▌b" {
		t.Fatalf("cursor=%q", got)
	}
	if got := withCursorAt("", 0); got != "▌" {
		t.Fatalf("empty cursor=%q", got)
	}
	start, end := requestCursorBounds("Type: raw\nRaw: json\n-----\nbody")
	if start != 3 || end != 3 {
		t.Fatalf("bounds=%d,%d", start, end)
	}
}
