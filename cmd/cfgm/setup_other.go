//go:build !linux

package main

import (
	"fmt"
	"io"
)

func setupCommand(args []string, getenv func(string) string, input io.Reader, output io.Writer) error {
	return fmt.Errorf("automatic shell setup is currently available on Linux AMD64")
}
