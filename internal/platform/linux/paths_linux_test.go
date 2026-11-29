package linux

import (
	"path/filepath"
	"testing"
)

func TestCatalogRoot(t *testing.T) {
	home := t.TempDir()
	r, err := Resolve(func(k string) string {
		if k == "HOME" {
			return home
		}
		return ""
	})
	if err != nil || r.Catalog != filepath.Join(home, ".config", "cfgm", "config.yml") {
		t.Fatalf("%+v %v", r, err)
	}
}

func TestAdditionalConfigurationDirectories(t *testing.T) {
	home := t.TempDir()
	a := t.TempDir()
	b := t.TempDir()
	env := map[string]string{"HOME": home, "XDG_CONFIG_DIRS": a + string(filepath.ListSeparator) + "relative" + string(filepath.ListSeparator) + b}
	roots, err := Resolve(func(key string) string { return env[key] })
	if err != nil {
		t.Fatal(err)
	}
	if len(roots.DirectoryLists["XDG_CONFIG_DIRS"]) != 2 {
		t.Fatal(roots.DirectoryLists)
	}
	if len(roots.ConfigDirectories) != 1 || roots.ConfigDirectories[0] != filepath.Join(home, ".config") {
		t.Fatalf("automatic discovery includes system directories: %v", roots.ConfigDirectories)
	}
}
