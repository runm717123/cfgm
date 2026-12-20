package tui

import (
	"context"
	"fmt"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	"cfgm/internal/agentconfig"
	"cfgm/internal/discovery"
	"cfgm/internal/files"
)

type ViewMode int

const (
	Configurations ViewMode = iota
	EnvironmentVariables
	AIAgentConfiguration
)

type agentRow struct {
	name, key string
	file      discovery.File
	depth     int
	parent    int
}

type agentBrowser struct {
	rows          []agentRow
	files         []discovery.File
	visible       []int
	open          map[string]bool
	selected      int
	top           int
	diagnostics   []string
	pluginTargets map[string]bool
	cancel        context.CancelFunc
	generation    uint64
	scanning      bool
}

type agentScanMsg struct {
	generation uint64
	result     agentconfig.Result
}

func (m *Model) nextView() tea.Cmd {
	switch m.Mode {
	case Configurations:
		m.Mode = EnvironmentVariables
		if m.Environment == nil {
			m.Dialog = "Environment variable management is available on Linux AMD64."
		}
	case EnvironmentVariables:
		if m.ScanAgents == nil {
			m.Mode = Configurations
			return nil
		}
		m.Mode = AIAgentConfiguration
		m.swapFileViewport()
		if m.agents.generation == 0 {
			return tea.Batch(m.startAgentScan(), m.loadPreview(), m.startWatch())
		}
		return tea.Batch(m.loadPreview(), m.startWatch())
	case AIAgentConfiguration:
		m.Mode = Configurations
		m.swapFileViewport()
		return tea.Batch(m.loadPreview(), m.startWatch())
	}
	return nil
}

func (m *Model) swapFileViewport() {
	inactive := &m.inactiveFileViewport
	m.Focus, inactive.focus = inactive.focus, m.Focus
	m.PageIndex, inactive.page = inactive.page, m.PageIndex
	m.Scroll, inactive.scroll = inactive.scroll, m.Scroll
	m.Preview = files.Page{}
}

func (m *Model) startAgentScan() tea.Cmd {
	if m.ScanAgents == nil {
		return nil
	}
	a := &m.agents
	if a.cancel != nil {
		a.cancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.cancel = cancel
	a.generation++
	a.scanning = true
	generation, scan := a.generation, m.ScanAgents
	return func() tea.Msg { return agentScanMsg{generation, scan(ctx)} }
}

func (m *Model) applyAgentScan(msg agentScanMsg) tea.Cmd {
	a := &m.agents
	if msg.generation != a.generation {
		return nil
	}
	a.scanning = false
	previous := a.selection()
	a.diagnostics = msg.result.Diagnostics
	a.pluginTargets = msg.result.PluginTargets
	a.rows = nil
	a.files = nil
	a.addRows(msg.result.Agents, 0, -1)
	a.selected = slices.IndexFunc(a.rows, func(row agentRow) bool { return row.key == previous.key })
	if a.selected < 0 {
		a.selected = max(0, slices.IndexFunc(a.rows, func(row agentRow) bool { return row.file.Path != "" }))
	}
	if a.open == nil {
		a.open = make(map[string]bool)
	}
	a.openParents(a.selected)
	changed := previous.key != a.selection().key
	if m.Mode != AIAgentConfiguration {
		if changed {
			m.inactiveFileViewport.page, m.inactiveFileViewport.scroll = 0, 0
		}
		return nil
	}
	if m.Searching {
		if changed {
			m.resetBrowsePreviewPosition()
		}
		return m.startSearch(true)
	}
	if changed {
		return m.selectionChanged()
	}
	return m.loadPreview()
}

func (a *agentBrowser) addRows(nodes []agentconfig.Node, depth, parent int) {
	for _, node := range nodes {
		index := len(a.rows)
		a.rows = append(a.rows, agentRow{node.Name, node.Key, node.File, depth, parent})
		if node.File.Path != "" {
			a.files = append(a.files, node.File)
		}
		a.addRows(node.Children, depth+1, index)
	}
}

func (a *agentBrowser) selection() agentRow {
	if len(a.rows) == 0 {
		return agentRow{}
	}
	return a.rows[a.selected]
}

func (a *agentBrowser) openParents(index int) {
	if len(a.rows) > 0 {
		for parent := a.rows[index].parent; parent >= 0; parent = a.rows[parent].parent {
			a.open[a.rows[parent].key] = true
		}
	}
	a.updateVisible()
}

func (a *agentBrowser) updateVisible() {
	a.visible = a.visible[:0]
	closedDepth := -1
	for index, row := range a.rows {
		if closedDepth >= 0 && row.depth > closedDepth {
			continue
		}
		closedDepth = -1
		a.visible = append(a.visible, index)
		if row.file.Path == "" && !a.open[row.key] {
			closedDepth = row.depth
		}
	}
}

func (a *agentBrowser) visibleWindow(height int) []int {
	cursor, _ := slices.BinarySearch(a.visible, a.selected)
	top := treeViewportTop(a.top, cursor, height)
	return a.visible[top:min(top+height, len(a.visible))]
}

func (m *Model) agentTreeLines(width, height int, focused bool) []string {
	a := &m.agents
	if len(a.rows) == 0 {
		if a.scanning {
			return []string{"Looking for agent files…"}
		}
		return []string{"No AI agent files found", "r Rescan"}
	}
	var lines []string
	for _, index := range a.visibleWindow(height) {
		row := a.rows[index]
		indent := strings.Repeat(" ", min(row.depth*2, max(0, width-9)))
		marker := "  "
		if row.file.Path == "" {
			marker = "▸ "
			if a.open[row.key] {
				marker = "▾ "
			}
		}
		label := indent + marker + singleLine(row.name)
		lines = append(lines, browseRow(label, width, index == a.selected, focused))
	}
	return lines
}

func (m *Model) selectAgentRow(index int) tea.Cmd {
	previous := m.Selected()
	m.setAgentRow(index)
	return m.refreshIfSelectionChanged(previous)
}

func (m *Model) setAgentRow(index int) {
	a := &m.agents
	a.selected = index
	cursor, _ := slices.BinarySearch(a.visible, index)
	a.top = treeViewportTop(a.top, cursor, m.treeHeight())
}

func (m *Model) moveAgentTree(delta int) tea.Cmd {
	a := &m.agents
	cursor, _ := slices.BinarySearch(a.visible, a.selected)
	next := cursor + delta
	if next < 0 || next >= len(a.visible) {
		return nil
	}
	return m.selectAgentRow(a.visible[next])
}

func (m *Model) agentBranch(key string) tea.Cmd {
	a := &m.agents
	if len(a.rows) == 0 {
		return nil
	}
	row := a.selection()
	switch key {
	case "h", "left":
		if a.open[row.key] {
			delete(a.open, row.key)
			a.updateVisible()
		} else if row.parent >= 0 {
			return m.selectAgentRow(row.parent)
		}
	case "l", "right", "enter":
		if row.file.Path != "" {
			return nil
		}
		if a.open[row.key] {
			return m.selectAgentRow(a.selected + 1)
		}
		a.open[row.key] = true
		a.updateVisible()
	}
	return nil
}

func (m *Model) clickAgentRow(index int) tea.Cmd {
	cmd := m.selectAgentRow(index)
	if row := m.agents.selection(); row.file.Path == "" {
		m.agents.open[row.key] = !m.agents.open[row.key]
		m.agents.updateVisible()
	}
	return cmd
}

func (m *Model) agentScanStatus() string {
	if m.agents.scanning {
		return "Looking for agent files…"
	}
	count := len(m.agents.files)
	if count == 1 {
		return "1 agent file found"
	}
	return fmt.Sprintf("%d agent files found", count)
}
