package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"cfgm/internal/platform"
	"cfgm/internal/tui"
)

func TestEditorPreferencesAndFailure(t *testing.T) {
	env, home := fixture(t)
	os.MkdirAll(filepath.Join(home, ".codex"), 0700)
	p := filepath.Join(home, ".codex", "config.toml")
	raw := []byte("# unchanged\na = 1\n")
	os.WriteFile(p, raw, 0600)
	m, err := newBrowser(env)
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct{ visual, editor, source, exe string }{{"visual editor", "other", "VISUAL", "visual editor"}, {"", "other", "EDITOR", "other"}, {"", "", "fallback", platform.Editor(func(string) string { return "" }).Executable}}
	for _, tc := range cases {
		m.Getenv = func(k string) string {
			if k == "VISUAL" {
				return tc.visual
			}
			if k == "EDITOR" {
				return tc.editor
			}
			return env(k)
		}
		pref := platform.Editor(m.Getenv)
		c := m.EditorCommand()
		if pref.Source != tc.source || c.Args[0] != tc.exe || len(c.Args) != 2 || c.Args[1] != p {
			t.Fatalf("%+v %v", pref, c.Args)
		}
	}
	m.Getenv = func(k string) string {
		if k == "VISUAL" {
			return filepath.Join(home, "no editor")
		}
		return env(k)
	}
	err = m.EditorCommand().Run()
	if err == nil {
		t.Fatal("wanted launch failure")
	}
	m.Update(tui.EditorDoneMsg{Err: err})
	if !strings.Contains(m.Dialog, "VISUAL") {
		t.Fatal(m.Dialog)
	}
	got, _ := os.ReadFile(p)
	if string(got) != string(raw) {
		t.Fatal("file changed")
	}
}
