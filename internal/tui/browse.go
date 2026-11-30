package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"cfgm/internal/files"
)

func (m *Model) View() tea.View {
	content := m.browseView()
	if m.Width < 28 || m.Height < 10 {
		content = "Resize terminal to at least 28 × 10\nq quit · ctrl+c quit"
	}
	v := tea.NewView(content)
	v.AltScreen = true
	return v
}
func selectedLine(text string, selected bool) string {
	if !selected {
		return "  " + text
	}
	return lipgloss.NewStyle().Foreground(lipgloss.Color("#c0caf5")).Background(lipgloss.Color("#33467c")).Render("> " + text)
}
func visibleLines(lines []string, selected, height int) []string {
	height = max(1, height)
	start := max(0, min(selected-height+1, len(lines)-height))
	return lines[start:min(len(lines), start+height)]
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
	if m.OpeningCatalog {
		return "Opening your config…"
	}
	if m.Dialog != "" {
		help := "j/k scroll · Enter/Esc dismiss · Ctrl+C quit"
		if m.confirm != nil {
			help = "y confirm · Esc cancel · Ctrl+C quit"
		}
		body := strings.Split(files.Safe(m.Dialog), "\n")
		return clipLines("Config Manager\n\n"+strings.Join(visibleLines(body, m.DialogScroll, m.Height-5), "\n")+"\n\n"+help, m.Width)
	}
	if m.Saving {
		return "Saving catalog…"
	}
	if m.CatalogOpen {
		return m.catalogView()
	}
	if m.Searching {
		return m.searchView()
	}
	return m.browseLayout()
}
