package tui

import (
	"image"

	tea "charm.land/bubbletea/v2"
)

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
	tree := layout.panels[browseTreeFocus]
	switch {
	case point.In(layout.panels[browsePreviewFocus]):
		m.Focus = browsePreviewFocus
	case point.In(tree):
		m.Focus = browseTreeFocus
		row := point.Y - tree.Min.Y - 1
		if m.Mode == AIAgentConfiguration {
			rows := m.agents.visibleWindow(tree.Dy() - 1)
			if row >= 0 && row < len(rows) {
				return m.clickAgentRow(rows[row])
			}
			return nil
		}
		rows := m.visibleTreeRows(tree.Dy() - 1)
		if row >= 0 && row < len(rows) {
			return m.selectTreeRow(rows[row])
		}
	}
	return nil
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

func (m *Model) scrollSearch(point image.Point, delta int) tea.Cmd {
	layout := m.searchGeometry(m.searchInnerWidth())
	if point.In(layout.results) {
		return m.selectSearchResult(m.ResultIndex + delta)
	}
	return nil
}

func (m *Model) scrollBrowse(point image.Point, delta int) tea.Cmd {
	layout := m.browseGeometry(m.browseWidths())
	switch {
	case point.In(layout.panels[browseTreeFocus]):
		return m.moveTree(delta)
	case point.In(layout.panels[browsePreviewFocus]):
		m.scrollBrowsePreview(delta)
	}
	return nil
}
