package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func (m *Model) View() tea.View {
	var content string
	screenFits := m.screenFits()
	if !screenFits {
		style := lipgloss.NewStyle().Foreground(browseAccent).Background(browseBackground).
			Width(max(1, m.Width)).Height(max(1, m.Height)).MaxHeight(max(1, m.Height))
		content = style.Render(clipLines("Resize terminal to at least 28 × 10\nq quit · ctrl+c quit", m.Width))
	} else {
		content = m.browseView()
	}
	v := tea.NewView(content)
	v.AltScreen = true
	if screenFits && !m.OpeningConfig && (!m.EnvironmentOpen || m.HelpOpen || m.Dialog != "") {
		v.MouseMode = tea.MouseModeCellMotion
	}
	return v
}

func (m *Model) screenFits() bool { return m.Width >= 28 && m.Height >= 10 }

func visibleRows(count, selected, height int) (int, int) {
	height = max(1, height)
	start := max(0, min(selected-height+1, count-height))
	return start, min(count, start+height)
}

func visibleLines(lines []string, selected, height int) []string {
	start, end := visibleRows(len(lines), selected, height)
	return lines[start:end]
}
func clipLines(text string, width int) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = ansi.Truncate(line, max(1, width), "…")
	}
	return strings.Join(lines, "\n")
}
func (m *Model) browseView() string {
	if m.HelpOpen {
		return m.helpView()
	}
	if m.OpeningConfig {
		return m.modalView("Config Manager", []string{accent("Opening your config…"), muted("Returning from the editor reloads discovery.")}, "Ctrl+C quit")
	}
	if m.Dialog != "" {
		body := m.dialogLines()
		start := min(m.DialogScroll, max(0, len(body)-m.modalPageHeight()))
		return m.modalView("Config Manager", body[start:min(len(body), start+m.modalPageHeight())], "Enter/Esc/q dismiss · j/k scroll · Ctrl+C quit")
	}
	if m.Searching {
		return m.searchView()
	}
	if m.EnvironmentOpen {
		return m.environmentView()
	}
	return m.browseLayout()
}
