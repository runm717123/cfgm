package tui

import (
	"fmt"
	"os/exec"

	tea "charm.land/bubbletea/v2"

	"cfgm/internal/catalog"
	"cfgm/internal/files"
	"cfgm/internal/platform"
)

type catalogReadyMsg struct{ Err error }
type CatalogEditorDoneMsg struct{ Err error }

func (m *Model) CatalogEditorCommand() *exec.Cmd {
	return files.EditorCommand(platform.Editor(m.Getenv), m.Catalog.Path)
}
func (m *Model) openConfig() tea.Cmd {
	m.OpeningCatalog = true
	path := m.Catalog.Path
	return func() tea.Msg { return catalogReadyMsg{catalog.Ensure(path)} }
}
func (m *Model) catalogReady(msg catalogReadyMsg) tea.Cmd {
	m.OpeningCatalog = false
	if msg.Err != nil {
		m.Dialog = msg.Err.Error()
		m.DialogScroll = 0
		return nil
	}
	// Snapshot the initialized file even if starting the editor fails.
	m.Catalog = catalog.Load(m.Catalog.Path)
	return tea.ExecProcess(m.CatalogEditorCommand(), func(err error) tea.Msg { return CatalogEditorDoneMsg{err} })
}
func (m *Model) catalogEditorDone(msg CatalogEditorDoneMsg) {
	m.Catalog = catalog.Load(m.Catalog.Path)
	m.CatalogIndex = min(m.CatalogIndex, max(0, len(m.Catalog.Entries)-1))
	m.DialogScroll = 0
	if msg.Err != nil {
		m.Dialog = fmt.Sprintf("Editor failed for %s: %v\nSet VISUAL or EDITOR to one executable name or path.", m.Catalog.Path, msg.Err)
	} else if m.Catalog.Err != nil {
		m.Dialog = fmt.Sprintf("Catalog %s: %v\nCtrl+O opens it again for repair.", m.Catalog.Path, m.Catalog.Err)
	} else {
		m.Dialog = "Catalog closed. Relaunch to apply discovery changes."
	}
}
