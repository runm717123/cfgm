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
	return files.EditorCommand(platform.Editor(m.Getenv), m.Selected().Path)
}
func (m *Model) edit() tea.Cmd {
	if m.Selected().Path == "" {
		return nil
	}
	return tea.ExecProcess(m.EditorCommand(), func(err error) tea.Msg { return EditorDoneMsg{err} })
}
func (m *Model) editorDone(msg EditorDoneMsg) tea.Cmd {
	if msg.Err != nil {
		m.Dialog = fmt.Sprintf("Editor failed: %v\nSet VISUAL or EDITOR to one executable name or path.", msg.Err)
	}
	return m.loadPreview()
}
func (m *Model) startWatch() tea.Cmd {
	m.stopWatch()
	m.Selection++
	file := m.Selected()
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
	if m.cancelScan != nil {
		m.cancelScan()
		m.cancelScan = nil
	}
}
func (m *Model) stopWatch() {
	if m.cancelWatch != nil {
		m.cancelWatch()
		m.cancelWatch = nil
	}
}
