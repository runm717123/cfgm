package windows_test

import (
	"path/filepath"
	"strings"
	"testing"

	"cfgm/internal/catalog"
	"cfgm/internal/platform"
)

func TestCandidateMatrix(t *testing.T) {
	home := t.TempDir()
	local := t.TempDir()
	roaming := t.TempDir()
	env := map[string]string{"USERPROFILE": home, "APPDATA": roaming, "LOCALAPPDATA": local}
	r, _ := platform.Resolve(func(k string) string { return env[k] })
	c := map[string][]string{}
	for _, def := range catalog.Builtins(r) {
		c[def.ID] = def.Paths
	}
	if c["neovim"][0] != filepath.Join(local, "nvim", "init.lua") || !strings.EqualFold(c["git"][1], filepath.Join(roaming, "Git", "config")) || len(c) != 5 {
		t.Fatal(c)
	}
}
