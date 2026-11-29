package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"cfgm/internal/catalog"
	"cfgm/internal/discovery"
)

func TestSearchOwnershipAndResize(t *testing.T) {
	m := New([]discovery.Application{{ID: "neovim", Name: "Neovim", Files: []discovery.File{{AppID: "neovim", Path: "/x/init.lua"}}}, {ID: "git", Name: "Git", Files: []discovery.File{{AppID: "git", Path: "/x/config"}}}}, &catalog.Document{}, nil)
	defer m.Close()
	for _, query := range []string{"nvm", "inla"} {
		results := m.matches(query)
		if len(results) != 1 || results[0].File.AppID != "neovim" {
			t.Fatal(query, results)
		}
	}
	if len(m.matches("xyzzy")) != 0 {
		t.Fatal("unexpected match")
	}
	m.Update(tea.KeyPressMsg{Code: '/', Text: "/"})
	m.Search.SetValue("inla")
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.Selected().AppID != "neovim" {
		t.Fatal(m.Selected())
	}
	m.Update(tea.WindowSizeMsg{Width: 30, Height: 10})
	if m.Selected().Path != "/x/init.lua" {
		t.Fatal("lost selection")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.Search.Value() != "" || m.Searching || len(m.Apps) != 2 {
		t.Fatal("reset failed")
	}
}

func TestDiagnosticsAreAccessible(t *testing.T) {
	m := New(nil, &catalog.Document{}, []string{"first error", "second error"})
	m.Update(tea.KeyPressMsg{Code: '?', Text: "?"})
	if m.Dialog == "" || !strings.Contains(m.View().Content, "second error") {
		t.Fatal(m.View().Content)
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.Dialog != "" {
		t.Fatal("dialog not dismissed")
	}
}
