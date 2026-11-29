package windows_test

import (
	"os"
	"path/filepath"
	"testing"

	"cfgm/internal/files"
)

func TestNativeLink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	link := filepath.Join(dir, "link")
	os.WriteFile(target, []byte("safe"), 0600)
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("Windows symlink privilege or Developer Mode unavailable: %v", err)
	}
	if got := files.Inspect(link); got.Status != files.Available {
		t.Fatal(got)
	}
}
