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
		s.urlInput.SetValue(s.effective("url"))
		s.urlInput.Focus()
	}
}

func (s *RequestScreen) exitEdit() {
	s.mode = modeNormal
	s.editField = ""
	s.urlInput.Blur()
}

func (s *RequestScreen) startExternalEditor(field string) tea.Cmd {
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
		s.message = "Editor failed"
		return nil
	}
	path := f.Name()
	if err := f.Chmod(0600); err != nil {
		f.Close()
		os.Remove(path)
		s.message = "Editor failed"
		return nil
	}
	if _, err := f.WriteString(text); err != nil {
		f.Close()
		os.Remove(path)
		s.message = "Editor failed"
		return nil
	}
	f.Close()

	s.editorPath = path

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
