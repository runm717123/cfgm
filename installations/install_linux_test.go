//go:build linux

package installations_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestLinuxInstaller(t *testing.T) {
	if runtime.GOARCH != "amd64" || os.Geteuid() == 0 {
		t.Skip("the installer runs as a regular user on Linux AMD64")
	}

	const tag = "v1.2.3"
	fixture := t.TempDir()
	assets := filepath.Join(fixture, "release assets")
	build := exec.Command("bash", "../scripts/release.sh", tag, assets)
	if log, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build release: %v\n%s", err, log)
	}
	installer, err := os.ReadFile(filepath.Join(assets, "install.sh"))
	if err != nil {
		t.Fatal(err)
	}

	tools := filepath.Join(fixture, "tools")
	if err := os.Mkdir(tools, 0755); err != nil {
		t.Fatal(err)
	}
	// Serve local assets through the same curl calls used by the public installer.
	fakeCurl := `#!/usr/bin/env bash
set -euo pipefail
while [[ $1 != --output ]]; do shift; done
destination=$2
case "$4" in
  https://github.com/runm717123/cfgm/releases/latest/download/SHA256SUMS)
    cp "$INSTALLER_TEST_ASSETS/SHA256SUMS" "$destination"
    if [[ $INSTALLER_TEST_FAILURE == invalid-checksum ]]; then
      sed -i 's/v1.2.3/v1.2.3-rc.1/' "$destination"
    fi
    ;;
  https://github.com/runm717123/cfgm/releases/download/v1.2.3/cfgm_v1.2.3_linux_amd64.tar.gz)
    if [[ $INSTALLER_TEST_FAILURE == missing-archive ]]; then exit 22; fi
    cp "$INSTALLER_TEST_ASSETS/cfgm_v1.2.3_linux_amd64.tar.gz" "$destination"
    if [[ $INSTALLER_TEST_FAILURE == corrupt-archive ]]; then
      printf 'corrupt bytes' >> "$destination"
    fi
    ;;
  *)
    printf 'unexpected download: %s\n' "$4" >&2
    exit 1
    ;;
esac
`
	if err := os.WriteFile(filepath.Join(tools, "curl"), []byte(fakeCurl), 0755); err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		name     string
		failure  string
		existing bool
		onPath   bool
		want     string
	}{
		{name: "new install", want: "put $HOME/.local/bin first on PATH"},
		{name: "replace existing install", existing: true, onPath: true, want: "Installed cfgm " + tag},
		{name: "missing archive", failure: "missing-archive", existing: true, want: "Could not download"},
		{name: "invalid checksum file", failure: "invalid-checksum", existing: true, want: "invalid Linux x86_64 checksum file"},
		{name: "corrupt archive", failure: "corrupt-archive", existing: true, want: "Checksum verification failed"},
	} {
		t.Run(test.name, func(t *testing.T) {
			home := filepath.Join(t.TempDir(), "home with spaces")
			binDir := filepath.Join(home, ".local", "bin")
			target := filepath.Join(binDir, "cfgm")
			const previous = "existing installation"
			if err := os.MkdirAll(home, 0755); err != nil {
				t.Fatal(err)
			}
			if test.existing {
				if err := os.MkdirAll(binDir, 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(target, []byte(previous), 0755); err != nil {
					t.Fatal(err)
				}
			}

			path := tools + ":" + os.Getenv("PATH")
			if test.onPath {
				path = binDir + ":" + path
			}
			temp := t.TempDir()
			command := exec.Command("bash")
			command.Stdin = strings.NewReader(string(installer))
			command.Env = append(os.Environ(), "HOME="+home, "PATH="+path, "TMPDIR="+temp,
				"INSTALLER_TEST_ASSETS="+assets, "INSTALLER_TEST_FAILURE="+test.failure)
			log, err := command.CombinedOutput()
			if (err != nil) != (test.failure != "") || !strings.Contains(string(log), test.want) {
				t.Fatalf("installer: %v\n%s", err, log)
			}
			if test.failure != "" {
				saved, err := os.ReadFile(target)
				if err != nil || string(saved) != previous {
					t.Fatalf("failed install changed the previous binary: %q, %v", saved, err)
				}
			} else {
				version := exec.Command("bash", "-c", "cfgm --version")
				version.Env = append(os.Environ(), "PATH="+binDir+":"+path)
				if got, err := version.CombinedOutput(); err != nil || string(got) != "cfgm "+tag+"\n" {
					t.Fatalf("installed command: %v, output %q", err, got)
				}
				upgrade := exec.Command(target, "upgrade", "unexpected")
				if got, err := upgrade.CombinedOutput(); err == nil || string(got) != "cfgm: usage: cfgm upgrade\n" {
					t.Fatalf("installed upgrade command: %v, output %q", err, got)
				}
				if test.onPath && strings.Contains(string(log), "first on PATH") {
					t.Fatalf("unexpected PATH instruction:\n%s", log)
				}
			}
			if files, err := os.ReadDir(temp); err != nil || len(files) != 0 {
				t.Fatalf("installer left temporary downloads: %v, %v", files, err)
			}
			if files, err := os.ReadDir(binDir); err != nil || len(files) != 1 || files[0].Name() != "cfgm" {
				t.Fatalf("unexpected bin directory entries: %v, %v", files, err)
			}
		})
	}
}
