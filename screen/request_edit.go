package screen

import (
	"os"
	"os/exec"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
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
// returns its path. It is separate from startExternalEditor so tests can check
// permissions and contents without spawning an editor.
func (s *RequestScreen) editorTempFile(field string) (string, error) {
	text := s.effective(field)
	ext := ".txt"
	if field == "body" {
		switch s.effective("bodyRawType") {
		case "json":
			ext = ".json"
		case "html":
			ext = ".html"
		default:
			ext = ".txt"
		}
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
