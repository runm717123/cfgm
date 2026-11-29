package files

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInspect(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config")
	os.WriteFile(path, []byte("hello"), 0600)
	if got := Inspect(path); got.Status != Available || got.Target != path {
		t.Fatal(got)
	}
	if got := Inspect(dir); got.Status != NonRegular {
		t.Fatal(got)
	}
	if got := Inspect(filepath.Join(dir, "absent")); got.Status != Missing {
		t.Fatal(got)
	}
}
func TestLinks(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	link := filepath.Join(dir, "link")
	os.WriteFile(target, []byte("hello"), 0600)
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("native account cannot create symlinks: %v", err)
	}
	if got := Inspect(link); got.Status != Available || got.Target != target {
		t.Fatal(got)
	}
	os.Remove(target)
	if got := Inspect(link); got.Status != Missing {
		t.Fatal(got)
	}
	os.Remove(link)
	os.Symlink(link, link)
	if got := Inspect(link); got.Status != InvalidLink {
		t.Fatal(got)
	}
}
