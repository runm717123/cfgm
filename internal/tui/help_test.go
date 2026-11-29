package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"cfgm/internal/catalog"
)

func TestShortcutHelpPreservesDraftAndDialog(t *testing.T) {
	m := New(nil, &catalog.Document{}, nil)
	m.CatalogOpen = true
	m.Form = newForm(nil)
	m.Form.Fields[0].SetValue("draft")
	m.Dialog = "Confirm removal?"
	confirmed := false
	m.confirm = func() tea.Cmd { confirmed = true; return nil }
	m.Update(tea.KeyPressMsg{Code: 'k', Mod: tea.ModCtrl})
	if !strings.Contains(m.View().Content, "Ctrl+O") || !strings.Contains(m.View().Content, "Keyboard shortcuts") {
		t.Fatal(m.View().Content)
	}
	m.Update(tea.KeyPressMsg{Code: 'y', Text: "y"})
	if confirmed {
		t.Fatal("help confirmed underlying operation")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.HelpOpen || m.Form.Fields[0].Value() != "draft" || m.Dialog != "Confirm removal?" {
		t.Fatal("help lost underlying state")
	}
	m.Update(tea.KeyPressMsg{Code: 'y', Text: "y"})
	if !confirmed {
		t.Fatal("confirmation lost")
	}
}
func TestShortcutHelpScrollsInNarrowTerminal(t *testing.T) {
	m := New(nil, &catalog.Document{}, nil)
	m.Update(tea.WindowSizeMsg{Width: 35, Height: 12})
	m.Update(tea.KeyPressMsg{Code: 'k', Mod: tea.ModCtrl})
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnd})
	if !strings.Contains(m.View().Content, "Ctrl+S") {
		t.Fatal(m.View().Content)
	}
	m.Update(tea.KeyPressMsg{Code: 'k', Mod: tea.ModCtrl})
	if m.HelpOpen {
		t.Fatal("help did not close")
	}
}

func TestCatalogFormPreservesAndEditsDiscoveryOptions(t *testing.T) {
	enabled := false
	original := catalog.Entry{ID: "git", Paths: []string{"~/work"}, ReplacePaths: true, Enabled: &enabled, PlatformPaths: map[string][]string{"windows": {"~/windows-work"}}}
	m := New(nil, &catalog.Document{}, nil)
	m.Form = newForm(&original)
	m.CatalogOpen = true
	got := m.Form.entry()
	if !got.ReplacePaths || got.Enabled == nil || *got.Enabled || len(got.PlatformPaths) != 1 {
		t.Fatal(got)
	}
	m.Update(tea.KeyPressMsg{Code: 'r', Mod: tea.ModCtrl})
	m.Update(tea.KeyPressMsg{Code: 'd', Mod: tea.ModCtrl})
	got = m.Form.entry()
	if got.ReplacePaths || got.Enabled == nil || !*got.Enabled {
		t.Fatal(got)
	}
	if !original.ReplacePaths || *original.Enabled {
		t.Fatal("draft modified saved entry")
	}
}
