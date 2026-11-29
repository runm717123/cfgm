package windows_test

import (
	"path/filepath"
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
	for _, def := range (&catalog.Document{}).Definitions(r) {
		c[def.ID] = def.Paths
	}
	if len(c) != 1 || len(c["cfgm"]) != 1 || c["cfgm"][0] != filepath.Join(roaming, "cfgm", "config.yml") {
		t.Fatal(c)
	}
}
