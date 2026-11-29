package catalog

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSaveRoundTripAndConflict(t *testing.T) {
	p := filepath.Join(t.TempDir(), "cfgm", "catalog.yml")
	d := Load(p)
	entry := Entry{ID: "git", Paths: []string{"~/work config"}}
	saved, err := d.Save("", &entry)
	if err != nil {
		t.Fatal(err)
	}
	if len(saved.Entries) != 1 || saved.Missing {
		t.Fatal(saved)
	}
	raw, _ := os.ReadFile(p)
	os.WriteFile(p, append(raw, []byte("# external change\n")...), 0600)
	if _, err = saved.Save("git", nil); err == nil {
		t.Fatal("lost external edit")
	}
	d = Load(p)
	removed, err := d.Save("git", nil)
	if err != nil || len(removed.Entries) != 0 {
		t.Fatalf("%+v %v", removed, err)
	}
}
func TestSavePreservesMalformedAndUnrelated(t *testing.T) {
	p := filepath.Join(t.TempDir(), "catalog.yml")
	os.WriteFile(p, []byte("other: keep\napplications:\n  - id: malformed\n    extra: preserved\n  - id: git\n    paths: ['~/a']\n"), 0640)
	d := Load(p)
	e := Entry{ID: "git", Paths: []string{"~/b"}}
	saved, err := d.Save("git", &e)
	if err != nil {
		t.Fatal(err)
	}
	if len(saved.Diagnostics) != 1 || !strings.Contains(string(saved.Raw), "preserved") || !strings.Contains(string(saved.Raw), "other: keep") {
		t.Fatal(string(saved.Raw))
	}
}
func TestBadDocumentAndSaveFailure(t *testing.T) {
	p := filepath.Join(t.TempDir(), "catalog.yml")
	raw := []byte("applications: [")
	os.WriteFile(p, raw, 0600)
	if _, err := Load(p).Save("", &Entry{ID: "git", Paths: []string{"~/x"}}); err == nil {
		t.Fatal("saved broken doc")
	}
	got, _ := os.ReadFile(p)
	if !bytes.Equal(got, raw) {
		t.Fatal("lost old bytes")
	}
	blocked := filepath.Join(t.TempDir(), "file")
	os.WriteFile(blocked, []byte("intact"), 0600)
	if _, err := Load(filepath.Join(blocked, "catalog.yml")).Save("", &Entry{ID: "git", Paths: []string{"~/x"}}); err == nil {
		t.Fatal("wanted save failure")
	}
}
