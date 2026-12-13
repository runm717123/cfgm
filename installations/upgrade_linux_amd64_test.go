package installations_test

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"cfgm/installations"
)

func TestUpgradeCommand(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("the installer and upgrader run as a regular user")
	}
	const latest = "v1.2.10"
	const archiveName = "cfgm_" + latest + "_linux_amd64.tar.gz"
	built := filepath.Join(t.TempDir(), "cfgm")
	build := exec.CommandContext(t.Context(), "go", "build", "-buildvcs=false", "-ldflags", "-X main.version="+latest, "-o", built, "../cmd/cfgm")
	if log, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build release binary: %v\n%s", err, log)
	}
	binary, err := os.ReadFile(built)
	if err != nil {
		t.Fatal(err)
	}
	archive := testUpgradeArchive(t, binary)

	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	current, err := os.ReadFile(executable)
	if err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		name    string
		version string
		failure string
		want    string
	}{
		{name: "upgrade", version: "v1.2.9", want: "Upgraded cfgm from v1.2.9 to " + latest},
		{name: "upgrade prerelease", version: latest + "-rc.1+build", want: "Upgraded cfgm from " + latest + "-rc.1+build to " + latest},
		{name: "current version", version: latest, want: "Great, you already using the latest version"},
		{name: "local version is newer", version: "v1.3.0", want: "Great, you already using the latest version"},
		{name: "missing archive", version: "v1.2.9", failure: "download", want: "HTTP 404"},
		{name: "checksum mismatch", version: "v1.2.9", failure: "checksum", want: "checksum verification failed"},
		{name: "invalid archive", version: "v1.2.9", failure: "archive", want: "install cfgm " + latest},
		{name: "changed installation", version: "v1.2.9", failure: "changed", want: "installation changed while upgrading"},
	} {
		t.Run(test.name, func(t *testing.T) {
			home := t.TempDir()
			binDir := filepath.Join(home, ".local", "bin")
			target := filepath.Join(binDir, "cfgm")
			if err := os.MkdirAll(binDir, 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(target, current, 0700); err != nil {
				t.Fatal(err)
			}

			body := archive
			if test.failure == "archive" {
				body = []byte("not a gzip archive")
			}
			digest := sha256.Sum256(body)
			if test.failure == "checksum" {
				digest = sha256.Sum256(nil)
			}
			upToDate := strings.HasPrefix(test.want, "Great,")
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/runm717123/cfgm/releases/latest/download/SHA256SUMS":
					fmt.Fprintf(w, "%x  %s\n", digest, archiveName)
				case "/runm717123/cfgm/releases/download/" + latest + "/" + archiveName:
					if upToDate {
						t.Error("an up-to-date installation requested the archive")
					}
					if test.failure == "download" {
						http.NotFound(w, r)
						return
					}
					if test.failure == "changed" {
						replacement := filepath.Join(home, "replacement")
						if err := os.WriteFile(replacement, []byte("replacement"), 0700); err != nil {
							t.Error(err)
						} else if err := os.Rename(replacement, target); err != nil {
							t.Error(err)
						}
					}
					w.Write(body)
				default:
					t.Errorf("unexpected upgrade request %s", r.URL)
					http.NotFound(w, r)
				}
			}))
			defer server.Close()

			command := exec.CommandContext(t.Context(), target, "-test.run=^TestRunInstalledUpgrade$")
			command.Env = append(os.Environ(), "HOME="+home, "CFGM_TEST_RELEASE_SERVER="+server.URL, "CFGM_TEST_VERSION="+test.version)
			log, err := command.CombinedOutput()
			if test.failure != "" {
				if err == nil || !strings.Contains(string(log), test.want) {
					t.Fatalf("upgrade: %v, output %q", err, log)
				}
			} else if err != nil || string(log) != test.want+"\n" {
				t.Fatalf("upgrade: %v, output %q", err, log)
			}

			wantBinary := current
			switch {
			case test.failure == "changed":
				wantBinary = []byte("replacement")
			case test.failure == "" && !upToDate:
				wantBinary = binary
				version := exec.CommandContext(t.Context(), target, "--version")
				if got, err := version.CombinedOutput(); err != nil || string(got) != "cfgm "+latest+"\n" {
					t.Fatalf("upgraded command: %v, output %q", err, got)
				}
			}
			if got, err := os.ReadFile(target); err != nil || !bytes.Equal(got, wantBinary) {
				t.Fatalf("unexpected installed binary: %v", err)
			}
			if entries, err := os.ReadDir(binDir); err != nil || len(entries) != 1 {
				t.Fatalf("unexpected files in installation directory: %v, %v", entries, err)
			}
		})
	}
}

func TestRunInstalledUpgrade(t *testing.T) {
	server := os.Getenv("CFGM_TEST_RELEASE_SERVER")
	if server == "" {
		t.Skip("subprocess helper")
	}
	endpoint, err := url.Parse(server)
	if err != nil {
		t.Fatal(err)
	}
	http.DefaultTransport = upgradeFixtureTransport{endpoint: endpoint, transport: http.DefaultTransport}
	version := os.Getenv("CFGM_TEST_VERSION")
	if err := installations.Upgrade(nil, version, os.Getenv, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(0)
}

type upgradeFixtureTransport struct {
	endpoint  *url.URL
	transport http.RoundTripper
}

func (f upgradeFixtureTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	if request.URL.Scheme != "https" || request.URL.Host != "github.com" {
		return nil, fmt.Errorf("unexpected release host %s", request.URL)
	}
	local := request.Clone(request.Context())
	local.URL.Scheme = f.endpoint.Scheme
	local.URL.Host = f.endpoint.Host
	local.Host = f.endpoint.Host
	return f.transport.RoundTrip(local)
}

func testUpgradeArchive(t *testing.T, binary []byte) []byte {
	t.Helper()
	var out bytes.Buffer
	gz := gzip.NewWriter(&out)
	archive := tar.NewWriter(gz)
	if err := archive.WriteHeader(&tar.Header{Name: "cfgm", Mode: 0755, Size: int64(len(binary))}); err != nil {
		t.Fatal(err)
	}
	if _, err := archive.Write(binary); err != nil {
		t.Fatal(err)
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}
