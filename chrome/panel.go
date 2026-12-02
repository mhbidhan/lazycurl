package chrome

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	xansi "github.com/charmbracelet/x/ansi"
	"github.com/mhbidhan/lazycurl/theme"
)

const (
	// PanelFrameWidth is the border plus horizontal padding around panel content.
	PanelFrameWidth = 4
	// PanelFrameHeight is the top and bottom border around panel content.
	PanelFrameHeight = 2
)

// PanelContentWidth is how many columns a panel can show inside its frame.
func PanelContentWidth(w int) int {
	return max(w-PanelFrameWidth, 1)
}

// PanelContentHeight is how many rows a panel can show inside its frame.
func PanelContentHeight(h int) int {
	return max(h-PanelFrameHeight, 1)
}

// RenderPanel draws the shared panel frame. Titles normally sit above the body;
// at three rows there is only one content row, so the title moves into the top
// border and the body keeps that row. The active flag is reserved for the
// chrome-owned scroll cursor inside the content.
func RenderPanel(title, body string, focused, active bool, w, h int) string {
	_ = active
	w, h = max(w, 1), max(h, 1)

	borderColor := "240"
	if focused {
		borderColor = theme.Primary
	}

	style := lipgloss.NewStyle().
		Width(max(w-2, 1)).
		Height(max(h-2, 1)).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color(borderColor)).
		Padding(0, 1)

	contentWidth := PanelContentWidth(w)
	title = xansi.Truncate(title, contentWidth, "")

	if h > 3 {
		body = clipPanelBody(body, max(PanelContentHeight(h)-1, 0), contentWidth)
		content := title
		if body != "" {
			content += "\n" + body
		}
		return style.Render(content)
	}

	body = clipPanelBody(body, PanelContentHeight(h), contentWidth)
	rendered := style.Render(body)
	lines := strings.Split(rendered, "\n")
	if len(lines) > 0 {
		lines[0] = panelTopBorder(title, w, borderColor)
	}
	return strings.Join(lines, "\n")
}

func clipPanelBody(body string, rows, width int) string {
	if body == "" || rows <= 0 || width <= 0 {
		return ""
	}
	lines := strings.Split(body, "\n")
	if len(lines) > rows {
		lines = lines[:rows]
	}
	for i, line := range lines {
		lines[i] = xansi.Truncate(line, width, "")
	}
	return strings.Join(lines, "\n")
}

func panelTopBorder(title string, w int, color string) string {
	inner := max(w-2, 0)
	label := "─ " + title + " "
	labelWidth := lipgloss.Width(label)
	if labelWidth > inner {
		title = ""
		label = "─ "
		labelWidth = lipgloss.Width(label)
	}
	fill := max(inner-labelWidth, 0)
	line := "╭" + label + strings.Repeat("─", fill) + "╮"
	return lipgloss.NewStyle().Foreground(lipgloss.Color(color)).Render(line)
}
