package tui

import (
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"

	"cfgm/internal/catalog"
	"cfgm/internal/discovery"
	"cfgm/internal/files"
)

func browseFixture() *Model {
	m := New([]discovery.Application{{ID: "docker", Name: "docker", Files: []discovery.File{
		{AppID: "docker", Path: "/home/example/.docker/config.json"},
		{AppID: "docker", Path: "/home/example/.docker/settings.json"},
	}}}, &catalog.Document{}, nil)
	m.Home = "/home/example"
	m.Version = "v0.1.0"
	m.Preview = files.Page{Plain: "{\n  \"credsStore\": \"desktop.exe\"\n}\n", Status: files.Available}
	return m
}

func TestBrowseTreeRowsKeepPanelBackground(t *testing.T) {
	for _, focus := range []int{browseTreeFocus, browsePreviewFocus} {
		t.Run(fmt.Sprintf("focus=%d", focus), func(t *testing.T) {
			m := browseFixture()
			m.Width, m.Height, m.Focus = 140, 30, focus
			view := m.View().Content
			lines := uv.NewStyledString(view).Lines(ansi.GraphemeWidth)
			plain := strings.Split(ansi.Strip(view), "\n")
			widths := m.browseWidths()
			treeStart := browsePaddingX
			for y, line := range plain {
				tree, _, found := strings.Cut(line, "│")
				if !found {
					continue
				}
				want := panelBackground
				if strings.Contains(tree, "config.json") {
					if strings.TrimSpace(tree) != "config.json" {
						t.Fatalf("selected filename has a marker: %q", tree)
					}
					want = color.RGBA{R: 0x28, G: 0x34, B: 0x48, A: 0xff}
					if focus == browseTreeFocus {
						want = color.RGBA{R: 0x36, G: 0x4b, B: 0x78, A: 0xff}
					}
				}
				for x := treeStart + 1; x < treeStart+widths[browseTreeFocus]-1; x++ {
					background := lines[y][x].Style.Bg
					if background == nil || color.NRGBAModel.Convert(background) != color.NRGBAModel.Convert(want) {
						t.Fatalf("file panel cell (%d,%d) has background %v, want %v", x, y, background, want)
					}
				}
			}
		})
	}
}

func TestHighlightedPreviewKeepsPanelBackground(t *testing.T) {
	for _, fixture := range []struct{ name, appID, content string }{
		{"config", "git", "[alias]\n\tbackup = commit -am backup\n\n[core]\n\teditor = nvim\n\tprogram = \"" + strings.Repeat("/long/path", 12) + "\"\n"},
		{"config.json", "tool", "{\n  \"name\": \"fixture\",\n  \"enabled\": true\n}\n"},
		{"config.toml", "tool", "[tool]\nname = 'fixture'\nenabled = true\n"},
		{"config.fish", "tool", "# fixture\nset -gx EDITOR nvim\n"},
		{"init.lua", "tool", "-- fixture\nreturn { enabled = true }\n"},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), fixture.name)
			if err := os.WriteFile(path, []byte(fixture.content), 0600); err != nil {
				t.Fatal(err)
			}
			m := browseFixture()
			m.Width, m.Height = 140, 30
			m.Apps[0].Files[0] = discovery.File{AppID: fixture.appID, Path: path}
			m.Update(m.loadPreview()())
			if m.Preview.Status != files.Available || !strings.Contains(m.Preview.Styled, "\x1b[") {
				t.Fatal("fixture did not produce a highlighted preview")
			}
			view := m.View().Content
			lines := uv.NewStyledString(view).Lines(ansi.GraphemeWidth)
			plain := strings.Split(ansi.Strip(view), "\n")
			widths := m.browseWidths()
			previewStart := browsePaddingX + widths[browseTreeFocus] + 1
			for y, line := range plain {
				if !strings.Contains(line, "│") {
					continue
				}
				for x := previewStart + 1; x < previewStart+widths[browsePreviewFocus]-1; x++ {
					background := lines[y][x].Style.Bg
					if background == nil || color.NRGBAModel.Convert(background) != color.NRGBAModel.Convert(panelBackground) {
						t.Fatalf("preview cell (%d,%d) has background %v, want %v", x, y, background, panelBackground)
					}
				}
			}
		})
	}
}

func TestBrowseDesignShowsSelectedPathAndFileDetails(t *testing.T) {
	m := browseFixture()
	defer m.Close()
	m.Width, m.Height = 140, 30
	view := ansi.Strip(m.View().Content)
	t.Log("\n" + view)
	header := strings.Split(view, "\n")[1]
	if strings.TrimSpace(header) != "cfgm  v0.1.0" {
		t.Fatalf("header = %q", header)
	}
	for _, text := range []string{"▾ docker", "config.json", "settings.json", "~/.docker/config.json", "Detected", "Preview · JSON", "1–3 of 3 lines", "Ctrl+O config", "Ctrl+K Shortcuts"} {
		if !strings.Contains(view, text) {
			t.Fatalf("missing %q in:\n%s", text, view)
		}
	}
	if strings.Index(view, "Preview · JSON") > strings.Index(view, "~/.docker/config.json") {
		t.Fatalf("selected path appears above the preview pane:\n%s", view)
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	if view := ansi.Strip(m.View().Content); !strings.Contains(view, "~/.docker/settings.json") {
		t.Fatalf("selection did not update the preview path:\n%s", view)
	}
}

func TestBrowseLayoutFitsTerminal(t *testing.T) {
	for _, empty := range []bool{false, true} {
		for _, width := range []int{28, 35, 60, 89, 90, 100, 140} {
			for _, height := range []int{10, 12, 20, 40} {
				for focus := browseTreeFocus; focus <= browsePreviewFocus; focus++ {
					t.Run(fmt.Sprintf("empty=%t/%dx%d/focus=%d", empty, width, height, focus), func(t *testing.T) {
						m := browseFixture()
						m.Width, m.Height, m.Focus = width, height, focus
						if empty {
							m.Apps = nil
						} else {
							m.Apps[0].Name = strings.Repeat("配置", 30) + "\nunsafe\x1b[2J"
							m.Apps[0].Files[0].Path = "/home/example/" + strings.Repeat("配置/", 30) + "settings.json"
							m.Apps[0].Files[0].Reason = strings.Repeat("discovery reason ", 30)
							m.Diagnostics = []string{strings.Repeat("diagnostic ", 30)}
							m.Preview = files.Page{Plain: strings.Repeat("very long 配置 line ", 100), Status: files.Available}
						}
						view := ansi.Strip(m.View().Content)
						lines := strings.Split(view, "\n")
						if len(lines) > height {
							t.Fatalf("%d rows exceed %d:\n%s", len(lines), height, view)
						}
						for _, line := range lines {
							if ansi.StringWidth(line) > width {
								t.Fatalf("row width %d exceeds %d: %q", ansi.StringWidth(line), width, line)
							}
						}
						if !strings.Contains(view, "cfgm") || !strings.Contains(view, "q Quit") {
							t.Fatalf("missing title or quit help:\n%s", view)
						}
					})
				}
			}
		}
	}
}

func TestBrowsePanesRetainFilenameForLongPaths(t *testing.T) {
	m := browseFixture()
	m.Width = 100
	m.Apps[0].Files[0].Path = filepath.Join("/", strings.Repeat("long-directory/", 20), "selected.json")
	view := ansi.Strip(m.View().Content)
	treeHasFilename, previewHasFilename := false, false
	for _, line := range strings.Split(view, "\n") {
		tree, preview, found := strings.Cut(line, "│")
		if !found {
			continue
		}
		if strings.Contains(tree, "…") && strings.HasSuffix(strings.TrimSpace(tree), "selected.json") {
			treeHasFilename = true
		}
		if strings.Contains(preview, "…") && strings.HasSuffix(strings.TrimSpace(preview), "selected.json") {
			previewHasFilename = true
		}
	}
	if !treeHasFilename || !previewHasFilename {
		t.Fatal(view)
	}
}

func TestBrowsePreviewWrapsAndScrollsWithLineNumbers(t *testing.T) {
	m := browseFixture()
	m.Width, m.Height, m.Focus = 90, 12, browsePreviewFocus
	m.Preview = files.Page{Plain: strings.Repeat("long line ", 15) + "\ntail-marker\n", Status: files.Available}
	for range 30 {
		m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	}
	view := ansi.Strip(m.View().Content)
	if !strings.Contains(view, "tail-marker") || !strings.Contains(view, "2–2 of 2 lines") {
		t.Fatalf("preview did not reach the last numbered line:\n%s", view)
	}
	m.Preview.Status = files.Missing
	view = ansi.Strip(m.View().Content)
	if !strings.Contains(view, "missing") || strings.Contains(view, "tail-marker") || strings.Contains(view, "of 2 lines") {
		t.Fatalf("unavailable file retained stale preview:\n%s", view)
	}
}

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
		{tea.KeyPressMsg{Code: '2'}, browsePreviewFocus},
		{tea.KeyPressMsg{Code: 'h', Text: "h"}, browsePreviewFocus},
		{tea.KeyPressMsg{Code: 'l', Text: "l"}, browsePreviewFocus},
		{tea.KeyPressMsg{Code: '1'}, browseTreeFocus},
		{tea.KeyPressMsg{Code: tea.KeyTab}, browsePreviewFocus},
		{tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift}, browseTreeFocus},
	} {
		m.Update(step.key)
		if m.Focus != step.want || m.Selected().Path != "selected" {
			t.Fatalf("after %s: focus=%d, selected=%+v", step.key.String(), m.Focus, m.Selected())
		}
	}
}

func TestBrowseTreeMovesThroughAppsAndTheirFiles(t *testing.T) {
	m := browseFixture()
	t.Cleanup(m.Close)
	m.Apps = append(m.Apps, discovery.Application{ID: "git", Name: "git", Files: []discovery.File{
		{AppID: "git", Path: filepath.Join(m.Home, ".config", "git", "config")},
		{AppID: "git", Path: filepath.Join(m.Home, ".config", "git", "work", "config")},
	}})
	if view := ansi.Strip(m.View().Content); !strings.Contains(view, "▸ git") || strings.Contains(view, "work/config") {
		t.Fatal(view)
	}
	for _, step := range []struct {
		key       rune
		appID     string
		file      int
		onApp     bool
		wantLabel string
	}{
		{'j', "docker", 1, false, "settings.json"},
		{'k', "docker", 0, false, "config.json"},
		{tea.KeyDown, "docker", 1, false, "settings.json"},
		{'l', "git", 0, true, "▾ git"},
		{tea.KeyDown, "git", 0, false, "config"},
		{tea.KeyDown, "git", 1, false, filepath.Join("work", "config")},
		{tea.KeyLeft, "git", 1, true, "▾ git"},
		{'h', "docker", 0, true, "▾ docker"},
		{tea.KeyRight, "git", 0, true, "▾ git"},
		{tea.KeyUp, "docker", 1, false, "settings.json"},
		{tea.KeyUp, "docker", 0, false, "config.json"},
		{'h', "docker", 0, true, "▾ docker"},
	} {
		m.Update(tea.KeyPressMsg{Code: step.key})
		view := ansi.Strip(m.View().Content)
		if m.Focus != browseTreeFocus || m.treeOnApp != step.onApp ||
			m.Selected().AppID != step.appID || m.FileIndex != step.file || !strings.Contains(view, step.wantLabel) {
			t.Fatalf("after %v: selected %+v in:\n%s", step.key, m.Selected(), view)
		}
	}
}

func TestBrowseTreeKeepsScrollPositionWhenChangingBranches(t *testing.T) {
	m := New(nil, nil, nil)
	t.Cleanup(m.Close)
	m.Home = t.TempDir()
	for i := range 15 {
		name := fmt.Sprintf("app-%02d", i)
		m.Apps = append(m.Apps, discovery.Application{ID: name, Name: name, Files: []discovery.File{
			{AppID: name, Path: filepath.Join(m.Home, name, "first.toml")},
			{AppID: name, Path: filepath.Join(m.Home, name, "second.toml")},
		}})
	}
	m.Width, m.Height, m.AppIndex = 100, 12, 10
	m.Update(tea.KeyPressMsg{Code: 'j'})
	top := mouseTarget(t, m, "▸ app-09").Y
	m.Update(tea.KeyPressMsg{Code: 'k'})
	if got := mouseTarget(t, m, "▸ app-09").Y; got != top {
		t.Fatalf("moving the cursor within the viewport moved app-09 from row %d to %d", top, got)
	}
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 14})
	clicked := mouseTarget(t, m, "▸ app-11")
	m.Update(tea.KeyPressMsg{Code: 'l'})
	if got := mouseTarget(t, m, "▾ app-11").Y; got != clicked.Y {
		t.Fatalf("expanding app-11 moved its header from row %d to %d", clicked.Y, got)
	}
	clicked = mouseTarget(t, m, "▾ app-10")
	mouseClick(m, clicked)
	if got := mouseTarget(t, m, "▾ app-10").Y; got != clicked.Y {
		t.Fatalf("clicking app-10 moved its header from row %d to %d", clicked.Y, got)
	}
}

func TestReloadCanKeepOnlySelectedAppExpanded(t *testing.T) {
	m := browseFixture()
	t.Cleanup(m.Close)
	m.Apps = append(m.Apps, discovery.Application{ID: "git", Name: "git", Files: []discovery.File{
		{AppID: "git", Path: filepath.Join(m.Home, ".gitconfig")},
	}})
	m.Update(tea.KeyPressMsg{Code: 'l'})
	view := ansi.Strip(m.View().Content)
	if !strings.Contains(view, "▾ docker") || !strings.Contains(view, "settings.json") || !strings.Contains(view, "▾ git") {
		t.Fatalf("apps should stay expanded by default:\n%s", view)
	}

	path := filepath.Join(t.TempDir(), "config.yml")
	if err := os.WriteFile(path, []byte("browse:\n  keep_apps_expanded: false\n"), 0600); err != nil {
		t.Fatal(err)
	}
	m.Update(scanMsg{OK: true, Update: discovery.Update{
		Apps: m.Apps, Catalog: catalog.Load(path), Progress: discovery.Progress{Done: true},
	}})
	view = ansi.Strip(m.View().Content)
	if m.Selected().AppID != "git" || !strings.Contains(view, "▸ docker") || strings.Contains(view, "settings.json") {
		t.Fatalf("reload should collapse inactive apps and keep the selection:\n%s", view)
	}
	m.Update(tea.KeyPressMsg{Code: 'h'})
	view = ansi.Strip(m.View().Content)
	if !strings.Contains(view, "▸ git") || strings.Contains(view, ".gitconfig") || !strings.Contains(view, "settings.json") {
		t.Fatalf("selection should expand only the newly selected app:\n%s", view)
	}
}

func TestPanelNavigationLettersRemainSearchText(t *testing.T) {
	m := New(nil, &catalog.Document{}, nil)
	defer m.Close()
	m.Update(tea.KeyPressMsg{Code: '/', Text: "/"})
	for _, key := range "hl" {
		m.Update(tea.KeyPressMsg{Code: key, Text: string(key)})
	}
	if m.Search.Value() != "hl" || m.Focus != 0 {
		t.Fatalf("text=%q, panel=%d", m.Search.Value(), m.Focus)
	}
}
