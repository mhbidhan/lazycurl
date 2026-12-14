package ui

import (
	"strings"
	"unicode"

	"github.com/charmbracelet/lipgloss"
	"github.com/mhbidhan/lazycurl/theme"
)

// HighlightVars styles every valid {{name}} placeholder in s with the accent
// colour. Invalid or malformed tokens are left untouched. Only ANSI styling is
// added; the visible text is unchanged.
func HighlightVars(s string) string {
	if !strings.Contains(s, "{{") {
		return s
	}

	style := lipgloss.NewStyle().Foreground(lipgloss.Color(theme.Accent))

	var out strings.Builder
	for i := 0; i < len(s); {
		start := strings.Index(s[i:], "{{")
		if start < 0 {
			out.WriteString(s[i:])
			break
		}
		start += i
		endRel := strings.Index(s[start+2:], "}}")
		if endRel < 0 {
			out.WriteString(s[i:])
			break
		}
		end := start + 2 + endRel
		token := s[start : end+2]
		if validVarName(strings.TrimSpace(s[start+2 : end])) {
			out.WriteString(s[i:start])
			out.WriteString(style.Render(token))
		} else {
			out.WriteString(s[i : end+2])
		}
		i = end + 2
	}
	return out.String()
}

// validVarName mirrors variable.validName: letters, digits, underscore, dash
// and dot, at least one character.
func validVarName(name string) bool {
	if name == "" {
		return false
	}
	for _, r := range name {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' && r != '-' && r != '.' {
			return false
		}
	}
	return true
}
