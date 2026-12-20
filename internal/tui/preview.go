package tui

import (
	"context"

	tea "charm.land/bubbletea/v2"

	"cfgm/internal/discovery"
	"cfgm/internal/files"
)

func (m *Model) currentFile() discovery.File {
	if m.Searching {
		return m.searchSelection().File
	}
	return m.Selected()
}

type previewMsg struct {
	Generation uint64
	Page       files.Page
}

func (m *Model) loadPreview() tea.Cmd {
	if m.cancelPreview != nil {
		m.cancelPreview()
		m.cancelPreview = nil
	}
	m.Generation++
	generation := m.Generation
	file := m.currentFile()
	page := m.PageIndex
	if file.Path == "" {
		m.Preview = files.Page{}
		return nil
	}
	if m.Searching {
		page = 0
		if m.SearchMode == ContentSearch {
			ctx, cancel := context.WithCancel(context.Background())
			m.cancelPreview = cancel
			line, height := m.searchSelection().Line, m.Height
			return func() tea.Msg { return previewMsg{generation, files.PreviewLine(ctx, file.Path, line, height)} }
		}
	}
	return func() tea.Msg { return previewMsg{generation, files.Preview(file.Path, file.AppID, page)} }
}
func (m *Model) selectionChanged() tea.Cmd {
	if !m.Searching {
		m.resetBrowsePreviewPosition()
	}
	m.Preview = files.Page{}
	return tea.Batch(m.loadPreview(), m.startWatch())
}

func (m *Model) resetBrowsePreviewPosition() {
	m.PageIndex, m.Scroll = 0, 0
}

func sameFileEntry(first, second discovery.File) bool {
	return first.Path == second.Path && first.AppID == second.AppID
}

func (m *Model) refreshIfSelectionChanged(previous discovery.File) tea.Cmd {
	if sameFileEntry(previous, m.Selected()) {
		return nil
	}
	return m.selectionChanged()
}
