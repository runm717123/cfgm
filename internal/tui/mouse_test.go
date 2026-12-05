package tui

import (
	"fmt"
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"cfgm/internal/discovery"
)

func mouseTarget(t *testing.T, m *Model, label string) image.Point {
	t.Helper()
	view := ansi.Strip(m.View().Content)
	for y, line := range strings.Split(view, "\n") {
		if x := strings.Index(line, label); x >= 0 {
			return image.Pt(ansi.StringWidth(line[:x]), y)
		}
	}
	t.Fatalf("could not find %q in:\n%s", label, view)
	return image.Point{}
}

func mouseClick(m *Model, point image.Point) tea.Cmd {
	_, cmd := m.Update(tea.MouseClickMsg{X: point.X, Y: point.Y, Button: tea.MouseLeft})
	return cmd
}

func mouseWheel(m *Model, point image.Point, button tea.MouseButton) {
	m.Update(tea.MouseWheelMsg{X: point.X, Y: point.Y, Button: button})
}

func TestMouseSelectsVisibleApplicationAndFile(t *testing.T) {
	m := New(nil, nil, nil)
	t.Cleanup(m.Close)
	m.Home = t.TempDir()
	for i := range 8 {
		name := fmt.Sprintf("app-%d", i)
		app := discovery.Application{ID: name, Name: name}
		for j := range 7 {
			filename := fmt.Sprintf("app-%d-config-%d.toml", i, j)
			app.Files = append(app.Files, discovery.File{AppID: app.ID, Path: filepath.Join(m.Home, filename)})
		}
		m.Apps = append(m.Apps, app)
	}
	m.Width, m.Height = 140, 19
	m.AppIndex, m.FileIndex = 7, 5
	if m.View().MouseMode != tea.MouseModeCellMotion {
		t.Fatal("terminal mouse reporting is disabled")
	}
	m.Scroll, m.PageIndex = 3, 1
	if cmd := mouseClick(m, mouseTarget(t, m, "▸ app-5")); cmd == nil || m.AppIndex != 5 || m.FileIndex != 0 || m.Focus != browseTreeFocus || m.Scroll != 0 || m.PageIndex != 0 {
		t.Fatalf("application click selected %v in panel %d, page %d, row %d", m.Selected(), m.Focus, m.PageIndex, m.Scroll)
	}
	file := m.Apps[5].Files[4]
	if err := os.WriteFile(file.Path, []byte("selected_by_mouse = true\n"), 0600); err != nil {
		t.Fatal(err)
	}
	oldSelection := m.Selection
	if cmd := mouseClick(m, mouseTarget(t, m, "app-5-config-4.toml")); cmd == nil || m.Selected().Path != file.Path || m.Focus != browseTreeFocus || m.Selection == oldSelection {
		t.Fatalf("file row click selected %v in pane %d", m.Selected(), m.Focus)
	}
	if cmd := m.loadPreview(); cmd != nil {
		m.Update(cmd())
	}
	if !strings.Contains(m.Preview.Plain, "selected_by_mouse") {
		t.Fatal("preview did not load the clicked file", m.Preview)
	}
	if cmd := mouseClick(m, mouseTarget(t, m, "▾ app-5 ")); cmd != nil || m.Selected().Path != file.Path || m.Focus != browseTreeFocus {
		t.Fatal("clicking the selected application should preserve its file preview")
	}
	mouseClick(m, mouseTarget(t, m, "Preview"))
	mouseWheel(m, mouseTarget(t, m, "▾ app-5"), tea.MouseWheelDown)
	if m.FileIndex != 0 || m.Focus != browsePreviewFocus {
		t.Fatal("tree wheel did not move to the first file while preserving preview focus")
	}
}

func TestMouseFocusAndFooterInNarrowBrowse(t *testing.T) {
	m := browseFixture()
	t.Cleanup(m.Close)
	m.Update(tea.WindowSizeMsg{Width: 28, Height: 10})
	m.FileIndex = 1
	for _, step := range []struct {
		label string
		focus int
	}{{"2 Preview", browsePreviewFocus}, {"1 Tree", browseTreeFocus}} {
		mouseClick(m, mouseTarget(t, m, step.label))
		if m.Focus != step.focus || m.FileIndex != 1 {
			t.Fatalf("%s selected panel %d and file %d", step.label, m.Focus, m.FileIndex)
		}
	}
	search := mouseTarget(t, m, "/ Search")
	m.Update(tea.MouseReleaseMsg{X: search.X, Y: search.Y, Button: tea.MouseLeft})
	m.Update(tea.MouseClickMsg{X: search.X, Y: search.Y, Button: tea.MouseRight})
	if m.Searching {
		t.Fatal("release or right click activated the footer")
	}
	mouseClick(m, mouseTarget(t, m, "Ctrl+K"))
	if !m.HelpOpen {
		t.Fatal("help footer did not open help")
	}
	mouseClick(m, search)
	if m.Searching {
		t.Fatal("click fell through the help overlay")
	}
	mouseWheel(m, image.Pt(10, 5), tea.MouseWheelDown)
	if m.HelpScroll != 1 {
		t.Fatal("mouse wheel did not scroll help")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	mouseClick(m, search)
	if !m.Searching {
		t.Fatal("search footer did not start search")
	}
	m.Update(tea.WindowSizeMsg{Width: 20, Height: 3})
	if m.View().MouseMode != tea.MouseModeNone {
		t.Fatal("mouse reporting is active on resize guidance")
	}
}

func TestMouseSelectsSearchModeAndResults(t *testing.T) {
	for _, size := range []image.Point{{X: 100, Y: 30}, {X: 46, Y: 30}, {X: 28, Y: 10}} {
		t.Run(size.String(), func(t *testing.T) {
			m := searchFixture(t)
			m.Update(tea.WindowSizeMsg{Width: size.X, Height: size.Y})
			completeSearch(t, m, "model")
			cmd := mouseClick(m, mouseTarget(t, m, "Content"))
			if m.SearchMode != ContentSearch || m.Search.Value() != "model" || cmd == nil {
				t.Fatal("search mode click did not restart the query in content mode")
			}
			m.Update(cmd())
			if size.Y == 10 {
				mouseWheel(m, mouseTarget(t, m, "Results"), tea.MouseWheelDown)
			} else {
				mouseClick(m, mouseTarget(t, m, "~/.config/opencode"))
				if m.ResultIndex != 0 {
					t.Fatal("clicking a group heading changed the result")
				}
				mouseClick(m, mouseTarget(t, m, "3:"))
			}
			result := m.searchSelection()
			if result.File.AppID != "opencode" || result.Line != 3 {
				t.Fatal("mouse selected the wrong result", result)
			}
			m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
			if m.Searching || m.Selected().AppID != "opencode" {
				t.Fatal("Enter did not open the mouse-selected result")
			}
		})
	}
}
