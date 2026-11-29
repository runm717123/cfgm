package files

import "os/exec"

func EditorCommand(executable, path string) *exec.Cmd {
	return exec.Command(executable, path)
}
