package windows

import (
	"path/filepath"
	"strings"
)

func PathKey(path string) string { return strings.ToLower(filepath.Clean(path)) }
