# Built-in discovery contract

Config Manager checks the candidate files in this matrix and each valid user-registered file. The roots below are for discovery of managed files. Config Manager's own catalog location is defined in the [catalog contract](catalog.md).

The actual candidate definitions are in the repository root [`config.yml`](../../../config.yml), embedded in the binary. Shared `paths` apply unless `platform_paths` supplies a list for the selected OS. User paths append by default; `replace_paths: true` replaces defaults, and `enabled: false` suppresses an application.

| Application | Default candidates |
|---|---|
| Codex | `~/.codex/config.toml` |
| OpenCode | `${XDG_CONFIG_HOME}/opencode/opencode.json` |
| Git | `${HOME}/.gitconfig` and the settings-directory candidate declared in `config.yml` |
| Fish | `${XDG_CONFIG_HOME}/fish/config.fish` |
| Neovim | `${XDG_CONFIG_HOME}/nvim/init.lua`, with the Windows alternatives declared in `config.yml` |

- `~` uses the current user's personal folder (`USERPROFILE` on Windows).
- A plain `${XDG_CONFIG_HOME}` uses an absolute override or defaults to `~/.config` on Linux/macOS and `USERPROFILE/.config` on Windows. Relative overrides are ignored.
- `${HOME}` uses `HOME` on Linux/macOS. On Windows its default follows absolute `HOME`, accessible `HOMEDRIVE` + `HOMEPATH`, then `USERPROFILE`.
- Windows' `${APPDATA}` and `${LOCALAPPDATA}` have normal profile-directory defaults when referenced without an explicit fallback; `${USERPROFILE}` uses the profile folder.
- `${NAME:-fallback}` uses the actual absolute directory override if provided; otherwise it expands the explicit fallback. It does not choose another candidate based on file existence. Nested fallbacks are supported. Unknown variables, unclosed expressions, and nonabsolute expanded paths produce diagnostics; no shell executes.
- Git on Windows chooses its second candidate under absolute `XDG_CONFIG_HOME`, then absolute `APPDATA`, then `HOME/.config`; the Windows directory name `git` is equivalent to `Git` on standard case-insensitive filesystems.
- Neovim on Windows chooses absolute `XDG_CONFIG_HOME`, absolute `LOCALAPPDATA`, then `USERPROFILE/AppData/Local`.
- Only `HOME`, `XDG_CONFIG_HOME`, `USERPROFILE`, `APPDATA`, and `LOCALAPPDATA` are directory variables. No application-specific placeholder names are introduced.
- The Windows Fish candidate is a profile-relative convention for Config Manager. Register files from other compatibility environments explicitly.

For each application, show all present, readable regular files at distinct normalized candidate paths. Skip missing files, broken links, cycles, directories, and other nonregular targets. A readable symbolic-link target is valid. Report inaccessible candidates and keep the remaining results available. The displayed path is the candidate path including any link. Applications with no discovered files are omitted from browsing, while their catalog remains accessible.
