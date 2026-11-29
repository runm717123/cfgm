package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"

	"cfgm/internal/catalog"
	"cfgm/internal/files"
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
	case "esc":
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
			m.Dialog = "Remove catalog registration " + e.ID + "?\n" + strings.Join(e.Paths, "\n") + "\ny confirm · Esc cancel"
			m.confirm = func() tea.Cmd { return m.saveEntry(e.ID, nil) }
		}
	}
	return m, nil
}
func (m *Model) catalogView() string {
	if m.Form != nil {
		return m.Form.view(m.Width, m.Height)
	}
	header := "Catalog · " + files.Safe(m.Catalog.Path) + "\nSaved changes trigger a new scan."
	var lines []string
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
		lines = append(lines, selectedLine(files.Safe(e.ID+" · "+name+settings+" · "+strings.Join(e.Paths, "; ")), i == m.CatalogIndex))
	}
	if len(lines) == 0 {
		lines = append(lines, "No registrations. Press a to add.")
	}
	status := ""
	if m.Catalog.Err != nil {
		status = "Repair document: " + files.Safe(m.Catalog.Err.Error())
	} else if len(m.Catalog.Diagnostics) > 0 {
		status = files.Safe(strings.Join(m.Catalog.Diagnostics, "\n"))
	}
	return clipLines(header+"\n"+strings.Join(visibleLines(lines, m.CatalogIndex, m.Height-7), "\n")+"\n"+status+"\na add · e edit · d remove\nEsc back · Ctrl+O config · Ctrl+K help", m.Width)
}
