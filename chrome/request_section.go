package chrome

import (
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	"github.com/mhbidhan/lazycurl/store"
	"github.com/mhbidhan/lazycurl/ui"
)

// RequestData is the snapshot the request chrome draws.
type RequestData struct {
	BodyType    string
	BodyRawType string
	Body        string
	Headers     []store.KeyValueField
	Query       []store.KeyValueField
	FormData    []store.KeyValueField
	URLEncoded  []store.KeyValueField
}

// RequestChrome owns the request viewport, tab, scroll cursor and KV selection.
type RequestChrome struct {
	vp         viewport.Model
	tab        int
	cursor     int
	content    string
	data       RequestData
	kvSelected map[string]int
	focused    bool
	active     bool
	width      int
	height     int
}

// NewRequestChrome builds an empty request panel.
func NewRequestChrome() *RequestChrome {
	return &RequestChrome{
		vp:         viewport.New(10, 5),
		kvSelected: make(map[string]int),
	}
}

// SetSize assigns the panel rectangle.
func (c *RequestChrome) SetSize(w, h int) {
	c.width, c.height = max(w, 1), max(h, 1)
	c.applySize()
}

// SetFocus updates border and scroll-mode state.
func (c *RequestChrome) SetFocus(focused, active bool) {
	c.focused, c.active = focused, active
	c.applySize()
}

// Tab returns the active request tab index.
func (c *RequestChrome) Tab() int { return c.tab }

// SetTab changes the active request tab. Call Sync to rebuild the content.
func (c *RequestChrome) SetTab(tab int) { c.tab = tab }

// Cursor returns the scroll cursor line.
func (c *RequestChrome) Cursor() int { return c.cursor }

// Sync is the only method that rebuilds content. It clamps the cursor against
// the current tab's selectable lines and updates the viewport.
func (c *RequestChrome) Sync(data RequestData) {
	c.data = data
	c.applySize()

	raw := c.buildContent()
	start, end := requestCursorBounds(raw)
	c.cursor = min(max(c.cursor, start), end)

	content := raw
	if c.active {
		content = withCursorAt(raw, c.cursor)
	}
	if content != c.content {
		c.vp.SetContent(content)
		c.content = content
	}
	if c.active {
		c.scrollToCursor()
	}
}

// CursorBounds returns the first and last selectable content lines.
func (c *RequestChrome) CursorBounds() (int, int) {
	return requestCursorBounds(c.buildContent())
}

// MoveCursor moves the scroll cursor by delta within the current tab.
func (c *RequestChrome) MoveCursor(delta int) {
	start, end := c.CursorBounds()
	c.SetCursor(min(max(c.cursor+delta, start), end))
}

// SetCursor clamps and selects a content line.
func (c *RequestChrome) SetCursor(cursor int) {
	start, end := c.CursorBounds()
	c.cursor = min(max(cursor, start), end)
	c.Sync(c.data)
	c.scrollToCursor()
}

// ResetCursor puts the cursor on the first selectable line.
func (c *RequestChrome) ResetCursor() {
	start, _ := c.CursorBounds()
	c.SetCursor(start)
	c.vp.SetYOffset(start)
}

// Reset clears transient state for a newly opened request.
func (c *RequestChrome) Reset() {
	c.tab = 0
	c.cursor = 0
	c.content = ""
	c.vp.SetContent("")
	c.vp.GotoTop()
	c.kvSelected = make(map[string]int)
}

// KVField returns the structured field for the current tab.
func (c *RequestChrome) KVField() string {
	switch c.tab {
	case 1:
		return "query"
	case 2:
		return "headers"
	case 0:
		switch c.data.BodyType {
		case "form-data":
			return "bodyFormData"
		case "x-www-form-urlencoded":
			return "bodyURLEncoded"
		}
	}
	return ""
}

// KVSelected returns the selected row for a structured field.
func (c *RequestChrome) KVSelected(field string) int {
	if c.kvSelected == nil {
		c.kvSelected = make(map[string]int)
	}
	return c.kvSelected[field]
}

// SetKVSelected stores the selected row for a structured field.
func (c *RequestChrome) SetKVSelected(field string, index int) {
	if c.kvSelected == nil {
		c.kvSelected = make(map[string]int)
	}
	c.kvSelected[field] = index
}

// View draws the cached request chrome.
func (c *RequestChrome) View() string {
	tabs := RenderTabs([]string{"body", "params", "headers"}, c.tab, c.focused)
	body := tabs + "\n" + c.vp.View()
	return RenderPanel("Request", body, c.focused, c.active, c.width, c.height)
}

func (c *RequestChrome) applySize() {
	width := PanelContentWidth(c.width)
	if c.active {
		width = max(width-1, 1)
	}
	c.vp.Width = width
	c.vp.Height = max(PanelContentHeight(c.height)-2, 1)
}

func (c *RequestChrome) scrollToCursor() {
	h := c.vp.Height
	if h <= 0 {
		return
	}
	offset := c.vp.YOffset
	if c.cursor < offset {
		c.vp.SetYOffset(c.cursor)
	} else if c.cursor >= offset+h {
		c.vp.SetYOffset(c.cursor - h + 1)
	}
}

func (c *RequestChrome) buildContent() string {
	switch c.tab {
	case 0:
		bodyType := c.data.BodyType
		if bodyType == "" {
			bodyType = "none"
		}
		var b strings.Builder
		b.WriteString("Type: " + bodyType + "\n")
		switch bodyType {
		case "raw":
			rawType := c.data.BodyRawType
			if rawType == "" {
				rawType = "json"
			}
			b.WriteString("Raw: " + rawType + "\n")
			b.WriteString(strings.Repeat("-", 40) + "\n")
			if c.data.Body == "" {
				b.WriteString("(empty body)")
			} else {
				b.WriteString(ui.Highlight(c.data.Body, c.rawContentType(rawType)))
			}
		case "none":
			b.WriteString("This request has no body")
		case "binary":
			b.WriteString("File: " + c.data.Body)
		case "form-data":
			b.WriteString(renderKVRows(c.data.FormData, c.KVSelected("bodyFormData")))
		case "x-www-form-urlencoded":
			b.WriteString(renderKVRows(c.data.URLEncoded, c.KVSelected("bodyURLEncoded")))
		}
		return b.String()
	case 1:
		return renderKVRows(c.data.Query, c.KVSelected("query"))
	case 2:
		return renderKVRows(c.data.Headers, c.KVSelected("headers"))
	}
	return ""
}

func (c *RequestChrome) rawContentType(rawType string) string {
	for _, row := range c.data.Headers {
		if row.Enabled && strings.EqualFold(row.Key, "Content-Type") {
			return row.Value
		}
	}
	switch rawType {
	case "json":
		return "application/json"
	case "text":
		return "text/plain; charset=utf-8"
	case "html":
		return "text/html; charset=utf-8"
	}
	return ""
}

// withCursorAt marks one content line while a viewport is in scroll mode. The
// marker lives inside the content, not in the pane title.
func withCursorAt(content string, cursor int) string {
	if content == "" {
		return "▌"
	}
	lines := strings.Split(content, "\n")
	if cursor < 0 {
		cursor = 0
	}
	if cursor >= len(lines) {
		cursor = len(lines) - 1
	}
	lines[cursor] = "▌" + lines[cursor]
	return strings.Join(lines, "\n")
}

func requestCursorBounds(content string) (int, int) {
	lines := strings.Split(content, "\n")
	start := 0
	for start < len(lines) {
		line := lines[start]
		if strings.HasPrefix(line, "Type: ") || strings.HasPrefix(line, "Raw: ") || strings.HasPrefix(line, "-----") {
			start++
			continue
		}
		break
	}
	return start, max(len(lines)-1, start)
}
