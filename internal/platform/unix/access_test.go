//go:build linux || darwin

package unix_test

import (
	"os"
	"path/filepath"
	"testing"

	"cfgm/internal/files"
)

func TestUnreadable(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("permission-denial requires a standard account")
	}
	p := filepath.Join(t.TempDir(), "denied")
	os.WriteFile(p, []byte("secret"), 0000)
	if got := files.Inspect(p); got.Status != files.Inaccessible {
		t.Fatal(got)
	}
}
