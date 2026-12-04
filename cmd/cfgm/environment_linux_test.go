package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestShellCommandsDoNotStartTerminalOrDiscoverFiles(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish"} {
		var out bytes.Buffer
		if err := run([]string{"shell-init", shell}, func(name string) string {
			t.Fatalf("shell-init accessed %s", name)
			return ""
		}, nil, &out); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out.String(), "--session-file") || !strings.Contains(out.String(), "env-script "+shell) {
			t.Fatalf("shell-init = %q", out.String())
		}
	}
	env, home := fixture(t)
	path := filepath.Join(home, ".config", "cfgm", "environment.json")
	os.MkdirAll(filepath.Dir(path), 0700)
	os.WriteFile(path, []byte(`{"CFGM_VALUE":"literal $HOME 'quote'","CFGM_EMPTY":""}`), 0600)
	var output bytes.Buffer
	if err := run([]string{"env-script", "bash"}, env, nil, &output); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "export CFGM_EMPTY=''") || !strings.Contains(output.String(), "literal $HOME") {
		t.Fatalf("persistent script = %q", output.String())
	}
	if _, err := os.Stat(filepath.Join(home, ".config", "cfgm", "config.yml")); !os.IsNotExist(err) {
		t.Fatal("env-script created discovery settings")
	}
	os.WriteFile(path, []byte("{broken"), 0600)
	output.Reset()
	if err := run([]string{"env-script", "bash"}, env, nil, &output); err == nil || output.Len() != 0 {
		t.Fatal("malformed persistence emitted a partial shell script")
	}
	for _, args := range [][]string{{"shell-init", "powershell"}, {"env-script"}, {"--unknown"}, {"--shell", "bash"}, {"--session-file", "missing"}} {
		if err := run(args, env, nil, &output); err == nil {
			t.Errorf("accepted %v", args)
		}
	}
}

func TestSessionOutputRequiresPrivateRegularFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "session")
	os.WriteFile(path, []byte("stale commands"), 0600)
	options, rest, err := parseSessionOptions([]string{"--shell", "bash", "--session-file", path})
	if err != nil || len(rest) != 0 {
		t.Fatalf("options = %#v %v %v", options, rest, err)
	}
	f, err := options.open()
	if err != nil {
		t.Fatal(err)
	}
	f.Close()
	data, _ := os.ReadFile(path)
	if len(data) != 0 {
		t.Fatal("stale session script survived opening")
	}
	os.Chmod(path, 0644)
	if f, err := options.open(); err == nil {
		f.Close()
		t.Fatal("accepted a public session script")
	}
	link := filepath.Join(dir, "symlink")
	os.Symlink(path, link)
	options.path = link
	if f, err := options.open(); err == nil {
		f.Close()
		t.Fatal("accepted a symlink session script")
	}
	options.path = dir
	if f, err := options.open(); err == nil {
		f.Close()
		t.Fatal("accepted a directory session script")
	}
}
