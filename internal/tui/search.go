package tui

import (
	"context"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	tea "charm.land/bubbletea/v2"

	"cfgm/internal/discovery"
	"cfgm/internal/files"
	"cfgm/internal/platform"
)

type SearchMode uint8

const (
	PathnameSearch SearchMode = iota
	ContentSearch
)

type SearchResult struct {
	File discovery.File
	Line int
	Text string
}

type searchMsg struct {
	Generation uint64
	Results    []SearchResult
	Error      string
}

func searchPath(path, home string) string {
	relative, err := filepath.Rel(home, path)
	if home != "" && err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "~/" + filepath.ToSlash(relative)
	}
	return path
}

func (m *Model) searchSelection() SearchResult {
	if len(m.SearchResults) == 0 {
		return SearchResult{}
	}
	return m.SearchResults[min(m.ResultIndex, len(m.SearchResults)-1)]
}

func (m *Model) startSearch(preserveSelection bool) tea.Cmd {
	if !m.Searching {
		return nil
	}
	if m.cancelSearch != nil {
		m.cancelSearch()
	}
	m.SearchGeneration++
	generation := m.SearchGeneration
	if !preserveSelection {
		m.SearchResults = nil
		m.ResultIndex = 0
		m.loadPreview()
		m.startWatch()
	}
	m.SearchError = ""
	m.SearchBusy = false
	query := m.Search.Value()
	expression, err := regexp.Compile(query)
	if err != nil || (m.SearchMode == ContentSearch && query == "") {
		m.SearchResults = nil
		m.ResultIndex = 0
		m.loadPreview()
		m.startWatch()
		if err != nil {
			m.SearchError = "Invalid regex: " + err.Error()
		}
		return nil
	}
	var candidates []discovery.File
	seen := map[string]bool{}
	for _, app := range m.Apps {
		for _, file := range app.Files {
			key := platform.PathKey(file.Path)
			if !seen[key] {
				candidates = append(candidates, file)
				seen[key] = true
			}
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	m.cancelSearch = cancel
	m.SearchBusy = true
	mode, home := m.SearchMode, m.Home
	return func() tea.Msg {
		result := searchMsg{Generation: generation}
		var failures []string
		for _, file := range candidates {
			if ctx.Err() != nil {
				return result
			}
			if mode == PathnameSearch {
				if expression.MatchString(file.Path) || expression.MatchString(searchPath(file.Path, home)) {
					result.Results = append(result.Results, SearchResult{File: file})
				}
				continue
			}
			matches, err := files.SearchContent(ctx, file.Path, expression)
			if err != nil {
				if ctx.Err() != nil {
					return result
				}
				failures = append(failures, fmt.Sprintf("%s: %v", searchPath(file.Path, home), err))
				continue
			}
			for _, match := range matches {
				result.Results = append(result.Results, SearchResult{File: file, Line: match.Line, Text: match.Text})
			}
		}
		if len(failures) > 0 {
			result.Error = "Could not search " + strings.Join(failures, " · ")
		}
		return result
	}
}

func (m *Model) applySearch(msg searchMsg) tea.Cmd {
	if !m.Searching || msg.Generation != m.SearchGeneration {
		return nil
	}
	// Navigation can change the selected result while a refresh runs.
	selected := m.searchSelection()
	m.SearchResults = msg.Results
	m.SearchError = msg.Error
	m.SearchBusy = false
	m.ResultIndex = 0
	for i, result := range msg.Results {
		if result.File.Path == selected.File.Path && result.Line == selected.Line {
			m.ResultIndex = i
			break
		}
	}
	return m.selectionChanged()
}

func (m *Model) leaveSearch() {
	if m.cancelSearch != nil {
		m.cancelSearch()
		m.cancelSearch = nil
	}
	m.SearchGeneration++
	m.Searching = false
	m.SearchBusy = false
	m.SearchResults = nil
	m.SearchError = ""
	m.ResultIndex = 0
	m.Search.SetValue("")
	m.Search.Blur()
}

func (m *Model) setSearchMode(mode SearchMode) tea.Cmd {
	if m.SearchMode == mode {
		return nil
	}
	m.SearchMode = mode
	return m.startSearch(false)
}

func (m *Model) selectSearchResult(index int) tea.Cmd {
	if index < 0 || index >= len(m.SearchResults) || index == m.ResultIndex {
		return nil
	}
	m.ResultIndex = index
	return m.selectionChanged()
}

func (m *Model) searchUpdate(msg tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "esc":
			m.leaveSearch()
			m.Preview = files.Page{}
			return m, tea.Batch(m.loadPreview(), m.startWatch())
		case "tab", "shift+tab":
			if m.SearchMode == PathnameSearch {
				return m, m.setSearchMode(ContentSearch)
			}
			return m, m.setSearchMode(PathnameSearch)
		case "down", "up":
			delta := 1
			if key.String() == "up" {
				delta = -1
			}
			return m, m.selectSearchResult(m.ResultIndex + delta)
		case "ctrl+e":
			return m, m.edit()
		case "enter":
			result := m.searchSelection()
			if result.File.Path == "" {
				return m, nil
			}
			for a, app := range m.Apps {
				for f, file := range app.Files {
					if file.AppID == result.File.AppID && file.Path == result.File.Path {
						m.setTreeSelection(treeRow{app: a, file: f})
						m.Focus = browseTreeFocus
						m.leaveSearch()
						return m, m.selectionChanged()
					}
				}
			}
			return m, nil
		}
	}
	previous := m.Search.Value()
	var cmd tea.Cmd
	m.Search, cmd = m.Search.Update(msg)
	if m.Search.Value() != previous {
		return m, tea.Batch(cmd, m.startSearch(false))
	}
	return m, cmd
}
