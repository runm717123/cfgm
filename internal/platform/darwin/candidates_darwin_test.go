package darwin_test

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
	for _, def := range catalog.Builtins(r) {
		c[def.ID] = def.Paths
	}
	if c["git"][0] != filepath.Join(home, ".gitconfig") || c["fish"][0] != filepath.Join(xdg, "fish", "config.fish") || len(c) != 5 {
		t.Fatal(c)
	}
}
