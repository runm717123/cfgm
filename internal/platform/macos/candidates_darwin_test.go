package macos_test

import (
	"path/filepath"
	"testing"

	"cfgm/internal/catalog"
	"cfgm/internal/platform"
)

func TestNativeCandidates(t *testing.T) {
	home := t.TempDir()
	xdg := t.TempDir()
	r, _ := platform.Resolve(func(k string) string {
		if k == "HOME" {
			return home
		}
		if k == "XDG_CONFIG_HOME" {
			return xdg
		}
		return ""
	})
	c := map[string][]string{}
	for _, def := range (&catalog.Document{}).Definitions(r) {
		c[def.ID] = def.Paths
	}
	if len(c) != 1 || len(c["cfgm"]) != 1 || c["cfgm"][0] != filepath.Join(home, "Library", "Application Support", "cfgm", "config.yml") {
		t.Fatal(c)
	}
}
