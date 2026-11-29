package darwin

import (
	"path/filepath"

	"cfgm/internal/platform/types"
	"cfgm/internal/platform/unix"
)

func Resolve(getenv func(string) string) (types.Roots, error) {
	r, err := unix.Resolve(getenv)
	r.OS = "macos"
	r.Catalog = filepath.Join(r.Home, "Library", "Application Support", "cfgm", "config.yml")
	return r, err
}
