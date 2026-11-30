package main

import (
	"context"
	"fmt"
	"io"
	"os"

	tea "charm.land/bubbletea/v2"

	"cfgm/internal/catalog"
	"cfgm/internal/discovery"
	"cfgm/internal/platform"
	"cfgm/internal/tui"
)

// Release builds set version from their Git tag through -ldflags.
var version = "dev"

func run(args []string, getenv func(string) string, input io.Reader, output io.Writer) error {
	if len(args) == 1 && args[0] == "--version" {
		_, err := fmt.Fprintln(output, "cfgm", version)
		return err
	}

	m, err := newBrowser(getenv)
	if err != nil {
		return err
	}
	defer m.Close()
	_, err = tea.NewProgram(m, tea.WithInput(input), tea.WithOutput(output)).Run()
	return err
}

func main() {
	if err := run(os.Args[1:], os.Getenv, os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "cfgm:", err)
		os.Exit(1)
	}
}

func newBrowser(getenv func(string) string) (*tui.Model, error) {
	roots, err := platform.Resolve(getenv)
	if err != nil {
		return nil, err
	}
	document := catalog.Load(roots.Catalog)
	apps, diagnostics := discovery.Discover(document.Definitions(roots), roots)
	diagnostics = append(diagnostics, document.Diagnostics...)
	if document.Err != nil {
		diagnostics = append(diagnostics, document.Path+": "+document.Err.Error())
	}
	m := tui.New(apps, document, diagnostics)
	m.Version = version
	m.Getenv = getenv
	m.Home = roots.Home
	m.Rescan = func(ctx context.Context, emit func(discovery.Update)) {
		scanRoots, err := platform.Resolve(getenv)
		if err != nil {
			emit(discovery.Update{Progress: discovery.Progress{Done: true, Incomplete: true}, Diagnostics: []string{err.Error()}})
			return
		}
		document := catalog.Load(scanRoots.Catalog)
		discovery.Scan(ctx, document, scanRoots, emit)
	}
	return m, nil
}
