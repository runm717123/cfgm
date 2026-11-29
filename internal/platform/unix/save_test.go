//go:build linux || darwin

package unix_test

import (
	"os"
	"path/filepath"
	"testing"

	"cfgm/internal/catalog"
)

func TestCatalogPermissionsAndFailure(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "catalog.yml")
	e := catalog.Entry{ID: "git", Paths: []string{"~/x"}}
	d, err := catalog.Load(p).Save("", &e)
	if err != nil {
		t.Fatal(err)
	}
	st, _ := os.Stat(p)
	if st.Mode().Perm() != 0600 {
		t.Fatal(st.Mode())
	}
	os.Chmod(p, 0640)
	d = catalog.Load(p)
	e.Paths = []string{"~/y"}
	d, err = d.Save("git", &e)
	if err != nil {
		t.Fatal(err)
	}
	st, _ = os.Stat(p)
	if st.Mode().Perm() != 0640 {
		t.Fatal(st.Mode())
	}
	if os.Geteuid() == 0 {
		t.Skip("save failure needs a standard account")
	}
	raw, _ := os.ReadFile(p)
	os.Chmod(dir, 0500)
	defer os.Chmod(dir, 0700)
	if _, err = d.Save("git", nil); err == nil {
		t.Fatal("saved into unwritable directory")
	}
	got, _ := os.ReadFile(p)
	if string(got) != string(raw) {
		t.Fatal("lost previous bytes")
	}
}
