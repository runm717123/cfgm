You are a senior Go engineer specializing in terminal user interfaces (TUI).

Build a cross-platform CLI application called **Config Manager** (`cfgm`), inspired by LazyGit.

## Goal

Create a unified terminal interface for discovering, browsing, viewing, and editing configuration files belonging to installed CLI tools and applications.

Examples:
- Codex: `~/.codex/config.toml`
- OpenCode: `~/.config/opencode/opencode.json`
- Git: `~/.gitconfig`
- Fish: `~/.config/fish/config.fish`
- Neovim: `~/.config/nvim/init.lua`

The application should automatically discover known configurations without requiring users to register every file manually.

## Tech Stack

- Language: Go (latest stable)
- TUI: Bubble Tea
- Components: Bubbles
- Styling: Lip Gloss
- File watching: fsnotify
- Fuzzy searching: sahilm/fuzzy

## Core Features (MVP)

1. **Automatic Discovery**
   - Scan standard configuration locations, including `$HOME`, `$XDG_CONFIG_HOME`, and platform-specific directories.
   - Use an extensible application registry to identify known configuration files.
   - Support custom configuration paths.
   - Avoid recursively scanning the entire home directory.
   - Handle missing files, permissions, and symbolic links safely.

2. **LazyGit-Inspired TUI**
   - Left panel: discovered applications.
   - Right panel: configuration files belonging to the selected application.
   - Preview panel: syntax-highlighted file contents.
   - Keyboard-driven navigation with Vim-style bindings.
   - Responsive layout that adapts to terminal resizing.
   - Search applications and files using fuzzy matching.

3. **Configuration Editing**
   - Open files using `$VISUAL`, `$EDITOR`, or a sensible fallback.
   - Preserve original formatting and comments.
   - Detect external file changes.
   - Provide a confirmation before destructive operations.
   - Never modify configuration files automatically.

4. **Application Registry**
   - Define supported applications using declarative configuration definitions.
   - Support multiple configuration files per application.
   - Allow users to register custom applications.
   - Keep discovery logic separate from the TUI.

## Architecture

Use a modular, idiomatic Go project structure with clear separation between:

- CLI entry point
- TUI models, views, and keybindings
- Application registry
- Configuration discovery
- File operations
- Platform-specific paths

Prioritize simplicity over unnecessary abstractions. Use Go interfaces only where they provide clear value.

## UI Requirements

Follow LazyGit's interaction patterns:
- Multiple focusable panels
- Visible keyboard shortcuts
- Clear selection highlighting
- Modal dialogs for confirmations and errors
- Consistent dark terminal styling
- Mouse support is optional

## Engineering Requirements

- Cross-platform: Linux, macOS, and Windows
- Support Linux XDG conventions and Windows AppData
- No root privileges required
- Unit tests for discovery and registry logic
- Graceful error handling
- Minimal dependencies
- Fast startup and low resource consumption

## Implementation Plan

1. Initialize the Go module and project structure.
2. Implement the application registry with five built-in applications.
3. Implement configuration discovery.
4. Build the initial three-panel TUI.
5. Implement keyboard navigation and fuzzy search.
6. Implement file preview and external editor integration.
7. Add unit tests and documentation.

## Instructions

- Start with a working MVP, not a fully featured product.
- Implement real functionality, not mock data.
- Keep the code maintainable and idiomatic.
- Avoid overengineering and premature optimization.
- Follow the latest stable APIs of the chosen libraries.
- Make reasonable technical decisions independently.
- Ensure the application compiles and runs before adding additional features.
- After implementation, provide the commands to build, test, and run the application.