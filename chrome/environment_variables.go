package chrome

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/mhbidhan/lazycurl/store"
)

type environmentEditorFinishedMsg struct {
	EnvID uint
	Path  string
	Err   error
}

func (p *EnvironmentPopup) openEditVariables() tea.Cmd {
	env, ok := p.list.currentEnvironment()
	if !ok {
		return nil
	}
	text, err := environmentEditorPrefill(env.Variables)
	if err != nil {
		return p.report(err)
	}
	f, err := os.CreateTemp("", "lazycurl-env-*.json")
	if err != nil {
		return p.report(err)
	}
	path := f.Name()
	if err := f.Chmod(0o600); err != nil {
		f.Close()
		os.Remove(path)
		return p.report(err)
	}
	if _, err := f.WriteString(text); err != nil {
		f.Close()
		os.Remove(path)
		return p.report(err)
	}
	if err := f.Close(); err != nil {
		os.Remove(path)
		return p.report(err)
	}

	editor := strings.TrimSpace(os.Getenv("EDITOR"))
	if editor == "" {
		editor = "vi"
	}
	args := strings.Fields(editor)
	args = append(args, path)
	cmd := exec.Command(args[0], args[1:]...)
	envID := env.ID
	p.state = envStateEdit
	p.target = env
	return tea.ExecProcess(cmd, func(err error) tea.Msg {
		return environmentEditorFinishedMsg{EnvID: envID, Path: path, Err: err}
	})
}

func (p *EnvironmentPopup) updateVariables(msg tea.Msg) tea.Cmd {
	ev, ok := msg.(environmentEditorFinishedMsg)
	if !ok {
		return p.pm.Update(msg)
	}
	p.state = envStateList
	defer func() { p.target = nil }()

	if ev.Err != nil {
		os.Remove(ev.Path)
		return p.report(errors.New("editor failed"))
	}
	data, err := os.ReadFile(ev.Path)
	os.Remove(ev.Path)
	if err != nil {
		return p.report(err)
	}

	vars, err := parseStrictVariableObject(string(data))
	if err != nil {
		return p.report(fmt.Errorf("invalid JSON: %w", err))
	}
	env, err := p.store.GetEnvironment(ev.EnvID)
	if err != nil {
		return p.report(err)
	}
	env.Variables = store.MarshalVariables(vars)
	if err := p.store.SaveEnvironment(env); err != nil {
		return p.report(err)
	}
	if err := p.reload(); err != nil {
		return p.report(err)
	}
	return nil
}

func environmentEditorPrefill(raw string) (string, error) {
	vars, err := store.ParseVariables(raw)
	if err != nil {
		return "", err
	}
	obj := make(map[string]string, len(vars))
	for _, v := range vars {
		obj[v.Key] = v.Value
	}
	data, err := json.MarshalIndent(obj, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data) + "\n", nil
}

func parseStrictVariableObject(raw string) ([]store.EnvironmentVariable, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, errors.New("variables must be a JSON object")
	}
	dec := json.NewDecoder(strings.NewReader(trimmed))
	dec.UseNumber()
	var value any
	if err := dec.Decode(&value); err != nil {
		return nil, err
	}
	var trailing any
	if err := dec.Decode(&trailing); !errors.Is(err, io.EOF) {
		if err == nil {
			return nil, errors.New("unexpected trailing JSON")
		}
		return nil, err
	}
	if _, ok := value.(map[string]any); !ok {
		return nil, errors.New("variables must be a JSON object")
	}
	return store.ParseVariables(trimmed)
}
