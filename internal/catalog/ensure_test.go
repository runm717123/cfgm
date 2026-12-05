package catalog

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEnsureCatalogNeverOverwrites(t *testing.T) {
	p := filepath.Join(t.TempDir(), "cfgm", "config.yml")
	if err := Ensure(p); err != nil {
		t.Fatal(err)
	}
	d := Load(p)
	if d.Missing || d.Err != nil || len(d.Entries) != 0 || !d.KeepAppsExpanded() {
		t.Fatal(d)
	}
	starter, err := os.ReadFile(p)
	if err != nil || !strings.Contains(string(starter), "# browse:\n#   keep_apps_expanded: false\n") {
		t.Fatalf("starter is missing the commented browse setting: %v\n%s", err, starter)
	}
	raw := []byte("applications: [broken but repairable\n")
	if err := os.WriteFile(p, raw, 0600); err != nil {
		t.Fatal(err)
	}
	if err := Ensure(p); err != nil {
		t.Fatal(err)
	}
	after, _ := os.ReadFile(p)
	if string(after) != string(raw) {
		t.Fatal("overwrote existing catalog")
	}
	if err := Ensure(filepath.Dir(p)); err == nil {
		t.Fatal("opened directory as catalog")
	}
}
