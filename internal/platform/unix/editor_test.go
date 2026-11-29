//go:build linux || darwin

package unix

import "testing"

func TestFallback(t *testing.T) {
	if Editor() != "vi" {
		t.Fatal(Editor())
	}
}
