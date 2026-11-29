package windows_test

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type terminal struct {
	command *exec.Cmd
	input   io.WriteCloser
	output  <-chan []byte
}

// Piped input exercises the supported binary on native Windows without depending
// on an installed interactive editor. Manual console handoff remains acceptance work.
func launch(t *testing.T, editor bool) (*terminal, string) {
	t.Helper()
	dir := t.TempDir()
	binary := filepath.Join(dir, "cfgm.exe")
	helper := filepath.Join(dir, "editor with spaces.exe")
	for _, build := range [][]string{{"build", "-o", binary, ".."}, {"build", "-o", helper, "testdata/editor_windows.go"}} {
		if out, err := exec.Command("go", build...).CombinedOutput(); err != nil {
			t.Fatalf("build: %v\n%s", err, out)
		}
	}
	home := filepath.Join(dir, "home with spaces")
	path := filepath.Join(home, ".codex", "config.toml")
	os.MkdirAll(filepath.Dir(path), 0700)
	os.WriteFile(path, []byte("name = 'before'\n"), 0600)
	command := exec.Command(binary)
	overrides := map[string]string{"HOME": home, "USERPROFILE": home, "XDG_CONFIG_HOME": filepath.Join(home, ".config"), "APPDATA": filepath.Join(home, "roaming"), "LOCALAPPDATA": filepath.Join(home, "local"), "VISUAL": helper}
	if !editor {
		overrides["VISUAL"] = filepath.Join(dir, "missing-editor.exe")
	}
	for _, entry := range os.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		if _, replace := overrides[strings.ToUpper(key)]; !replace {
			command.Env = append(command.Env, entry)
		}
	}
	for key, value := range overrides {
		command.Env = append(command.Env, key+"="+value)
	}
	input, err := command.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	output, err := command.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	command.Stderr = os.Stderr
	if err = command.Start(); err != nil {
		t.Fatal(err)
	}
	chunks := make(chan []byte, 128)
	go func() {
		defer close(chunks)
		buf := make([]byte, 8192)
		for {
			n, err := output.Read(buf)
			if n > 0 {
				chunks <- append([]byte(nil), buf[:n]...)
			}
			if err != nil {
				return
			}
		}
	}()
	term := &terminal{command, input, chunks}
	t.Cleanup(func() { input.Close(); command.Process.Kill(); command.Wait() })
	term.wait(t, "Ctrl+O config", 5*time.Second)
	term.input.Write([]byte("/codex"))
	term.wait(t, "> ~/.codex/config.toml", 5*time.Second)
	term.input.Write([]byte{13})
	term.wait(t, "before", 5*time.Second)
	term.input.Write([]byte{27})
	return term, path
}
func (term *terminal) wait(t *testing.T, text string, timeout time.Duration) {
	t.Helper()
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	var output bytes.Buffer
	for {
		select {
		case chunk, ok := <-term.output:
			if !ok {
				t.Fatalf("binary exited before %q: %s", text, output.String())
			}
			output.Write(chunk)
			if strings.Contains(output.String(), text) {
				return
			}
		case <-timer.C:
			t.Fatalf("timeout waiting for %q: %s", text, output.String())
		}
	}
}
