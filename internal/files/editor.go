package files

import (
	"os/exec"

	"cfgm/internal/platform"
)

func EditorCommand(pref platform.Preference, path string) *exec.Cmd {
	return exec.Command(pref.Executable, path)
}
