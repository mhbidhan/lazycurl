package chrome

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/mhbidhan/lazycurl/theme"
)

// RenderTabs renders a tab row with active/inactive styling.
func RenderTabs(names []string, active int, focused bool) string {
	views := make([]string, len(names))
	for i, name := range names {
		style := lipgloss.NewStyle().Padding(0, 1)
		if i == active {
			style = style.Background(lipgloss.Color(theme.Primary)).
				Foreground(lipgloss.Color(theme.OnPrimary))
		} else if focused {
			style = style.Foreground(lipgloss.Color(theme.Accent))
		}
		views[i] = style.Render(name)
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, views...)
}

// CycleTab advances a tab index by delta within count tabs.
func CycleTab(current, delta, count int) int {
	if count <= 0 {
		return current
	}
	current += delta
	for current < 0 {
		current += count
	}
	for current >= count {
		current -= count
	}
	return current
}
