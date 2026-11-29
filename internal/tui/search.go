package tui

import (
	"path/filepath"

	tea "charm.land/bubbletea/v2"
	"github.com/sahilm/fuzzy"

	"cfgm/internal/discovery"
)

type SearchResult struct {
	AppIndex, FileIndex int
	Name                string
	File                discovery.File
}

func (m *Model) matches(query string) []SearchResult {
	var candidates []string
	var all []SearchResult
	for a, app := range m.Apps {
		for f, file := range app.Files {
			all = append(all, SearchResult{a, f, app.Name, file})
			candidates = append(candidates, app.Name+" "+filepath.Base(file.Path))
		}
	}
	if query == "" {
		return all
	}
	var results []SearchResult
	for _, match := range fuzzy.Find(query, candidates) {
		results = append(results, all[match.Index])
	}
	return results
}
func (m *Model) searchUpdate(msg tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "esc":
			m.Searching = false
			m.Query = ""
			m.Search.SetValue("")
			return m, nil
		case "down":
			m.ResultIndex++
			return m, nil
		case "up":
			m.ResultIndex = max(0, m.ResultIndex-1)
			return m, nil
		case "enter":
			results := m.matches(m.Search.Value())
			if len(results) > 0 {
				r := results[min(m.ResultIndex, len(results)-1)]
				m.AppIndex = r.AppIndex
				m.FileIndex = r.FileIndex
				m.Focus = 1
				m.Searching = false
				m.Query = m.Search.Value()
				return m, m.selectionChanged()
			}
			return m, nil
		}
	}
	var cmd tea.Cmd
	m.Search, cmd = m.Search.Update(msg)
	m.ResultIndex = 0
	return m, cmd
}
