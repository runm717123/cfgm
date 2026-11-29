package macos

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestCatalogRoot(t *testing.T) {
	home := t.TempDir()
	r, err := Resolve(func(k string) string {
		if k == "HOME" {
			return home
		}
		if k == "XDG_CONFIG_HOME" {
			return "/override"
		}
		return ""
	})
	if err != nil || r.Catalog != filepath.Join(home, "Library", "Application Support", "cfgm", "config.yml") {
		t.Fatalf("%+v %v", r, err)
	}
	want := []string{filepath.Join(home, "Library", "Application Support"), filepath.Join(home, "Library", "Preferences"), "/override"}
	if !slices.Equal(r.ConfigDirectories, want) {
		t.Fatalf("automatic discovery must use only per-user locations: %v", r.ConfigDirectories)
	}
}
