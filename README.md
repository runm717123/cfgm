# cfgm

**Find, search, and edit your application configurations from one terminal.**

Config Manager (`cfgm`) brings scattered configuration files into a terminal interface with keyboard and mouse controls. It discovers files in your user configuration directories, groups them by application, and lets you preview or open them in your preferred editor.

[Download releases](https://github.com/runm717123/cfg-dev/releases) · [Discovery guide](docs/automatic-discovery.md) · [Report an issue](https://github.com/runm717123/cfg-dev/issues) · [MIT license](LICENSE)

## Features

- **Automatic discovery.** Find application configurations without registering each tool first.
- **Application groups.** Browse an application's configuration files together.
- **Global search.** Search file paths or file contents with regular expressions and a live preview.
- **Syntax highlighting.** Preview TOML, JSON, Fish, Lua, and Git configuration files.
- **Your editor.** Open the selected file using `VISUAL` or `EDITOR` and see the updated preview when you return.
- **Personal discovery rules.** Add directories and file paths, rename application groups, or hide applications.

Browsing and searching read your files. Changes to application configurations happen through the editor you open.

## Platform availability

cfgm is in early development. Releases currently target **Linux AMD64 (`x86_64`) only**.

| Platform | Architecture | Status |
|---|---|---|
| Linux | AMD64 (`x86_64`) | Release target |
| Linux | ARM64 (`aarch64` / `arm64`) | **Not ready for users yet** |
| macOS | Intel / Apple Silicon | **Not ready for users yet** |
| Windows | All | **Not ready for users yet** |

Linux ARM64, macOS, and Windows releases are not available. The installation instructions below are for Linux AMD64.

## Install on Linux AMD64

You need an interactive terminal and an AMD64 (`x86_64`) Linux system. Release archives include a standalone executable; Go and Node.js are not required. Installation into your home directory does not require root.

### 1. Download

Check your architecture:

```sh
uname -m
```

Confirm the output is `x86_64`. From [GitHub Releases](https://github.com/runm717123/cfg-dev/releases), choose a published version and download these two files into an empty directory:

- `cfgm_<version>_linux_amd64.tar.gz`.
- `SHA256SUMS` from the same release.

### 2. Verify

In the download directory, run:

```sh
sha256sum --check --ignore-missing SHA256SUMS
```

Continue after your downloaded archive reports `OK`.

### 3. Install

Extract your downloaded archive. For example, for **version `v0.1.0` on AMD64**:

```sh
tar -xzf cfgm_v0.1.0_linux_amd64.tar.gz
mkdir -p "$HOME/.local/bin"
install -m 755 cfgm "$HOME/.local/bin/cfgm"
```

Replace the example filename with the version you downloaded.

If `~/.local/bin` is not already on your `PATH`, add this line to `~/.bashrc` for Bash or `~/.zshrc` for Zsh, then open a new terminal:

```sh
export PATH="$HOME/.local/bin:$PATH"
```

You can also run that line in your current terminal to use the command immediately.

### 4. Launch

```sh
cfgm --version
cfgm
```

Run cfgm as your normal user. No initial configuration is required.

## First steps

1. Launch `cfgm` and browse the applications and files it discovers.
2. Select a file to preview it. Click a panel or press `Tab` to move between panels.
3. Press `/` to search. Press `Tab` in search to switch between **Pathname** and **Content**.
4. Press `e` while browsing to open a file in your editor.
5. Press `Ctrl+K` at any time to see the full shortcut list.

Choose your editor before launching cfgm:

```sh
export VISUAL=nvim
cfgm
```

cfgm checks `VISUAL` first, then `EDITOR`, and falls back to `vi`. Set either variable to an executable name or path, such as `nvim` or `/usr/bin/vim`. Embedded shell commands and flags are not supported.

## Keyboard shortcuts

| Action | Keys |
|---|---|
| Next / previous panel | `Tab` or `l` / `Shift+Tab` or `h` |
| Select an application or file; scroll preview | `j` / `k` or arrow keys |
| Search paths or contents | `/` |
| Switch search mode | `Tab` while searching |
| Open a search result in browsing | `Enter` |
| Edit the selected file | `e` while browsing; `Ctrl+E` while searching |
| Next / previous preview page | `PgDn` / `PgUp` |
| Open your cfgm settings | `Ctrl+O` |
| Reload settings and rescan | `r` |
| Read diagnostics | `?` |
| Show all shortcuts | `Ctrl+K` |
| Cancel or return | `Esc` |
| Quit | `q` while browsing; `Ctrl+C` from any screen |

Narrow terminals show one focused panel at a time. Help can be opened while searching, preserving your current input.

## Mouse controls

- Click an application or file to select it and update the preview. In a narrow terminal, click **Apps**, **Files**, or **Preview** above the panel to switch panels.
- Use the wheel over Applications or Files to move the selection, or over Preview to scroll the file. The wheel also scrolls the shortcut list and long dialogs.
- Click a shortcut in the browse footer to run it. In search, click **Pathname** or **Content** to change modes, then click a result or use the wheel over the results to update the preview. Press `Enter` to return to browsing with that file selected.

## Discovery and configuration

By default, cfgm searches `~/.config` (or `XDG_CONFIG_HOME`) and hidden files and application directories under your home folder. It does not scan `/etc` or ordinary home folders such as Documents and Downloads by default. Scans run in the background while you browse.

For example, `~/.config/nvim/init.lua` appears under **nvim**. A standalone hidden file without an assigned application appears under **Unnamed configurations**. Source labels distinguish files found by scanning (**Detected**), explicit personal registrations (**Custom**), and shipped definitions (**Recognized**).

Press `Ctrl+O` to create or open your personal settings:

```text
~/.config/cfgm/config.yml
```

If `XDG_CONFIG_HOME` is set, the location is `$XDG_CONFIG_HOME/cfgm/config.yml`. You can add a scan directory, label a discovered group, register an explicit file, or hide an application:

```yaml
discovery:
  directories:
    - '~/my-configurations'

applications:
  - id: nvim
    name: My editor
  - id: git
    paths:
      - '~/work/git.conf'
  - id: fish
    enabled: false
```

Returning from the settings editor reloads discovery. Press `r` after editing the settings separately.

See the [discovery guide](docs/automatic-discovery.md) for matching rules, application IDs, exclusions, scan limits, and advanced settings.

## Search and previews

**Pathname** search matches full paths. **Content** search reads the complete contents of discovered text files and shows matching line numbers. Search is case-sensitive by default; use `(?i)model` to ignore case or `\bmodel\b` to match a whole word.

Select a result to update the preview. `Enter` opens it in browsing; `Ctrl+E` opens it directly in your editor. Invalid regular expressions are shown in the interface.

Previews refresh after editor saves and external changes to the selected file. Use `PgDn` and `PgUp` to read longer files. Binary property lists display a text-preview-unavailable message.

## Troubleshooting

- **`cfgm: command not found`:** Check that `$HOME/.local/bin/cfgm` exists and `~/.local/bin` is on your `PATH`. Open a new terminal after updating your shell configuration.
- **The editor does not open:** Set `VISUAL` or `EDITOR` to an installed executable and check its availability with `command -v`, for example `command -v nvim`.
- **A configuration is missing:** Press `?` for diagnostics and `r` to rescan. Add its directory or register its exact path through `Ctrl+O`.
- **The scan is incomplete:** Review the affected paths under `?`. Scans have depth and entry limits; see the [discovery guide](docs/automatic-discovery.md#scan-limits-and-incomplete-results).
- **The binary will not run:** Confirm you are using Linux, `uname -m` reports `x86_64`, and you downloaded the AMD64 archive. Linux ARM64, macOS, and Windows are not ready yet.

For bugs, [open an issue](https://github.com/runm717123/cfg-dev/issues) with your `cfgm --version` output, Linux distribution, CPU architecture, and steps to reproduce the problem.

## Update or uninstall

To update, download a newer release, verify its checksum, and repeat the installation steps to replace the executable.

To uninstall the executable installed by this guide:

```sh
rm "$HOME/.local/bin/cfgm"
```

Your personal cfgm settings and application configuration files remain on disk.

## License

cfgm is released under the [MIT License](LICENSE).
