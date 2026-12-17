package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const editorCancel = "Cancel"

// startEditorPick is what every "edit" control calls. With several editors
// available it asks which one to use; with one (or none) it just opens it.
func (m Model) startEditorPick() (tea.Model, tea.Cmd) {
	opts := editorChoices()
	if len(opts) <= 1 {
		cmd := ""
		if len(opts) == 1 {
			cmd = opts[0].cmd
		}
		return m, m.openConfigEditor(cmd)
	}
	m.editorOptions = opts
	m.editorFocus = 0
	m.statusMsg = ""
	m.state = StateEditorPick
	return m, nil
}

// pickEditor opens the config in the highlighted editor.
func (m Model) pickEditor() (tea.Model, tea.Cmd) {
	cmd := m.editorOptions[m.editorFocus].cmd
	m.state = StateList
	return m, m.openConfigEditor(cmd)
}

func (m Model) updateEditorPick(msg tea.Msg) (tea.Model, tea.Cmd) {
	km, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	switch km.String() {
	case "up", "k":
		if m.editorFocus > 0 {
			m.editorFocus--
		}
	case "down", "j":
		if m.editorFocus < len(m.editorOptions)-1 {
			m.editorFocus++
		}
	case "enter":
		return m.pickEditor()
	case "esc", "q":
		m.state = StateList
	case "ctrl+c":
		return m, tea.Quit
	}
	return m, nil
}

// visibleEditorRows is how many editors fit on screen at once.
func (m Model) visibleEditorRows() int {
	if m.height <= 0 {
		return len(m.editorOptions)
	}
	return max(1, min(len(m.editorOptions), m.height-11))
}

// editorWindowStart is the index of the first editor shown when the list is
// taller than the screen. Mouse zones are numbered within the window, so the
// hover and click handlers add this back to get the real editor index.
func (m Model) editorWindowStart(total int) int {
	n := m.visibleEditorRows()
	return min(max(m.editorFocus-n+1, 0), max(total-n, 0))
}

func (m Model) drawEditorPick(c *canvas) {
	opts := m.editorOptions
	if len(opts) == 0 { // e.g. rendered in tests before a pick starts
		opts = editorChoices()
	}
	m.editorOptions = opts
	m.header(c, "Edit Config", "")
	c.gap()
	c.add("  " + lipgloss.NewStyle().Foreground(colorPurple).Bold(true).Render("Open config.yaml with which editor?"))
	c.gap()
	n := m.visibleEditorRows()
	start := m.editorWindowStart(len(opts))
	choices := make([]choiceView, 0, n)
	for _, o := range opts[start:min(start+n, len(opts))] {
		choices = append(choices, choiceView{icon: "✎", label: o.label})
	}
	d := c.d
	c.d = dTight // one row per editor so a long list always fits
	m.drawChoices(c, m.editorFocus-start, choices)
	c.d = d
	c.gap()
	c.footer(m, [][2]string{{"↑/↓", "move"}, {"enter", "open"}, {"esc", "cancel"}})
}
