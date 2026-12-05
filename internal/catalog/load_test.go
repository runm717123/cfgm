package catalog

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadEntries(t *testing.T) {
	p := filepath.Join(t.TempDir(), "catalog.yml")
	cases := []struct {
		yaml           string
		valid, invalid int
		documentError  bool
	}{
		{"", 0, 0, false},
		{"applications:\n  - id: git\n    paths: ['~/git work']\n  - id: tool\n    name: Tool\n    paths: ['~/a', '~/b']\n", 2, 0, false},
		{"applications:\n  - id: tool\n    paths: ['~/a']\n  - id: git\n    paths: ['relative']\n  - id: fish\n    paths: ['~/good']\n", 2, 1, false},
		{"applications:\n  - id: git\n    paths: ['~/a']\n  - id: git\n    paths: ['~/b']\n", 0, 2, false},
		{"applications: [", 0, 0, true}, {"applications: wrong", 0, 0, true}, {"other: true", 0, 0, true}, {"[]", 0, 0, true}, {"---\napplications: []\n---\napplications: []", 0, 0, true},
	}
	for _, tc := range cases {
		os.WriteFile(p, []byte(tc.yaml), 0600)
		d := Load(p)
		if len(d.Entries) != tc.valid || len(d.Diagnostics) != tc.invalid || (d.Err != nil) != tc.documentError {
			t.Fatalf("%q: %+v", tc.yaml, d)
		}
	}
	os.Remove(p)
	d := Load(p)
	if !d.Missing || d.Err != nil {
		t.Fatal(d)
	}
}

func TestRejectNonStringFields(t *testing.T) {
	p := filepath.Join(t.TempDir(), "catalog.yml")
	for _, record := range []string{"id: 123\n    name: Tool\n    paths: ['~/a']", "id: tool\n    name: 42\n    paths: ['~/a']", "id: git\n    paths: [123]"} {
		os.WriteFile(p, []byte("applications:\n  - "+record+"\n"), 0600)
		d := Load(p)
		if len(d.Entries) != 0 || len(d.Diagnostics) != 1 {
			t.Fatalf("%s: %+v", record, d)
		}
	}
}

func TestBrowseSettings(t *testing.T) {
	for _, tc := range []struct {
		name, input   string
		keep, invalid bool
	}{
		{"default", "applications: []\n", true, false},
		{"disabled", "browse:\n  keep_apps_expanded: false\n", false, false},
		{"enabled", "browse:\n  keep_apps_expanded: true\n", true, false},
		{"invalid", "browse:\n  keep_apps_expanded: 'false'\napplications:\n  - id: git\n", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			document := parse("config.yml", []byte(tc.input))
			if document.Err != nil || document.KeepAppsExpanded() != tc.keep || (len(document.Diagnostics) > 0) != tc.invalid {
				t.Fatalf("keep_apps_expanded = %t, document = %+v", document.KeepAppsExpanded(), document)
			}
			if tc.invalid && len(document.Entries) != 1 {
				t.Fatal("invalid browse settings discarded a valid application")
			}
		})
	}
}

func TestDiscoveryOptionsValidation(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.yml")
	for _, tc := range []struct {
		record string
		valid  bool
	}{
		{"id: git\n    enabled: false", true},
		{"id: git\n    enabled: true", true},
		{"id: git\n    replace_paths: false\n    paths: ['${XDG_CONFIG_HOME}/git/work']", true},
		{"id: git\n    replace_paths: false\n    paths: ['${INVALID-NAME}/git/work']", false},
		{"id: git\n    enabled: 'false'", false},
		{"id: git\n    replace_paths: true\n    paths: []", false},
		{"id: git\n    paths_mode: replace\n    paths: ['~/git/work']", false},
		{"id: git\n    platform_paths: {windows: [123]}", false},
	} {
		os.WriteFile(p, []byte("applications:\n  - "+tc.record+"\n"), 0600)
		d := Load(p)
		if (len(d.Entries) == 1) != tc.valid || d.Err != nil {
			t.Fatalf("%s: %+v", tc.record, d)
		}
	}
}

func TestCatalogCanCarryPathsForOtherSystems(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.yml")
	raw := "applications:\n  - id: neovim\n    paths: ['~/common/init.lua']\n    platform_paths:\n      windows: ['C:\\Users\\Example\\nvim\\init.lua']\n      linux: ['/home/example/.config/nvim/init.lua']\n"
	os.WriteFile(p, []byte(raw), 0600)
	d := Load(p)
	if d.Err != nil || len(d.Diagnostics) != 0 || len(d.Entries) != 1 {
		t.Fatal(d)
	}
}

func TestMacOSPlatformName(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.yml")
	raw := "applications:\n  - id: neovim\n    platform_paths:\n      macos: ['~/mac/init.lua']\n"
	os.WriteFile(p, []byte(raw), 0600)
	d := Load(p)
	if d.Err != nil || len(d.Diagnostics) != 0 || len(d.Entries) != 1 {
		t.Fatal(d)
	}
}
