package catalog

import (
	"os"
	"path/filepath"
	"testing"

	defaults "cfgm"
	"cfgm/internal/platform"
)

func TestUserDiscoveryOverrides(t *testing.T) {
	home := t.TempDir()
	roots, err := platform.Resolve(func(key string) string {
		if key == "HOME" || key == "USERPROFILE" {
			return home
		}
		return ""
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		replace bool
		enabled *bool
		want    int
	}{{false, nil, 2}, {true, nil, 1}, {false, boolValue(false), 0}} {
		d := &Document{Entries: []Entry{{ID: "cfgm", Paths: []string{"~/work.conf"}, ReplacePaths: tc.replace, Enabled: tc.enabled}}}
		var paths []string
		for _, def := range d.Definitions(roots) {
			if def.ID == "cfgm" {
				paths = def.Paths
			}
		}
		if len(paths) != tc.want {
			t.Fatalf("replace=%v enabled=%v: %v", tc.replace, tc.enabled, paths)
		}
	}
}
func boolValue(value bool) *bool { return &value }

func TestTemplateRegistrationAndInvalidOverride(t *testing.T) {
	home := t.TempDir()
	p := filepath.Join(home, "config.yml")
	raw := "applications:\n  - id: git\n    replace_paths: true\n    paths: ['${XDG_CONFIG_HOME}/work.conf']\n  - id: fish\n    enabled: false\n  - id: neovim\n    replace_paths: 'true'\n    paths: ['~/invalid']\n"
	if err := os.WriteFile(p, []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	d := Load(p)
	if d.Err != nil || len(d.Entries) != 2 || len(d.Diagnostics) != 1 {
		t.Fatalf("%+v", d)
	}
}

func TestOverrideSettingsSurviveSave(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.yml")
	raw := "applications:\n  - id: git\n    replace_paths: true\n    enabled: false\n    paths: ['~/work.conf']\n"
	os.WriteFile(p, []byte(raw), 0600)
	d := Load(p)
	entry := d.Entries[0]
	entry.Paths = []string{"~/edited.conf"}
	saved, err := d.Save("git", &entry)
	if err != nil {
		t.Fatal(err)
	}
	got := saved.Entries[0]
	if !got.ReplacePaths || got.Enabled == nil || *got.Enabled {
		t.Fatal(got)
	}
}

func TestEmbeddedConfigIsValidAndUsesPlatformPaths(t *testing.T) {
	raw := []byte(defaults.DefaultConfig)
	d := parse("config.yml", raw)
	if d.Err != nil || len(d.Diagnostics) > 0 || len(d.Entries) != len(BuiltinIDs()) {
		t.Fatalf("%+v", d)
	}
	if len(d.Entries) != 1 || d.Entries[0].ID != "cfgm" || d.Discovery != nil {
		t.Fatalf("base configuration must contain only cfgm: %+v", d)
	}
	home := t.TempDir()
	xdg := filepath.Join(home, "xdg")
	roaming := filepath.Join(home, "roaming")
	for _, tc := range []struct{ os, path string }{
		{"linux", filepath.Join(xdg, "cfgm", "config.yml")},
		{"macos", filepath.Join(home, "Library", "Application Support", "cfgm", "config.yml")},
		{"windows", filepath.Join(roaming, "cfgm", "config.yml")},
	} {
		roots := platform.Roots{Home: home, XDG: xdg, OS: tc.os, Environment: map[string]string{"APPDATA": roaming}}
		definitions := (&Document{}).Definitions(roots)
		if len(definitions) != 1 || len(definitions[0].Paths) != 1 || definitions[0].Paths[0] != tc.path {
			t.Fatalf("%s: %+v", tc.os, definitions)
		}
	}
}

func TestPlatformSpecificUserPaths(t *testing.T) {
	roots := platform.Roots{Home: t.TempDir(), OS: "linux"}
	roots.XDG = filepath.Join(roots.Home, ".config")
	d := &Document{Entries: []Entry{{ID: "git", ReplacePaths: true, Paths: []string{"~/common"}, PlatformPaths: map[string][]string{"linux": {"~/linux-only"}}}}}
	for _, def := range d.Definitions(roots) {
		if def.ID == "git" && (len(def.Paths) != 1 || def.Paths[0] != "~/linux-only") {
			t.Fatal(def)
		}
	}
}

func TestUserCanEnableAnApplicationDisabledInDefaults(t *testing.T) {
	roots := platform.Roots{Home: t.TempDir()}
	definitions := mergedDefinitions([]Entry{{ID: "neovim", Name: "Neovim", Paths: []string{"~/init.lua"}, Enabled: boolValue(false)}}, []Entry{{ID: "neovim", Enabled: boolValue(true)}}, roots)
	if len(definitions) != 1 || definitions[0].Name != "Neovim" || len(definitions[0].Paths) != 1 {
		t.Fatal(definitions)
	}
}

func TestPlatformOnlyReplacementLeavesOtherDefaults(t *testing.T) {
	home := t.TempDir()
	roots := platform.Roots{Home: home, XDG: filepath.Join(home, ".config"), OS: "linux"}
	d := &Document{Entries: []Entry{{ID: "cfgm", ReplacePaths: true, PlatformPaths: map[string][]string{"windows": {"~/windows-only"}}}}}
	for _, def := range d.Definitions(roots) {
		if def.ID == "cfgm" && (len(def.Paths) != 1 || def.Paths[0] != filepath.Join(roots.XDG, "cfgm", "config.yml")) {
			t.Fatal(def)
		}
	}
}
