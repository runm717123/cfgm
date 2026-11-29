//go:build linux || darwin

package unix_test

import (
	"path/filepath"
	"testing"

	"cfgm/internal/catalog"
	"cfgm/internal/platform"
)

func TestFiniteMatrix(t *testing.T) {
	home := t.TempDir()
	xdg := filepath.Join(home, "override")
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
	if len(c) != 5 || len(c["git"]) != 2 || c["neovim"][0] != filepath.Join(xdg, "nvim", "init.lua") {
		t.Fatal(c)
	}
}
