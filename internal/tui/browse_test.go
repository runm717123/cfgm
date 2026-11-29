package tui

import (
	"testing"

	tea "charm.land/bubbletea/v2"

	"cfgm/internal/catalog"
	"cfgm/internal/discovery"
)

func TestPanelNavigationPreservesSelection(t *testing.T) {
	m := New([]discovery.Application{{ID: "git", Files: []discovery.File{
		{AppID: "git", Path: "first"},
		{AppID: "git", Path: "selected"},
	}}}, &catalog.Document{}, nil)
	m.FileIndex = 1
	m.Update(tea.WindowSizeMsg{Width: 60, Height: 20})
	for _, step := range []struct {
		key  tea.KeyPressMsg
		want int
	}{
		{tea.KeyPressMsg{Code: 'l', Text: "l"}, 1},
		{tea.KeyPressMsg{Code: 'l', Text: "l"}, 2},
		{tea.KeyPressMsg{Code: 'l', Text: "l"}, 0},
		{tea.KeyPressMsg{Code: 'h', Text: "h"}, 2},
		{tea.KeyPressMsg{Code: 'h', Text: "h"}, 1},
		{tea.KeyPressMsg{Code: 'h', Text: "h"}, 0},
		{tea.KeyPressMsg{Code: tea.KeyTab}, 1},
		{tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift}, 0},
	} {
		m.Update(step.key)
		if m.Focus != step.want || m.Selected().Path != "selected" {
			t.Fatalf("after %s: focus=%d, selected=%+v", step.key.String(), m.Focus, m.Selected())
		}
	}
}

func TestPanelNavigationLettersRemainInputText(t *testing.T) {
	for _, screen := range []string{"search", "catalog form"} {
		t.Run(screen, func(t *testing.T) {
			m := New(nil, &catalog.Document{}, nil)
			if screen == "search" {
				m.Update(tea.KeyPressMsg{Code: '/', Text: "/"})
			} else {
				m.CatalogOpen = true
				m.Form = newForm(nil)
			}
			for _, key := range "hl" {
				m.Update(tea.KeyPressMsg{Code: key, Text: string(key)})
			}
			value := m.Search.Value()
			if m.Form != nil {
				value = m.Form.Fields[0].Value()
			}
			if value != "hl" || m.Focus != 0 {
				t.Fatalf("text=%q, panel=%d", value, m.Focus)
			}
		})
	}
}
