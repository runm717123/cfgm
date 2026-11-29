package linux_test

import (
	"path/filepath"
	"testing"

	"cfgm/internal/catalog"
	"cfgm/internal/platform"
)

func TestNativeCandidates(t *testing.T) {
	home := t.TempDir()
	env := map[string]string{"HOME": home, "XDG_CONFIG_HOME": "relative"}
	r, _ := platform.Resolve(func(k string) string { return env[k] })
	c := map[string][]string{}
	for _, def := range catalog.Builtins(r) {
		c[def.ID] = def.Paths
	}
	if c["git"][0] != filepath.Join(home, ".gitconfig") || c["fish"][0] != filepath.Join(home, ".config", "fish", "config.fish") || len(c) != 5 {
		t.Fatal(c)
	}
}
