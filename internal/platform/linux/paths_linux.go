package linux

import (
	"path/filepath"

	"cfgm/internal/platform/types"
	"cfgm/internal/platform/unix"
)

func Resolve(getenv func(string) string) (types.Roots, error) {
	r, err := unix.Resolve(getenv)
	r.OS = "linux"
	r.DirectoryLists = map[string][]string{"XDG_CONFIG_DIRS": configDirectories(getenv("XDG_CONFIG_DIRS"))}
	r.ConfigDirectories = []string{r.XDG}
	r.Catalog = filepath.Join(r.XDG, "cfgm", "config.yml")
	return r, err
}

func configDirectories(value string) []string {
	if value == "" {
		return []string{"/etc/xdg"}
	}
	var result []string
	for _, directory := range filepath.SplitList(value) {
		if filepath.IsAbs(directory) {
			result = append(result, filepath.Clean(directory))
		}
	}
	return result
}
