package unix_test

import (
	"os/exec"
	"path/filepath"
	"testing"
)

func TestEnvironmentVariablesThroughLaunchingShell(t *testing.T) {
	testEnvironmentShell(t, false)
}

func TestAutomaticSetupThroughFreshShell(t *testing.T) {
	testEnvironmentShell(t, true)
}

func testEnvironmentShell(t *testing.T, setup bool) {
	t.Helper()
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Fatal("environment terminal integration requires Python 3")
	}
	dir := t.TempDir()
	binary := filepath.Join(dir, "cfgm")
	if setup {
		binary = filepath.Join(dir, "cfgm 'quoted' $literal")
	}
	if out, err := exec.Command("go", "build", "-o", binary, "..").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	for _, shell := range []string{"bash", "zsh", "fish"} {
		t.Run(shell, func(t *testing.T) {
			executable, err := exec.LookPath(shell)
			if err != nil {
				t.Skip(shell + " is unavailable")
			}
			args := []string{"-B", "testdata/environment_terminal.py", binary, t.TempDir(), executable, shell}
			if setup {
				args = append(args, "setup")
			}
			cmd := exec.Command(python, args...)
			if output, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("environment PTY: %v\n%s", err, output)
			} else {
				t.Log(string(output))
			}
		})
	}
}
