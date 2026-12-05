package chrome

import (
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/mhbidhan/lazycurl/keybind"
	"github.com/mhbidhan/lazycurl/ui"
)

const scriptHelpText = `// lz script quick reference

// Pre-request (lz.req is mutable)
  lz.req.method = "POST";
  lz.req.url = "https://api.example.com/users";
  lz.req.headers.push({
    key: "Authorization",
    value: "Bearer " + lz.env.get("token"),
    enabled: true,
    type: "text",
  });
  lz.req.body = JSON.stringify({ name: "Ada" });
  console.log("req", lz.req.method, lz.req.url);

// Post-request (lz.res is mutable)
  console.log("status", lz.res.statusCode, lz.res.status);
  console.log("body", lz.res.body);
  lz.res.body = JSON.stringify({ wrapped: JSON.parse(lz.res.body) });

// Environment (lz.env)
  lz.env.get("token");
  lz.env.set("token", "abc");
  lz.env.unset("token");
  lz.env.all();
  lz.env.baseUrl = "https://api.example.com";
  console.log(lz.env.baseUrl);

// Notes
//   - pre runs before HTTP; failure aborts request
//   - post runs after HTTP; failure keeps response
//   - env writes persist only on success
//   - use console.log(...) to see output
`

// ScriptHelpPopup shows scripting examples.
type ScriptHelpPopup struct {
	vp       viewport.Model
	keybinds *keybind.HelpPopupKeys
}

func highlightScriptHelp(text string) string {
	lines := strings.Split(text, "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(line, "  ") && trimmed != "" && !strings.HasPrefix(trimmed, "-") {
			out = append(out, ui.Highlight(line, "application/javascript"))
			continue
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

// NewScriptHelpPopup builds a popup with scripting examples.
func NewScriptHelpPopup(w, h int) *ScriptHelpPopup {
	vp := viewport.New(max(w, 1), max(h, 1))
	vp.MouseWheelEnabled = true
	vp.SetContent(highlightScriptHelp(scriptHelpText))
	return &ScriptHelpPopup{vp: vp, keybinds: keybind.NewHelpPopupKeys()}
}

func (h *ScriptHelpPopup) Init() tea.Cmd { return nil }

func (h *ScriptHelpPopup) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if keyMsg, ok := msg.(tea.KeyMsg); ok {
		switch {
		case key.Matches(keyMsg, h.keybinds.Escape):
			return h, func() tea.Msg { return DismissPopup{} }
		}
	}
	var cmd tea.Cmd
	h.vp, cmd = h.vp.Update(msg)
	return h, cmd
}

func (h *ScriptHelpPopup) SetSize(w, height int) {
	h.vp.Width = max(w, 1)
	h.vp.Height = max(height, 1)
}

func (h *ScriptHelpPopup) View() string { return ui.PopupBox(h.vp.View()) }
