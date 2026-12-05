package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSetupPreviewCancelAndConfirmation(t *testing.T) {
	for _, action := range []string{"preview", "cancel", "eof", "confirm", "yes"} {
		t.Run(action, func(t *testing.T) {
			getenv, home := fixture(t)
			path := filepath.Join(home, ".bashrc")
			original := "# preserve shell configuration\n"
			os.WriteFile(path, []byte(original), 0644)
			args := []string{"setup", "--shell", "bash"}
			answer := ""
			switch action {
			case "preview":
				args = append(args, "--dry-run")
			case "cancel":
				answer = "n\n"
			case "confirm":
				answer = "yes\n"
			case "yes":
				args = append(args, "--yes")
			}
			var output bytes.Buffer
			if err := run(args, getenv, strings.NewReader(answer), &output); err != nil {
				t.Fatal(err)
			}
			data, _ := os.ReadFile(path)
			installed := action == "confirm" || action == "yes"
			if strings.Contains(string(data), "shell-init bash") != installed {
				t.Fatalf("setup output=%s startup=%s", &output, data)
			}
			if !strings.Contains(output.String(), "Startup file:") || !strings.Contains(output.String(), "Executable:") {
				t.Fatal("setup omitted its preview")
			}
			backups, _ := filepath.Glob(path + ".cfgm-backup-*")
			if installed {
				if len(backups) != 1 || !strings.Contains(output.String(), "Restart your shell") {
					t.Fatal("setup omitted backup or restart instructions")
				}
				old, _ := os.ReadFile(backups[0])
				if string(old) != original {
					t.Fatal("backup differs from original startup file")
				}
				output.Reset()
				if err := run([]string{"setup", "--shell", "bash"}, getenv, nil, &output); err != nil || !strings.Contains(output.String(), "already configured") {
					t.Fatalf("repeat setup = %v, %s", err, &output)
				}
			} else if string(data) != original || len(backups) != 0 {
				t.Fatal("cancelled setup or preview changed files")
			}
		})
	}
}

func TestSetupArgumentsAndNoPreviewSideEffects(t *testing.T) {
	getenv, home := fixture(t)
	var out bytes.Buffer
	if err := run([]string{"setup", "--shell", "fish", "--dry-run"}, getenv, nil, &out); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(home, ".config")); !os.IsNotExist(err) {
		t.Fatal("preview created configuration directories")
	}
	for _, args := range [][]string{{"setup", "--shell", "powershell"}, {"setup", "--unknown"}, {"setup", "unexpected"}} {
		if err := run(args, getenv, nil, &out); err == nil {
			t.Fatalf("accepted %v", args)
		}
	}
}
