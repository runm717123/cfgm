package catalog

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEnsureCatalogNeverOverwrites(t *testing.T) {
	p := filepath.Join(t.TempDir(), "cfgm", "config.yml")
	if err := Ensure(p); err != nil {
		t.Fatal(err)
	}
	d := Load(p)
	if d.Missing || d.Err != nil || len(d.Entries) != 0 {
		t.Fatal(d)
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
