package tui

import (
	"fmt"
	"os/exec"

	tea "charm.land/bubbletea/v2"

	"cfgm/internal/catalog"
)

type configReadyMsg struct{ Err error }
type ConfigEditorDoneMsg struct{ Err error }

func (m *Model) ConfigEditorCommand() *exec.Cmd {
	return m.editorCommandForPath(m.Catalog.Path)
}
func (m *Model) openConfig() tea.Cmd {
	m.OpeningConfig = true
	path := m.Catalog.Path
	return func() tea.Msg { return configReadyMsg{catalog.Ensure(path)} }
}

func (m *Model) setCatalog(document *catalog.Document) {
	if !document.KeepAppsExpanded() && len(m.expandedApps) > 0 {
		height := m.treeHeight()
		screenRow := m.treeCursor() - m.treeTop(height)
		m.expandedApps = nil
		m.treeStart = max(0, m.treeCursor()-screenRow)
	}
	m.Catalog = document
}

func (m *Model) configReady(msg configReadyMsg) tea.Cmd {
	m.OpeningConfig = false
	if msg.Err != nil {
		m.Dialog = msg.Err.Error()
		m.DialogScroll = 0
		return nil
	}
	// Load the initialized configuration before opening the editor.
	m.setCatalog(catalog.Load(m.Catalog.Path))
	return tea.ExecProcess(m.ConfigEditorCommand(), func(err error) tea.Msg { return ConfigEditorDoneMsg{err} })
}
func (m *Model) configEditorDone(msg ConfigEditorDoneMsg) {
	m.setCatalog(catalog.Load(m.Catalog.Path))
	m.DialogScroll = 0
	if msg.Err != nil {
		m.Dialog = fmt.Sprintf("Editor failed for %s: %v\nSet VISUAL or EDITOR to one executable name or path.", m.Catalog.Path, msg.Err)
	} else if m.Catalog.Err != nil {
		m.Dialog = fmt.Sprintf("Configuration %s: %v\nCtrl+O opens it again for repair.", m.Catalog.Path, m.Catalog.Err)
	} else {
		m.Dialog = "Configuration closed. Refreshing discovery."
	}
}
