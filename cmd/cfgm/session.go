package main

import (
	"fmt"
	"os"

	"cfgm/internal/environment"
)

type sessionOptions struct{ shell, path string }

func parseSessionOptions(args []string) (sessionOptions, []string, error) {
	var options sessionOptions
	for len(args) > 0 && (args[0] == "--shell" || args[0] == "--session-file") {
		if len(args) < 2 {
			return options, nil, fmt.Errorf("%s requires a value", args[0])
		}
		if args[0] == "--shell" {
			options.shell = args[1]
		} else {
			options.path = args[1]
		}
		args = args[2:]
	}
	if options.shell != "" || options.path != "" {
		if options.path == "" {
			return options, nil, fmt.Errorf("--shell requires --session-file; use cfgm shell-init")
		}
		if err := environment.CheckShell(options.shell); err != nil {
			return options, nil, err
		}
	}
	return options, args, nil
}

func (o sessionOptions) open() (*os.File, error) {
	if o.path == "" {
		return nil, nil
	}
	info, err := os.Lstat(o.path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 {
		return nil, fmt.Errorf("session file must be an existing owner-only regular file")
	}
	f, err := os.OpenFile(o.path, os.O_WRONLY, 0600)
	if err != nil {
		return nil, err
	}
	opened, err := f.Stat()
	if err == nil && !os.SameFile(info, opened) {
		err = fmt.Errorf("session file changed while opening")
	}
	if err == nil {
		err = f.Truncate(0)
	}
	if err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}
