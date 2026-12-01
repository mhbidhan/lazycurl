package ui

import (
	"errors"
	"os/exec"
	"strings"
)

// CopyToClipboard copies text to the system clipboard using an available tool.
func CopyToClipboard(text string) error {
	for _, spec := range []struct {
		name string
		args []string
	}{
		{"wl-copy", nil},
		{"xclip", []string{"-selection", "clipboard"}},
		{"xsel", []string{"--clipboard", "--input"}},
		{"pbcopy", nil},
	} {
		path, err := exec.LookPath(spec.name)
		if err != nil {
			continue
		}
		cmd := exec.Command(path, spec.args...)
		cmd.Stdin = strings.NewReader(text)
		return cmd.Run()
	}
	return errors.New("no clipboard tool")
}
