package catalog

import (
	"cfgm/internal/platform"
	"os"
	"path/filepath"
	"testing"
)

func TestDiscoveryOnlyConfigAndRoundTrip(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.yml")
	raw := "discovery:\n  replace_directories: true\n  directories: ['~/configs']\n"
	os.WriteFile(p, []byte(raw), 0600)
	d := Load(p)
	if d.Err != nil || d.Discovery == nil || len(d.Discovery.Directories) != 1 {
		t.Fatal(d)
	}
	saved, err := d.Save("", &Entry{ID: "my-tool", Paths: []string{"~/tool.toml"}})
	if err != nil || saved.Discovery == nil || len(saved.Discovery.Directories) != 1 || saved.Discovery.Directories[0] != "~/configs" {
		t.Fatalf("%+v %v", saved, err)
	}
}
func TestBadDiscoverySettingsLeaveValidApplicationsAvailable(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.yml")
	os.WriteFile(p, []byte("discovery: {directories: wrong}\napplications: [{id: tool, paths: ['~/tool.toml']}]\n"), 0600)
	d := Load(p)
	if d.Err != nil || d.Discovery != nil || len(d.Entries) != 1 || len(d.Diagnostics) != 1 {
		t.Fatal(d)
	}
}

func TestHiddenScanningAndDepthAreNotConfigurable(t *testing.T) {
	for _, setting := range []string{"max_depth: 8", "scan_home_hidden_files: false", "scan_home_hidden_directories: false"} {
		t.Run(setting, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), "config.yml")
			if err := os.WriteFile(p, []byte("discovery: {"+setting+"}\n"), 0600); err != nil {
				t.Fatal(err)
			}
			d := Load(p)
			if d.Discovery != nil || len(d.Diagnostics) != 1 {
				t.Fatalf("removed setting is still supported: %+v", d)
			}
		})
	}
}
func TestDiscoveryOptionsMergeDirectories(t *testing.T) {
	home := t.TempDir()
	roots := platform.Roots{Home: home, XDG: filepath.Join(home, ".config"), OS: "linux"}
	d := &Document{Discovery: &DiscoverySettings{ReplaceDirectories: true, Directories: []string{"~/configs"}}}
	options, diagnostics := d.DiscoveryOptions(roots)
	if len(diagnostics) != 0 || len(options.Directories) != 1 || options.Directories[0] != filepath.Join(home, "configs") {
		t.Fatalf("%+v %v", options, diagnostics)
	}
}
