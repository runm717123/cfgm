package linux

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func setupFixture(t *testing.T) (string, string, func(string) string) {
	t.Helper()
	home := t.TempDir()
	executable := filepath.Join(t.TempDir(), "cfgm 'quoted' $literal")
	if err := os.WriteFile(executable, []byte("#!/bin/sh\nexit 0\n"), 0700); err != nil {
		t.Fatal(err)
	}
	getenv := func(name string) string {
		switch name {
		case "HOME":
			return home
		case "XDG_CONFIG_HOME":
			return filepath.Join(home, "custom config")
		case "ZDOTDIR":
			return filepath.Join(home, "zsh dotfiles")
		}
		return ""
	}
	return home, executable, getenv
}

func TestShellSetupPreservesFileBacksUpAndDoesNotDuplicate(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish"} {
		t.Run(shell, func(t *testing.T) {
			home, executable, getenv := setupFixture(t)
			plan, err := PrepareShellSetup(shell, executable, getenv)
			if err != nil {
				t.Fatal(err)
			}
			paths := map[string]string{"bash": filepath.Join(home, ".bashrc"), "zsh": filepath.Join(home, "zsh dotfiles", ".zshrc"), "fish": filepath.Join(home, "custom config", "fish", "config.fish")}
			if plan.Path != paths[shell] {
				t.Fatalf("startup file = %q", plan.Path)
			}
			original := "# existing configuration\n# preserve exact bytes\r\nvalue=original"
			os.MkdirAll(filepath.Dir(plan.Path), 0700)
			os.WriteFile(plan.Path, []byte(original), 0640)
			plan, err = PrepareShellSetup(shell, executable, getenv)
			if err != nil {
				t.Fatal(err)
			}
			backup, err := plan.Apply()
			if err != nil {
				t.Fatal(err)
			}
			data, _ := os.ReadFile(plan.Path)
			old, _ := os.ReadFile(backup)
			info, _ := os.Stat(plan.Path)
			if string(old) != original || !strings.HasPrefix(string(data), original) || info.Mode().Perm() != 0640 {
				t.Fatal("setup lost original content, backup, or permissions")
			}
			if !strings.Contains(string(data), "shell-init "+shell) {
				t.Fatal("startup file has no shell integration")
			}
			next, err := PrepareShellSetup(shell, executable, getenv)
			if err != nil || next.Changed() {
				t.Fatalf("repeat setup changed file: %v", err)
			}
			if backup, err := next.Apply(); backup != "" || err != nil {
				t.Fatalf("repeat setup created a backup: %q %v", backup, err)
			}
			other := filepath.Join(filepath.Dir(executable), "new cfgm")
			os.WriteFile(other, []byte("#!/bin/sh\n"), 0700)
			updated, err := PrepareShellSetup(shell, other, getenv)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := updated.Apply(); err != nil {
				t.Fatal(err)
			}
			data, _ = os.ReadFile(plan.Path)
			if strings.Count(string(data), "# >>> cfgm shell integration >>>") != 1 || !strings.Contains(string(data), "new cfgm") || !strings.HasPrefix(string(data), original) {
				t.Fatal("updating executable duplicated integration or removed user content")
			}
		})
	}
}

func TestShellSetupCreatesNewFileAndPreservesSymlinks(t *testing.T) {
	home, executable, getenv := setupFixture(t)
	plan, err := PrepareShellSetup("bash", executable, getenv)
	if err != nil {
		t.Fatal(err)
	}
	if backup, err := plan.Apply(); err != nil || backup != "" {
		t.Fatalf("new setup = %q %v", backup, err)
	}
	info, _ := os.Stat(plan.Path)
	if info.Mode().Perm() != 0600 {
		t.Fatal("new shell startup file was not private")
	}
	os.Remove(plan.Path)
	target := filepath.Join(home, "managed-dotfile")
	if err := os.WriteFile(target, []byte("# linked dotfile\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, plan.Path); err != nil {
		t.Fatal(err)
	}
	plan, err = PrepareShellSetup("bash", executable, getenv)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := plan.Apply(); err != nil {
		t.Fatal(err)
	}
	if info, _ := os.Lstat(plan.Path); info.Mode()&os.ModeSymlink == 0 {
		t.Fatal("setup replaced a dotfile symlink")
	}
	data, _ := os.ReadFile(target)
	if !strings.Contains(string(data), "shell-init bash") || !strings.HasPrefix(string(data), "# linked dotfile\n") {
		t.Fatal("symlink target did not retain configuration and integration")
	}
}

func TestShellSetupRejectsStalePreviewAndConflictingBlocks(t *testing.T) {
	_, executable, getenv := setupFixture(t)
	plan, _ := PrepareShellSetup("bash", executable, getenv)
	os.WriteFile(plan.Path, []byte("# external edit\n"), 0600)
	if _, err := plan.Apply(); err == nil || !strings.Contains(err.Error(), "changed since preview") {
		t.Fatalf("stale preview = %v", err)
	}
	data, _ := os.ReadFile(plan.Path)
	if string(data) != "# external edit\n" {
		t.Fatal("stale setup overwrote external changes")
	}
	for _, content := range []string{
		"# >>> cfgm shell integration >>>\n",
		"# <<< cfgm shell integration <<<\n",
		plan.Block + plan.Block,
		"eval \"$(command cfgm shell-init bash)\"\n",
	} {
		os.WriteFile(plan.Path, []byte(content), 0600)
		if _, err := PrepareShellSetup("bash", executable, getenv); err == nil {
			t.Fatalf("accepted conflicting integration: %q", content)
		}
		data, _ := os.ReadFile(plan.Path)
		if string(data) != content {
			t.Fatal("preview modified a startup file")
		}
	}
}

func TestShellSetupValidatesShellAndPaths(t *testing.T) {
	_, executable, getenv := setupFixture(t)
	if _, err := PrepareShellSetup("powershell", executable, getenv); err == nil {
		t.Fatal("accepted unsupported shell")
	}
	if _, err := PrepareShellSetup("bash", "relative/cfgm", getenv); err == nil {
		t.Fatal("accepted relative executable")
	}
	if _, err := PrepareShellSetup("bash", t.TempDir(), getenv); err == nil {
		t.Fatal("accepted directory as executable")
	}
	for _, test := range []struct{ parent, login, want string }{
		{"fish", "/bin/bash", "fish"},
		{"zsh", "/bin/fish", "zsh"},
		{"test-runner", "/bin/bash", "bash"},
		{"test-runner", "/bin/unsupported", ""},
	} {
		got, err := chooseShell(test.parent, test.login)
		if got != test.want || (err != nil) != (test.want == "") {
			t.Fatalf("shell detection %v = %q, %v", test, got, err)
		}
	}
}
