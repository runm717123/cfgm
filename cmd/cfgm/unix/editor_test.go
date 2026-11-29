//go:build linux || darwin

package unix_test

import "testing"

func TestBinaryEditorHandoff(t *testing.T) { runTerminalScenario(t, "editor") }

func TestBinaryEditorFailure(t *testing.T) { runTerminalScenario(t, "failure") }

func TestBinaryEditorNoSave(t *testing.T) { runTerminalScenario(t, "nosave") }
