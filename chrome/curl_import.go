package chrome

import (
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textarea"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/mhbidhan/lazycurl/curl"
	"github.com/mhbidhan/lazycurl/ui"
)

// CurlImportPopup is a global multiline curl command editor.
type CurlImportPopup struct {
	input  textarea.Model
	err    string
	width  int
	height int
	submit key.Binding
	cancel key.Binding
}

// NewCurlImportPopup builds an empty multiline import popup.
func NewCurlImportPopup(w, h int) *CurlImportPopup {
	input := textarea.New()
	input.Placeholder = "Paste curl command..."
	input.Focus()
	p := &CurlImportPopup{
		input:  input,
		submit: key.NewBinding(key.WithKeys("ctrl+enter"), key.WithHelp("ctrl+enter", "import")),
		cancel: key.NewBinding(key.WithKeys("esc", "ctrl+c"), key.WithHelp("esc/ctrl+c", "cancel")),
	}
	p.SetSize(w, h)
	return p
}

func (p *CurlImportPopup) Init() tea.Cmd { return textarea.Blink }

func (p *CurlImportPopup) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if keyMsg, ok := msg.(tea.KeyMsg); ok {
		if key.Matches(keyMsg, p.cancel) {
			return p, func() tea.Msg { return DismissPopup{} }
		}
		if isCtrlEnter(keyMsg) {
			req, err := curl.Parse(p.input.Value())
			if err != nil {
				p.err = err.Error()
				return p, nil
			}
			p.err = ""
			return p, func() tea.Msg { return CurlImportedMsg{Request: req} }
		}
	}
	var cmd tea.Cmd
	p.input, cmd = p.input.Update(msg)
	return p, cmd
}

func (p *CurlImportPopup) SetSize(w, h int) {
	p.width, p.height = max(w, 1), max(h, 1)
	p.input.SetWidth(max(w-2, 1))
	p.input.SetHeight(max(h-4, 1))
}

func isCtrlEnter(msg tea.KeyMsg) bool {
	return msg.String() == "ctrl+enter" || msg.Type == tea.KeyCtrlJ
}

func (p *CurlImportPopup) OnOpen() {
	p.input.SetValue("")
	p.input.Focus()
	p.err = ""
}

func (p *CurlImportPopup) View() string {
	content := p.input.View()
	if p.err != "" {
		content += "\nerror: " + p.err
	}
	content += "\nctrl+enter import • esc/ctrl+c cancel"
	return ui.PopupBox(content)
}
