package tui

import (
	"image"

	tea "charm.land/bubbletea/v2"
)

func (m *Model) mouseUpdate(msg tea.MouseMsg) tea.Cmd {
	if !m.screenFits() || m.OpeningConfig {
		return nil
	}
	if m.EnvironmentOpen && !m.HelpOpen && m.Dialog == "" {
		return nil
	}
	mouse := msg.Mouse()
	point := image.Pt(mouse.X, mouse.Y)
	if !point.In(image.Rect(0, 0, m.Width, m.Height)) {
		return nil
	}
	switch msg.(type) {
	case tea.MouseClickMsg:
		if mouse.Button != tea.MouseLeft || m.HelpOpen || m.Dialog != "" {
			return nil
		}
		if m.Searching {
			return m.clickSearch(point)
		}
		return m.clickBrowse(point)
	case tea.MouseWheelMsg:
		switch mouse.Button {
		case tea.MouseWheelUp:
			return m.scrollMouse(point, -1)
		case tea.MouseWheelDown:
			return m.scrollMouse(point, 1)
		}
	}
	return nil
}

func (m *Model) clickBrowse(point image.Point) tea.Cmd {
	layout := m.browseGeometry(m.browseWidths())
	x := point.X - browsePaddingX
	if m.Width < wideBrowseWidth && point.Y == layout.panels[m.Focus].Min.Y-1 {
		if key, ok := browseTabs.keyAt(x); ok {
			_, cmd := m.Update(key)
			return cmd
		}
		return nil
	}
	if point.Y >= layout.footerY {
		rows := m.browseFooterRows(m.Width - 2*browsePaddingX)
		row := point.Y - layout.footerY
		if row < len(rows) {
			if key, ok := rows[row].keyAt(x); ok {
				_, cmd := m.Update(key)
				return cmd
			}
		}
		return nil
	}
	for panel, rect := range layout.panels {
		if !point.In(rect) {
			continue
		}
		m.Focus = panel
		if !point.In(rect.Inset(1)) {
			return nil
		}
		row := point.Y - rect.Min.Y - 1
		height := rect.Dy() - 2
		switch panel {
		case 0:
			start, _ := visibleRows(len(m.Apps), m.AppIndex, height)
			return m.selectBrowseApp(start + row)
		case 1:
			fileRow := m.browseFileStart(height) + row
			if fileRow%fileRowHeight != fileRowHeight-1 {
				return m.selectBrowseFile(fileRow / fileRowHeight)
			}
		}
		return nil
	}
	return nil
}

func (m *Model) selectBrowseApp(index int) tea.Cmd {
	if index < 0 || index >= len(m.Apps) || index == m.AppIndex {
		return nil
	}
	m.AppIndex, m.FileIndex = index, 0
	return m.selectionChanged()
}

func (m *Model) selectBrowseFile(index int) tea.Cmd {
	if len(m.Apps) == 0 || index < 0 || index >= len(m.Apps[m.AppIndex].Files) || index == m.FileIndex {
		return nil
	}
	m.FileIndex = index
	return m.selectionChanged()
}

func (m *Model) clickSearch(point image.Point) tea.Cmd {
	layout := m.searchGeometry(m.searchInnerWidth())
	for i, tab := range layout.tabs {
		if point.In(tab) {
			return m.setSearchMode(SearchMode(i))
		}
	}
	if point.In(layout.results.Inset(1)) {
		row := point.Y - layout.results.Min.Y - 2 // Skip the border and heading.
		rows := m.visibleSearchRows(layout.results.Dy() - 3)
		if row >= 0 && row < len(rows) {
			return m.selectSearchResult(rows[row].index)
		}
	}
	return nil
}

func (m *Model) scrollMouse(point image.Point, delta int) tea.Cmd {
	if m.HelpOpen {
		m.scrollHelp(delta)
		return nil
	}
	if m.Dialog != "" {
		m.scrollDialog(delta)
		return nil
	}
	if m.Searching {
		layout := m.searchGeometry(m.searchInnerWidth())
		if point.In(layout.results) {
			return m.selectSearchResult(m.ResultIndex + delta)
		}
		return nil
	}
	layout := m.browseGeometry(m.browseWidths())
	switch {
	case point.In(layout.panels[0]):
		return m.selectBrowseApp(m.AppIndex + delta)
	case point.In(layout.panels[1]):
		return m.selectBrowseFile(m.FileIndex + delta)
	case point.In(layout.panels[2]):
		m.scrollBrowsePreview(delta)
	}
	return nil
}
