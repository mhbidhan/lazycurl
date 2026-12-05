package screen

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/mhbidhan/lazycurl/store"
)

func (s *RequestScreen) enterEdit(field string) {
	s.mode = modeEdit
	s.editField = field
	if field == "url" {
		s.urlChrome.SetValue(s.effective("url"))
		s.urlChrome.BeginEdit()
	}
}

func (s *RequestScreen) exitEdit() {
	if s.editField == "url" {
		s.urlChrome.EndEdit()
		s.temp["url"] = s.urlChrome.Value()
	}
	s.mode = modeNormal
	s.editField = ""
	s.syncChromes()
}

func (s *RequestScreen) startExternalEditor(field string) tea.Cmd {
	path, err := s.editorTempFile(field)
	if err != nil {
		s.message = "Editor failed"
		return nil
	}

	editor := strings.TrimSpace(os.Getenv("EDITOR"))
	if editor == "" {
		editor = "vi"
	}
	args := strings.Fields(editor)
	args = append(args, path)
	cmd := exec.Command(args[0], args[1:]...)
	return tea.ExecProcess(cmd, func(err error) tea.Msg {
		return EditorFinishedMsg{Field: field, Path: path, Err: err}
	})
}

// editorTempFile writes the current field value to a private temp file and
// returns its path. Headers and query params use JSON editor syntax.
func (s *RequestScreen) editorTempFile(field string) (string, error) {
	var text string
	ext := ".txt"
	switch field {
	case "headers", "query":
		text = headerParamEditorJSON(s.effectiveRows(field), field)
		ext = ".json"
	case "body":
		text = s.effective(field)
		switch s.effective("bodyRawType") {
		case "json":
			ext = ".json"
		case "html":
			ext = ".html"
		default:
			ext = ".txt"
		}
	case "preScript", "postScript":
		text = s.effective(field)
		ext = ".js"
	default:
		text = s.effective(field)
	}
	f, err := os.CreateTemp("", "lazycurl-*"+ext)
	if err != nil {
		return "", err
	}
	path := f.Name()
	if err := f.Chmod(0600); err != nil {
		f.Close()
		os.Remove(path)
		return "", err
	}
	if _, err := f.WriteString(text); err != nil {
		f.Close()
		os.Remove(path)
		return "", err
	}
	if err := f.Close(); err != nil {
		os.Remove(path)
		return "", err
	}
	return path, nil
}

func (s *RequestScreen) effectiveRows(field string) []store.KeyValueField {
	rows, _ := store.ParseKeyValueFields(s.effective(field))
	return rows
}

// headerParamEditorJSON returns a lossless JSON prefill. Simple unique
// string-only rows use an object; duplicates, disabled rows, and metadata use
// the internal array format. Empty fields use a commented skeleton.
func headerParamEditorJSON(rows []store.KeyValueField, field string) string {
	if len(rows) == 0 {
		label := "headers"
		if field == "query" {
			label = "params"
		}
		return "// Add " + label + " as json\n{\n  // cursor here\n}\n"
	}

	keyCounts := make(map[string]int)
	for _, row := range rows {
		keyCounts[row.Key]++
	}
	useArray := false
	simple := make(map[string]any, len(rows))
	for _, row := range rows {
		if !row.Enabled || (row.Type != "" && row.Type != "text") || keyCounts[row.Key] > 1 {
			useArray = true
			break
		}
		simple[row.Key] = row.Value
	}
	var value any = simple
	if useArray {
		value = rows
	}
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return "{}"
	}
	return string(data) + "\n"
}

// parseHeaderParamJSON parses the JSON-only editor buffer. Full-line // comments
// are stripped before parsing. Values may be strings, string arrays, or
// normalized key/value rows.
func parseHeaderParamJSON(raw string) ([]store.KeyValueField, error) {
	stripped := stripFullLineComments(raw)
	var value any
	if err := json.Unmarshal([]byte(strings.TrimSpace(stripped)), &value); err != nil {
		return nil, err
	}
	switch v := value.(type) {
	case []any:
		data, err := json.Marshal(v)
		if err != nil {
			return nil, err
		}
		var rows []store.KeyValueField
		if err := json.Unmarshal(data, &rows); err != nil {
			return nil, err
		}
		for i := range rows {
			if rows[i].Type == "" {
				rows[i].Type = "text"
			}
		}
		return rows, nil
	case map[string]any:
		keys := make([]string, 0, len(v))
		for key := range v {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		rows := make([]store.KeyValueField, 0, len(keys))
		for _, key := range keys {
			switch values := v[key].(type) {
			case string:
				rows = append(rows, store.KeyValueField{Key: key, Value: values, Type: "text", Enabled: true})
			case []any:
				for _, item := range values {
					value, ok := item.(string)
					if !ok {
						return nil, fmt.Errorf("value for %q must be a string or string array", key)
					}
					rows = append(rows, store.KeyValueField{Key: key, Value: value, Type: "text", Enabled: true})
				}
			default:
				return nil, fmt.Errorf("value for %q must be a string or string array", key)
			}
		}
		return rows, nil
	default:
		return nil, fmt.Errorf("JSON must be an object or array")
	}
}

func stripFullLineComments(raw string) string {
	lines := strings.Split(raw, "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "//") {
			continue
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}
