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
- **Environment variables.** Press `Ctrl+T` to view, search, copy, and manage session or persistent user variables. Bash, Zsh, and Fish integration applies session edits to your launching shell.

Browsing and searching read your files. Changes to application configurations happen through the editor you open. Environment-variable changes use the separate Environment Variables view.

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

### 4. Set up shell integration for Environment Variables

Before using cfgm to update your shell's environment variables, choose **one** of the two setup options below. Shell integration loads your persistent User variables and defines a `cfgm` shell function that applies Session edits to the launching shell after the app exits.

#### Option 1: Automatic setup with `cfgm setup`

Run setup using the current cfgm executable:

```sh
cfgm setup
# From a source checkout: ./cfgm setup
```

Setup detects the launching shell, falling back to `$SHELL`. It previews the shell, startup file, executable, and initialization block, then asks before writing. Use `--shell bash`, `--shell zsh`, or `--shell fish` to choose explicitly. `--dry-run` previews without writing; `--yes` applies without the confirmation prompt.

Setup configures `~/.bashrc` for Bash, `$ZDOTDIR/.zshrc` (or `~/.zshrc`) for Zsh, and `$XDG_CONFIG_HOME/fish/config.fish` (or `~/.config/fish/config.fish`) for Fish. Existing files receive an exact, owner-only backup named `<startup-file>.cfgm-backup-*`. Setup preserves the startup file's permissions and follows existing dotfile symlinks without replacing them. A marked cfgm block avoids duplicate initialization and allows setup to update the executable path later. Existing manual initialization lines or malformed blocks are reported without modification.

If your startup file is managed by Nix/Home Manager and resolves into the read-only `/nix/store`, use **Option 2**. Automatic setup cannot write to that file.

#### Option 2: Manual setup

Add the appropriate block near the end of your shell startup file. All examples use the installation path from step 3 (`~/.local/bin/cfgm`) and load integration only when that file exists and is executable. If you installed elsewhere, change the path in both the check and the initialization command.

For **Bash**, add to `~/.bashrc`:

```bash
if [ -x "$HOME/.local/bin/cfgm" ]; then
  # Load User variables and the cfgm wrapper for applying Session edits on exit.
  eval "$(command "$HOME/.local/bin/cfgm" shell-init bash)"
fi
```

For **Zsh**, add to `$ZDOTDIR/.zshrc` (or `~/.zshrc`):

```zsh
if [ -x "$HOME/.local/bin/cfgm" ]; then
  # Load User variables and the cfgm wrapper for applying Session edits on exit.
  eval "$(command "$HOME/.local/bin/cfgm" shell-init zsh)"
fi
```

For **Fish**, add to `$XDG_CONFIG_HOME/fish/config.fish` (or `~/.config/fish/config.fish`):

```fish
if test -x "$HOME/.local/bin/cfgm"
  # Load User variables and the cfgm wrapper for applying Session edits on exit.
  command "$HOME/.local/bin/cfgm" shell-init fish | source
end
```

For **Home Manager with Fish**, add the same block through your Nix configuration instead of editing the generated `config.fish`:

```nix
programs.fish.interactiveShellInit = ''
  if test -x "${config.home.homeDirectory}/.local/bin/cfgm"
    # Load User variables and the cfgm wrapper for applying Session edits on exit.
    command "${config.home.homeDirectory}/.local/bin/cfgm" shell-init fish | source
  end
'';
```

If you already define `interactiveShellInit`, add only the `if ... end` block inside its existing string. Apply the Nix configuration with `home-manager switch`.

In every example, the executable check avoids loading a missing or non-executable file. `shell-init` prints initialization code and `source` (Fish) or `eval` (Bash/Zsh) executes it in the current shell. Shell-local, unexported variables are outside cfgm's inherited snapshot.

**After either setup option, restart your shell and launch `cfgm` by name.** Running `./cfgm` or an absolute executable path directly bypasses the shell function. The function uses the executable selected during initialization, even if an older cfgm is elsewhere on `PATH`. Restart your shell after upgrading cfgm to reload the function. After moving or reinstalling that executable elsewhere, update your manual initialization path or rerun automatic setup from the new location.

The Environment Variables view should show **“Shell integration active.”** Without integration, Session edits affect only cfgm and its child processes, and Session saves say they affect cfgm only.

### 5. Launch

```sh
cfgm --version
cfgm
```

Run cfgm as your normal user. Configuration-file browsing needs no initial configuration; complete step 4 before using shell integration with the Environment Variables manager.

## First steps

1. Launch `cfgm` and browse the applications and files it discovers.
2. Move through the configuration tree to preview a file. The selected app expands to show its files, and the preview shows the selected file's path. Press `1` to focus the tree or `2` to focus the preview.
3. Press `/` to search. Press `Tab` in search to switch between **Pathname** and **Content**.
4. Press `e` while browsing to open a file in your editor.
5. Press `Ctrl+K` at any time to see the full shortcut list.

### Choose your editor

When you press `e`, cfgm uses the first nonempty value of `VISUAL` or `EDITOR`, in that order. It falls back to `vi`. `EDITOR` is your general-purpose editor setting, and `VISUAL` is the preference for full-screen editing. For example, with `VISUAL=nvim` and `EDITOR=code`, cfgm opens Neovim.

To use VS Code, set `VISUAL=code` before launching cfgm.

```sh
export VISUAL=code
cfgm
```

Use a single executable name or path, such as `code` or `/usr/bin/vim`. Shell commands with flags are unsupported.

To change the editor while cfgm is open, press `Ctrl+T`, select **Session**, and edit or add `VISUAL`. Use **User** to save the preference for new shells with shell integration.

## Keyboard shortcuts

| Action | Keys |
|---|---|
| Focus the configuration tree or preview | `1` or `2` |
| Switch between the configuration tree and the preview | `Tab` or `Shift+Tab` |
| Switch Configurations / Environment Variables | `Ctrl+T` while browsing |
| Move through the tree or scroll the focused preview | `j` / `k` or `↓` / `↑` |
| Move to the parent app, or to the previous app when already on an app row | `h` or `←` in the tree |
| Jump to the next app | `l` or `→` in the tree |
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

Apps stay expanded as you move between them. The tree scrolls as needed to keep the cursor visible. You can choose to keep only the selected app open in your personal settings. [Customize the configuration tree](docs/automatic-discovery.md#customize-the-configuration-tree)

Narrow terminals show one pane at a time. Help can be opened while searching, preserving your current input.

## Mouse controls

- Click an application to expand it or click a file to update the preview. In a narrow terminal, click **Tree** or **Preview** above the pane to switch views.
- Use the wheel over the tree to move the selection, or over the preview to scroll the file. The wheel also scrolls the shortcut list and long dialogs.
- Click a shortcut in the browse footer to run it. In search, click **Pathname** or **Content** to change modes, then click a result or use the wheel over the results to update the preview. Press `Enter` to return to browsing with that file selected.

## Environment variables

Complete [shell integration setup](#4-set-up-shell-integration-for-environment-variables) during installation to apply Session edits to your launching shell and load persistent User variables in new shells.

Press `Ctrl+T` to switch to **Environment Variables**. The three panels show scopes, variable names, and the selected variable's value and lifetime. Values are displayed directly.

- **Session** starts with the exported environment inherited by cfgm. Edits affect editors launched from cfgm. With shell integration, they also apply to the launching shell when cfgm exits successfully.
- **User** contains persistent variables managed by cfgm in `~/.config/cfgm/environment.json` (or `$XDG_CONFIG_HOME/cfgm/environment.json`). Shell integration loads them into new shells. Saving a user variable does not immediately change an already-running shell's session value.
- **System** shows `/etc/environment` assignments read-only, without shell expansion. It does not aggregate every system or shell startup file.
- **All variables** shows each scope's entries separately. An inherited session value can also appear in User or System; cfgm does not infer its origin or merge equal names.

See [Choose your editor](#choose-your-editor) for how cfgm uses `VISUAL` and `EDITOR` when you press `e`.

Use `/` for a case-insensitive, literal name filter, `Enter` to apply it, and `Esc` to clear it. Use `a` to add, `e` to edit, `d` to request deletion, `y` to confirm deletion, and `c` to copy a value. Copy uses the terminal's OSC 52 clipboard support. Press `r` to reload User and System while retaining session edits.

In an add/edit form, `Tab` switches fields, arrow keys or `Space` select Session or User scope, and `Ctrl+S` saves. `Enter` inserts a newline in the value field and saves from the other fields. `Esc` cancels. Editing keeps the variable's name fixed; use add/delete to rename it. Changing **Session → User** saves the value persistently and keeps it active in Session. Changing **User → Session** removes the persistent entry and keeps the value for the current session. With shell integration, either conversion applies the edited session value to the launching shell on exit. A different existing destination value blocks the conversion so it is not overwritten; edit or remove that entry first.

Names use letters, digits, and underscores, starting with a letter or underscore. Values support UTF-8 and newlines, excluding NUL bytes. Existing values containing tabs or other control characters open as quoted Go string literals so saving preserves them exactly.

Without integration, Session edits last only for the current cfgm process and its children. To reload saved User values into an existing shell, run `eval "$(command cfgm env-script bash)"` (use `zsh` for Zsh), or `command cfgm env-script fish | source` for Fish. Removing a User entry stops future exports from cfgm; unset or delete an already-exported Session value separately.

User saves create an owner-only file atomically. If another writer changes it, reload with `r` before retrying. A malformed file is reported without overwriting it. Concurrent cfgm writes use an `environment.json.lock` directory; if cfgm was forcibly terminated during a save, remove that empty lock directory after checking that no writer is running.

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

Select a result to update the preview. Content previews keep up to 32 KiB of text around the selected line and may shorten long lines. Search still matches against the complete file. `Enter` opens the result in browsing; `Ctrl+E` opens it directly in your editor. Invalid regular expressions are shown in the interface.

Previews refresh after editor saves and external changes to the selected file. Use `PgDn` and `PgUp` to read longer files. Binary property lists display a text-preview-unavailable message.

## Troubleshooting

- **`cfgm: command not found`:** Check that `$HOME/.local/bin/cfgm` exists and `~/.local/bin` is on your `PATH`. Open a new terminal after updating your shell configuration.
- **The wrong editor opens:** Check `VISUAL` in the **Session** scope. A nonempty `VISUAL` takes priority over `EDITOR`. [Choose your editor](#choose-your-editor)
- **The editor does not open:** Check that the selected executable is installed and available on `PATH` by running a command such as `command -v code`.
- **A configuration is missing:** Press `?` for diagnostics and `r` to rescan. Add its directory or register its exact path through `Ctrl+O`.
- **The scan reports a problem:** Press `?` to see the affected paths and reasons. See the [discovery guide](docs/automatic-discovery.md#scan-limits-and-incomplete-results) for scan limits and what to do when a file is outside the scan scope.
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
