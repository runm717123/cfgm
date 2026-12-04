package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"cfgm/internal/files"
	"cfgm/internal/platform/linux"
)

func setupCommand(args []string, getenv func(string) string, input io.Reader, output io.Writer) error {
	flags := flag.NewFlagSet("cfgm setup", flag.ContinueOnError)
	flags.SetOutput(output)
	shell := flags.String("shell", "", "shell to configure: bash, zsh, or fish (default: detect)")
	yes := flags.Bool("yes", false, "apply the preview without prompting")
	dryRun := flags.Bool("dry-run", false, "preview without changing files")
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("usage: cfgm setup [--shell bash|zsh|fish] [--yes] [--dry-run]")
	}
	if *shell == "" {
		detected, err := linux.DetectShell(getenv)
		if err != nil {
			return err
		}
		*shell = detected
	}
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	plan, err := linux.PrepareShellSetup(*shell, executable, getenv)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(output, "Shell: %s\nStartup file: %s\nExecutable: %s\n\n%s\n", plan.Shell, files.Safe(plan.Path), files.Safe(plan.Executable), files.Safe(plan.Block)); err != nil {
		return err
	}
	if !plan.Changed() {
		_, err := fmt.Fprintln(output, "Shell integration is already configured. Restart your shell, then launch cfgm by name.")
		return err
	}
	if *dryRun {
		_, err := fmt.Fprintln(output, "Preview only. No files changed.")
		return err
	}
	if !*yes {
		if _, err := fmt.Fprint(output, "Install this integration? [y/N] "); err != nil {
			return err
		}
		if input == nil {
			return fmt.Errorf("setup needs confirmation; use --yes to apply or --dry-run to preview")
		}
		answer, err := bufio.NewReader(input).ReadString('\n')
		if err != nil && err != io.EOF {
			return err
		}
		answer = strings.ToLower(strings.TrimSpace(answer))
		if answer != "y" && answer != "yes" {
			_, err := fmt.Fprintln(output, "Setup cancelled. No files changed.")
			return err
		}
	}
	backup, err := plan.Apply()
	if err != nil {
		return err
	}
	if backup != "" {
		if _, err := fmt.Fprintln(output, "Backup:", files.Safe(backup)); err != nil {
			return err
		}
	}
	_, err = fmt.Fprintln(output, "Shell integration installed. Restart your shell, then launch cfgm by name (the shell function).")
	return err
}
