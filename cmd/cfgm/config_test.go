package main

import (
	"os"
	"path/filepath"
	"testing"

	tea "charm.land/bubbletea/v2"

	"cfgm/internal/catalog"
	"cfgm/internal/discovery"
	"cfgm/internal/tui"
)

func TestConfigChangesAcrossRelaunch(t *testing.T) {
	env, home := fixture(t)
	file := filepath.Join(home, "custom.toml")
	raw := []byte("# preserve\nname = 'custom'\n")
	if err := os.WriteFile(file, raw, 0600); err != nil {
		t.Fatal(err)
	}
	m, _ := newBrowser(env)
	if err := catalog.Ensure(m.Catalog.Path); err != nil {
		t.Fatal(err)
	}
	config := "applications:\n  - id: my-tool\n    name: My Tool\n    paths: ['" + filepath.ToSlash(file) + "']\n"
	if err := os.WriteFile(m.Catalog.Path, []byte(config), 0600); err != nil {
		t.Fatal(err)
	}
	next, _ := newBrowser(env)
	if !hasFile(next.Apps, file) {
		t.Fatal(next.Apps)
	}
	if err := os.WriteFile(m.Catalog.Path, []byte("applications: []\n"), 0600); err != nil {
		t.Fatal(err)
	}
	final, _ := newBrowser(env)
	if hasFile(final.Apps, file) {
		t.Fatal(final.Apps)
	}
	got, err := os.ReadFile(file)
	if err != nil || string(got) != string(raw) {
		t.Fatal("managed file changed", err)
	}
}

func TestOpenConfigFromEmptyStartup(t *testing.T) {
	env, _ := fixture(t)
	m, err := newBrowser(env)
	if err != nil {
		t.Fatal(err)
	}
	_, prepare := m.Update(tea.KeyPressMsg{Code: 'o', Mod: tea.ModCtrl})
	if prepare == nil {
		t.Fatal("no config preparation")
	}
	_, open := m.Update(prepare())
	if open == nil {
		t.Fatalf("no editor handoff: %s", m.Dialog)
	}
	d := catalog.Load(m.Catalog.Path)
	if d.Missing || d.Err != nil {
		t.Fatal(d)
	}
	command := m.ConfigEditorCommand()
	if len(command.Args) != 2 || command.Args[1] != m.Catalog.Path {
		t.Fatal(command.Args)
	}
	// Returning from the config editor reloads discovery settings.
	raw := "applications:\n  - id: git\n    paths: ['~/external.conf']\n    replace_paths: true\n"
	if err = os.WriteFile(m.Catalog.Path, []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	m.Update(tui.ConfigEditorDoneMsg{})
	if len(m.Catalog.Entries) != 1 || !m.Catalog.Entries[0].ReplacePaths {
		t.Fatal(m.Catalog)
	}
	if len(m.Apps) != 0 {
		t.Fatal("results changed without processing scan messages")
	}
}

func TestConfigCreationFailureIsDismissible(t *testing.T) {
	env, home := fixture(t)
	m, err := newBrowser(env)
	if err != nil {
		t.Fatal(err)
	}
	blocked := filepath.Join(home, "not-a-directory")
	os.WriteFile(blocked, []byte("unchanged"), 0600)
	m.Catalog.Path = filepath.Join(blocked, "config.yml")
	_, prepare := m.Update(tea.KeyPressMsg{Code: 'o', Mod: tea.ModCtrl})
	_, handoff := m.Update(prepare())
	if handoff != nil || m.Dialog == "" {
		t.Fatal("creation failure did not stay in the UI")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.Dialog != "" {
		t.Fatal("cannot dismiss failure")
	}
	after, _ := os.ReadFile(blocked)
	if string(after) != "unchanged" {
		t.Fatal("creation failure changed existing bytes")
	}
}

func hasFile(apps []discovery.Application, path string) bool {
	for _, app := range apps {
		for _, file := range app.Files {
			if file.Path == path {
				return true
			}
		}
	}
	return false
}
