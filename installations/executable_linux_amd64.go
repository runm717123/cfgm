package installations

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
)

// upgradeTarget matches the running executable against the user installation.
func upgradeTarget(home string) (string, os.FileInfo, error) {
	if os.Geteuid() == 0 {
		return "", nil, fmt.Errorf("run cfgm upgrade as your regular user without sudo")
	}
	if !filepath.IsAbs(home) {
		return "", nil, fmt.Errorf("HOME must be set to an absolute path")
	}
	const installLocation = "run the release binary installed at ~/.local/bin/cfgm to upgrade"
	dir, err := filepath.EvalSymlinks(filepath.Join(home, ".local", "bin"))
	if err != nil {
		return "", nil, fmt.Errorf("%s: %w", installLocation, err)
	}
	target := filepath.Join(dir, "cfgm")
	executable, err := os.Executable()
	if err != nil {
		return "", nil, err
	}
	if executable != target {
		return "", nil, errors.New(installLocation)
	}
	running, err := os.Stat("/proc/self/exe")
	if err != nil {
		return "", nil, err
	}
	if err := checkUpgradeTarget(target, running); err != nil {
		return "", nil, err
	}
	return target, running, nil
}

// replaceExecutable stages the release beside the destination before renaming it.
func replaceExecutable(target string, running os.FileInfo, binary io.Reader) error {
	dir, err := os.Open(filepath.Dir(target))
	if err != nil {
		return err
	}
	defer dir.Close()

	staged, err := os.CreateTemp(dir.Name(), ".cfgm-upgrade-*")
	if err != nil {
		return err
	}
	defer os.Remove(staged.Name())
	defer staged.Close()
	if _, err := io.Copy(staged, binary); err != nil {
		return err
	}
	if err := staged.Chmod(running.Mode().Perm()); err != nil {
		return err
	}
	if err := staged.Sync(); err != nil {
		return err
	}
	if err := staged.Close(); err != nil {
		return err
	}

	// Serialize the check and rename across cfgm upgrade processes in this directory.
	if err := unix.Flock(int(dir.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		return fmt.Errorf("lock installation directory: %w", err)
	}
	if err := checkUpgradeTarget(target, running); err != nil {
		return err
	}
	return os.Rename(staged.Name(), target)
}

func checkUpgradeTarget(target string, running os.FileInfo) error {
	installed, err := os.Lstat(target)
	if err != nil {
		return err
	}
	if !installed.Mode().IsRegular() || !os.SameFile(installed, running) {
		return fmt.Errorf("the cfgm installation changed while upgrading. Run cfgm upgrade again")
	}
	return nil
}
