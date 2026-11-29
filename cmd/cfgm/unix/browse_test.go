//go:build linux || darwin

package unix_test

import "testing"

func TestBinarySearchAndResize(t *testing.T) { runTerminalScenario(t, "browse") }
func TestBinaryCatalogForm(t *testing.T)     { runTerminalScenario(t, "catalog") }

func TestBinaryOpenNewConfigAndHelp(t *testing.T) { runTerminalScenario(t, "open-config-new") }
func TestBinaryOpenExistingConfig(t *testing.T)   { runTerminalScenario(t, "open-config-existing") }

func TestBinaryConfigEditorFailure(t *testing.T) { runTerminalScenario(t, "open-config-failure") }

func TestBinaryAutomaticDiscoveryAndRescan(t *testing.T) { runTerminalScenario(t, "discovery") }

func TestBinaryRegexSearchModesAndLivePreview(t *testing.T) { runTerminalScenario(t, "search") }
