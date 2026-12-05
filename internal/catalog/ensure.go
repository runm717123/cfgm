package catalog

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const starterConfig = `# Your Config Manager settings. Save and return to cfgm to reload.
# Apps stay expanded as you move through the configuration tree.
# Uncomment both lines below to keep only the selected app open.
# browse:
#   keep_apps_expanded: false
#
# Paths extend the built-in definitions unless replace_paths is true.
# Use enabled: false to disable an application.
# ~ means your home directory; ${XDG_CONFIG_HOME} means your settings directory.
#
# Example: add a Git file
#   - id: git
#     paths:
#       - '~/work/git.conf'
#
# Example: replace Neovim's automatically discovered paths
#   - id: nvim
#     replace_paths: true
#     paths:
#       - '~/dotfiles/neovim/init.lua'
#
# Example: add a custom application
#   - id: my-tool
#     name: My Tool
#     paths:
#       - '~/my-tool/settings.toml'
#
# Automatic directory scanning works even when applications is empty.
# See docs/automatic-discovery.md for scan directories, filters and exclusions.
# Replace [] below with a list of entries like the examples above.
applications: []
`

// Ensure creates a starter catalog only when absent. Exclusive creation prevents
// a concurrent creator's file from being overwritten, including malformed YAML
// that the user may be opening specifically to repair.
func Ensure(path string) error {
	if st, err := os.Stat(path); err == nil {
		if !st.Mode().IsRegular() {
			return fmt.Errorf("catalog %s is not a regular file", path)
		}
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("open catalog %s: %w", path, err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return fmt.Errorf("create catalog directory: %w", err)
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if errors.Is(err, os.ErrExist) {
		st, statErr := os.Stat(path)
		if statErr != nil {
			return statErr
		}
		if !st.Mode().IsRegular() {
			return fmt.Errorf("catalog %s is not a regular file", path)
		}
		return nil
	}
	if err != nil {
		return fmt.Errorf("create catalog %s: %w", path, err)
	}
	_, writeErr := file.WriteString(starterConfig)
	if writeErr == nil {
		writeErr = file.Sync()
	}
	closeErr := file.Close()
	if writeErr != nil {
		return fmt.Errorf("write catalog %s: %w", path, writeErr)
	}
	if closeErr != nil {
		return fmt.Errorf("close catalog %s: %w", path, closeErr)
	}
	return nil
}
