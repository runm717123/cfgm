package windows

import (
	"path/filepath"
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
