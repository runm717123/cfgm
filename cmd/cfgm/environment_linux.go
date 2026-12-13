package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"cfgm/internal/environment"
	"cfgm/internal/platform"
	"cfgm/internal/platform/linux"
	"cfgm/internal/tui"
)

func configureEnvironment(m *tui.Model, path string) {
	m.Environment = environment.New(path, os.Environ())
	m.LoadSystemEnvironment = func() (map[string]string, error) {
		return linux.SystemEnvironment("/etc/environment")
	}
	m.Environment.SystemValues, m.Environment.SystemError = m.LoadSystemEnvironment()
}

func shellCommand(args []string, getenv func(string) string, output io.Writer) error {
	if len(args) != 2 || (args[0] != "shell-init" && args[0] != "env-script") {
		return fmt.Errorf("usage: cfgm [--version] | upgrade | setup [--shell bash|zsh|fish] [--yes] [--dry-run] | shell-init bash|zsh|fish | env-script bash|zsh|fish")
	}
	if err := environment.CheckShell(args[1]); err != nil {
		return err
	}
	var script string
	if args[0] == "shell-init" {
		executable, err := os.Executable()
		if err != nil {
			return err
		}
		script, _ = environment.ShellInit(args[1], executable)
	} else {
		roots, err := platform.Resolve(getenv)
		if err != nil {
			return err
		}
		store := &environment.Store{Path: filepath.Join(filepath.Dir(roots.Catalog), "environment.json")}
		if err := store.Load(); err != nil {
			return err
		}
		values := map[string]*string{}
		for name, value := range store.Values {
			values[name] = &value
		}
		script, _ = environment.Render(args[1], values)
	}
	_, err := io.WriteString(output, script)
	return err
}
