package installations

import (
	"archive/tar"
	"bytes"
	"cmp"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
)

const releaseURL = "https://github.com/runm717123/cfgm/releases"
const maxReleaseSize = 64 << 20

type releaseVersion struct {
	tag        string
	numbers    [3]string
	prerelease bool
}

var releaseVersionPattern = regexp.MustCompile(
	`^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?(\+[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?$`,
)

func parseReleaseVersion(tag string) (releaseVersion, bool) {
	match := releaseVersionPattern.FindStringSubmatch(tag)
	if match == nil {
		return releaseVersion{}, false
	}
	return releaseVersion{tag: tag, numbers: [3]string{match[1], match[2], match[3]}, prerelease: match[4] != ""}, true
}

func (v releaseVersion) newerThan(current releaseVersion) bool {
	for i, part := range v.numbers {
		other := current.numbers[i]
		// Canonical decimal components have no leading zeros.
		if len(part) != len(other) {
			return len(part) > len(other)
		}
		if order := cmp.Compare(part, other); order != 0 {
			return order > 0
		}
	}
	return !v.prerelease && current.prerelease
}

// Upgrade checks for a newer stable release and installs it in place.
func Upgrade(args []string, version string, getenv func(string) string, output io.Writer) error {
	if len(args) != 0 {
		return fmt.Errorf("usage: cfgm upgrade")
	}
	current, ok := parseReleaseVersion(version)
	if !ok {
		return fmt.Errorf("upgrade requires a cfgm release build. Use the curl installer to install one")
	}
	target, running, err := upgradeTarget(getenv("HOME"))
	if err != nil {
		return err
	}
	client := &http.Client{
		Timeout:       2 * time.Minute,
		CheckRedirect: checkReleaseRedirect,
	}
	return upgradeInstalled(client, releaseURL, current, target, running, output)
}

func checkReleaseRedirect(request *http.Request, previous []*http.Request) error {
	if request.URL.Scheme != "https" || len(previous) >= 10 {
		return fmt.Errorf("invalid release download redirect")
	}
	return nil
}

func upgradeInstalled(client *http.Client, baseURL string, current releaseVersion, target string, running os.FileInfo, output io.Writer) error {
	checksums, err := downloadReleaseAsset(client, baseURL+"/latest/download/SHA256SUMS", 4096)
	if err != nil {
		return fmt.Errorf("check for upgrades: %w", err)
	}
	fields := strings.Fields(string(checksums))
	if len(fields) != 2 {
		return fmt.Errorf("invalid Linux x86_64 release checksum file")
	}
	digest, err := hex.DecodeString(fields[0])
	if err != nil || len(digest) != sha256.Size {
		return fmt.Errorf("invalid Linux x86_64 release checksum")
	}
	archiveName := fields[1]
	tag, ok := strings.CutPrefix(archiveName, "cfgm_")
	if !ok {
		return fmt.Errorf("invalid release archive name")
	}
	tag, ok = strings.CutSuffix(tag, "_linux_amd64.tar.gz")
	if !ok {
		return fmt.Errorf("invalid Linux x86_64 release archive name")
	}
	latest, ok := parseReleaseVersion(tag)
	if !ok || latest.prerelease {
		return fmt.Errorf("invalid stable release version")
	}
	if !latest.newerThan(current) {
		_, err := fmt.Fprintln(output, "Great, you already using the latest version")
		return err
	}

	// Fetch by tag so the archive still matches if GitHub's latest release changes.
	archive, err := downloadReleaseAsset(client, baseURL+"/download/"+tag+"/"+archiveName, maxReleaseSize)
	if err != nil {
		return fmt.Errorf("download %s: %w", archiveName, err)
	}
	sum := sha256.Sum256(archive)
	if !bytes.Equal(sum[:], digest) {
		return fmt.Errorf("checksum verification failed for %s", archiveName)
	}
	if err := installReleaseBinary(archive, target, running); err != nil {
		return fmt.Errorf("install cfgm %s: %w", tag, err)
	}
	_, err = fmt.Fprintf(output, "Upgraded cfgm from %s to %s\n", current.tag, tag)
	return err
}

func downloadReleaseAsset(client *http.Client, assetURL string, limit int64) ([]byte, error) {
	response, err := client.Get(assetURL)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("release download returned HTTP %d", response.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("release download exceeds %d bytes", limit)
	}
	return data, nil
}

func installReleaseBinary(archive []byte, target string, running os.FileInfo) error {
	compressed, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return err
	}
	defer compressed.Close()

	files := tar.NewReader(io.LimitReader(compressed, maxReleaseSize))
	for {
		header, err := files.Next()
		if err == io.EOF {
			return fmt.Errorf("release archive is missing cfgm")
		}
		if err != nil {
			return err
		}
		if header.Name == "cfgm" {
			if header.Typeflag != tar.TypeReg || header.Size <= 0 || header.Mode&0111 == 0 {
				return fmt.Errorf("release archive has an invalid cfgm executable")
			}
			return replaceExecutable(target, running, files)
		}
	}
}
