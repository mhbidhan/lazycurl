package chrome

import (
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mhbidhan/lazycurl/store"
	"github.com/mhbidhan/lazycurl/theme"
	"github.com/mhbidhan/lazycurl/ui"
)

const (
	envListHeaderLines = 2
	envListRowLines    = 2
	envListVisibleRows = 4
	envListMinHeight   = envListHeaderLines + envListVisibleRows*envListRowLines
)

type environmentList struct {
	vp     viewport.Model
	rows   []store.Environment
	active *uint
	cursor int
	gap    bool
}

func newEnvironmentList(w, h int) *environmentList {
	vp := viewport.New(w, h)
	vp.MouseWheelEnabled = true
	l := &environmentList{vp: vp}
	l.SetSize(max(w, 40), max(h, envListMinHeight))
	return l
}

func (l *environmentList) setRows(rows []store.Environment, active *uint) {
	l.rows = rows
	l.active = active
	if l.cursor > len(l.rows) { // index 0 is (none)
		l.cursor = len(l.rows)
	}
	if l.cursor < 0 {
		l.cursor = 0
	}
}

func (l *environmentList) count() int { return len(l.rows) + 1 }

func (l *environmentList) moveDown() {
	if l.count() == 0 {
		return
	}
	l.cursor = (l.cursor + 1) % l.count()
	l.syncView()
}

func (l *environmentList) moveUp() {
	if l.count() == 0 {
		return
	}
	l.cursor = (l.cursor - 1 + l.count()) % l.count()
	l.syncView()
}

func (l *environmentList) currentEnvironment() (*store.Environment, bool) {
	if l.cursor <= 0 || l.cursor-1 >= len(l.rows) {
		return nil, false
	}
	env := l.rows[l.cursor-1]
	return &env, true
}

func (l *environmentList) isNoneSelected() bool { return l.cursor == 0 }

func (l *environmentList) rowY(i int) int { return i * envListRowLines }

func (l *environmentList) scrollToCursor() {
	y := l.rowY(l.cursor)
	if y < l.vp.YOffset {
		l.vp.SetYOffset(y)
		return
	}
	if y >= l.vp.YOffset+l.vp.Height {
		l.vp.SetYOffset(y - l.vp.Height + envListRowLines)
	}
}

func (l *environmentList) refresh() { l.vp.SetContent(l.renderRows()) }

func (l *environmentList) syncView() {
	l.refresh()
	l.scrollToCursor()
}

func (l *environmentList) header() string {
	return lipgloss.NewStyle().
		Foreground(lipgloss.Color(theme.Heading)).
		Align(lipgloss.Center, lipgloss.Center).
		Render("Environments")
}

func (l *environmentList) renderRows() string {
	items := make([]string, 0, l.count())
	normal := lipgloss.NewStyle().Padding(0, 1)
	selected := lipgloss.NewStyle().Padding(0, 1).Background(lipgloss.Color(theme.Primary)).Foreground(lipgloss.Color(theme.OnPrimary))
	for i := 0; i < l.count(); i++ {
		label := "(none)"
		active := l.active == nil
		if i > 0 {
			env := l.rows[i-1]
			label = env.Name
			active = l.active != nil && *l.active == env.ID
		}
		if active {
			label = "* " + label
		} else {
			label = "  " + label
		}
		style := normal
		if i == l.cursor {
			style = selected
		}
		row := style.Render(label)
		if i == l.count()-1 {
			row += "\n"
		}
		items = append(items, row)
	}
	return lipgloss.NewStyle().Align(lipgloss.Left).Render(strings.Join(items, strings.Repeat("\n", envListRowLines)))
}

func (l *environmentList) update(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	l.vp, cmd = l.vp.Update(msg)
	return cmd
}

func (l *environmentList) view() string {
	parts := []string{l.header()}
	if l.gap {
		parts = append(parts, ui.GapVertical(1))
	}
	return lipgloss.JoinVertical(lipgloss.Top, append(parts, l.vp.View())...)
}

func (l *environmentList) SetSize(w, h int) {
	l.vp.Width = w
	l.vp.Height = max(h-envListHeaderLines, 1)
	l.gap = h >= l.vp.Height+envListHeaderLines
}
