package windows

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReplacement(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, "catalog.yml")
	staged := filepath.Join(dir, "stage")
	os.WriteFile(dest, []byte("old"), 0600)
	os.WriteFile(staged, []byte("new"), 0600)
	if err := Publish(staged, dest); err != nil {
		t.Fatal(err)
	}
	if err := Publish(staged, dest); err == nil {
		t.Fatal("missing stage should fail")
	}
	got, _ := os.ReadFile(dest)
	if string(got) != "new" {
		t.Fatal(string(got))
	}
}
