package tui

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"cfgm/internal/agentconfig"
	"cfgm/internal/discovery"
	"cfgm/internal/files"
)

func TestAgentEditorRechecksAChangedSkillLink(t *testing.T) {
	home := t.TempDir()
	codexHome := filepath.Join(home, ".codex")
	bundle := filepath.Join(codexHome, "plugins", "review-kit")
	protected := filepath.Join(bundle, "skills", "review", "SKILL.md")
	standalone := filepath.Join(home, "standalone.md")
	linked := filepath.Join(home, ".agents", "skills", "linked", "SKILL.md")
	for _, path := range []string{filepath.Join(bundle, "plugin.json"), protected, standalone} {
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("fixture\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Dir(linked), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(standalone, linked); err != nil {
		t.Fatal(err)
	}

	m := New(nil, nil, nil)
	t.Cleanup(m.Close)
	m.Mode = AIAgentConfiguration
	m.ScanAgents = func(ctx context.Context) agentconfig.Result {
		return agentconfig.Discover(ctx, agentconfig.Roots{Home: home, CodexHome: codexHome})
	}
	m.Update(m.startAgentScan()())
	if chosen := m.Selected(); chosen.Path != linked || chosen.ReadOnly {
		t.Fatalf("expected editable linked skill, got %+v", chosen)
	}

	if err := os.Remove(linked); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(protected, linked); err != nil {
		t.Fatal(err)
	}
	_, cmd := m.Update(tea.KeyPressMsg{Code: 'e'})
	if cmd != nil || m.Dialog != "Plugin files are read-only in cfgm." {
		t.Fatalf("expected read-only warning for the new target, got dialog %q", m.Dialog)
	}
}

func TestAgentRescanResetsBrowsePageWhenSearchIsOpen(t *testing.T) {
	dir := t.TempDir()
	original := filepath.Join(dir, "original.md")
	replacement := filepath.Join(dir, "replacement.md")
	if err := os.WriteFile(original, []byte(strings.Repeat("original\n", 5000)), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(replacement, []byte("replacement preview\n"), 0600); err != nil {
		t.Fatal(err)
	}
	path := original
	m := New(nil, nil, nil)
	t.Cleanup(m.Close)
	m.Mode = AIAgentConfiguration
	m.ScanAgents = func(context.Context) agentconfig.Result {
		file := discovery.File{Path: path, AppID: "codex/global"}
		return agentconfig.Result{Agents: []agentconfig.Node{{Key: path, File: file}}}
	}
	m.Update(m.startAgentScan()())
	m.Preview = files.Preview(original, "codex/global", 0)
	m.Update(tea.KeyPressMsg{Code: tea.KeyPgDown})
	if m.PageIndex != 1 {
		t.Fatal("expected to advance the original file's preview")
	}

	path = replacement
	_, rescan := m.Update(tea.KeyPressMsg{Code: 'r'})
	m.Update(tea.KeyPressMsg{Code: '/'})
	m.Update(rescan())
	_, reload := m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	commands := reload().(tea.BatchMsg)
	m.Update(commands[0]())
	if m.Selected().Path != replacement || m.PageIndex != 0 || !strings.Contains(m.Preview.Plain, "replacement preview") {
		t.Fatalf("replacement preview: path=%q page=%d text=%q", m.Selected().Path, m.PageIndex, m.Preview.Plain)
	}
}
