package linux

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"cfgm/internal/environment"
)

// ShellSetup retains the previewed snapshot so confirmation cannot overwrite a
// startup file changed while the user was reviewing the proposed integration.
type ShellSetup struct {
	Shell, Path, Executable, Block string
	target                         string
	original, updated              []byte
	mode                           os.FileMode
	exists                         bool
}

func DetectShell(getenv func(string) string) (string, error) {
	parent, _ := os.ReadFile(fmt.Sprintf("/proc/%d/comm", os.Getppid()))
	return chooseShell(strings.TrimSpace(string(parent)), getenv("SHELL"))
}

func chooseShell(parent, login string) (string, error) {
	if environment.CheckShell(parent) == nil {
		return parent, nil
	}
	shell := filepath.Base(login)
	if environment.CheckShell(shell) == nil {
		return shell, nil
	}
	return "", fmt.Errorf("cannot detect Bash, Zsh, or Fish; pass --shell bash|zsh|fish")
}

func PrepareShellSetup(shell, executable string, getenv func(string) string) (*ShellSetup, error) {
	if err := environment.CheckShell(shell); err != nil {
		return nil, err
	}
	roots, err := Resolve(getenv)
	if err != nil {
		return nil, err
	}
	if !filepath.IsAbs(executable) {
		return nil, fmt.Errorf("cfgm executable must have an absolute path")
	}
	info, err := os.Stat(executable)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0111 == 0 {
		return nil, fmt.Errorf("%s is not an executable file", executable)
	}
	path := filepath.Join(roots.Home, ".bashrc")
	if shell == "fish" {
		path = filepath.Join(roots.XDG, "fish", "config.fish")
	} else if shell == "zsh" {
		dir := getenv("ZDOTDIR")
		if dir == "" {
			dir = roots.Home
		}
		if !filepath.IsAbs(dir) {
			return nil, fmt.Errorf("ZDOTDIR must be absolute for automatic setup")
		}
		path = filepath.Join(dir, ".zshrc")
	}
	target, original, mode, exists, err := readStartup(path)
	if err != nil {
		return nil, err
	}
	block, err := environment.ShellSetupBlock(shell, executable)
	if err != nil {
		return nil, err
	}
	updated, err := replaceSetupBlock(string(original), block, shell)
	if err != nil {
		return nil, err
	}
	return &ShellSetup{Shell: shell, Path: path, Executable: executable, Block: block,
		target: target, original: original, updated: []byte(updated), mode: mode, exists: exists}, nil
}

func readStartup(path string) (string, []byte, os.FileMode, bool, error) {
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return path, nil, 0600, false, nil
	}
	if err != nil {
		return "", nil, 0, false, err
	}
	target := path
	if info.Mode()&os.ModeSymlink != 0 {
		target, err = filepath.EvalSymlinks(path)
		if err != nil {
			return "", nil, 0, false, err
		}
		info, err = os.Stat(target)
		if err != nil {
			return "", nil, 0, false, err
		}
	}
	if !info.Mode().IsRegular() {
		return "", nil, 0, false, fmt.Errorf("%s must be a regular shell startup file", path)
	}
	data, err := os.ReadFile(target)
	return target, data, info.Mode().Perm(), true, err
}

func replaceSetupBlock(content, block, shell string) (string, error) {
	const begin = "# >>> cfgm shell integration >>>"
	const end = "# <<< cfgm shell integration <<<"
	start, finish, offset := -1, -1, 0
	manual := false
	for _, line := range strings.SplitAfter(content, "\n") {
		text := strings.TrimSpace(line)
		switch text {
		case begin:
			if start != -1 || finish != -1 {
				return "", fmt.Errorf("duplicate cfgm setup blocks; repair the startup file before setup")
			}
			start = offset
		case end:
			if start == -1 || finish != -1 {
				return "", fmt.Errorf("invalid cfgm setup block; repair the startup file before setup")
			}
			finish = offset + len(line)
		default:
			if (start == -1 || finish != -1) && !strings.HasPrefix(text, "#") && strings.Contains(text, "cfgm") && strings.Contains(text, "shell-init "+shell) {
				manual = true
			}
		}
		offset += len(line)
	}
	if start != -1 && finish == -1 {
		return "", fmt.Errorf("incomplete cfgm setup block; repair the startup file before setup")
	}
	if manual {
		return "", fmt.Errorf("a manual cfgm shell-init line already exists; remove it before using automatic setup to avoid duplicate initialization")
	}
	if start != -1 {
		return content[:start] + block + content[finish:], nil
	}
	if content == "" {
		return block, nil
	}
	if !strings.HasSuffix(content, "\n") {
		content += "\n"
	}
	return content + "\n" + block, nil
}

func (s *ShellSetup) Changed() bool { return !bytes.Equal(s.original, s.updated) }

// Apply returns the backup path, if an existing startup file was changed.
func (s *ShellSetup) Apply() (string, error) {
	if !s.Changed() {
		return "", nil
	}
	dir := filepath.Dir(s.target)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	lock := s.target + ".cfgm-setup.lock"
	if err := os.Mkdir(lock, 0700); err != nil {
		return "", fmt.Errorf("cannot lock shell startup file: %w", err)
	}
	defer os.Remove(lock)
	target, current, mode, exists, err := readStartup(s.Path)
	if err != nil {
		return "", err
	}
	if target != s.target || exists != s.exists || mode != s.mode || !bytes.Equal(current, s.original) {
		return "", fmt.Errorf("%s changed since preview; run cfgm setup again", s.Path)
	}
	backup := ""
	committed := false
	defer func() {
		if !committed && backup != "" {
			os.Remove(backup)
		}
	}()
	if s.exists {
		f, err := os.CreateTemp(dir, filepath.Base(s.target)+".cfgm-backup-*")
		if err != nil {
			return "", err
		}
		backup = f.Name()
		if err := writeSetupFile(f, s.original, 0600); err != nil {
			return "", err
		}
	}
	f, err := os.CreateTemp(dir, ".cfgm-setup-*")
	if err != nil {
		return "", err
	}
	defer os.Remove(f.Name())
	if err := writeSetupFile(f, s.updated, s.mode); err != nil {
		return "", err
	}
	if err := os.Rename(f.Name(), s.target); err != nil {
		return "", err
	}
	committed = true
	s.original = s.updated
	s.exists = true
	return backup, nil
}

func writeSetupFile(f *os.File, data []byte, mode os.FileMode) error {
	defer f.Close()
	if err := f.Chmod(mode); err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		return err
	}
	if err := f.Sync(); err != nil {
		return err
	}
	return f.Close()
}
