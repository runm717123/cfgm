package tui

import (
	"os"
	"path/filepath"
	"testing"

	"cfgm/internal/catalog"
	"cfgm/internal/discovery"
)

func TestStalePreviewAndWatchResults(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a")
	b := filepath.Join(dir, "b")
	os.WriteFile(a, []byte("old file"), 0600)
	os.WriteFile(b, []byte("selected file"), 0600)
	m := New([]discovery.Application{{ID: "tool", Files: []discovery.File{{AppID: "tool", Path: a}, {AppID: "tool", Path: b}}}}, &catalog.Document{}, nil)
	defer m.Close()
	old := m.loadPreview()
	oldSelection := m.Selection
	m.FileIndex = 1
	current := m.loadPreview()
	m.Update(current())
	m.Update(old())
	if m.Preview.Plain != "selected file" {
		t.Fatal(m.Preview)
	}
	m.startWatch()
	_, cmd := m.Update(watchMsg{Selection: oldSelection})
	if cmd != nil {
		t.Fatal("stale watch event started a read")
	}
}
