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

func TestCatalogAcrossRelaunch(t *testing.T) {
	env, home := fixture(t)
	file := filepath.Join(home, "custom.toml")
	raw := []byte("# preserve\nname = 'custom'\n")
	os.WriteFile(file, raw, 0600)
	m, _ := newBrowser(env)
	press(m, "c")
	press(m, "a")
	if m.Form == nil {
		t.Fatal("missing form")
	}
	m.Form.Fields[0].SetValue("my-tool")
	m.Form.Fields[1].SetValue("My Tool")
	m.Form.Fields[2].SetValue(file)
	_, cmd := m.Update(tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
	if cmd == nil {
		t.Fatal("missing save command")
	}
	m.Update(cmd())
	if len(m.Catalog.Entries) != 1 {
		t.Fatalf("%+v %s", m.Catalog, m.Dialog)
	}
	next, _ := newBrowser(env)
	if !hasFile(next.Apps, file) {
		t.Fatal(next.Apps)
	}
	press(next, "c")
	press(next, "d")
	next.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if len(catalog.Load(next.Catalog.Path).Entries) != 1 {
		t.Fatal("cancel removed entry")
	}
	press(next, "d")
	_, cmd = next.Update(tea.KeyPressMsg{Code: 'y', Text: "y"})
	if cmd == nil {
		t.Fatal("missing removal")
	}
	next.Update(cmd())
	final, _ := newBrowser(env)
	if hasFile(final.Apps, file) {
		t.Fatal(final.Apps)
	}
	got, _ := os.ReadFile(file)
	if string(got) != string(raw) {
		t.Fatal("managed file changed")
	}
}

func TestExternalCatalogAndInAppEdits(t *testing.T) {
	env, home := fixture(t)
	m, _ := newBrowser(env)
	os.MkdirAll(filepath.Dir(m.Catalog.Path), 0700)
	p := filepath.Join(home, "external.txt")
	os.WriteFile(p, []byte("untouched"), 0600)
	e := catalog.Entry{ID: "tool", Name: "Tool", Paths: []string{p}}
	_, err := m.Catalog.Save("", &e)
	if err != nil {
		t.Fatal(err)
	}
	m, _ = newBrowser(env)
	press(m, "c")
	press(m, "e")
	m.Form.Fields[1].SetValue("Changed Tool")
	_, cmd := m.Update(tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
	m.Update(cmd())
	if got := catalog.Load(m.Catalog.Path).Entries[0].Name; got != "Changed Tool" {
		t.Fatal(got)
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	press(m, "e")
	m.Form.Fields[2].SetValue("")
	m.Update(tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
	if m.Dialog == "" {
		t.Fatal("missing confirmation")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if len(catalog.Load(m.Catalog.Path).Entries) != 1 {
		t.Fatal("cancel changed registration")
	}
	m.Update(tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
	_, cmd = m.Update(tea.KeyPressMsg{Code: 'y', Text: "y"})
	m.Update(cmd())
	if len(catalog.Load(m.Catalog.Path).Entries) != 0 {
		t.Fatal("final path did not remove entry")
	}
}

func TestOpenCatalogFromEmptyStartup(t *testing.T) {
	env, _ := fixture(t)
	m, err := newBrowser(env)
	if err != nil {
		t.Fatal(err)
	}
	_, prepare := m.Update(tea.KeyPressMsg{Code: 'o', Mod: tea.ModCtrl})
	if prepare == nil {
		t.Fatal("no catalog preparation")
	}
	_, open := m.Update(prepare())
	if open == nil {
		t.Fatalf("no editor handoff: %s", m.Dialog)
	}
	d := catalog.Load(m.Catalog.Path)
	if d.Missing || d.Err != nil {
		t.Fatal(d)
	}
	command := m.CatalogEditorCommand()
	if len(command.Args) != 2 || command.Args[1] != m.Catalog.Path {
		t.Fatal(command.Args)
	}
	// Returning from an external catalog edit must update the save snapshot.
	e := catalog.Entry{ID: "git", Paths: []string{"~/external.conf"}, ReplacePaths: true}
	if _, err = d.Save("", &e); err != nil {
		t.Fatal(err)
	}
	m.Update(tui.CatalogEditorDoneMsg{})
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
