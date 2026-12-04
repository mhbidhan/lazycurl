package chrome

import (
	"strings"
	"testing"
)

func TestNamePromptMultilineLabelPutsInputOnNewLine(t *testing.T) {
	const prompt = "New node name: \n"
	p := NewNamePromptPopup(prompt, "")
	p.SetSize(30, 8)
	p.OnOpen()
	p.Update(keyMsg("x"))

	view := p.View()
	label := strings.Index(view, "New node name:")
	input := strings.LastIndex(view, "x")
	if label < 0 || input < 0 || input < label {
		t.Fatalf("multiline prompt/input ordering is wrong:\n%s", view)
	}
	if p.input.Prompt != prompt {
		t.Fatalf("multiline prompt was not preserved: prompt=%q", p.input.Prompt)
	}
	if p.input.Width != 29 {
		t.Fatalf("input width = %d, want full content width 29", p.input.Width)
	}
}
