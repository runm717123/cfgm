package tui

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"

	"cfgm/internal/catalog"
)

func TestThemedScreensFitTerminalAndPaintBackground(t *testing.T) {
	screens := map[string]func(*Model){
		"shortcuts":     func(m *Model) { m.HelpOpen = true },
		"empty catalog": func(m *Model) { m.CatalogOpen = true },
		"catalog": func(m *Model) {
			m.CatalogOpen = true
			for i := range 30 {
				m.Catalog.Entries = append(m.Catalog.Entries, catalog.Entry{ID: fmt.Sprintf("app-%d", i), Name: "配置", Paths: []string{strings.Repeat("/path", 30)}})
			}
			m.CatalogIndex = 29
		},
		"add form": func(m *Model) { m.CatalogOpen = true; m.Form = newForm(nil) },
		"edit form": func(m *Model) {
			m.CatalogOpen = true
			m.Form = newForm(&catalog.Entry{ID: "fixture", Paths: []string{"/example"}})
		},
		"diagnostics": func(m *Model) { m.Dialog = "Diagnostics\n" + strings.Repeat("Long 配置 diagnostic ", 100) },
		"confirmation": func(m *Model) {
			m.Dialog = "Remove catalog registration fixture?"
			m.confirm = func() tea.Cmd { return nil }
		},
		"error":          func(m *Model) { m.Dialog = "Editor failed: set VISUAL or EDITOR." },
		"saved":          func(m *Model) { m.Dialog = "Catalog saved. Refreshing discovery." },
		"saving":         func(m *Model) { m.Saving = true },
		"opening config": func(m *Model) { m.OpeningCatalog = true },
		"search":         func(m *Model) { m.Searching = true },
	}
	for name, setup := range screens {
		for _, size := range [][2]int{{28, 10}, {35, 12}, {60, 24}, {100, 30}, {140, 40}} {
			t.Run(fmt.Sprintf("%s/%dx%d", name, size[0], size[1]), func(t *testing.T) {
				m := browseFixture()
				m.Width, m.Height = size[0], size[1]
				setup(m)
				view := m.View().Content
				lines := uv.NewStyledString(view).Lines(ansi.GraphemeWidth)
				if len(lines) > m.Height {
					t.Fatalf("%d lines exceed height %d", len(lines), m.Height)
				}
				for y, line := range lines {
					if len(line) > m.Width {
						t.Fatalf("row %d has width %d exceeding %d", y, len(line), m.Width)
					}
					for x, cell := range line {
						if cell.Style.Bg == nil {
							t.Fatalf("cell (%d,%d) uses the terminal background:\n%s", x, y, ansi.Strip(view))
						}
					}
				}
			})
		}
	}
}

func TestShortcutDialogGroupsKeysAndCentersCard(t *testing.T) {
	m := browseFixture()
	m.Width, m.Height, m.HelpOpen = 120, 40, true
	view := ansi.Strip(m.View().Content)
	for _, text := range []string{"Keyboard shortcuts", "Navigation", "Actions", "General", "Switch panel", "Ctrl+O", "Press Esc or Ctrl+K to close"} {
		if !strings.Contains(view, text) {
			t.Fatalf("missing %q in dialog:\n%s", text, view)
		}
	}
	for _, line := range strings.Split(view, "\n") {
		if strings.Contains(line, "╭") && strings.Index(line, "╭") != 21 {
			t.Fatalf("card is not centered: %q", line)
		}
	}
}

func TestWrappedDialogScrollsToFinalLine(t *testing.T) {
	m := browseFixture()
	m.Width, m.Height = 35, 12
	m.Dialog = strings.Repeat("long diagnostic ", 100) + "tail-marker"
	if strings.Contains(ansi.Strip(m.View().Content), "tail-marker") {
		t.Fatal("long dialog was not constrained")
	}
	for range 200 {
		m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	}
	if !strings.Contains(ansi.Strip(m.View().Content), "tail-marker") {
		t.Fatal("cannot reach final wrapped diagnostic")
	}
}

func TestFormKeepsFocusedAddedPathVisible(t *testing.T) {
	m := browseFixture()
	m.Width, m.Height, m.CatalogOpen = 35, 12, true
	m.Form = newForm(nil)
	for range 20 {
		m.Update(tea.KeyPressMsg{Code: 'n', Mod: tea.ModCtrl})
	}
	m.Form.Fields[m.Form.Focus].SetValue("last-path")
	view := ansi.Strip(m.View().Content)
	if !strings.Contains(view, "Path 21:") || !strings.Contains(view, "last-path") || !strings.Contains(view, "Ctrl+S save") {
		t.Fatal(view)
	}
}

func TestResizeGuidanceFitsTinyTerminalWithHelpOpen(t *testing.T) {
	m := browseFixture()
	m.HelpOpen = true
	for _, size := range [][2]int{{20, 3}, {1, 1}, {0, 0}} {
		m.Width, m.Height = size[0], size[1]
		view := m.View().Content
		if len(strings.Split(view, "\n")) > max(1, m.Height) {
			t.Fatal("resize guidance exceeded height")
		}
	}
}
