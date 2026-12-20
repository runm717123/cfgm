package tui

import (
	"context"
	"fmt"
	"os/exec"

	tea "charm.land/bubbletea/v2"

	"cfgm/internal/files"
	"cfgm/internal/platform"
)

type EditorDoneMsg struct{ Err error }
type watchMsg struct {
	Selection uint64
	Closed    bool
}

func (m *Model) EditorCommand() *exec.Cmd {
	return m.editorCommandForPath(m.currentFile().Path)
}

func (m *Model) editorCommandForPath(path string) *exec.Cmd {
	editor := platform.Editor(m.editorGetenv)
	command := files.EditorCommand(editor, path)
	if m.Environment != nil {
		command.Env = m.Environment.Environ()
	}
	return command
}

func (m *Model) editorGetenv(name string) string {
	if m.Environment != nil {
		if value, changed := m.Environment.SessionOverride(name); changed {
			return value
		}
	}
	return m.Getenv(name)
}
func (m *Model) edit() tea.Cmd {
	file := m.currentFile()
	if file.Path == "" {
		return nil
	}
	if m.Mode == AIAgentConfiguration {
		access := files.Inspect(file.Path)
		if file.ReadOnly || m.agents.pluginTargets[access.Target] {
			m.Dialog = "Plugin files are read-only in cfgm."
			return nil
		}
		if access.Status != files.Available {
			m.Dialog = fmt.Sprintf("Cannot edit %s: %s. Press r to rescan.", file.Path, access.Status)
			return nil
		}
	}
	return tea.ExecProcess(m.editorCommandForPath(file.Path), func(err error) tea.Msg { return EditorDoneMsg{err} })
}
func (m *Model) editorDone(msg EditorDoneMsg) tea.Cmd {
	if msg.Err != nil {
		m.Dialog = fmt.Sprintf("Editor failed: %v\nSet VISUAL or EDITOR to one executable name or path.", msg.Err)
	}
	if m.Searching {
		return m.startSearch(true)
	}
	return m.loadPreview()
}
func (m *Model) startWatch() tea.Cmd {
	m.stopWatch()
	m.Selection++
	file := m.currentFile()
	if file.Path == "" {
		return nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	m.cancelWatch = cancel
	m.changes = files.Watch(ctx, file.Path)
	return m.waitChange()
}
func (m *Model) waitChange() tea.Cmd {
	ch := m.changes
	generation := m.Selection
	if ch == nil {
		return nil
	}
	return func() tea.Msg { _, ok := <-ch; return watchMsg{generation, !ok} }
}
func (m *Model) Close() {
	m.stopWatch()
	if m.cancelSearch != nil {
		m.cancelSearch()
		m.cancelSearch = nil
	}
	if m.cancelPreview != nil {
		m.cancelPreview()
		m.cancelPreview = nil
	}
	if m.cancelScan != nil {
		m.cancelScan()
		m.cancelScan = nil
	}
	if m.agents.cancel != nil {
		m.agents.cancel()
		m.agents.cancel = nil
	}
}
func (m *Model) stopWatch() {
	if m.cancelWatch != nil {
		m.cancelWatch()
		m.cancelWatch = nil
	}
}
