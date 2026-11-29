package linux

import (
	"path/filepath"

	"cfgm/internal/platform/types"
	"cfgm/internal/platform/unix"
)

func Resolve(getenv func(string) string) (types.Roots, error) {
	r, err := unix.Resolve(getenv)
	r.OS = "linux"
	r.Catalog = filepath.Join(r.XDG, "cfgm", "config.yml")
	return r, err
}
