# cfgm usage guide

See the [README](../README.md#installation) to install cfgm. This guide covers shell setup, controls, and troubleshooting. See the [discovery guide](automatic-discovery.md) for scan rules and personal settings.

## Shell integration

Shell integration is optional. You can browse, search, and edit configuration files and use the Environment Variables view without it. Choose one setup option below to apply Session edits to the launching shell when cfgm exits successfully and to load saved User variables automatically in new shells.

### Automatic setup with `cfgm setup`

Run setup using the current cfgm executable:

```sh
cfgm setup
# From a source checkout: ./cfgm setup
```

Setup detects the launching shell, falling back to `$SHELL`. It previews the shell, startup file, executable, and initialization block, then asks before writing. Use `--shell bash`, `--shell zsh`, or `--shell fish` to choose explicitly. `--dry-run` previews without writing; `--yes` applies without the confirmation prompt.

Setup configures `~/.bashrc` for Bash, `$ZDOTDIR/.zshrc` (or `~/.zshrc`) for Zsh, and `$XDG_CONFIG_HOME/fish/config.fish` (or `~/.config/fish/config.fish`) for Fish. Existing files receive an exact, owner-only backup named `<startup-file>.cfgm-backup-*`. Setup preserves the startup file's permissions and follows existing dotfile symlinks without replacing them. A marked cfgm block avoids duplicate initialization and allows setup to update the executable path later. Existing manual initialization lines or malformed blocks are reported without modification.

If your startup file is managed by Nix/Home Manager and resolves into the read-only `/nix/store`, follow [manual setup](#manual-setup). Automatic setup cannot write to that file.

### Manual setup

Add the appropriate block near the end of your shell startup file. All examples use the path used in the [installation instructions](../README.md#installation) (`~/.local/bin/cfgm`) and load integration only when that file exists and is executable. If you installed elsewhere, change the path in both the check and the initialization command.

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

## Choose your editor

When you press `e`, cfgm uses the first nonempty value of `VISUAL` or `EDITOR`, in that order. It falls back to `vi`. `EDITOR` is your general-purpose editor setting, and `VISUAL` is the preference for full-screen editing. For example, with `VISUAL=nvim` and `EDITOR=code`, cfgm opens Neovim.

To use VS Code, set `VISUAL=code` before launching cfgm.

```sh
export VISUAL=code
cfgm
```

Use a single executable name or path, such as `code` or `/usr/bin/vim`. Shell commands with flags are unsupported.

To change the editor while cfgm is open, use `Ctrl+T` to reach **Environment Variables**, select **Session**, and edit or add `VISUAL`. Use **User** to save the preference for new shells with shell integration.

## Keyboard shortcuts

| Action | Keys |
|---|---|
| Focus the configuration tree or preview | `1` or `2` |
| Switch between the configuration tree and the preview | `Tab` or `Shift+Tab` |
| Cycle Configurations / Environment Variables / AI Agent Configuration | `Ctrl+T` while browsing |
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

Apps stay expanded as you move between them. The tree scrolls as needed to keep the cursor visible. You can choose to keep only the selected app open in your personal settings. [Customize the configuration tree](automatic-discovery.md#customize-the-configuration-tree)

Narrow terminals show one pane at a time. Help can be opened while searching, preserving your current input.

## Mouse controls

- Click an application to expand it or click a file to update the preview. In a narrow terminal, click **Tree** or **Preview** above the pane to switch views.
- Use the wheel over the tree to move the selection, or over the preview to scroll the file. The wheel also scrolls the shortcut list and long dialogs.
- Click a shortcut in the browse footer to run it. In search, click **Pathname** or **Content** to change modes, then click a result or use the wheel over the results to update the preview. Press `Enter` to return to browsing with that file selected.

## Environment variables

Use `Ctrl+T` to reach **Environment Variables**. The three panels show scopes, variable names, and the selected variable's value and lifetime. Values are displayed directly. You can view variables and edit Session and User values without setting up shell integration.

- **Session** starts with the exported environment inherited by cfgm. Edits affect editors launched from cfgm. With shell integration, they also apply to the launching shell when cfgm exits successfully.
- **User** saves variables to `~/.config/cfgm/environment.json` (or `$XDG_CONFIG_HOME/cfgm/environment.json`) with or without shell integration. Integration loads them automatically in new shells. Saving a user variable does not immediately change an already-running shell's session value.
- **System** shows `/etc/environment` assignments read-only, without shell expansion. It does not aggregate every system or shell startup file.
- **All variables** shows each scope's entries separately. An inherited session value can also appear in User or System; cfgm does not infer its origin or merge equal names.

See [Choose your editor](#choose-your-editor) for how cfgm uses `VISUAL` and `EDITOR` when you press `e`.

Use `/` for a case-insensitive, literal name filter, `Enter` to apply it, and `Esc` to clear it. Use `a` to add, `e` to edit, `d` to request deletion, `y` to confirm deletion, and `c` to copy a value. Copy uses the terminal's OSC 52 clipboard support. Press `r` to reload User and System while retaining session edits.

In an add/edit form, `Tab` switches fields, arrow keys or `Space` select Session or User scope, and `Ctrl+S` saves. `Enter` inserts a newline in the value field and saves from the other fields. `Esc` cancels. Editing keeps the variable's name fixed; use add/delete to rename it. Changing **Session → User** saves the value persistently and keeps it active in Session. Changing **User → Session** removes the persistent entry and keeps the value for the current session. With shell integration, either conversion applies the edited session value to the launching shell on exit. A different existing destination value blocks the conversion so it is not overwritten; edit or remove that entry first.

Names use letters, digits, and underscores, starting with a letter or underscore. Values support UTF-8 and newlines, excluding NUL bytes. Existing values containing tabs or other control characters open as quoted Go string literals so saving preserves them exactly.

Without integration, Session edits last only for the current cfgm process and its children. To reload saved User values into an existing shell, run `eval "$(command cfgm env-script bash)"` (use `zsh` for Zsh), or `command cfgm env-script fish | source` for Fish. Removing a User entry stops future exports from cfgm; unset or delete an already-exported Session value separately.

User saves create an owner-only file atomically. If another writer changes it, reload with `r` before retrying. A malformed file is reported without overwriting it. Concurrent cfgm writes use an `environment.json.lock` directory; if cfgm was forcibly terminated during a save, remove that empty lock directory after checking that no writer is running.

## AI agent configuration

Use `Ctrl+T` to reach **AI Agent Configuration**. The left pane groups files by agent, scope, and type. Use `j` and `k` to move, `Enter` or the right arrow to expand a branch or move into it, and the left arrow to collapse a branch or move to its parent. Select a file to preview it. Use `/` to search the paths or contents in this view and `r` to discover files again.

**Global** looks in `~/.claude` and `~/.codex`, using absolute `CLAUDE_CONFIG_DIR` and `CODEX_HOME` values when set. Codex also reads skills from `~/.agents/skills`. **Local** uses the exact launch folder. If you launch from `my-project/src`, its `.claude`, `.codex`, and `.agents/skills` paths are relative to `src`. When Global and Local overlap, the tree can show a file under both scopes. Search checks each path once.

| Type | Claude Code | Codex |
| --- | --- | --- |
| Skills | `skills/<name>/SKILL.md` under the agent directory | `.agents/skills/<name>/SKILL.md` and the agent directory's `skills/<name>/SKILL.md` |
| Instructions | `CLAUDE.md` in the agent directory or launch folder and `CLAUDE.local.md` in the launch folder | `AGENTS.md` and `AGENTS.override.md` in the agent directory or launch folder |
| Settings | `settings.json` in the agent directory and `settings.local.json` in the Local agent directory | `config.toml` in the agent directory |
| Plugins | Packages with `.claude-plugin/plugin.json` | Packages with `plugin.json` or `.codex-plugin/plugin.json` |

Plugin discovery checks the launch folder, packages directly inside its `plugins` folder, and the agent directories' `plugins` and `plugins/cache` layouts. A Claude Code skill directory with a plugin manifest is shown as a plugin. A cached plugin can also appear when its README or bundled skills are present. Within a package you can preview manifests, `README.md`, and bundled `SKILL.md` files found on disk. Pressing `e` on a plugin file or `Ctrl+E` on its search result opens a read-only warning. The warning also applies to symlinks that resolve to a discovered plugin file. For other agent files, these shortcuts open the existing file in your editor.

On a normal exit, cfgm remembers the current primary view for the next launch. It stores the choice in a `last-view` file beside its personal configuration.

## Search and previews

**Pathname** search matches full paths. **Content** search reads the complete contents of discovered text files and shows matching line numbers. Search is case-sensitive by default; use `(?i)model` to ignore case or `\bmodel\b` to match a whole word.

Select a result to update the preview. Content previews keep up to 32 KiB of text around the selected line and may shorten long lines. Search still matches against the complete file. `Enter` opens the result in browsing; `Ctrl+E` opens it directly in your editor. Invalid regular expressions are shown in the interface.

Previews refresh after editor saves and external changes to the selected file. Use `PgDn` and `PgUp` to read longer files. Binary property lists display a text-preview-unavailable message.

## Troubleshooting

- **`cfgm: command not found`:** Check that `$HOME/.local/bin/cfgm` exists and `~/.local/bin` is on your `PATH`. Open a new terminal after updating your shell configuration.
- **The wrong editor opens:** Check `VISUAL` in the **Session** scope. A nonempty `VISUAL` takes priority over `EDITOR`. [Choose your editor](#choose-your-editor)
- **The editor does not open:** Check that the selected executable is installed and available on `PATH` by running a command such as `command -v code`.
- **A configuration is missing:** Press `?` for diagnostics and `r` to rescan. Add its directory or register its exact path through `Ctrl+O`.
- **The scan reports a problem:** Press `?` to see the affected paths and reasons. See the [discovery guide](automatic-discovery.md#scan-limits-and-incomplete-results) for scan limits and what to do when a file is outside the scan scope.
- **The binary will not run:** Confirm you are using Linux, `uname -m` reports `x86_64`, and you downloaded the AMD64 archive. Linux ARM64, macOS, and Windows are not ready yet.

For bugs, [open an issue](https://github.com/runm717123/cfgm/issues) with your `cfgm --version` output, Linux distribution, CPU architecture, and steps to reproduce the problem.

## Upgrade or uninstall

Run `cfgm upgrade` to check for a newer stable release. On Linux x86_64, the command verifies the release archive's checksum and replaces the release binary at `~/.local/bin/cfgm` in place. Run it as your regular user.

If your installed version predates `cfgm upgrade`, rerun the curl installer from the [installation steps](../README.md#installation). You can also download a newer archive, verify its checksum, and repeat the manual installation steps.

To uninstall the executable installed by this guide:

```sh
rm "$HOME/.local/bin/cfgm"
```

Your personal cfgm settings and application configuration files remain on disk.
