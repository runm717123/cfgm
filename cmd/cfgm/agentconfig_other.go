//go:build !linux || !amd64

package main

import "cfgm/internal/tui"

func configureAgentBrowser(*tui.Model, string, func(string) string) {}
