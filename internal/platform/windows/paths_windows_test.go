package windows

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestRoots(t *testing.T) {
	home := t.TempDir()
	alt := t.TempDir()
	roaming := t.TempDir()
	local := t.TempDir()
	env := map[string]string{"USERPROFILE": home, "HOME": alt, "APPDATA": roaming, "LOCALAPPDATA": local}
	r, err := Resolve(func(k string) string { return env[k] })
	if err != nil || r.DefaultEnvironment["HOME"] != alt || r.Environment["APPDATA"] != roaming || r.Environment["LOCALAPPDATA"] != local || r.Catalog != filepath.Join(roaming, "cfgm", "config.yml") {
		t.Fatalf("%+v %v", r, err)
	}
	if !slices.Equal(r.ConfigDirectories, []string{roaming, local, filepath.Join(home, ".config")}) {
		t.Fatalf("automatic discovery must use only per-user locations: %v", r.ConfigDirectories)
	}
	env["HOME"] = "relative"
	env["XDG_CONFIG_HOME"] = "relative"
	r, err = Resolve(func(k string) string { return env[k] })
	if err != nil || r.DefaultEnvironment["HOME"] != home || r.XDG != filepath.Join(home, ".config") {
		t.Fatalf("%+v %v", r, err)
	}
	env["XDG_CONFIG_HOME"] = alt
	r, _ = Resolve(func(k string) string { return env[k] })
	if r.Environment["XDG_CONFIG_HOME"] != alt {
		t.Fatal(r)
	}
}

func TestProgramDataDirectory(t *testing.T) {
	home := t.TempDir()
	root := filepath.VolumeName(home)
	env := map[string]string{"USERPROFILE": home, "SystemDrive": root}
	r, err := Resolve(func(key string) string { return env[key] })
	if err != nil {
		t.Fatal(err)
	}
	if r.DefaultEnvironment["PROGRAMDATA"] != filepath.Join(root+string(filepath.Separator), "ProgramData") {
		t.Fatal(r)
	}
}
