//go:build linux

package release_test

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"debug/elf"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestLinuxRelease(t *testing.T) {
	const tag = "v1.2.3-rc.1+build.7"
	output := filepath.Join(t.TempDir(), "release assets")
	build := exec.Command("bash", "release.sh", tag, output)
	if log, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build release: %v\n%s", err, log)
	}

	name := fmt.Sprintf("cfgm_%s_linux_amd64.tar.gz", tag)
	assets, err := os.ReadDir(output)
	if err != nil {
		t.Fatal(err)
	}
	if len(assets) != 3 || assets[0].Name() != "SHA256SUMS" || assets[1].Name() != name || assets[2].Name() != "install.sh" {
		t.Fatalf("expected the AMD64 archive, SHA256SUMS, and install.sh, got %v", assets)
	}
	installer, err := os.ReadFile(filepath.Join(output, "install.sh"))
	if err != nil {
		t.Fatal(err)
	}
	source, err := os.ReadFile("../installations/install.sh")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(installer, source) {
		t.Fatal("release installer differs from the repository installer")
	}

	checksums, err := os.ReadFile(filepath.Join(output, "SHA256SUMS"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(checksums)), "\n")
	if len(lines) != 1 {
		t.Fatalf("expected one AMD64 checksum, got %q", checksums)
	}
	archive, err := os.ReadFile(filepath.Join(output, name))
	if err != nil {
		t.Fatal(err)
	}
	wantChecksum := fmt.Sprintf("%x  %s", sha256.Sum256(archive), name)
	if lines[0] != wantChecksum {
		t.Fatalf("checksum = %q, want %q", lines[0], wantChecksum)
	}
	binary := releaseBinary(t, archive)
	executable, err := elf.NewFile(bytes.NewReader(binary))
	if err != nil {
		t.Fatal(err)
	}
	defer executable.Close()
	if executable.Machine != elf.EM_X86_64 {
		t.Fatalf("ELF machine = %s, want %s", executable.Machine, elf.EM_X86_64)
	}
	for _, program := range executable.Progs {
		if program.Type == elf.PT_INTERP {
			t.Fatal("release binary requires a dynamic linker")
		}
	}
	if runtime.GOARCH == "amd64" {
		binDir := filepath.Join(t.TempDir(), "bin with spaces")
		if err := os.MkdirAll(binDir, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(binDir, "cfgm"), binary, 0755); err != nil {
			t.Fatal(err)
		}
		command := exec.Command("sh", "-c", "cfgm --version")
		command.Env = append(os.Environ(), "PATH="+binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
		got, err := command.CombinedOutput()
		if err != nil || string(got) != "cfgm "+tag+"\n" {
			t.Fatalf("installed command: %v, output %q", err, got)
		}
	}

	build = exec.Command("bash", "release.sh", tag, output)
	if log, err := build.CombinedOutput(); err == nil || !strings.Contains(string(log), "already exists") {
		t.Fatalf("expected refusal to overwrite release assets: %v\n%s", err, log)
	}
}

func releaseBinary(t *testing.T, archive []byte) []byte {
	t.Helper()
	gz, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		t.Fatal(err)
	}
	defer gz.Close()
	reader := tar.NewReader(gz)
	wantFiles := map[string]bool{"cfgm": false, "README.md": false, "LICENSE": false, "docs/automatic-discovery.md": false}
	var binary []byte
	for {
		header, err := reader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if seen, ok := wantFiles[header.Name]; !ok || seen || header.Typeflag != tar.TypeReg {
			t.Fatalf("unexpected archive entry: %+v", header)
		}
		wantFiles[header.Name] = true
		if header.Name == "cfgm" {
			if header.Mode&0111 == 0 {
				t.Fatal("archived binary is not executable")
			}
			binary, err = io.ReadAll(reader)
			if err != nil {
				t.Fatal(err)
			}
		}
		if header.Name == "LICENSE" {
			license, err := io.ReadAll(reader)
			if err != nil {
				t.Fatal(err)
			}
			want, err := os.ReadFile("../LICENSE")
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(license, want) {
				t.Fatal("archive license differs from the repository license")
			}
		}
	}
	for name, found := range wantFiles {
		if !found {
			t.Fatalf("archive missing %s", name)
		}
	}
	return binary
}

func TestReleaseRejectsInvalidTags(t *testing.T) {
	for _, tag := range []string{"", "1.2.3", "v1.2", "v01.2.3", "v1.2.3-01", "v1.2.3-", "v1.2.3+", "../v1.2.3", "v1.2.3\n"} {
		t.Run(tag, func(t *testing.T) {
			output := filepath.Join(t.TempDir(), "release")
			command := exec.Command("bash", "release.sh", tag, output)
			if log, err := command.CombinedOutput(); err == nil || !strings.Contains(string(log), "Invalid release tag") {
				t.Fatalf("expected invalid tag error: %v\n%s", err, log)
			}
			if _, err := os.Stat(output); !os.IsNotExist(err) {
				t.Fatalf("invalid tag created release assets: %v", err)
			}
		})
	}
}
