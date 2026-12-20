package tui

import (
	"context"
	"fmt"
	"sort"

	tea "charm.land/bubbletea/v2"

	"cfgm/internal/discovery"
	"cfgm/internal/platform"
)

type scanMsg struct {
	Generation uint64
	Update     discovery.Update
	OK         bool
}

func (m *Model) startScan() tea.Cmd {
	if m.Rescan == nil {
		return nil
	}
	if m.cancelScan != nil {
		m.cancelScan()
	}
	ctx, cancel := context.WithCancel(context.Background())
	m.cancelScan = cancel
	m.ScanGeneration++
	m.Scanning = true
	m.ScanProgress = discovery.Progress{}
	updates := make(chan discovery.Update, 1)
	m.scanUpdates = updates
	run := m.Rescan
	go func() {
		defer close(updates)
		run(ctx, func(update discovery.Update) {
			if ctx.Err() != nil {
				return
			}
			// Keep the latest snapshot; the UI never accumulates an unbounded queue.
			select {
			case updates <- update:
				return
			default:
			}
			select {
			case <-updates:
			default:
			}
			select {
			case updates <- update:
			case <-ctx.Done():
			}
		})
	}()
	return m.WaitForScan()
}

// WaitForScan returns the next background update command for the terminal loop.
func (m *Model) WaitForScan() tea.Cmd {
	channel, generation := m.scanUpdates, m.ScanGeneration
	if channel == nil {
		return nil
	}
	return func() tea.Msg { update, ok := <-channel; return scanMsg{generation, update, ok} }
}
func (m *Model) applyScan(msg scanMsg) tea.Cmd {
	if msg.Generation != m.ScanGeneration {
		return nil
	}
	if !msg.OK {
		m.Scanning = false
		return nil
	}
	selected := m.selectedConfiguration()
	selectedApp := ""
	if len(m.Apps) > 0 {
		selectedApp = m.Apps[m.AppIndex].ID
	}
	m.ScanProgress = msg.Update.Progress
	m.Scanning = !msg.Update.Progress.Done
	apps := msg.Update.Apps
	if m.Scanning {
		apps = mergeScanResults(m.Apps, apps)
	}
	m.Apps = apps
	m.AppIndex = 0
	m.FileIndex = 0
	found := false
	for a, app := range apps {
		if app.ID == selectedApp {
			m.AppIndex = a
		}
		for f, file := range app.Files {
			if file.AppID == selected.AppID && platform.PathKey(file.Path) == platform.PathKey(selected.Path) && selected.Path != "" {
				m.AppIndex = a
				m.FileIndex = f
				found = true
				break
			}
		}
		if found {
			break
		}
	}
	m.Diagnostics = append([]string(nil), msg.Update.Diagnostics...)
	if msg.Update.Catalog != nil {
		m.setCatalog(msg.Update.Catalog)
	}
	var commands []tea.Cmd
	next := m.selectedConfiguration()
	changed := !sameFileEntry(selected, next)
	if m.Mode == AIAgentConfiguration {
		if changed {
			m.inactiveFileViewport.page, m.inactiveFileViewport.scroll = 0, 0
		}
	} else if !m.Searching && changed {
		commands = append(commands, m.selectionChanged())
	}
	if m.Searching && m.Mode != AIAgentConfiguration {
		commands = append(commands, m.startSearch(true))
	}
	if m.Scanning {
		commands = append(commands, m.WaitForScan())
	}
	return tea.Batch(commands...)
}
func mergeScanResults(previous, current []discovery.Application) []discovery.Application {
	result := append([]discovery.Application(nil), current...)
	for _, old := range previous {
		index := -1
		for i, app := range result {
			if app.ID == old.ID {
				index = i
				break
			}
		}
		if index < 0 {
			result = append(result, old)
			continue
		}
		result[index].Files = append([]discovery.File(nil), result[index].Files...)

		present := map[string]bool{}
		for _, file := range result[index].Files {
			present[platform.PathKey(file.Path)] = true
		}
		for _, file := range old.Files {
			if !present[platform.PathKey(file.Path)] {
				result[index].Files = append(result[index].Files, file)
			}
		}
	}
	sort.SliceStable(result, func(i, j int) bool {
		if result[i].ID == "" {
			return false
		}
		if result[j].ID == "" {
			return true
		}
		return result[i].Name < result[j].Name
	})
	return result
}
func (m *Model) scanStatus() string {
	if m.Rescan == nil {
		return ""
	}
	if m.ScanGeneration == 0 {
		return "Discovery ready · r rescan"
	}
	if m.Scanning {
		return fmt.Sprintf("Scanning %s · %d configurations · %d entries checked", m.ScanProgress.Directory, m.ScanProgress.Files, m.ScanProgress.Entries)
	}
	progress := m.ScanProgress
	if progress.StartFailed {
		return "Couldn’t start scan · ? details"
	}
	count := fmt.Sprintf("%d configurations found", progress.Files)
	if progress.Files == 1 {
		count = "1 configuration found"
	}
	var reason string
	switch {
	case progress.Cancelled:
		reason = "Scan cancelled"
	case progress.UnreadableFolders == 1:
		reason = "Couldn’t read 1 folder"
	case progress.UnreadableFolders > 1:
		reason = fmt.Sprintf("Couldn’t read %d folders", progress.UnreadableFolders)
	case progress.EntryLimitReached:
		reason = "Scan reached the entry limit"
	case progress.DirectoryLinkCycle:
		reason = "Skipped a directory link loop"
	}
	if reason != "" {
		return fmt.Sprintf("%s · %s · ? details", reason, count)
	}
	return count
}
