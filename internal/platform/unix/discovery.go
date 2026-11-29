//go:build linux || darwin

package unix

import "path/filepath"

func PathKey(path string) string { return filepath.Clean(path) }
