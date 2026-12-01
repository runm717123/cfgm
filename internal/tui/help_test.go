package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"cfgm/internal/catalog"
)

func TestShortcutHelpPreservesSearchAndDialog(t *testing.T) {
	m := New(nil, &catalog.Document{}, nil)
	m.Searching = true
	m.Search.SetValue("query")
	m.Dialog = "Editor failed"
	m.Update(tea.KeyPressMsg{Code: 'k', Mod: tea.ModCtrl})
	if !strings.Contains(m.View().Content, "Ctrl+O") || !strings.Contains(m.View().Content, "Keyboard shortcuts") {
		t.Fatal(m.View().Content)
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.HelpOpen || m.Search.Value() != "query" || m.Dialog != "Editor failed" {
		t.Fatal("help lost underlying state")
	}
}
func TestShortcutHelpScrollsInNarrowTerminal(t *testing.T) {
	m := New(nil, &catalog.Document{}, nil)
	m.Update(tea.WindowSizeMsg{Width: 35, Height: 12})
	m.Update(tea.KeyPressMsg{Code: 'k', Mod: tea.ModCtrl})
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnd})
	if !strings.Contains(m.View().Content, "Delete next character") {
		t.Fatal(m.View().Content)
	}
	m.Update(tea.KeyPressMsg{Code: 'k', Mod: tea.ModCtrl})
	if m.HelpOpen {
		t.Fatal("help did not close")
	}
}

func TestQClosesTopDialogBeforeQuitting(t *testing.T) {
	m := New(nil, &catalog.Document{}, nil)
	defer m.Close()
	m.Dialog = "Editor failed"
	m.DialogScroll = 3
	m.HelpOpen = true
	q := tea.KeyPressMsg{Code: 'q', Text: "q"}
	_, cmd := m.Update(q)
	if cmd != nil || m.HelpOpen || m.Dialog != "Editor failed" {
		t.Fatal("q did not close only the shortcuts dialog")
	}
	_, cmd = m.Update(q)
	if cmd != nil || m.Dialog != "" || m.DialogScroll != 0 {
		t.Fatal("q did not dismiss the dialog")
	}
	_, cmd = m.Update(q)
	if cmd == nil {
		t.Fatal("q no longer quits from browsing")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatal("q did not issue a quit command from browsing")
	}
}

func TestQRemainsTextInSearch(t *testing.T) {
	m := New(nil, &catalog.Document{}, nil)
	defer m.Close()
	m.Searching = true
	m.Search.Focus()
	m.HelpOpen = true
	q := tea.KeyPressMsg{Code: 'q', Text: "q"}
	m.Update(q)
	if m.HelpOpen {
		t.Fatal("q did not close help above search")
	}
	m.Update(q)
	if !m.Searching || m.Search.Value() != "q" {
		t.Fatalf("searching=%v, input=%q", m.Searching, m.Search.Value())
	}
}
