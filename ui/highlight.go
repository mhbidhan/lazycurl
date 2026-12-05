package ui

import (
	"bytes"
	"strings"

	"github.com/alecthomas/chroma/quick"
)

// Highlight applies basic syntax highlighting to body based on contentType,
// with a body-prefix fallback. It returns the original body when highlighting
// fails or is unavailable.
func Highlight(body, contentType string) string {
	lexerName := ""
	lower := strings.ToLower(contentType)
	switch {
	case strings.Contains(lower, "json"):
		lexerName = "json"
	case strings.Contains(lower, "xml"):
		lexerName = "xml"
	case strings.Contains(lower, "html"):
		lexerName = "html"
	case strings.Contains(lower, "javascript"), strings.Contains(lower, "ecmascript"):
		lexerName = "javascript"
	default:
		trimmed := strings.TrimSpace(body)
		if strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "[") {
			lexerName = "json"
		} else if strings.HasPrefix(trimmed, "<") {
			if strings.Contains(strings.ToLower(trimmed), "<html") {
				lexerName = "html"
			} else {
				lexerName = "xml"
			}
		}
	}
	var buf bytes.Buffer
	if err := quick.Highlight(&buf, body, lexerName, "terminal256", "monokai"); err != nil {
		return body
	}
	if buf.Len() == 0 {
		return body
	}
	return buf.String()
}
