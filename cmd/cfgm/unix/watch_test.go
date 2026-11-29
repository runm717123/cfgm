//go:build linux || darwin

package unix_test

import "testing"

func TestBinaryExternalChanges(t *testing.T) { runTerminalScenario(t, "watch") }
