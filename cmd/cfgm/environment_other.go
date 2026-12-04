//go:build !linux

package main

import (
	"fmt"
	"io"

	"cfgm/internal/tui"
)

func configureEnvironment(m *tui.Model, path string) {}

func shellCommand(args []string, getenv func(string) string, output io.Writer) error {
	return fmt.Errorf("environment variable management is currently available on Linux AMD64")
}
