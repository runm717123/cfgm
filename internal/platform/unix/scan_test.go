//go:build linux || darwin

package unix_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"cfgm/internal/catalog"
	"cfgm/internal/discovery"
	"cfgm/internal/platform"
)

func TestScanLinkedUnknownDirectoryCyclesAndPermissions(t *testing.T) {
	home := t.TempDir()
	config := filepath.Join(home, ".config")
	target := t.TempDir()
	os.MkdirAll(config, 0700)
	os.WriteFile(filepath.Join(target, "settings.toml"), []byte("safe=true\n"), 0600)
	os.Symlink(target, filepath.Join(config, "linked-app"))
	os.Symlink(target, filepath.Join(target, "cycle"))
	denied := filepath.Join(config, "denied-app")
	os.Mkdir(denied, 0000)
	defer os.Chmod(denied, 0700)
	doc := &catalog.Document{Discovery: &catalog.DiscoverySettings{ReplaceDirectories: true, Directories: []string{config}}}
	var final discovery.Update
	discovery.Scan(context.Background(), doc, platform.Roots{Home: home, XDG: config, OS: "linux"}, func(update discovery.Update) { final = update })
	found := false
	for _, app := range final.Apps {
		if app.ID == "linked-app" {
			found = true
			if app.Files[0].Path != filepath.Join(config, "linked-app", "settings.toml") {
				t.Fatal("lost symlink candidate identity", app)
			}
		}
	}
	if !found || !final.Progress.Done || !final.Progress.DirectoryLinkCycle || len(final.Diagnostics) == 0 {
		t.Fatal(final)
	}
	if os.Geteuid() != 0 && final.Progress.UnreadableFolders != 1 {
		t.Fatal("inaccessible directory was not reported", final)
	}
}
