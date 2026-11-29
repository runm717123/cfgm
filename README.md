# Config Manager (`cfgm`)

Automatically find, group, search, preview, and edit application configuration files from one keyboard-driven terminal interface. cfgm scans per-user application configuration directories for unknown applications and combines those results with known application definitions and your registrations. Supports Linux, macOS, and Windows.

Read **[Automatic discovery](docs/automatic-discovery.md)** for the default scan locations, naming rules, filters, exclusions, limits, and configuration examples.

## Build and run

Install Go **1.27.4**, then run:

```sh
go build -o cfgm ./cmd/cfgm
./cfgm
```

On Windows: `go build -o cfgm.exe ./cmd/cfgm`, then `.\cfgm.exe`. Run in an interactive terminal as your normal user.

```sh
go test ./...
go vet ./...
```

Python 3 is used by optional Unix terminal-integration tests and the measurement helper, not by the application. See the [validation record](specs/001-config-manager/implementation-validation.md) for actual results and remaining native checks.

## Automatic discovery

With no personal registrations, cfgm scans per-user configuration directories and hidden application directories under home. System-wide directories such as `/etc`, `/Library`, and Windows `PROGRAMDATA` are excluded from the defaults. For example, `~/.config/unknown-tool/settings.toml` appears under **unknown-tool**. Files are selected by configurable names, extensions, and filename patterns. Scan progress and incomplete results are visible while browsing stays responsive.

IDs come from application directories. Display names use a configured `name`, otherwise the ID. `~/.config/nvim/init.lua` is **nvim** by default. `~/.neovimconfig` appears under **Unnamed configurations**, without guessing an application from its filename.

The root **[config.yml](config.yml)** contains only the `cfgm` definition. Other applications are found automatically. Hidden files are included by default. Scanning stops after three directory levels; standalone unnamed files are checked directly. Hidden scanning and depth have no configuration options. **[defaults.go](defaults.go)** embeds it in the executable; changing this base file requires rebuilding. Personal changes opened with Ctrl+O apply when cfgm rescans, without rebuilding. See [the full explanation](docs/automatic-discovery.md).

Files show **Recognized**, **Detected**, or **Custom** source labels. Candidate selection does not guarantee that every matching JSON or other file contains configuration. Discovery is read-only; previews read only the selected file, and the original path is handed to your editor.

## Keyboard

| Action | Keys |
|---|---|
| Create/open your personal cfgm configuration | `Ctrl+O` |
| Show all shortcuts | `Ctrl+K` |
| Reload saved settings and rescan | `r` |
| Next / previous panel | `Tab` or `l` / `Shift+Tab` or `h` |
| Select an application/file or scroll preview | `j`/`k`, arrows |
| Open pathname regex search | `/` |
| Switch Pathname / Content search | `Tab` in search |
| Edit the selected search result | `Ctrl+E` in search |
| Select a search result | arrows, `Enter` |
| Clear search or dismiss a dialog | `Esc` |
| Load another 32 KiB preview page | `PgDn`, `PgUp` |
| Edit the selected file | `e` |
| Manage registrations in-app | `c` |
| Read diagnostics, including incomplete scan reasons | `?` |
| Exit from browsing / any screen | `q` / `Ctrl+C` |

A narrow terminal shows one focused panel. Very small terminals show resize guidance and allow `q` to exit. Help can open over search, a form, or a confirmation without losing its state. It supports j/k, arrows, PgUp/PgDn, and Home/End; Esc, Enter, or Ctrl+K closes it.

## Search

Press `/` to open Global Search. There are two modes: **Pathname** (the default) searches full paths; **Content** searches the complete contents of discovered files. Press Tab to switch modes while keeping the query. Both use regular expressions, with case-sensitive matching by default. Use `(?i)model` to ignore case or `\bmodel\b` to match a whole word. There are no separate case or whole-word toggles.

Results appear beside a live preview. Content results are grouped by file and show matching line numbers. Repeated matches on the same line produce one result; a regex spanning lines is represented by its starting line. Only the selected row and preview line are highlighted. Up/Down moves, Enter opens the result in browsing, Ctrl+E edits that file, and Esc returns to browsing. Search never rewrites file contents.

Content search includes text beyond the normal 32 KiB preview page and has no line-length cutoff. It runs in the background; changing the query or leaving search cancels old work. Invalid regexes appear inline, and unreadable files do not hide matches in readable files. Binary property lists are skipped in content mode. On narrow terminals, the results and preview can stack vertically.

## Configure discovery

Ctrl+O opens the personal file shown in the catalog screen:

| Platform | Location |
|---|---|
| Linux | `${XDG_CONFIG_HOME}/cfgm/config.yml`, normally `~/.config/cfgm/config.yml` |
| macOS | `~/Library/Application Support/cfgm/config.yml` |
| Windows | `${APPDATA}/cfgm/config.yml` |

A missing catalog is empty; Ctrl+O creates a commented starter only if absent. Existing files, including malformed YAML that needs repair, remain intact before editor handoff.

```yaml
discovery:
  directories:
    - '~/my-configurations'

applications:
  - id: nvim
    name: My editor
  - id: git
    replace_paths: true
    paths:
      - '~/work/git.conf'
  - id: fish
    enabled: false
```

`replace_paths` defaults to false (extend). True restricts that application to the specified paths across all sources; false `enabled` suppresses it across all sources. Names are optional, and name-only entries can label detected applications. Use `nvim` to configure the group discovered from an `nvim` directory. Explicit `neovim` registrations remain separate IDs.

In the catalog screen, `a` adds, `e` edits, and `d` removes after confirmation. Tab/Shift+Tab moves fields; Ctrl+B selects a built-in ID; Ctrl+N adds a path; Ctrl+R toggles replacement; Ctrl+D toggles enablement; Ctrl+S saves; Esc cancels. Advanced discovery and directory rules are preserved by the form and can be edited using Ctrl+O.

Saving or returning from Ctrl+O starts a fresh scan. Press r after an edit made separately. Managed files are never removed when you remove a registration. Invalid entries produce diagnostics while valid entries load. Saves preserve unrelated YAML records, reject changed-on-disk snapshots, and use staged publication. Existing Unix permissions are preserved; new catalogs use owner-only permissions.

## Editor and previews

Set `VISUAL`, then `EDITOR` as fallback. Each names one executable or executable path; embedded shell commands/flags are not parsed. The original absolute file path is passed as one argument. With neither preference set, cfgm uses `vi` on Linux/macOS or `notepad.exe` on Windows.

```sh
export VISUAL=nvim
./cfgm
```

PowerShell: `$env:VISUAL = 'notepad.exe'`. Editor errors are dismissible. Preview refreshes on editor return and external edits, replacements, permission changes, and removal. Only the selected candidate and its resolved target are watched, with a one-second recovery check.

TOML, JSON, Fish, Lua, and Git configuration previews have syntax highlighting; other text has a plain preview. File-supplied control characters display literally. Binary property lists show an explicit unavailable-text-preview message. Reads remain bounded to 32 KiB pages.

## Source layout and validation

`cmd/cfgm` owns startup. `internal/catalog`, `discovery`, `files`, and `tui` own configuration, scanning, file operations, and interaction. Native code is separated under `internal/platform/linux`, `windows`, `macos`, and shared `unix`; `select_<GOOS>.go` only wires adapters. macOS Go filenames retain their `_darwin.go` build suffix. Portable Windows pathname grammar lives under `windows/pathsyntax` and imports no native APIs.

The [acceptance guide](specs/001-config-manager/quickstart.md) covers native behavior checks. To measure startup and idle memory on a Unix host:

```sh
go build -o /tmp/cfgm ./cmd/cfgm
# Linux:
python3 cmd/cfgm/unix/testdata/metrics.py /tmp/cfgm .config/cfgm/config.yml
# macOS:
python3 cmd/cfgm/unix/testdata/metrics.py /tmp/cfgm 'Library/Application Support/cfgm/config.yml'
```
