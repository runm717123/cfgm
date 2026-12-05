package tui

import (
	"context"
	"testing"

	"cfgm/internal/catalog"
	"cfgm/internal/discovery"
)

func TestBackgroundResultsPreserveSelectedFile(t *testing.T) {
	selected := discovery.File{AppID: "zeta", Path: "/selected"}
	m := New([]discovery.Application{{ID: "zeta", Name: "zeta", Files: []discovery.File{selected}}}, &catalog.Document{}, nil)
	defer m.Close()
	m.Scanning = true
	m.ScanGeneration = 1
	update := discovery.Update{Apps: []discovery.Application{{ID: "alpha", Name: "alpha", Files: []discovery.File{{AppID: "alpha", Path: "/new"}}}}}
	m.Update(scanMsg{Generation: 1, Update: update, OK: true})
	if m.Selected().Path != "/selected" {
		t.Fatal("partial scan lost selection")
	}
	update.Apps = append(update.Apps, discovery.Application{ID: "zeta", Name: "zeta", Files: []discovery.File{selected}})
	update.Progress.Done = true
	m.Update(scanMsg{Generation: 1, Update: update, OK: true})
	if m.Selected().Path != "/selected" || m.Scanning {
		t.Fatal(m.Selected())
	}
	m.Update(scanMsg{Generation: 0, Update: discovery.Update{}, OK: true})
	if m.Selected().Path != "/selected" {
		t.Fatal("stale scan changed results")
	}
}
func TestScanCanBeRestartedAndCancelled(t *testing.T) {
	m := New(nil, &catalog.Document{}, nil)
	defer m.Close()
	m.Rescan = func(ctx context.Context, emit func(discovery.Update)) {
		emit(discovery.Update{Progress: discovery.Progress{Done: true}, Apps: []discovery.Application{{ID: "unknown", Name: "unknown", Files: []discovery.File{{AppID: "unknown", Path: "/new"}}}}})
	}
	cmd := m.startScan()
	m.Update(cmd())
	if m.Scanning || m.Selected().AppID != "unknown" {
		t.Fatal(m.Apps)
	}
	first := m.ScanGeneration
	m.startScan()
	if m.ScanGeneration == first {
		t.Fatal("scan generation unchanged")
	}
	m.Close()
}

func TestFinishedScanStatus(t *testing.T) {
	m := New(nil, &catalog.Document{}, nil)
	defer m.Close()
	m.Rescan = func(context.Context, func(discovery.Update)) {}
	m.ScanGeneration = 1
	tests := []struct {
		progress discovery.Progress
		want     string
	}{
		{discovery.Progress{Files: 42}, "42 configurations found"},
		{discovery.Progress{Files: 1, UnreadableFolders: 1}, "Couldn’t read 1 folder · 1 configuration found · ? details"},
		{discovery.Progress{UnreadableFolders: 2}, "Couldn’t read 2 folders · 0 configurations found · ? details"},
		{discovery.Progress{EntryLimitReached: true}, "Scan reached the entry limit · 0 configurations found · ? details"},
		{discovery.Progress{DirectoryLinkCycle: true}, "Skipped a directory link loop · 0 configurations found · ? details"},
		{discovery.Progress{Cancelled: true}, "Scan cancelled · 0 configurations found · ? details"},
		{discovery.Progress{StartFailed: true}, "Couldn’t start scan · ? details"},
	}
	for _, tt := range tests {
		tt.progress.Done = true
		m.Update(scanMsg{Generation: 1, Update: discovery.Update{Progress: tt.progress}, OK: true})
		if got := m.scanStatus(); got != tt.want {
			t.Errorf("scan status = %q, want %q", got, tt.want)
		}
	}
}
