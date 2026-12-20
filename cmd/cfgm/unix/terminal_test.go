//go:build linux || darwin

package unix_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"cfgm/internal/platform"
)

func TestTerminalRunnerDrainsOutputBeforeExit(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("native PTY integration requires Python 3")
	}
	if out, err := exec.Command(python, "-B", "testdata/terminal_io_test.py").CombinedOutput(); err != nil {
		t.Fatalf("terminal runner: %v\n%s", err, out)
	}
}

func runTerminalScenario(t *testing.T, scenario string) {
	t.Helper()
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("native PTY integration requires Python 3")
	}
	dir := t.TempDir()
	binary := filepath.Join(dir, "cfgm")
	build := exec.Command("go", "build", "-o", binary, "..")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	home := filepath.Join(dir, "home with spaces")
	os.MkdirAll(filepath.Join(home, ".codex"), 0700)
	config := filepath.Join(home, ".codex", "config.toml")
	os.WriteFile(config, []byte("name = 'before'\n"), 0600)
	editor := filepath.Join(dir, "editor with spaces")
	os.WriteFile(editor, []byte("#!/bin/sh\nprintf \"name = 'editor_saved'\\n\" > \"$1\"\n"), 0700)
	if scenario == "open-config-new" || scenario == "open-config-existing" {
		script := `#!/bin/sh
cp "$1" "$1.before"
printf '%s' "$1" > "$1.opened"
printf 'applications: []\n# saved by config editor\n' > "$1"
`
		if err := os.WriteFile(editor, []byte(script), 0700); err != nil {
			t.Fatal(err)
		}
	}
	noSave := filepath.Join(dir, "no-save editor")
	if err := os.WriteFile(noSave, []byte("#!/bin/sh\nexit 0\n"), 0700); err != nil {
		t.Fatal(err)
	}
	if scenario == "nosave" {
		editor = noSave
	}
	roots, err := platform.Resolve(func(k string) string {
		if k == "HOME" {
			return home
		}
		if k == "XDG_CONFIG_HOME" {
			return filepath.Join(home, ".config")
		}
		return ""
	})
	if err != nil {
		t.Fatal(err)
	}
	script := "testdata/terminal.py"
	if scenario == "agentconfig" {
		script = "testdata/agentconfig_terminal.py"
	}
	c := exec.Command(python, "-B", script, binary, home, editor, scenario, roots.Catalog)
	if out, err := c.CombinedOutput(); err != nil {
		t.Fatalf("PTY scenario %s: %v\n%s", scenario, err, out)
	} else {
		t.Log(string(out))
	}
}
