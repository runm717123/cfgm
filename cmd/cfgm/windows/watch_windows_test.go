package windows_test

import (
	"os"
	"testing"
	"time"

	native "cfgm/internal/platform/windows"
)

func TestBinaryReplacementAndRemoval(t *testing.T) {
	term, path := launch(t, true)
	os.WriteFile(path, []byte("name = 'external_saved'\n"), 0600)
	term.wait(t, "external_saved", 1950*time.Millisecond)
	staged := path + ".tmp"
	os.WriteFile(staged, []byte("name = 'replacement_saved'\n"), 0600)
	if err := native.Publish(staged, path); err != nil {
		t.Fatal(err)
	}
	term.wait(t, "replacement_saved", 1950*time.Millisecond)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	term.wait(t, "missing", 1950*time.Millisecond)
}
