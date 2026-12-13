//go:build !linux || !amd64

package main

import (
	"fmt"
	"io"
)

func upgradeCommand(args []string, getenv func(string) string, output io.Writer) error {
	return fmt.Errorf("cfgm upgrade is available on Linux x86_64")
}
