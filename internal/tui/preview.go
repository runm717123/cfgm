package tui

import (
	tea "charm.land/bubbletea/v2"

	"cfgm/internal/files"
)

type previewMsg struct {
	Generation uint64
	Page       files.Page
}

func (m *Model) loadPreview() tea.Cmd {
	m.Generation++
	generation := m.Generation
	file := m.Selected()
	page := m.PageIndex
	if file.Path == "" {
		m.Preview = files.Page{}
		return nil
	}
	return func() tea.Msg { return previewMsg{generation, files.Preview(file.Path, file.AppID, page)} }
}
func (m *Model) selectionChanged() tea.Cmd {
	m.PageIndex = 0
	m.Scroll = 0
	m.Preview = files.Page{}
	return tea.Batch(m.loadPreview(), m.startWatch())
}
