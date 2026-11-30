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

func TestBrowseFileRowsKeepPanelBackground(t *testing.T) {
	for _, focus := range []int{0, 1} {
		t.Run(fmt.Sprintf("focus=%d", focus), func(t *testing.T) {
			m := browseFixture()
			m.Width, m.Height, m.Focus = 140, 30, focus
			view := m.View().Content
			lines := uv.NewStyledString(view).Lines(ansi.GraphemeWidth)
			plain := strings.Split(ansi.Strip(view), "\n")
			widths := m.browseWidths()
			fileStart := 1 + widths[0] + 1
			for y, line := range plain {
				if !strings.Contains(line, "│") {
					continue
				}
				want := panelBackground
				if strings.Contains(line, "› config.json") {
					want = color.RGBA{R: 0x28, G: 0x34, B: 0x48, A: 0xff}
					if focus == 1 {
						want = color.RGBA{R: 0x36, G: 0x4b, B: 0x78, A: 0xff}
					}
				}
				for x := fileStart + 2; x < fileStart+widths[1]-2; x++ {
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
			previewStart := 1 + widths[0] + 1 + widths[1] + 1
			for y, line := range plain {
				if !strings.Contains(line, "│") {
					continue
				}
				for x := previewStart + 1; x < previewStart+widths[2]-1; x++ {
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
	if !strings.Contains(header, "Config Manager (cfgm)  v0.1.0") || !strings.HasSuffix(strings.TrimSpace(header), "~/.docker/config.json") {
		t.Fatalf("header = %q", header)
	}
	for _, text := range []string{"1 Applications", "2 Files", "3 Preview", "docker", "config.json", "Detected", "JSON", "1–3 of 3 lines", "Ctrl+O config", "Ctrl+K Shortcuts"} {
		if !strings.Contains(view, text) {
			t.Fatalf("missing %q in:\n%s", text, view)
		}
	}
	if strings.Contains(header, "configurations") {
		t.Fatalf("header contains a configuration count: %q", header)
	}
	m.Focus = 1
	m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	header = strings.Split(ansi.Strip(m.View().Content), "\n")[1]
	if !strings.HasSuffix(strings.TrimSpace(header), "~/.docker/settings.json") {
		t.Fatalf("selection did not update the header: %q", header)
	}
}

func TestBrowseLayoutFitsTerminal(t *testing.T) {
	for _, empty := range []bool{false, true} {
		for _, width := range []int{28, 35, 60, 89, 90, 100, 140} {
			for _, height := range []int{10, 12, 20, 40} {
				for focus := 0; focus < 3; focus++ {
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
						if !strings.Contains(view, "Config Manager (cfgm)") || !strings.Contains(view, "q quit") && !strings.Contains(view, "q Quit") {
							t.Fatalf("missing title or quit help:\n%s", view)
						}
					})
				}
			}
		}
	}
}

func TestBrowseHeaderRetainsFilenameForLongPaths(t *testing.T) {
	m := browseFixture()
	m.Width = 100
	m.Apps[0].Files[0].Path = filepath.Join("/", strings.Repeat("long-directory/", 20), "selected.json")
	header := strings.Split(ansi.Strip(m.View().Content), "\n")[1]
	if !strings.Contains(header, "Config Manager (cfgm)") || !strings.Contains(header, "…") || !strings.HasSuffix(strings.TrimSpace(header), "selected.json") {
		t.Fatal(header)
	}
}

func TestBrowsePreviewWrapsAndScrollsWithLineNumbers(t *testing.T) {
	m := browseFixture()
	m.Width, m.Height, m.Focus = 90, 12, 2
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
