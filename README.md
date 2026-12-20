# cfgm

Browse and edit application configurations, environment variables, and AI agent files from one terminal.

[Releases](https://github.com/runm717123/cfgm/releases) · [Usage guide](docs/usage.md) · [Report an issue](https://github.com/runm717123/cfgm/issues)

## Overview

![cfgm Configurations view with an application tree and a syntax-highlighted TOML preview](docs/cfgm-screenshot.png)

![cfgm Environment Variables view showing fictional User variables and a sample API URL](docs/cfgm-environment-screenshot.png)

![cfgm AI Agent Configuration view showing Claude Code and Codex in the tree and a sample Codex skill in the preview pane](docs/cfgm-agent-configuration-screenshot.png)

## Installation

cfgm releases target **Linux AMD64 (`x86_64`)**. Run the installer in a terminal.

```sh
curl -fsSL https://github.com/runm717123/cfgm/releases/latest/download/install.sh | bash
```

The installer verifies the latest stable release's archive and installs the executable at `~/.local/bin/cfgm` without `sudo`. Follow the printed instructions if you need to add that directory to your `PATH`. Then run `cfgm --version` to check the installation and `cfgm` to open the app.

Run `cfgm upgrade` to check for and install a newer stable release.

### Manual installation

Use `uname -m` to check for `x86_64`. Linux ARM64, macOS, and Windows support is deferred.

1. Download `cfgm_<version>_linux_amd64.tar.gz` and `SHA256SUMS` from the same [release](https://github.com/runm717123/cfgm/releases) into an empty directory.
2. In the download directory, run the commands below. Replace `v1.0.1` with the version you downloaded.

   ```sh
   sha256sum --check SHA256SUMS &&
     tar -xzf cfgm_v1.0.1_linux_amd64.tar.gz &&
     mkdir -p "$HOME/.local/bin" &&
     install -m 755 cfgm "$HOME/.local/bin/cfgm"
   ```

3. Make sure `~/.local/bin` is on your `PATH`, then run `cfgm --version` and `cfgm`.

The release archive contains a standalone executable. See the [build instructions](docs/development.md#build-and-run) if you want to build from source.

### Shell integration

Run `cfgm setup` to set up Bash, Zsh, or Fish. Review the proposed change, restart your shell, then launch `cfgm` by name. In the Environment Variables view, look for **Shell integration active**.

Shell integration applies Session edits to your launching shell when cfgm exits successfully and loads saved User variables in new shells. For manual setup, Nix/Home Manager, or setup options, see the [shell integration guide](docs/usage.md#shell-integration).

## Views

### Configurations

cfgm discovers configuration files in your user directories and groups them by application. Browse the tree, preview files with syntax highlighting, search paths or contents with regular expressions, and open files in your preferred editor.

### Environment Variables

View, search, copy, and edit environment variables. Values are displayed directly.

- **Session** shows the exported environment inherited by cfgm and any changes made during this run.
- **User** contains persistent variables managed by cfgm.
- **System** shows read-only assignments from `/etc/environment`.
- **All variables** lists entries from each scope separately.

Press `/` to filter by name, `a` to add, `e` to edit, `d` to delete, or `c` to copy. See [environment variable usage](docs/usage.md#environment-variables) for scope behavior and editing details.

### AI Agent Configuration

Browse existing Claude Code and Codex skills, instructions, settings, and plugin files. **Global** reads your user-level files. **Local** starts in the exact folder where you ran cfgm. Preview or search the files, and press `e` to edit skills, instructions, and settings. Plugin files are read-only in this view. Discovery works from files on disk, including files left behind after an agent is uninstalled.

See [AI agent configuration usage](docs/usage.md#ai-agent-configuration) for discovery locations.

## Keyboard shortcuts

| Action | Keys |
| --- | --- |
| Move through the tree | `j` / `k` or `↓` / `↑` |
| Focus the configuration tree or preview | `1` / `2` |
| Search paths or contents | `/`, then `Tab` to switch modes |
| Edit the selected file using `VISUAL` or `EDITOR` | `e` |
| Open cfgm settings or rescan | `Ctrl+O` / `r` |
| Cycle through Configurations, Environment Variables, and AI Agent Configuration | `Ctrl+T` |
| Show all shortcuts | `Ctrl+K` |

cfgm remembers the primary view when you quit. See the [full shortcut list](docs/usage.md#keyboard-shortcuts) and [mouse controls](docs/usage.md#mouse-controls).

## Documentation

- [Usage guide](docs/usage.md) covers shell setup (for env manager edit feature), editor selection, search, troubleshooting, and updates.
- [Discovery guide](docs/automatic-discovery.md) covers scan locations, matching rules, and personal configuration.
- [Development guide](docs/development.md) covers building, validation, and source layout.

## License

[MIT License](LICENSE)
