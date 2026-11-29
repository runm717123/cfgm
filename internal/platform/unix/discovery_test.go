//go:build linux || darwin

package unix_test

import (
	"os"
	"path/filepath"
	"testing"

	"cfgm/internal/catalog"
	"cfgm/internal/discovery"
	"cfgm/internal/platform"
)

func TestDiscoveryContinuesAfterAccessAndLinkFailures(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("permission test requires a standard user")
	}
	dir := t.TempDir()
	good := filepath.Join(dir, "good")
	denied := filepath.Join(dir, "denied")
	link := filepath.Join(dir, "link")
	cycle := filepath.Join(dir, "cycle")
	os.WriteFile(good, []byte("good"), 0600)
	os.WriteFile(denied, []byte("denied"), 0000)
	os.Symlink(good, link)
	os.Symlink(cycle, cycle)
	apps, diagnostics := discovery.Discover([]catalog.Definition{{ID: "tool", Name: "Tool", Paths: []string{denied, cycle, good, link}}}, platform.Roots{Home: dir})
	if len(apps) != 1 || len(apps[0].Files) != 2 || len(diagnostics) != 1 {
		t.Fatalf("%+v %v", apps, diagnostics)
	}
	if apps[0].Files[0].Path != good || apps[0].Files[1].Path != link || apps[0].Files[1].Target != good {
		t.Fatal(apps)
	}
}
