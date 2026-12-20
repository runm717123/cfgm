package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"cfgm/internal/tui"
)

func loadLastView(path string) tui.ViewMode {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return tui.Configurations
	}
	file, err := os.Open(path)
	if err != nil {
		return tui.Configurations
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, 64))
	if err != nil {
		return tui.Configurations
	}
	switch strings.TrimSpace(string(data)) {
	case "environment":
		return tui.EnvironmentVariables
	case "agents":
		return tui.AIAgentConfiguration
	default:
		return tui.Configurations
	}
}

func saveLastView(path string, view tui.ViewMode) error {
	value := "configurations"
	switch view {
	case tui.EnvironmentVariables:
		value = "environment"
	case tui.AIAgentConfiguration:
		value = "agents"
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("save last view: %w", err)
	}
	file, err := os.CreateTemp(dir, ".last-view-*")
	if err != nil {
		return fmt.Errorf("save last view: %w", err)
	}
	defer os.Remove(file.Name())
	_, writeErr := io.WriteString(file, value+"\n")
	closeErr := file.Close()
	if writeErr != nil {
		return fmt.Errorf("save last view: %w", writeErr)
	}
	if closeErr != nil {
		return fmt.Errorf("save last view: %w", closeErr)
	}
	if err := os.Rename(file.Name(), path); err != nil {
		return fmt.Errorf("save last view: %w", err)
	}
	return nil
}
