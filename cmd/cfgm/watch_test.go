package main

import (
	"os"
	"path/filepath"
	"testing"

	tea "charm.land/bubbletea/v2"

	"cfgm/internal/tui"
)

func TestStalePreviewRejected(t *testing.T) {
	env, home := fixture(t)
	os.MkdirAll(filepath.Join(home, ".codex"), 0700)
	p := filepath.Join(home, ".codex", "config.toml")
	os.WriteFile(p, []byte("first"), 0600)
	m, _ := newBrowser(env)
	selectDiscoveredFile(t, m, p)
	defer m.Close()
	old := m.Init()
	os.WriteFile(p, []byte("second"), 0600)
	m.Update(tui.EditorDoneMsg{})
	oldResult := old().(tea.BatchMsg)[0]()
	m.Update(oldResult)
	if m.Preview.Plain != "" {
		t.Fatal("stale result accepted")
	}
}
