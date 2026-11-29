package platform

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestDirectoryTemplates(t *testing.T) {
	home := t.TempDir()
	xdg := filepath.Join(home, ".config")
	roots := Roots{Home: home, XDG: xdg, Environment: map[string]string{"HOME": home}, DefaultEnvironment: map[string]string{"HOME": home, "XDG_CONFIG_HOME": xdg}}
	for input, want := range map[string]string{
		"~/custom.toml":                 filepath.Join(home, "custom.toml"),
		"${XDG_CONFIG_HOME}/git/config": filepath.Join(xdg, "git", "config"),
		"${XDG_CONFIG_HOME:-${APPDATA:-${HOME}/.config}}/git/config": filepath.Join(xdg, "git", "config"),
		"${HOME:-${APPDATA}}/file":                                   filepath.Join(home, "file"),
	} {
		got, err := Expand(input, roots)
		if err != nil || got != want {
			t.Fatalf("%s: %q %v", input, got, err)
		}
	}
	for _, path := range []string{"${UNKNOWN}/file", "${HOME/file", "$HOME/file", "relative/file", "${HOME:-${INVALID-NAME}}/file"} {
		if _, err := Expand(path, roots); err == nil {
			t.Fatalf("accepted %q", path)
		}
	}
	if _, err := Expand("${APPDATA}/file", roots); err == nil || !strings.Contains(err.Error(), "unset") {
		t.Fatal(err)
	}
}

func TestLiteralDollarInFileName(t *testing.T) {
	home := t.TempDir()
	got, err := Expand("~/price$5.conf", Roots{Home: home})
	if err != nil || got != filepath.Join(home, "price$5.conf") {
		t.Fatalf("%q %v", got, err)
	}
}
