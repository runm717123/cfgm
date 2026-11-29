package tui

import (
	"fmt"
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
	help := "Tab/h/l focus · j/k move · / search · e edit · c catalog · q quit\nCtrl+O config · Ctrl+K shortcuts · r rescan"
	if m.Width < 90 {
		help = "Tab/h/l focus · j/k · q quit\n/ search · e edit · c catalog\nCtrl+O config · Ctrl+K help"
	}
	if m.Searching {
		results := m.matches(m.Search.Value())
		m.ResultIndex = min(m.ResultIndex, max(0, len(results)-1))
		var lines []string
		for i, r := range results {
			lines = append(lines, selectedLine(files.Safe(r.Name+" · "+r.File.Path), i == m.ResultIndex))
		}
		if len(lines) == 0 {
			lines = append(lines, "No matches")
		}
		return clipLines(m.Search.View()+"\n"+strings.Join(visibleLines(lines, m.ResultIndex, m.Height-4), "\n")+"\nArrows select · Enter open · Esc clear", m.Width)
	}
	if len(m.Apps) == 0 {
		lines := []string{"Config Manager", "No configuration files found yet.", "Ctrl+O create/open config · c manage catalog.", files.Safe(m.Catalog.Path)}
		lines = append(lines, files.Safe(m.scanStatus()), files.Safe(strings.Join(m.Diagnostics, "\n")))
		return clipLines(strings.Join(lines, "\n")+"\n"+help, m.Width)
	}
	width := (m.Width - 6) / 3
	if m.Width < 90 {
		width = m.Width - 2
	}
	height := max(2, m.Height-9)
	if m.Width < 90 {
		height = max(2, m.Height-9)
	}
	var apps, paths []string
	for i, a := range m.Apps {
		apps = append(apps, selectedLine(files.Safe(a.Name), i == m.AppIndex))
	}
	for i, f := range m.Apps[m.AppIndex].Files {
		paths = append(paths, selectedLine("["+f.SourceLabel()+"] "+files.Safe(f.Path), i == m.FileIndex))
	}
	preview := m.Preview.Styled
	if m.Preview.Status != "" && m.Preview.Status != files.Available {
		preview = string(m.Preview.Status)
	}
	lines := strings.Split(ansi.Hardwrap(preview, width, true), "\n")
	scroll := min(m.Scroll, max(0, len(lines)-1))
	preview = strings.Join(lines[scroll:min(len(lines), scroll+max(1, height-2))], "\n")
	if m.Selected().Reason != "" {
		preview = clipLines(files.Safe(m.Selected().SourceLabel()+": "+m.Selected().Reason), width) + "\n" + preview
	}
	panels := []string{strings.Join(visibleLines(apps, m.AppIndex, height-1), "\n"), strings.Join(visibleLines(paths, m.FileIndex, height-1), "\n"), preview}
	titles := []string{"Applications", "Files", fmt.Sprintf("Preview · page %d", m.PageIndex+1)}
	var rendered []string
	for i, text := range panels {
		if m.Width < 90 && i != m.Focus {
			continue
		}
		color := lipgloss.Color("#414868")
		if i == m.Focus {
			color = lipgloss.Color("#7aa2f7")
		}
		style := lipgloss.NewStyle().Width(width).Height(height).MaxHeight(height + 2).MaxWidth(width + 2).Border(lipgloss.RoundedBorder()).BorderForeground(color).Foreground(lipgloss.Color("#c0caf5")).Background(lipgloss.Color("#1a1b26"))
		rendered = append(rendered, style.Render(clipLines(titles[i]+"\n"+text, width)))
	}
	diagnostic := files.Safe(m.scanStatus())
	if len(m.Diagnostics) > 0 {
		diagnostic += " · " + files.Safe(m.Diagnostics[0]) + fmt.Sprintf(" (%d diagnostics; ? view all)", len(m.Diagnostics))
	}
	return fmt.Sprintf("Config Manager\n%s\n%s\n%s\n%s", clipLines(files.Safe(m.Selected().Path), m.Width), lipgloss.JoinHorizontal(lipgloss.Top, rendered...), clipLines(diagnostic, m.Width), help)
}
