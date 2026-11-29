package windows

import "testing"

func TestFallback(t *testing.T) {
	if Editor() != "notepad.exe" {
		t.Fatal(Editor())
	}
}
