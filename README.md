# Config Manager (`cfgm`)

Browse, search, preview, and open CLI configuration files from one keyboard-driven terminal interface. Supports Linux, macOS, and Windows. Discovery and previews are read-only; editing hands the original file to your external editor.

## Build and run

Install Go **1.27.4**, then run from this directory:

```sh
go build -o cfgm ./cmd/cfgm
./cfgm
```

On Windows use `go build -o cfgm.exe ./cmd/cfgm` and `.\cfgm.exe`. Run in an interactive terminal as your normal user.

```sh
go test ./...
go vet ./...
```

The Linux/macOS binary integration tests use Python 3 and a pseudo-terminal. Those tests report a skip when Python is absent. See [implementation validation](specs/001-config-manager/implementation-validation.md) for actual results and remaining native acceptance checks.

## Keyboard

| Action | Keys |
|---|---|
| Create/open your cfgm catalog in your editor | `Ctrl+O` |
| Show all available shortcuts | `Ctrl+K` |
| Next / previous panel | `Tab` or `l` / `Shift+Tab` or `h` |
| Select an application/file or scroll the preview | `j`/`k`, arrows |
| Search application names and filenames | `/`, then type a fuzzy query |
| Select a search result | arrows, `Enter` |
| Clear search or dismiss a dialog | `Esc` |
| Load another 32 KiB preview page | `PgDn`, `PgUp` |
| Open the selected file in your editor | `e` |
| Manage user registrations | `c` |
| Read all discovery/catalog diagnostics | `?` (`j`/`k` scroll) |
| Exit from browsing | `q` |
| Exit from any screen | `Ctrl+C` |

A narrow terminal shows the focused panel; `Tab`, `Shift+Tab`, `h`, and `l` still access the other panels. Very small terminals show resize guidance and allow `q` to exit. The selected path remains visible above the panels. TOML, JSON, Fish, Lua, and Git configurations have syntax highlighting. Other text has a plain preview. File-supplied terminal control characters display literally. Previews load only the selected file in bounded pages.

## Discovery

Only the following candidates and explicitly registered paths are inspected. No recursive home scan or application installation is required. Every readable regular file at a distinct candidate path is selectable, including valid symlinks. Missing files, broken/cyclic links, directories, and other nonregular files are skipped; access failures produce diagnostics.

The built-in application names and all candidate paths live in the repository's **[config.yml](config.yml)**. [defaults.go](defaults.go) bundles that file into the executable, so installed binaries work from any directory without the source checkout. Change that file and rebuild to change shipped defaults. Users customize their own catalog instead.

| Application | Linux/macOS | Windows |
|---|---|---|
| Codex | `~/.codex/config.toml` | `~/.codex/config.toml` |
| OpenCode | `${XDG_CONFIG_HOME}/opencode/opencode.json` | Same, using the Windows directory defaults |
| Git | `${HOME}/.gitconfig`, `${XDG_CONFIG_HOME}/git/config` | `${HOME}/.gitconfig`, then the XDG/AppData path selected in `config.yml` |
| Fish | `${XDG_CONFIG_HOME}/fish/config.fish` | Same, using the Windows directory defaults |
| Neovim | `${XDG_CONFIG_HOME}/nvim/init.lua` | Uses absolute `XDG_CONFIG_HOME`, then `LOCALAPPDATA`, then `USERPROFILE/AppData/Local` |

`~` means your personal folder. `XDG_CONFIG_HOME` is a standard variable naming the settings directory; when unset or relative, a plain `${XDG_CONFIG_HOME}` uses `~/.config`. The actual directory for Neovim remains `nvim`, matching Neovim's own layout, while its application ID is `neovim`.

Supported directory variables are `${HOME}`, `${XDG_CONFIG_HOME}`, and Windows' `${USERPROFILE}`, `${APPDATA}`, `${LOCALAPPDATA}`. They use this same syntax in YAML on every OS. `${NAME:-fallback}` uses the fallback when that directory variable is unset or relative, and fallbacks may contain other supported variables. Unknown variables and malformed expressions produce diagnostics. No shell commands run during expansion.

On Windows, `${HOME}` uses absolute `HOME`, then accessible `HOMEDRIVE` + `HOMEPATH`, then `USERPROFILE`; `~` uses `USERPROFILE`. Git's second candidate prefers an absolute XDG override, then `APPDATA`, then `HOME/.config`. Neovim's corresponding choices are visible directly in the YAML's `platform_paths.windows` list. Windows Fish files in other compatibility-environment homes need explicit registration.

## Editor

`VISUAL` takes precedence over `EDITOR`. Each variable names **one executable**, possibly an absolute executable path containing spaces; shell commands and embedded flags are not parsed. The original absolute candidate path is passed as one argument. With neither variable set, the fallback is `vi` on Linux/macOS and `notepad.exe` on Windows.

```sh
export VISUAL=nvim
./cfgm
```

PowerShell: `$env:VISUAL = 'notepad.exe'`. Launch/process errors return a dismissible dialog. The preview refreshes on editor return and on external edits, replacements, permission changes, and removal. Directory watches follow the selected candidate and its resolved target, with a one-second recovery check.

## User catalog

The empty state and catalog screen show the resolved file location:

| Platform | Location |
|---|---|
| Linux | `${XDG_CONFIG_HOME}/cfgm/config.yml` (normally `~/.config/cfgm/config.yml`) |
| macOS | `~/Library/Application Support/cfgm/config.yml` |
| Windows | `%APPDATA%\cfgm\config.yml` |

If Windows AppData is unset, the catalog uses `%USERPROFILE%\AppData\Roaming\cfgm\config.yml`. A missing catalog is empty. `Ctrl+O` creates a commented starter file if needed and opens it with your configured editor; an existing file is opened intact, including malformed YAML that needs repair. An explicit in-app save also creates a missing catalog.

Press `Ctrl+O` to edit this file with your editor, edit it externally, or press `c` for the in-app form:

```yaml
applications:
  - id: git
    paths:
      - '~/fixtures/git work.conf'
  - id: neovim
    replace_paths: true
    paths:
      - '~/dotfiles/neovim/init.lua'
  - id: fish
    enabled: false
  - id: example-tool
    name: Example Tool
    paths:
      - '~/fixtures/example.toml'
      - '~/fixtures/example.json'
```

IDs contain lowercase ASCII letters, digits, and hyphens and start with a letter or digit. Custom applications require a nonblank name. Built-in IDs (`codex`, `opencode`, `git`, `fish`, `neovim`) append paths by default. `replace_paths: true` uses only your selected paths; omitted or `false` extends the built-in paths. `enabled: false` disables discovery for that application without deleting its files. Paths must be native absolute paths, start with `~/`, or begin with a supported directory variable. Missing files remain valid registrations. Single-quoted YAML handles spaces and Windows backslashes.

For platform-specific paths, use the optional `platform_paths` mapping with `linux`, `macos`, or `windows` keys. Each value is a nonempty path list. That list replaces the same entry's `paths` on that platform; `paths` remains the fallback on other platforms. A platform-only entry has no path effect on other systems. The user entry's `replace_paths` then determines whether to extend or replace the selected built-in candidates. The root `config.yml` shows working examples. Advanced platform lists are preserved by the in-app form and can be edited with Ctrl+O.

Saved discovery changes apply after relaunch. Returning from Ctrl+O reloads the catalog and its save snapshot; it leaves the current discovery results in place until relaunch. Save or cancel an active form before opening the catalog externally.

In the catalog screen:

- `a` adds a registration; `e` edits the selected registration.
- `Ctrl+B` cycles built-in IDs and custom mode. Enter the ID/name directly for a custom app.
- `Tab`/`Shift+Tab` moves through ID, name, and path fields. Printable keys are text.
- `Ctrl+N` adds a path field. Clear a path field to remove that registration; clearing the final path of a path-based entry removes it after confirmation.
- `Ctrl+R` toggles `replace_paths`; `Ctrl+D` toggles `enabled`. The draft shows both settings. A disabled entry may omit paths; a built-in can be re-enabled with `enabled: true`.
- `Ctrl+S` saves. Removal of saved paths requires `y` confirmation; `Esc` cancels.
- `d` removes the selected entry after confirmation. Managed files and built-in candidates remain intact.
- `Esc` cancels the form or returns to browsing. Relaunch to discover using saved changes.

`Ctrl+K` opens a scrollable shortcut list from browsing, search, forms, and dialogs. `j`/`k`, arrows, or PgUp/PgDn scroll; Home/End jumps; Esc, Enter, or Ctrl+K closes it and restores the underlying state.

Valid entries load alongside diagnostics for malformed records. Unknown application fields and non-boolean options are reported rather than silently ignored. Duplicate ID records are excluded. Saving unrelated entries preserves malformed records and unrelated YAML fields, but may normalize YAML formatting. A document-level syntax/shape error blocks saves until repaired externally. Saves compare the loaded bytes with disk and reject external changes with relaunch guidance. Staged writes preserve existing Unix permissions and use `0600` for a new catalog.

## Layout and validation

`cmd/cfgm` owns startup; `internal/catalog`, `discovery`, `files`, and `tui` own their respective behavior. Native policy lives under `internal/platform/linux`, `darwin`, `windows`, or shared `unix`; the facade selects the adapter at build time.

The full [acceptance guide](specs/001-config-manager/quickstart.md) includes native tests, cross-builds, performance targets, and usability scenarios. On Linux/macOS, reproduce the binary startup/memory measurements with:

```sh
go build -o /tmp/cfgm ./cmd/cfgm
# Linux:
python3 cmd/cfgm/unix/testdata/metrics.py /tmp/cfgm .config/cfgm/config.yml
# macOS:
python3 cmd/cfgm/unix/testdata/metrics.py /tmp/cfgm 'Library/Application Support/cfgm/config.yml'
```
