package chrome

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/mhbidhan/lazycurl/store"
)

// RenderKeyValueLines renders read-only key/value rows with response-style key
// coloring. Order is preserved; disabled rows are marked and dimmed.
func RenderKeyValueLines(rows []store.KeyValueField, empty string) string {
	if len(rows) == 0 {
		if empty == "" {
			empty = "(no rows)"
		}
		return empty
	}
	keyStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("12")).Bold(true)
	valueStyle := lipgloss.NewStyle()
	disabledStyle := lipgloss.NewStyle().Faint(true)
	var b strings.Builder
	for _, row := range rows {
		line := keyStyle.Render(row.Key) + ": " + row.Value
		if !row.Enabled {
			line += " (disabled)"
			line = disabledStyle.Render(line)
		} else {
			line = keyStyle.Render(row.Key) + ": " + valueStyle.Render(row.Value)
		}
		b.WriteString(line)
		b.WriteByte('\n')
	}
	return strings.TrimRight(b.String(), "\n")
}
