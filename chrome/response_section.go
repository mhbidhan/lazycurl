package chrome

import (
	"bytes"
	"encoding/json"
	"net/http"
	"sort"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	"github.com/charmbracelet/lipgloss"
	"github.com/mhbidhan/lazycurl/ui"
)

// ResponseData is the snapshot the response chrome draws.
type ResponseData struct {
	Running    bool
	Err        error
	Status     string
	StatusCode int
	Duration   string
	Headers    http.Header
	Cookies    []*http.Cookie
	Body       string
}

// ResponseChrome owns the response viewport, tab, scroll cursor and status.
type ResponseChrome struct {
	vp         viewport.Model
	tab        int
	cursor     int
	content    string
	data       ResponseData
	headerKeys []string
	focused    bool
	active     bool
	width      int
	height     int
}

// NewResponseChrome builds an empty response panel.
func NewResponseChrome() *ResponseChrome {
	return &ResponseChrome{vp: viewport.New(10, 5)}
}

// SetSize assigns the panel rectangle.
func (c *ResponseChrome) SetSize(w, h int) {
	c.width, c.height = max(w, 1), max(h, 1)
	c.applySize()
}

// SetFocus updates border and scroll-mode state.
func (c *ResponseChrome) SetFocus(focused, active bool) {
	c.focused, c.active = focused, active
	c.applySize()
}

// Tab returns the active response tab index.
func (c *ResponseChrome) Tab() int { return c.tab }

// SetTab changes the active response tab. Call Sync to rebuild the content.
func (c *ResponseChrome) SetTab(tab int) { c.tab = tab }

// Cursor returns the scroll cursor line.
func (c *ResponseChrome) Cursor() int { return c.cursor }

// Sync is the only method that rebuilds content. Headers are sorted once here
// rather than on every render.
func (c *ResponseChrome) Sync(data ResponseData) {
	c.data = data
	c.applySize()

	c.headerKeys = c.headerKeys[:0]
	for key := range c.data.Headers {
		c.headerKeys = append(c.headerKeys, key)
	}
	sort.Strings(c.headerKeys)

	raw := c.buildContent()
	end := max(len(strings.Split(raw, "\n"))-1, 0)
	c.cursor = min(max(c.cursor, 0), end)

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
func (c *ResponseChrome) CursorBounds() (int, int) {
	end := max(len(strings.Split(c.buildContent(), "\n"))-1, 0)
	return 0, end
}

// MoveCursor moves the scroll cursor by delta.
func (c *ResponseChrome) MoveCursor(delta int) {
	start, end := c.CursorBounds()
	c.SetCursor(min(max(c.cursor+delta, start), end))
}

// SetCursor clamps and selects a content line.
func (c *ResponseChrome) SetCursor(cursor int) {
	start, end := c.CursorBounds()
	c.cursor = min(max(cursor, start), end)
	c.Sync(c.data)
	c.scrollToCursor()
}

// Reset clears transient state for a newly opened response.
func (c *ResponseChrome) Reset() {
	c.tab = 0
	c.cursor = 0
	c.content = ""
	c.headerKeys = nil
	c.vp.SetContent("")
	c.vp.GotoTop()
}

// View draws the cached response chrome.
func (c *ResponseChrome) View() string {
	tabs := RenderTabs([]string{"body", "headers", "cookies"}, c.tab, c.focused)
	line := tabs + "  " + c.status()
	body := line + "\n" + c.vp.View()
	return RenderPanel("Response", body, c.focused, c.active, c.width, c.height)
}

func (c *ResponseChrome) applySize() {
	width := PanelContentWidth(c.width)
	if c.active {
		width = max(width-1, 1)
	}
	c.vp.Width = width
	c.vp.Height = max(PanelContentHeight(c.height)-2, 1)
}

func (c *ResponseChrome) scrollToCursor() {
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

func (c *ResponseChrome) status() string {
	if c.data.Running {
		return "Running..."
	}
	if c.data.Err != nil {
		return "Error"
	}
	if c.data.Status == "" {
		return "No response"
	}
	status := c.data.Status
	if c.data.Duration != "" {
		status += " · " + c.data.Duration
	}
	return status
}

func (c *ResponseChrome) buildContent() string {
	if c.data.Running {
		return "Running..."
	}
	if c.data.Err != nil {
		return "Error: " + c.data.Err.Error()
	}
	if c.data.Status == "" && c.data.StatusCode == 0 {
		return "No response yet."
	}

	switch c.tab {
	case 1:
		if len(c.headerKeys) == 0 {
			return "(no headers)"
		}
		keyStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("12")).Bold(true)
		var b strings.Builder
		for _, key := range c.headerKeys {
			for _, value := range c.data.Headers.Values(key) {
				b.WriteString(keyStyle.Render(key) + ": " + value + "\n")
			}
		}
		return strings.TrimRight(b.String(), "\n")
	case 2:
		if len(c.data.Cookies) == 0 {
			return "(no cookies)"
		}
		keyStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("12")).Bold(true)
		var b strings.Builder
		for _, cookie := range c.data.Cookies {
			b.WriteString(keyStyle.Render(cookie.Name) + ": " + cookie.Value + "\n")
		}
		return strings.TrimRight(b.String(), "\n")
	}

	if c.data.Body == "" {
		return "(empty body)"
	}
	contentType := ""
	if c.data.Headers != nil {
		contentType = c.data.Headers.Get("Content-Type")
	}
	body := c.data.Body
	if isJSONContentType(contentType) || (contentType == "" && looksLikeJSON(body)) {
		if formatted, err := prettyJSON(body); err == nil {
			body = formatted
		}
	}
	return ui.Highlight(body, contentType)
}

func isJSONContentType(ct string) bool {
	ct = strings.ToLower(strings.TrimSpace(ct))
	return strings.Contains(ct, "application/json") || strings.Contains(ct, "+json")
}

func looksLikeJSON(s string) bool {
	s = strings.TrimSpace(s)
	return (strings.HasPrefix(s, "{") && strings.HasSuffix(s, "}")) || (strings.HasPrefix(s, "[") && strings.HasSuffix(s, "]"))
}

func prettyJSON(s string) (string, error) {
	var buf bytes.Buffer
	if err := json.Indent(&buf, []byte(s), "", "  "); err != nil {
		return "", err
	}
	return buf.String(), nil
}
