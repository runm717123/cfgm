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
