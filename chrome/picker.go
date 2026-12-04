package chrome

import (
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mhbidhan/lazycurl/theme"
)

// PickerSelectedMsg is emitted when a picker option is chosen.
type PickerSelectedMsg struct {
	Value string
}

// Picker is a simple popup list.
type Picker struct {
	title   string
	options []string
	cursor  int
	width   int
	height  int
}

// NewPicker builds a picker popup.
func NewPicker(title string, options []string) *Picker {
	return &Picker{title: title, options: append([]string(nil), options...)}
}

func (p *Picker) Init() tea.Cmd { return nil }

func (p *Picker) SetSize(w, h int) {
	p.width, p.height = max(w, 1), max(h, 1)
}

func (p *Picker) OnOpen() { p.cursor = 0 }

func (p *Picker) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	keyMsg, ok := msg.(tea.KeyMsg)
	if !ok {
		return p, nil
	}
	switch {
	case key.Matches(keyMsg, key.NewBinding(key.WithKeys("j", "down"))):
		if p.cursor < len(p.options)-1 {
			p.cursor++
		}
	case key.Matches(keyMsg, key.NewBinding(key.WithKeys("k", "up"))):
		if p.cursor > 0 {
			p.cursor--
		}
	case key.Matches(keyMsg, key.NewBinding(key.WithKeys("enter", "ctrl+j"))):
		value := p.options[p.cursor]
		return p, func() tea.Msg { return PickerSelectedMsg{Value: value} }
	case key.Matches(keyMsg, key.NewBinding(key.WithKeys("esc", "ctrl+c"))):
		return p, func() tea.Msg { return DismissPopup{} }
	}
	return p, nil
}

func (p *Picker) View() string {
	lines := []string{p.title}
	for i, opt := range p.options {
		line := opt
		if i == p.cursor {
			line = lipgloss.NewStyle().
				Background(lipgloss.Color(theme.Primary)).
				Foreground(lipgloss.Color(theme.OnPrimary)).
				Render(line)
		}
		lines = append(lines, line)
	}
	return lipgloss.NewStyle().Width(p.width).Height(p.height).Render(lipgloss.JoinVertical(lipgloss.Left, lines...))
}
