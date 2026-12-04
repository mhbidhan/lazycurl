package chrome

import (
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/mhbidhan/lazycurl/ui"
)

// CurlExportPopup shows a generated curl command read-only and copies it.
type CurlExportPopup struct {
	vp        viewport.Model
	text      string
	status    string
	width     int
	height    int
	copy      key.Binding
	cancel    key.Binding
	clipboard func(string) error
}

// NewCurlExportPopup builds a read-only export popup. A nil clipboard uses
// ui.CopyToClipboard; tests can inject a fake.
func NewCurlExportPopup(text string, w, h int, clipboard func(string) error) *CurlExportPopup {
	if clipboard == nil {
		clipboard = ui.CopyToClipboard
	}
	p := &CurlExportPopup{
		vp:        viewport.New(max(w, 1), max(h, 1)),
		text:      text,
		copy:      key.NewBinding(key.WithKeys("y"), key.WithHelp("y", "copy")),
		cancel:    key.NewBinding(key.WithKeys("esc", "ctrl+c"), key.WithHelp("esc/ctrl+c", "close")),
		clipboard: clipboard,
	}
	p.vp.SetContent(text)
	p.SetSize(w, h)
	return p
}

func (p *CurlExportPopup) Init() tea.Cmd { return nil }

func (p *CurlExportPopup) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if keyMsg, ok := msg.(tea.KeyMsg); ok {
		if key.Matches(keyMsg, p.cancel) {
			return p, func() tea.Msg { return DismissPopup{} }
		}
		if key.Matches(keyMsg, p.copy) {
			if err := p.clipboard(p.text); err != nil {
				p.status = "Clipboard unavailable"
			} else {
				p.status = "Copied"
			}
			return p, nil
		}
	}
	var cmd tea.Cmd
	p.vp, cmd = p.vp.Update(msg)
	return p, cmd
}

func (p *CurlExportPopup) SetSize(w, h int) {
	p.width, p.height = max(w, 1), max(h, 1)
	p.vp.Width = max(w-2, 1)
	p.vp.Height = max(h-4, 1)
}

func (p *CurlExportPopup) OnOpen() { p.status = "" }

func (p *CurlExportPopup) View() string {
	content := p.vp.View()
	if p.status != "" {
		content += "\n" + p.status
	}
	return ui.PopupBox(content)
}
