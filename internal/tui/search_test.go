package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"cfgm/internal/catalog"
	"cfgm/internal/discovery"
)

func searchFixture(t *testing.T) *Model {
	t.Helper()
	home := t.TempDir()
	var apps []discovery.Application
	for _, item := range []struct{ id, name, body string }{
		{"codex", "Unrelated display label", "model = \"gpt-5\"\napproval_policy = \"on-request\"\n"},
		{"opencode", "Other label", "{\n  \"theme\": \"dark\",\n  \"model\": \"provider/model-a\",\n  \"small_model\": \"provider/model-b\"\n}\n"},
	} {
		path := filepath.Join(home, ".config", item.id, "config.toml")
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(item.body), 0600); err != nil {
			t.Fatal(err)
		}
		apps = append(apps, discovery.Application{ID: item.id, Name: item.name, Files: []discovery.File{{AppID: item.id, Path: path}}})
	}
	m := New(apps, &catalog.Document{}, nil)
	m.Home = home
	t.Cleanup(m.Close)
	m.Update(tea.KeyPressMsg{Code: '/', Text: "/"})
	return m
}

func completeSearch(t *testing.T, m *Model, query string) {
	t.Helper()
	m.Search.SetValue(query)
	if cmd := m.startSearch(false); cmd != nil {
		m.Update(cmd())
	}
	if cmd := m.loadPreview(); cmd != nil {
		m.Update(cmd())
	}
}

func TestPathnameSearchUsesRegexAndPathsRatherThanApplicationLabels(t *testing.T) {
	m := searchFixture(t)
	if m.SearchMode != PathnameSearch {
		t.Fatal("pathname is not the default")
	}
	for _, tc := range []struct {
		query string
		want  int
	}{
		{"codex/config", 1}, {"^~/\\.config/opencode/", 1}, {"config\\.toml$", 2},
		{"Unrelated", 0}, {"cdx", 0}, {"CODEX", 0}, {"(?i)CODEX", 1},
	} {
		completeSearch(t, m, tc.query)
		if len(m.SearchResults) != tc.want {
			t.Fatalf("%q: %+v", tc.query, m.SearchResults)
		}
	}
	completeSearch(t, m, "[")
	if len(m.SearchResults) != 0 || !strings.Contains(m.SearchError, "Invalid regex") || !strings.Contains(m.View().Content, "Invalid regex") {
		t.Fatal("invalid regex was not shown inline", m.View().Content)
	}
}

func TestAgentSearchListsAFileOnceWhenScopesOverlap(t *testing.T) {
	m := searchFixture(t)
	m.Mode = AIAgentConfiguration
	path := m.Apps[0].Files[0].Path
	m.agents.files = []discovery.File{
		{AppID: "codex/global", Path: path},
		{AppID: "codex/local", Path: path},
	}
	completeSearch(t, m, "config")
	if result := m.searchSelection(); len(m.SearchResults) != 1 || result.File.Path != path {
		t.Fatalf("pathname results: %+v", m.SearchResults)
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	completeSearch(t, m, "model")
	if result := m.searchSelection(); len(m.SearchResults) != 1 || result.File.Path != path || result.Line != 1 {
		t.Fatalf("content results: %+v", m.SearchResults)
	}
}

func TestContentSearchMatchesReferenceGroupingPreviewAndKeyboard(t *testing.T) {
	m := searchFixture(t)
	m.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	if m.SearchMode != ContentSearch {
		t.Fatal("Tab did not select content mode")
	}
	completeSearch(t, m, "model")
	if len(m.SearchResults) != 3 {
		t.Fatal(m.SearchResults)
	}
	view := ansi.Strip(m.View().Content)
	for _, text := range []string{"Config Manager / Global Search", "Pathname", "Content", "3 matching lines", "2 files", "Regex", "Results", "Preview", "~/.config/codex/config.toml", "~/.config/opencode/config.toml", "3:", "Ctrl+E edit"} {
		if !strings.Contains(view, text) {
			t.Fatalf("missing %q: %s", text, view)
		}
	}
	if !strings.Contains(m.Preview.Plain, "gpt-5") {
		t.Fatal("first result has no live preview", m.Preview)
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	if cmd := m.loadPreview(); cmd != nil {
		m.Update(cmd())
	}
	if m.searchSelection().Line != 3 || !strings.Contains(m.Preview.Plain, "provider/model-a") {
		t.Fatal(m.searchSelection(), m.Preview)
	}
	if command := m.EditorCommand(); command.Args[len(command.Args)-1] != m.searchSelection().File.Path {
		t.Fatal("editing targets the browser selection instead of the search result", command.Args)
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.Searching || m.Selected().AppID != "opencode" {
		t.Fatal("Enter did not open the selected result", m.Selected())
	}
	m.Update(tea.KeyPressMsg{Code: '/', Text: "/"})
	if m.SearchMode != PathnameSearch {
		t.Fatal("new searches must default to pathname")
	}
}

func TestSearchModeSwitchingRetainsQueryAndEscapeRestoresBrowsing(t *testing.T) {
	m := searchFixture(t)
	original := m.Selected()
	completeSearch(t, m, "model")
	for i, want := range []SearchMode{ContentSearch, PathnameSearch, ContentSearch} {
		_, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyTab})
		if cmd != nil {
			m.Update(cmd())
		}
		if m.SearchMode != want || m.Search.Value() != "model" {
			t.Fatal(i, m.SearchMode, m.Search.Value())
		}
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.Searching || m.Search.Value() != "" || m.Selected().Path != original.Path {
		t.Fatal("Escape did not restore browsing", m.Selected())
	}
}

func TestStaleSearchAndPreviewCannotOverwriteNewQuery(t *testing.T) {
	m := searchFixture(t)
	m.Search.SetValue("codex")
	old := m.startSearch(false)
	m.Search.SetValue("opencode")
	current := m.startSearch(false)
	m.Update(current())
	m.Update(old())
	if len(m.SearchResults) != 1 || m.SearchResults[0].File.AppID != "opencode" {
		t.Fatal(m.SearchResults)
	}
	oldPreview := m.loadPreview()
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	currentPreview := m.loadPreview()
	m.Update(currentPreview())
	m.Update(oldPreview())
	if !strings.Contains(m.Preview.Plain, "gpt-5") {
		t.Fatal("stale search preview replaced browsing", m.Preview)
	}
}

func TestSearchLayoutFitsResizedTerminalAndHighlightsWholeLines(t *testing.T) {
	m := searchFixture(t)
	m.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	completeSearch(t, m, "model")
	for _, size := range [][2]int{{100, 30}, {70, 20}, {46, 22}, {28, 10}} {
		m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		if cmd := m.loadPreview(); cmd != nil {
			m.Update(cmd())
		}
		view := m.View().Content
		if len(strings.Split(view, "\n")) > size[1] {
			t.Fatalf("height exceeded %v: %s", size, view)
		}
		for _, line := range strings.Split(view, "\n") {
			if ansi.StringWidth(line) > size[0] {
				t.Fatalf("width exceeded %v: %q", size, line)
			}
		}
	}
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	completeSearch(t, m, "model")
	m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	if cmd := m.loadPreview(); cmd != nil {
		m.Update(cmd())
	}
	view := m.View().Content
	if !strings.Contains(view, "48;2;51;70;124") {
		t.Fatal("no full-line selection highlight", view)
	}
	if len(m.SearchResults) != 3 {
		t.Fatal("resize lost search results")
	}
}

func TestContentSearchKeepsValidResultsWhenAnotherFileDisappears(t *testing.T) {
	m := searchFixture(t)
	if err := os.Remove(m.Apps[0].Files[0].Path); err != nil {
		t.Fatal(err)
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	completeSearch(t, m, "model")
	if len(m.SearchResults) != 2 || m.SearchError == "" {
		t.Fatal("read failure hid valid matches or was silent", m.SearchResults, m.SearchError)
	}
}

func TestSearchRefreshesAfterDiscoveryWithoutLosingQueryOrSelection(t *testing.T) {
	m := searchFixture(t)
	completeSearch(t, m, "config")
	m.ResultIndex = 1
	selected := m.searchSelection().File.Path
	added := filepath.Join(m.Home, ".config", "new-tool", "config.toml")
	if err := os.MkdirAll(filepath.Dir(added), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(added, []byte("new = true\n"), 0600); err != nil {
		t.Fatal(err)
	}
	apps := append([]discovery.Application{{ID: "new-tool", Files: []discovery.File{{AppID: "new-tool", Path: added}}}}, m.Apps...)
	m.ScanGeneration = 1
	_, cmd := m.Update(scanMsg{Generation: 1, OK: true, Update: discovery.Update{Apps: apps, Progress: discovery.Progress{Done: true}}})
	if cmd == nil {
		t.Fatal("discovery did not refresh the active search")
	}
	m.Update(cmd())
	if m.Search.Value() != "config" || len(m.SearchResults) != 3 || m.searchSelection().File.Path != selected {
		t.Fatal("discovery changed the query or selected result", m.Search.Value(), m.SearchResults)
	}
}

func TestSearchHighlightCoversTheRowWithoutHighlightingSubstrings(t *testing.T) {
	row := searchLine("model = value", 35, true)
	if ansi.StringWidth(row) != 35 || !strings.Contains(ansi.Strip(row), "model = value") {
		t.Fatal(row)
	}
	if !strings.Contains(ansi.Cut(row, 0, 5), "48;2;51;70;124") || !strings.Contains(ansi.Cut(row, 34, 35), "48;2;51;70;124") {
		t.Fatal("selection does not cover the whole row", row)
	}
}

func TestSearchRefreshRetainsSelectionMadeWhileItRuns(t *testing.T) {
	m := searchFixture(t)
	completeSearch(t, m, "config")
	m.ScanGeneration = 1
	_, refresh := m.Update(scanMsg{
		Generation: 1,
		OK:         true,
		Update:     discovery.Update{Apps: m.Apps, Progress: discovery.Progress{Done: true}},
	})
	if refresh == nil {
		t.Fatal("scan did not refresh the active search")
	}

	m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	selected := m.searchSelection().File.Path
	if selected != m.Apps[1].Files[0].Path {
		t.Fatal("keyboard navigation did not select the second result")
	}
	m.Update(refresh())
	if got := m.searchSelection().File.Path; got != selected {
		t.Fatalf("refresh moved selection to %s, want %s", got, selected)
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
