package chrome

import (
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/mhbidhan/lazycurl/ui"
)

// URLChrome owns the URL input, its edit state and its panel.
type URLChrome struct {
	input   textinput.Model
	value   string
	focused bool
	active  bool
	editing bool
	width   int
	height  int
}

// NewURLChrome builds an empty URL panel.
func NewURLChrome() *URLChrome {
	input := textinput.New()
	input.Placeholder = "https://example.com"
	return &URLChrome{input: input}
}

// SetValue replaces the URL when the chrome is not editing.
func (c *URLChrome) SetValue(v string) {
	c.value = v
	if !c.editing {
		c.input.SetValue(v)
		c.input.CursorEnd()
	}
}

// Value returns the edit buffer while editing, otherwise the stored URL.
func (c *URLChrome) Value() string {
	if c.editing {
		return c.input.Value()
	}
	return c.value
}

// BeginEdit starts inline URL editing.
func (c *URLChrome) BeginEdit() {
	c.editing = true
	c.input.SetValue(c.value)
	c.input.CursorEnd()
	c.input.Focus()
}

// EndEdit commits the edit buffer and leaves edit mode.
func (c *URLChrome) EndEdit() {
	c.value = c.input.Value()
	c.editing = false
	c.input.Blur()
}

// Editing reports whether the URL is being edited inline.
func (c *URLChrome) Editing() bool { return c.editing }

// SetFocus updates border and scroll-mode state.
func (c *URLChrome) SetFocus(focused, active bool) {
	c.focused, c.active = focused, active
}

// SetSize assigns the panel rectangle and fits the input.
func (c *URLChrome) SetSize(w, h int) {
	c.width, c.height = max(w, 1), max(h, 1)
	c.input.Width = PanelContentWidth(c.width)
}

// Update forwards input messages while editing.
func (c *URLChrome) Update(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	c.input, cmd = c.input.Update(msg)
	c.value = c.input.Value()
	return cmd
}

// View draws the URL panel.
func (c *URLChrome) View() string {
	value := c.value
	if c.editing {
		value = c.input.View()
	} else {
		value = ui.HighlightVars(value)
	}
	return RenderPanel("URL", value, c.focused, c.active, c.width, c.height)
}
