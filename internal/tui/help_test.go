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

func TestQClosesTopDialogAndCancelsConfirmation(t *testing.T) {
	m := New(nil, &catalog.Document{}, nil)
	defer m.Close()
	m.CatalogOpen = true
	m.Form = newForm(nil)
	m.Form.Fields[0].SetValue("draft")
	m.Dialog = "Confirm removal?"
	m.DialogScroll = 3
	confirmed := false
	m.confirm = func() tea.Cmd { confirmed = true; return nil }
	m.HelpOpen = true
	q := tea.KeyPressMsg{Code: 'q', Text: "q"}

	_, cmd := m.Update(q)
	if cmd != nil || m.HelpOpen || m.Dialog != "Confirm removal?" || m.confirm == nil || m.Form.Fields[0].Value() != "draft" {
		t.Fatal("q did not close only the shortcuts dialog")
	}
	_, cmd = m.Update(q)
	if cmd != nil || m.Dialog != "" || m.DialogScroll != 0 || m.confirm != nil || confirmed || m.Form.Fields[0].Value() != "draft" {
		t.Fatal("q did not cancel the confirmation while preserving the draft")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	_, cmd = m.Update(q)
	if cmd != nil || m.CatalogOpen {
		t.Fatal("q did not return from the catalog to browsing")
	}
	_, cmd = m.Update(q)
	if cmd == nil {
		t.Fatal("q no longer quits from browsing")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatal("q did not issue a quit command from browsing")
	}
}

func TestQRemainsTextInSearchAndCatalogFields(t *testing.T) {
	for _, screen := range []string{"search", "ID", "name", "path"} {
		t.Run(screen, func(t *testing.T) {
			m := New(nil, &catalog.Document{}, nil)
			defer m.Close()
			if screen == "search" {
				m.Searching = true
				m.Search.Focus()
			} else {
				m.CatalogOpen = true
				m.Form = newForm(nil)
				for (screen == "name" && m.Form.Focus < 1) || (screen == "path" && m.Form.Focus < 2) {
					m.Update(tea.KeyPressMsg{Code: tea.KeyTab})
				}
			}
			m.HelpOpen = true
			m.Update(tea.KeyPressMsg{Code: 'q', Text: "q"})
			if m.HelpOpen {
				t.Fatal("q did not close help above a text input")
			}
			m.Update(tea.KeyPressMsg{Code: 'q', Text: "q"})
			value := m.Search.Value()
			if screen == "search" {
				if !m.Searching {
					t.Fatal("q closed search")
				}
			} else {
				if m.Form == nil || !m.CatalogOpen {
					t.Fatal("q closed the form")
				}
				value = m.Form.Fields[m.Form.Focus].Value()
			}
			if value != "q" {
				t.Fatalf("input = %q, want q", value)
			}
		})
	}
}
