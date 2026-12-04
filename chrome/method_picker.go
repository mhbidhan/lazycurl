package chrome

import (
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mhbidhan/lazycurl/theme"
)

// MethodPicker is a popup that selects an HTTP method.
type MethodPicker struct {
	methods []string
	cursor  int
	width   int
	height  int
}

// NewMethodPicker builds the picker with the standard methods.
func NewMethodPicker() *MethodPicker {
	return &MethodPicker{
		methods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"},
	}
}

func (p *MethodPicker) Init() tea.Cmd { return nil }

func (p *MethodPicker) SetSize(w, h int) {
	p.width, p.height = max(w, 1), max(h, 1)
}

func (p *MethodPicker) OnOpen() {
	p.cursor = 0
}

func (p *MethodPicker) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	keyMsg, ok := msg.(tea.KeyMsg)
	if !ok {
		return p, nil
	}
	switch {
	case key.Matches(keyMsg, key.NewBinding(key.WithKeys("j", "down"))):
		if p.cursor < len(p.methods)-1 {
			p.cursor++
		}
	case key.Matches(keyMsg, key.NewBinding(key.WithKeys("k", "up"))):
		if p.cursor > 0 {
			p.cursor--
		}
	case key.Matches(keyMsg, key.NewBinding(key.WithKeys("enter", "ctrl+j"))):
		method := p.methods[p.cursor]
		return p, func() tea.Msg { return MethodSelectedMsg{Method: method} }
	case key.Matches(keyMsg, key.NewBinding(key.WithKeys("esc", "ctrl+c"))):
		return p, func() tea.Msg { return DismissPopup{} }
	}
	return p, nil
}

func (p *MethodPicker) View() string {
	lines := make([]string, 0, len(p.methods))
	for i, m := range p.methods {
		line := m
		if i == p.cursor {
			line = lipgloss.NewStyle().
				Background(lipgloss.Color(theme.Primary)).
				Foreground(lipgloss.Color(theme.OnPrimary)).
				Render(line)
		}
		lines = append(lines, line)
	}
	content := lipgloss.JoinVertical(lipgloss.Left, lines...)
	return lipgloss.NewStyle().Width(p.width).Height(p.height).Render(content)
}
