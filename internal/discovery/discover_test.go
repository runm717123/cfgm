package discovery

import (
	"os"
	"path/filepath"
	"testing"

	"cfgm/internal/catalog"
	"cfgm/internal/platform"
)

func TestFiniteCandidates(t *testing.T) {
	home := t.TempDir()
	a := filepath.Join(home, "first")
	b := filepath.Join(home, "second")
	os.WriteFile(a, []byte("a"), 0600)
	os.WriteFile(b, []byte("b"), 0600)
	defs := []catalog.Definition{{ID: "git", Name: "Git", Paths: []string{a, a, "~/second", filepath.Join(home, "absent"), home}}}
	apps, diagnostics := Discover(defs, platform.Roots{Home: home})
	if len(apps) != 1 || len(apps[0].Files) != 2 {
		t.Fatalf("%+v %v", apps, diagnostics)
	}
	if apps[0].Files[0].Path != a || apps[0].Files[1].Path != b {
		t.Fatal(apps)
	}
}
func TestDoesNotWalkHome(t *testing.T) {
	home := t.TempDir()
	os.WriteFile(filepath.Join(home, "init.lua"), []byte("ignored"), 0600)
	apps, _ := Discover((&catalog.Document{}).Definitions(platform.Roots{Home: home, XDG: filepath.Join(home, ".config")}), platform.Roots{Home: home})
	if len(apps) != 0 {
		t.Fatal(apps)
	}
}
