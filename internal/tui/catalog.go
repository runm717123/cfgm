package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"cfgm/internal/catalog"
)

type savedMsg struct {
	Document *catalog.Document
	Err      error
}

func (m *Model) saveEntry(oldID string, e *catalog.Entry) tea.Cmd {
	m.Saving = true
	document := m.Catalog
	return func() tea.Msg { next, err := document.Save(oldID, e); return savedMsg{next, err} }
}
func (m *Model) catalogUpdate(key string) (tea.Model, tea.Cmd) {
	entries := m.Catalog.Entries
	switch key {
	case "esc", "q":
		m.CatalogOpen = false
	case "j", "down":
		if len(entries) > 0 {
			m.CatalogIndex = (m.CatalogIndex + 1) % len(entries)
		}
	case "k", "up":
		if len(entries) > 0 {
			m.CatalogIndex = (m.CatalogIndex + len(entries) - 1) % len(entries)
		}
	case "a":
		m.Form = newForm(nil)
		return m, m.Form.Fields[0].Focus()
	case "e":
		if len(entries) > 0 {
			m.Form = newForm(&entries[m.CatalogIndex])
			return m, m.Form.Fields[0].Focus()
		}
	case "d":
		if len(entries) > 0 {
			e := entries[m.CatalogIndex]
			m.Dialog = "Remove catalog registration " + e.ID + "?\n" + strings.Join(e.Paths, "\n") + "\ny confirm · Esc/q cancel"
			m.confirm = func() tea.Cmd { return m.saveEntry(e.ID, nil) }
		}
	}
	return m, nil
}
func (m *Model) catalogView() string {
	if m.Form != nil {
		return m.Form.view(m.Width, m.Height)
	}
	width := m.Width - 8
	rows := []string{muted(singleLine(m.Catalog.Path))}
	status := "Saved changes trigger a new scan."
	statusStyle := lipgloss.NewStyle().Foreground(browseMuted)
	if m.Catalog.Err != nil {
		status = "Repair document: " + singleLine(m.Catalog.Err.Error())
		statusStyle = statusStyle.Foreground(errorColor)
	} else if len(m.Catalog.Diagnostics) > 0 {
		status = singleLine(strings.Join(m.Catalog.Diagnostics, "; "))
		statusStyle = statusStyle.Foreground(warningColor)
	}
	if m.Height >= 14 {
		rows = append(rows, statusStyle.Render(status), "")
	}
	var entries []string
	for i, e := range m.Catalog.Entries {
		name := e.Name
		if name == "" {
			name = catalog.BuiltinName(e.ID)
			if name == "" {
				name = e.ID
			}
		}
		settings := ""
		if e.ReplacePaths {
			settings += " [replace paths]"
		}
		if e.Enabled != nil && !*e.Enabled {
			settings += " [disabled]"
		}
		prefix := "  "
		if i == m.CatalogIndex {
			prefix = "› "
		}
		text := prefix + singleLine(e.ID+" · "+name+settings+" · "+strings.Join(e.Paths, "; "))
		entries = append(entries, browseRow(text, width, i == m.CatalogIndex, true))
	}
	if len(entries) == 0 {
		entries = []string{muted("No registrations. Press a to add.")}
	}
	rows = append(rows, visibleLines(entries, m.CatalogIndex, m.Height-8-len(rows))...)
	footer := "a add · e edit · d remove · Esc/q back · Ctrl+O config · Ctrl+K help"
	if m.Width < 75 {
		footer = "a/e/d · Esc/q back · Ctrl+K help"
	}
	card := framedView(fmt.Sprintf("Catalog · %d registrations", len(m.Catalog.Entries)), rows, footer, m.Width-2, m.Height-2)
	return lipgloss.Place(m.Width, m.Height, lipgloss.Center, lipgloss.Center, card,
		lipgloss.WithWhitespaceStyle(lipgloss.NewStyle().Background(browseBackground)))
}
