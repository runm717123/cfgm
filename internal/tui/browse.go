package tui

import (
	"fmt"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"cfgm/internal/discovery"
)

const (
	browseTreeFocus = iota
	browsePreviewFocus
)

const appRow = -1

type treeRow struct {
	app, file int
}

// The active browser uses Model.Focus, PageIndex, and Scroll.
type fileViewport struct {
	focus, page, scroll int
}

func (m *Model) appExpanded(index int) bool {
	return index == m.AppIndex || m.expandedApps[m.Apps[index].ID]
}

// The same row order drives display, keyboard navigation, and mouse selection.
func (m *Model) treeRows(start, count int) []treeRow {
	var rows []treeRow
	for a, app := range m.Apps {
		size := 1
		if m.appExpanded(a) {
			size += len(app.Files)
		}
		if start >= size {
			start -= size
			continue
		}
		for offset := start; offset < size; offset++ {
			rows = append(rows, treeRow{app: a, file: offset + appRow})
			if len(rows) == count {
				return rows
			}
		}
		start = 0
	}
	return rows
}

func (m *Model) treeCursor() int {
	index := m.AppIndex
	for a := 0; a < m.AppIndex; a++ {
		if m.appExpanded(a) {
			index += len(m.Apps[a].Files)
		}
	}
	if !m.treeOnApp && len(m.Apps) > 0 && len(m.Apps[m.AppIndex].Files) > 0 {
		index += 1 + m.FileIndex
	}
	return index
}

func (m *Model) treeTop(height int) int {
	return treeViewportTop(m.treeStart, m.treeCursor(), height)
}

func treeViewportTop(current, cursor, height int) int {
	// Leave blank space below the last row when a branch closes near the end.
	return max(0, cursor-height+1, min(current, cursor))
}

func (m *Model) visibleTreeRows(height int) []treeRow {
	return m.treeRows(m.treeTop(height), height)
}

func (m *Model) treeHeight() int {
	return m.browseGeometry(m.browseWidths()).panelHeight - 1
}

func (m *Model) setTreeSelection(row treeRow) {
	height := m.treeHeight()
	m.treeStart = m.treeTop(height)
	if m.AppIndex != row.app {
		if m.Catalog.KeepAppsExpanded() {
			if m.expandedApps == nil {
				m.expandedApps = make(map[string]bool)
			}
			m.expandedApps[m.Apps[m.AppIndex].ID] = true
		} else {
			m.anchorTreeApp(row.app, height)
		}
		m.AppIndex, m.FileIndex = row.app, 0
	}
	m.treeOnApp = row.file == appRow
	if !m.treeOnApp {
		m.FileIndex = row.file
	}
	m.treeStart = m.treeTop(height)
}

func (m *Model) anchorTreeApp(next, height int) {
	oldFiles := len(m.Apps[m.AppIndex].Files)
	oldHeader := next
	if next > m.AppIndex {
		oldHeader += oldFiles
	}
	if oldHeader >= m.treeStart && oldHeader < m.treeStart+height {
		// Keep a visible header on the same screen row as it expands.
		m.treeStart = max(0, next-(oldHeader-m.treeStart))
		return
	}
	// Keep the first visible row anchored when the new header is offscreen.
	// If that row is a file in the closing branch, use its app row instead.
	if m.treeStart > m.AppIndex {
		m.treeStart = max(m.AppIndex, m.treeStart-oldFiles)
	}
	if m.treeStart > next {
		m.treeStart += len(m.Apps[next].Files)
	}
}

func (m *Model) selectTreeRow(row treeRow) tea.Cmd {
	before := m.Selected()
	m.setTreeSelection(row)
	return m.refreshIfSelectionChanged(before)
}

func (m *Model) selectBrowseFile(target discovery.File) bool {
	if target.Path == "" {
		return false
	}
	if m.Mode == AIAgentConfiguration {
		for i, row := range m.agents.rows {
			if sameFileEntry(row.file, target) {
				m.agents.openParents(i)
				m.setAgentRow(i)
				return true
			}
		}
		return false
	}
	for a, app := range m.Apps {
		for f, file := range app.Files {
			if sameFileEntry(file, target) {
				m.setTreeSelection(treeRow{app: a, file: f})
				return true
			}
		}
	}
	return false
}

func (m *Model) moveTree(delta int) tea.Cmd {
	if m.Mode == AIAgentConfiguration {
		return m.moveAgentTree(delta)
	}
	next := m.treeCursor() + delta
	if next < 0 {
		return nil
	}
	rows := m.treeRows(next, 1)
	if len(rows) == 0 {
		return nil
	}
	return m.selectTreeRow(rows[0])
}

func (m *Model) moveTreeApp(delta int) tea.Cmd {
	next := m.AppIndex + delta
	if next < 0 || next >= len(m.Apps) {
		return nil
	}
	return m.selectTreeRow(treeRow{app: next, file: appRow})
}

func (m *Model) browseTreeLines(width, height int, focused bool) []string {
	if m.Mode == AIAgentConfiguration {
		return m.agentTreeLines(width, height, focused)
	}
	if len(m.Apps) == 0 {
		return []string{"No configurations found", "Ctrl+O config"}
	}
	cursor := m.treeCursor() - m.treeTop(height)
	baseApp, base := -1, ""
	var lines []string
	for i, row := range m.visibleTreeRows(height) {
		app := m.Apps[row.app]
		if row.file == appRow {
			marker := "▸ "
			if m.appExpanded(row.app) && len(app.Files) > 0 {
				marker = "▾ "
			}
			label := alignEnds(marker+singleLine(app.Name), muted(fmt.Sprint(len(app.Files))), width)
			lines = append(lines, browseRow(label, width, i == cursor, focused))
			continue
		}
		if baseApp != row.app {
			baseApp, base = row.app, commonFileDirectory(app.Files)
		}
		path := app.Files[row.file].Path
		label := searchPath(path, m.Home)
		if base != "" {
			if relative, err := filepath.Rel(base, path); err == nil {
				label = relative
			}
		}
		const fileIndent = "    "
		label = fitBrowsePath(singleLine(label), width-len(fileIndent))
		lines = append(lines, browseRow(fileIndent+label, width, i == cursor, focused))
	}
	return lines
}

func commonFileDirectory(configs []discovery.File) string {
	if len(configs) == 0 {
		return ""
	}
	base := filepath.Dir(configs[0].Path)
	for _, file := range configs[1:] {
		for {
			relative, err := filepath.Rel(base, file.Path)
			if err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
				break
			}
			parent := filepath.Dir(base)
			if parent == base {
				return ""
			}
			base = parent
		}
	}
	if filepath.Dir(base) == base && filepath.IsAbs(base) {
		return ""
	}
	return base
}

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
		m.Focus = browseTreeFocus
	case "2":
		m.Focus = browsePreviewFocus
	case "q":
		m.Close()
		return m, tea.Quit
	case "e":
		return m, m.edit()
	case "r":
		if m.Mode == AIAgentConfiguration {
			return m, m.startAgentScan()
		}
		return m, m.startScan()
	case "?":
		diagnostics := m.browseDiagnostics()
		m.Dialog = "Diagnostics\n" + strings.Join(diagnostics, "\n")
		if len(diagnostics) == 0 {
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
	case "tab", "shift+tab":
		if m.Focus == browseTreeFocus {
			m.Focus = browsePreviewFocus
		} else {
			m.Focus = browseTreeFocus
		}
	case "h", "left":
		if m.Focus == browseTreeFocus {
			if m.Mode == AIAgentConfiguration {
				return m, m.agentBranch(key)
			}
			if !m.treeOnApp && len(m.Apps) > 0 && len(m.Apps[m.AppIndex].Files) > 0 {
				return m, m.selectTreeRow(treeRow{app: m.AppIndex, file: appRow})
			}
			return m, m.moveTreeApp(-1)
		}
	case "l", "right", "enter":
		if m.Focus == browseTreeFocus {
			if m.Mode == AIAgentConfiguration {
				return m, m.agentBranch(key)
			}
			if key != "enter" {
				return m, m.moveTreeApp(1)
			}
		}
	case "j", "down":
		if m.Focus == browsePreviewFocus {
			m.scrollBrowsePreview(1)
			return m, nil
		}
		return m, m.moveTree(1)
	case "k", "up":
		if m.Focus == browsePreviewFocus {
			m.scrollBrowsePreview(-1)
			return m, nil
		}
		return m, m.moveTree(-1)
	}
	return m, nil
}

func (m *Model) browseDiagnostics() []string {
	if m.Mode == AIAgentConfiguration {
		return m.agents.diagnostics
	}
	return m.Diagnostics
}
