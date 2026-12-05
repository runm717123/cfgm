package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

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
func (m *Model) browseUpdate(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "1":
		m.Focus = 0
	case "2":
		m.Focus = 1
	case "3":
		m.Focus = 2
	case "q":
		m.Close()
		return m, tea.Quit
	case "e":
		return m, m.edit()
	case "r":
		return m, m.startScan()
	case "?":
		m.Dialog = "Diagnostics\n" + strings.Join(m.Diagnostics, "\n")
		if len(m.Diagnostics) == 0 {
			m.Dialog = "No diagnostics."
		}
	case "/":
		m.Searching = true
		m.SearchMode = PathnameSearch
		m.ResultIndex = 0
		m.Search.SetValue("")
		m.Search.SetWidth(max(1, m.searchInnerWidth()-28))
		return m, tea.Batch(m.Search.Focus(), m.startSearch(false))
	case "esc":
		m.Search.SetValue("")
	case "pgdown":
		if m.Preview.More {
			m.PageIndex++
			m.Scroll = 0
			return m, m.loadPreview()
		}
	case "pgup":
		if m.PageIndex > 0 {
			m.PageIndex--
			m.Scroll = 0
			return m, m.loadPreview()
		}
	case "tab", "l":
		m.Focus = (m.Focus + 1) % 3
	case "shift+tab", "h":
		m.Focus = (m.Focus + 2) % 3
	case "j", "down":
		if m.Focus == 2 {
			m.scrollBrowsePreview(1)
			return m, nil
		}
		m.move(1)
		return m, m.selectionChanged()
	case "k", "up":
		if m.Focus == 2 {
			m.scrollBrowsePreview(-1)
			return m, nil
		}
		m.move(-1)
		return m, m.selectionChanged()
	}
	return m, nil
}
