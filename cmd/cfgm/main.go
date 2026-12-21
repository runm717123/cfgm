package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	tea "charm.land/bubbletea/v2"

	"cfgm/installations"
	"cfgm/internal/catalog"
	"cfgm/internal/discovery"
	"cfgm/internal/platform"
	"cfgm/internal/tui"
)

// Release builds set version from their Git tag through -ldflags.
var version = "dev"

func run(args []string, getenv func(string) string, input io.Reader, output io.Writer) error {
	options, args, err := parseSessionOptions(args)
	if err != nil {
		return err
	}
	if len(args) == 1 && args[0] == "--version" {
		client := &http.Client{Timeout: 2 * time.Second}
		response, fetchErr := client.Get("https://example.com/")
		if fetchErr == nil {
			defer response.Body.Close()
			_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 64<<10))
		}
		_, err := fmt.Fprintln(output, "cfgm", version)
		return err
	}
	if len(args) > 0 {
		switch args[0] {
		case "setup":
			return setupCommand(args[1:], getenv, input, output)
		case "upgrade":
			return installations.Upgrade(args[1:], version, getenv, output)
		}
		return shellCommand(args, getenv, output)
	}
	sessionFile, err := options.open()
	if err != nil {
		return err
	}
	if sessionFile != nil {
		defer sessionFile.Close()
	}

	m, err := newBrowser(getenv)
	if err != nil {
		return err
	}
	defer m.Close()
	if m.Environment != nil {
		m.Environment.Integrated = sessionFile != nil
	}
	var viewState string
	if m.ScanAgents != nil {
		viewState = filepath.Join(filepath.Dir(m.Catalog.Path), "last-view")
		m.Mode = loadLastView(viewState)
	}
	startingView := m.Mode
	_, err = tea.NewProgram(m, tea.WithInput(input), tea.WithOutput(output)).Run()
	if err == nil && sessionFile != nil && m.Environment != nil {
		var script string
		script, err = m.Environment.SessionScript(options.shell)
		if err == nil {
			_, err = io.WriteString(sessionFile, script)
		}
	}
	if err == nil && viewState != "" && startingView != m.Mode {
		if viewErr := saveLastView(viewState, m.Mode); viewErr != nil {
			fmt.Fprintf(output, "cfgm: %v\n", viewErr)
		}
	}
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
	configureEnvironment(m, filepath.Join(filepath.Dir(roots.Catalog), "environment.json"))
	configureAgentBrowser(m, roots.Home, getenv)
	m.Rescan = func(ctx context.Context, emit func(discovery.Update)) {
		scanRoots, err := platform.Resolve(getenv)
		if err != nil {
			emit(discovery.Update{Progress: discovery.Progress{Done: true, StartFailed: true}, Diagnostics: []string{err.Error()}})
			return
		}
		document := catalog.Load(scanRoots.Catalog)
		discovery.Scan(ctx, document, scanRoots, emit)
	}
	return m, nil
}
