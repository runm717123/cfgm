//go:build !linux || !amd64

package installations

import (
	"fmt"
	"io"
)

// Upgrade reports that self-upgrades are unavailable on this platform.
func Upgrade(args []string, version string, getenv func(string) string, output io.Writer) error {
	return fmt.Errorf("cfgm upgrade is available on Linux x86_64")
}
