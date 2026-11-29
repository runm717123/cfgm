//go:build linux || darwin

package unix

import (
	"fmt"
	"path/filepath"

	"cfgm/internal/platform/types"
)

func Resolve(getenv func(string) string) (types.Roots, error) {
	home := getenv("HOME")
	if !filepath.IsAbs(home) {
		return types.Roots{}, fmt.Errorf("HOME must be an absolute directory")
	}
	override := getenv("XDG_CONFIG_HOME")
	if !filepath.IsAbs(override) {
		override = ""
	}
	xdg := override
	if xdg == "" {
		xdg = filepath.Join(home, ".config")
	}
	return types.Roots{Home: home, XDG: xdg,
		Environment:        map[string]string{"HOME": home, "XDG_CONFIG_HOME": override},
		DefaultEnvironment: map[string]string{"HOME": home, "XDG_CONFIG_HOME": xdg},
	}, nil
}
