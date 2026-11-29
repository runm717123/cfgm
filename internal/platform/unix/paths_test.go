//go:build linux || darwin

package unix

import (
	"path/filepath"
	"testing"
)

func TestXDG(t *testing.T) {
	home := t.TempDir()
	for _, override := range []string{"", "relative", filepath.Join(home, "config")} {
		env := map[string]string{"HOME": home, "XDG_CONFIG_HOME": override}
		r, err := Resolve(func(k string) string { return env[k] })
		if err != nil {
			t.Fatal(err)
		}
		want := override
		if override == "" || override == "relative" {
			want = filepath.Join(home, ".config")
		}
		if r.XDG != want {
			t.Fatalf("%q: %s != %s", override, r.XDG, want)
		}
	}
}
