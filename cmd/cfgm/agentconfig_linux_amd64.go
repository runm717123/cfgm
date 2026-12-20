package main

import (
	"context"
	"os"
	"path/filepath"

	"cfgm/internal/agentconfig"
	"cfgm/internal/tui"
)

func configureAgentBrowser(m *tui.Model, home string, getenv func(string) string) {
	local, localErr := os.Getwd()
	roots := agentconfig.Roots{
		Home:       home,
		Local:      local,
		ClaudeHome: agentHome(getenv("CLAUDE_CONFIG_DIR"), filepath.Join(home, ".claude")),
		CodexHome:  agentHome(getenv("CODEX_HOME"), filepath.Join(home, ".codex")),
	}
	m.ScanAgents = func(ctx context.Context) agentconfig.Result {
		result := agentconfig.Discover(ctx, roots)
		if localErr != nil {
			result.Diagnostics = append(result.Diagnostics, localErr.Error())
		}
		return result
	}
}

func agentHome(value, fallback string) string {
	if filepath.IsAbs(value) {
		return filepath.Clean(value)
	}
	return fallback
}
