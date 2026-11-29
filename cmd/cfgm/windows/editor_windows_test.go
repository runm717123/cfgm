package windows_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestBinaryEditor(t *testing.T) {
	term, path := launch(t, true)
	term.input.Write([]byte("e"))
	term.wait(t, "editor_saved", 5*time.Second)
	raw, _ := os.ReadFile(path)
	if string(raw) != "name = 'editor_saved'\n" {
		t.Fatal(string(raw))
	}
}
func TestBinaryEditorFailure(t *testing.T) {
	term, path := launch(t, false)
	before, _ := os.ReadFile(path)
	term.input.Write([]byte("e"))
	term.wait(t, "Editor failed", 5*time.Second)
	after, _ := os.ReadFile(path)
	if string(before) != string(after) {
		t.Fatal("failure changed bytes")
	}
	term.input.Write([]byte{27})
	term.input.Write([]byte("q"))
}

func TestBinaryOpenConfigAndHelp(t *testing.T) {
	term, path := launch(t, true)
	term.input.Write([]byte{15})
	term.wait(t, "Relaunch to apply discovery changes", 5*time.Second)
	config := filepath.Join(filepath.Dir(filepath.Dir(path)), "roaming", "cfgm", "config.yml")
	raw, err := os.ReadFile(config)
	if err != nil || !strings.Contains(string(raw), "saved by config editor") {
		t.Fatalf("%s: %v", raw, err)
	}
	term.input.Write([]byte{11})
	term.wait(t, "Keyboard shortcuts", 5*time.Second)
}
