package linux_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"cfgm/internal/catalog"
	"cfgm/internal/discovery"
	"cfgm/internal/platform"
)

func TestNativeCandidates(t *testing.T) {
	home := t.TempDir()
	env := map[string]string{"HOME": home, "XDG_CONFIG_HOME": "relative"}
	r, _ := platform.Resolve(func(k string) string { return env[k] })
	c := map[string][]string{}
	for _, def := range (&catalog.Document{}).Definitions(r) {
		c[def.ID] = def.Paths
	}
	if len(c) != 1 || len(c["cfgm"]) != 1 || c["cfgm"][0] != filepath.Join(home, ".config", "cfgm", "config.yml") {
		t.Fatal(c)
	}
}

func TestAutomaticDiscoverySkipsSystemConfiguration(t *testing.T) {
	home := t.TempDir()
	shared := t.TempDir()
	appConfig := filepath.Join(home, ".config", "my-editor", "settings.toml")
	systemConfig := filepath.Join(shared, "dbus-1", "system.d", "com.ubuntu.Example.conf")
	for _, path := range []string{appConfig, systemConfig} {
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("# fixture\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	env := map[string]string{"HOME": home, "XDG_CONFIG_DIRS": shared}
	roots, err := platform.Resolve(func(key string) string { return env[key] })
	if err != nil {
		t.Fatal(err)
	}
	doc := &catalog.Document{}
	scan := func() map[string]bool {
		var final discovery.Update
		discovery.Scan(context.Background(), doc, roots, func(update discovery.Update) { final = update })
		found := map[string]bool{}
		for _, app := range final.Apps {
			for _, file := range app.Files {
				found[file.Path] = true
			}
		}
		return found
	}
	found := scan()
	if found[systemConfig] {
		t.Fatalf("system D-Bus configuration was automatically discovered: %s", systemConfig)
	}
	if !found[appConfig] || len(found) != 1 {
		t.Fatalf("expected only the user's app configuration: %v", found)
	}
	// A deliberate file registration still supports app configs in custom locations.
	doc.Entries = []catalog.Entry{{ID: "custom-app", Paths: []string{systemConfig}}}
	if found = scan(); !found[appConfig] || !found[systemConfig] || len(found) != 2 {
		t.Fatalf("explicit registration stopped working: %v", found)
	}
}
