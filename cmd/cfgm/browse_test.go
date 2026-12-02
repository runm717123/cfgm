package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"cfgm/internal/catalog"
	"cfgm/internal/platform"
	"cfgm/internal/tui"
)

func fixture(t *testing.T) (func(string) string, string) {
	t.Helper()
	home := t.TempDir()
	env := map[string]string{"HOME": home, "USERPROFILE": home, "APPDATA": filepath.Join(home, "roaming"), "LOCALAPPDATA": filepath.Join(home, "local")}
	return func(k string) string { return env[k] }, home
}
func press(m *tui.Model, key string) { m.Update(tea.KeyPressMsg{Code: []rune(key)[0], Text: key}) }
func selectDiscoveredFile(t *testing.T, m *tui.Model, path string) {
	t.Helper()
	t.Cleanup(m.Close)
	m.Init()
	for m.Scanning {
		m.Update(m.WaitForScan()())
	}
	for a, app := range m.Apps {
		for f, file := range app.Files {
			if file.Path == path {
				m.AppIndex, m.FileIndex = a, f
				return
			}
		}
	}
	t.Fatalf("configuration was not automatically discovered: %s", path)
}
func TestBrowseStartup(t *testing.T) {
	env, home := fixture(t)
	os.MkdirAll(filepath.Join(home, ".codex"), 0700)
	p := filepath.Join(home, ".codex", "config.toml")
	os.WriteFile(p, []byte("hello = true"), 0600)
	m, err := newBrowser(env)
	if err != nil {
		t.Fatal(err)
	}
	selectDiscoveredFile(t, m, p)
	if !strings.Contains(m.View().Content, "codex") || m.Selected().Path != p {
		t.Fatal(m.View().Content)
	}
	m.Update(tea.WindowSizeMsg{Width: 20, Height: 3})
	if !strings.Contains(m.View().Content, "q quit") {
		t.Fatal(m.View())
	}
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	if m.Selected().Path != p {
		t.Fatal("lost selection")
	}
	_, cmd := m.Update(tea.KeyPressMsg{Code: 'q', Text: "q"})
	if cmd == nil {
		t.Fatal("quit missing")
	}
}
func TestEmptyStartup(t *testing.T) {
	env, _ := fixture(t)
	m, err := newBrowser(env)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(m.View().Content, "Ctrl+O config") {
		t.Fatal(m.View())
	}
}

func TestAllBuiltinsFromSelectedMatrix(t *testing.T) {
	env, _ := fixture(t)
	roots, err := platform.Resolve(env)
	if err != nil {
		t.Fatal(err)
	}
	expected := 0
	for _, definition := range (&catalog.Document{}).Definitions(roots) {
		for _, p := range definition.Paths {
			os.MkdirAll(filepath.Dir(p), 0700)
			if err := os.WriteFile(p, []byte("# fixture\nvalue = true\n"), 0600); err != nil {
				t.Fatal(err)
			}
			expected++
		}
	}
	m, err := newBrowser(env)
	if err != nil {
		t.Fatal(err)
	}
	actual := 0
	for _, app := range m.Apps {
		actual += len(app.Files)
	}
	if len(m.Apps) != len(catalog.BuiltinIDs()) || actual != expected {
		t.Fatalf("%d apps; %d/%d files", len(m.Apps), actual, expected)
	}
}

func TestStartupScansUnknownAppsWithCorrectNaming(t *testing.T) {
	env, home := fixture(t)
	roots, err := platform.Resolve(env)
	if err != nil {
		t.Fatal(err)
	}
	config := filepath.Join(home, ".config")
	unknown := filepath.Join(config, "never-registered", "settings.toml")
	standalone := filepath.Join(home, ".neovimconfig")
	os.MkdirAll(filepath.Dir(unknown), 0700)
	os.WriteFile(unknown, []byte("value=true\n"), 0600)
	os.WriteFile(standalone, []byte("value=true\n"), 0600)
	os.MkdirAll(filepath.Dir(roots.Catalog), 0700)
	raw := "applications: []\n"
	os.WriteFile(roots.Catalog, []byte(raw), 0600)
	m, err := newBrowser(env)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	m.Init()
	for m.Scanning {
		m.Update(m.WaitForScan()())
	}
	if !hasFile(m.Apps, unknown) || !hasFile(m.Apps, standalone) {
		t.Fatal(m.Apps)
	}
	for _, app := range m.Apps {
		for _, file := range app.Files {
			if file.Path != unknown && file.Path != standalone && file.Path != roots.Catalog {
				t.Fatalf("automatic discovery included files outside the user fixture: %s", file.Path)
			}
			if file.Path == unknown && app.Name != "never-registered" {
				t.Fatal(app)
			}
			if file.Path == standalone && app.ID != "" {
				t.Fatal("standalone config was assigned an app", app)
			}
		}
	}
}
