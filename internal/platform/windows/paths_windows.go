package windows

import (
	"fmt"
	"os"
	"path/filepath"

	"cfgm/internal/platform/types"
)

func Resolve(getenv func(string) string) (types.Roots, error) {
	home := getenv("USERPROFILE")
	if !filepath.IsAbs(home) {
		return types.Roots{}, fmt.Errorf("USERPROFILE must be an absolute directory")
	}
	environment := map[string]string{}
	for _, key := range []string{"HOME", "USERPROFILE", "XDG_CONFIG_HOME", "APPDATA", "LOCALAPPDATA", "PROGRAMDATA"} {
		value := getenv(key)
		if !filepath.IsAbs(value) {
			value = ""
		}
		environment[key] = value
	}
	environmentHome := environment["HOME"]
	if environmentHome == "" {
		environmentHome = getenv("HOMEDRIVE") + getenv("HOMEPATH")
		st, err := os.Stat(environmentHome)
		if !filepath.IsAbs(environmentHome) || err != nil || !st.IsDir() {
			environmentHome = home
		}
	}
	roaming := environment["APPDATA"]
	if roaming == "" {
		roaming = filepath.Join(home, "AppData", "Roaming")
	}
	xdg := environment["XDG_CONFIG_HOME"]
	if xdg == "" {
		xdg = filepath.Join(home, ".config")
	}
	systemDrive := getenv("SystemDrive")
	if !filepath.IsAbs(systemDrive + string(filepath.Separator)) {
		systemDrive = filepath.VolumeName(home)
	}
	roots := types.Roots{Home: home, XDG: xdg, OS: "windows", Catalog: filepath.Join(roaming, "cfgm", "config.yml"), Environment: environment,
		DefaultEnvironment: map[string]string{"HOME": environmentHome, "USERPROFILE": home, "XDG_CONFIG_HOME": xdg, "APPDATA": roaming, "LOCALAPPDATA": filepath.Join(home, "AppData", "Local"), "PROGRAMDATA": filepath.Join(systemDrive+string(filepath.Separator), "ProgramData")},
	}
	for _, key := range []string{"APPDATA", "LOCALAPPDATA", "XDG_CONFIG_HOME"} {
		directory := environment[key]
		if directory == "" {
			directory = roots.DefaultEnvironment[key]
		}
		roots.ConfigDirectories = append(roots.ConfigDirectories, directory)
	}
	return roots, nil
}
