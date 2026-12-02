package chrome

// MethodChrome owns the method value and its compact panel.
type MethodChrome struct {
	value   string
	focused bool
	active  bool
	width   int
	height  int
}

// NewMethodChrome builds an empty method panel.
func NewMethodChrome() *MethodChrome {
	return &MethodChrome{}
}

// Value returns the current method.
func (c *MethodChrome) Value() string { return c.value }

// SetValue replaces the current method.
func (c *MethodChrome) SetValue(v string) { c.value = v }

// SetFocus updates border and scroll-mode state.
func (c *MethodChrome) SetFocus(focused, active bool) {
	c.focused, c.active = focused, active
}

// SetSize assigns the panel rectangle.
func (c *MethodChrome) SetSize(w, h int) {
	c.width, c.height = max(w, 1), max(h, 1)
}

// View draws the method panel.
func (c *MethodChrome) View() string {
	return RenderPanel("Method", c.value, c.focused, c.active, c.width, c.height)
}
