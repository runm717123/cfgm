# Automatic discovery

Automatic discovery is a main feature of Config Manager. On launch, cfgm scans your per-user application configuration directories and finds possible configurations for applications that have no built-in registration. You do not have to register an application before its files can appear.

For example, creating `~/.config/unknown-tool/settings.toml` is enough for it to appear under `unknown-tool` after a scan. No installed executable or application-specific Go code is required.

## How it works

Three sources contribute files:

1. **Directory scanning** finds candidates by filename, extension, or pattern.
2. **The application registry** checks explicit paths, including unusual names and locations. Registry directory declarations also provide explicit ownership for files found inside them.
3. **Your registrations** add paths, declare application directories, assign names, and override defaults.

cfgm combines these sources, removes duplicate paths within each application, and applies your application settings. Discovery checks file availability but does not rewrite files or read every file's contents. A preview reads only the selected file in bounded pages.

Scans run in the background. You can browse while results arrive. The status line identifies the directory being scanned and the number of configurations found. Existing selections are preserved as results arrive. Press **r** to reload saved settings and rescan. A newer scan cancels the old one; late results from the old scan are ignored.

## Default scan locations

| Platform | Directories |
|---|---|
| Linux / WSL | `XDG_CONFIG_HOME` (normally `~/.config`) |
| Windows | `APPDATA`, `LOCALAPPDATA`, and `XDG_CONFIG_HOME` (normally the profile's `.config`) |
| macOS | `~/Library/Application Support`, `~/Library/Preferences`, and `XDG_CONFIG_HOME` (normally `~/.config`) |

On every platform, cfgm also checks hidden files and hidden application directories immediately under your home folder. It then searches inside those hidden directories up to three directory levels. Ordinary home folders such as Documents and Downloads are not scanned by default.

Automatic scanning focuses on your application settings. It does not add `/etc`, Linux shared directories from `XDG_CONFIG_DIRS`, Windows `PROGRAMDATA`, or macOS machine-wide `/Library` directories to the default scan. This avoids listing system service policies such as `/etc/dbus-1/system.d/com.ubuntu…`. Existing explicit path registrations and custom scan directories still work when you deliberately add them.

Missing directories are skipped. Access failures are reported without stopping other directories. Per-user locations reduce system noise; a filename match still does not prove what kind of program owns a file.

The root [`config.yml`](../config.yml) contains only the `cfgm` application definition. Other applications are found by scanning. The file is embedded into the executable at build time; editing it requires rebuilding. Default matching rules live in [`internal/catalog/discovery.go`](../internal/catalog/discovery.go), and standard directory locations are resolved in the platform folders. The installed binary does not depend on a source checkout.

## How application IDs and displayed names work

For a scanned configuration, the **first application directory under the scan root supplies the ID**. The ID is also the displayed name unless a configuration entry explicitly supplies a `name`. Hidden application directories under home lose their leading dot when supplying an ID.

| File | Default ID | Default displayed name |
|---|---|---|
| `~/.config/nvim/init.lua` | `nvim` | `nvim` |
| `~/.config/unknown-tool/settings.toml` | `unknown-tool` | `unknown-tool` |
| `~/.config/Code/User/settings.json` | `Code` | `Code` |
| `~/.unknown-tool/settings.toml` | `unknown-tool` | `unknown-tool` |
| `~/.neovimconfig` | No application ID | Unnamed configurations |

Standalone files directly inside a scan root have no inferred application directory. They appear in **Unnamed configurations**, unless an explicit path registration assigns them to an application. cfgm does not infer a name from words inside a filename. In particular, `.neovimconfig` is not associated with `nvim` or `neovim` automatically.

An exact configured path or configured application directory can explicitly assign an ID. User path registrations take priority over built-in path ownership. A more specific configured application directory takes priority over a broader one. Otherwise the folder-derived ID applies. IDs preserve folder spelling, including case and Unicode; a configured name changes the label, not the ID.

For example, this changes only the label for the `nvim` group:

```yaml
applications:
  - id: nvim
    name: My editor
```

This explicitly assigns a standalone file to that group:

```yaml
applications:
  - id: nvim
    paths:
      - '~/.neovimconfig'
```

If both `~/.config/nvim/init.lua` and `~/.neovimconfig` exist, both remain separately selectable. cfgm does not decide which configuration an application actually loads.

The `nvim` group is discovered from its directory; it does not need a bundled application definition. An explicit `neovim` registration remains a separate ID; cfgm does not silently convert IDs.

## How files qualify

The default filters include:

- Extensions: `.toml`, `.yaml`, `.yml`, `.ini`, `.conf`, `.json`, `.jsonc`, `.cfg`, `.xml`, `.properties`, `.plist`.
- Names: `config`, `settings`, `preferences`, `init.lua`, `init.vim`, `config.fish`.
- Filename patterns: `.*rc`, `*.rc`, `*config`, `*settings`, `*preferences`.

Patterns match the filename, not the full path, using Go's `filepath.Match` syntax. For example, `*config` matches `.neovimconfig` and `ssh_config`. These are candidate-selection rules: JSON and other matching files may contain application data rather than settings. No universal filename test can confirm every configuration's purpose.

Files must resolve to readable regular files. Missing files, directories in place of files, broken links, and cyclic file links are skipped. Valid linked files retain their original candidate paths. Linked directories are followed by default with ancestor-cycle detection; `follow_symlinks: false` disables directory-link traversal. Directory and file access problems are visible under **?**.

Common cache, log, dependency, version-control, and tool-install directories are excluded before traversal. Excluded paths are also checked against resolved directory-link targets. Default exclusions live alongside the matching rules in `internal/catalog/discovery.go`. Explicit registered file paths are still checked even when their parent is excluded from automatic scanning.

Binary property-list files can be discovered on macOS; their preview displays **Binary configuration file — text preview unavailable**. cfgm does not render raw binary preference bytes as text.

## Source labels

| Label | Meaning |
|---|---|
| Recognized | An explicit path in a shipped application definition |
| Detected | A file found by directory scanning and matching a filter |
| Custom | An explicit path registered in your personal configuration |

A file may have several discovery sources. It is shown once per application, with Custom preferred as the visible label, then Recognized, then Detected. Preview details show the matching reason. Separately registered symlink paths remain distinct; availability such as missing/unreadable is separate from discovery source.

## Your configuration

**Ctrl+O** creates or opens your personal cfgm configuration with your chosen editor. Its location is shown in the catalog screen:

| Platform | Personal cfgm configuration |
|---|---|
| Linux | `${XDG_CONFIG_HOME}/cfgm/config.yml`, normally `~/.config/cfgm/config.yml` |
| macOS | `~/Library/Application Support/cfgm/config.yml` |
| Windows | `${APPDATA}/cfgm/config.yml` |

A missing file means no personal overrides. The default scanner still runs. A personal file may contain `discovery`, `applications`, or both. Remove `max_depth`, `scan_home_hidden_files`, and `scan_home_hidden_directories` from older personal files; these options are no longer supported. Ctrl+O and in-app saves start a new scan after saving/returning; `r` can also reload external changes. Save or cancel a form before opening the file externally.

### Customize scanning

```yaml
discovery:
  directories:
    - '~/my-configurations'
  file_extensions:
    - .customconf
  exclude_directories:
    - temporary-results
```

Directory lists, filters, and exclusions extend the defaults. Existing controls include:

| Setting | Meaning |
|---|---|
| `replace_directories: true` | Use only your `directories` and selected `platform_directories`, plus your directory-list variables |
| `replace_filters: true` | Use only your extensions, names, and filename patterns |
| `replace_exclusions: true` | Use only your excluded directory names and paths |
| `follow_symlinks: false` | Stop entering linked directories |

Hidden files and hidden application directories under home are always checked, including when you replace the scan directory list. There are no hidden-file or depth settings.

`platform_directories` maps `linux`, `macos`, and `windows` to additional directory lists. `directory_variables` and `platform_directory_variables` expand supported native path-list variables. Currently Linux supplies `XDG_CONFIG_DIRS` for explicit custom rules; it is not part of default scanning. It is split as a list, never interpreted as one colon-containing path. Ordinary `${NAME}` expressions refer to a single directory.

Filters use `file_extensions`, `file_names`, and `file_patterns`. Exclusions use `exclude_directories` (directory names at any depth) and `exclude_paths` (absolute/home-relative/template paths and their descendants).

### Configure applications

```yaml
applications:
  - id: nvim
    name: My editor

  - id: git
    replace_paths: true
    paths:
      - '~/work/git.conf'

  - id: fish
    enabled: false

  - id: my-tool
    directories:
      - '~/custom-install/my-tool/config'
```

- `name` is optional. Without any configured name, the ID is the label.
- `paths` extends the built-in explicit path list by default.
- `replace_paths: true` restricts that application's visible results to the listed paths, including results that scanning would otherwise find. It requires at least one explicit path for an active application.
- `enabled: false` suppresses the application across every discovery source. Its files cannot reappear as an unnamed group through scanning.
- `directories` declares ownership and adds a configuration directory to scan using the normal filters and limits.
- `platform_paths` and `platform_directories` select alternate lists inside an application entry for `linux`, `macos`, or `windows`.

Duplicate IDs inside the personal file are invalid. Matching an ID between the base and personal files is how an override works. Malformed entries are reported while valid entries remain usable. Invalid discovery settings fall back to the base scanning settings. In-app catalog edits preserve discovery settings and unrelated/malformed records.

## Paths and environment variables

Use a native absolute path, a `~/` path, or `${NAME}` for an environment variable containing an absolute path. Known native defaults include HOME, XDG_CONFIG_HOME, USERPROFILE, APPDATA, LOCALAPPDATA, and PROGRAMDATA where applicable. Additional variables, such as DOCKER_CONFIG (a directory) or STARSHIP_CONFIG (a file), are read from the process environment when referenced. Unknown/unset variables produce diagnostics rather than executing anything.

`${NAME:-fallback}` uses an explicit fallback when the variable is unset or relative; nested fallbacks are supported. For example, a personal path can use `${DOCKER_CONFIG:-~/.docker}/config.json`. Ordinary dollar characters in filenames remain literal. No shell commands execute during expansion.

## Scan limits and incomplete results

Scanning stops at **three directory levels below each root**. This is fixed behavior, with no configuration option. For example, `~/.config/tool/one/two/settings.json` is included; `~/.config/tool/one/two/three/settings.json` is beyond the limit. Standalone unnamed files are checked directly, so recursion depth does not apply to them.

Scanning also has an existing budget of **50,000 examined entries per root**. An entry is a file, directory, or link, including entries excluded from deeper traversal. Folder reads are batched rather than loading an entire large directory at once. Overlapping candidate directories are visited once, with more specific roots processed first.

Depth limits, entry limits, cancellation, inaccessible directories, and directory-link cycles produce an explicit **Scan incomplete** status. Press **?** for affected paths and reasons, then press **r** to rescan after any changes. A completed scan is not a promise that every file is configuration or that every configuration on the machine was found. Files outside configured roots/rules require an additional directory, filter, or explicit registration.

Cancellation is checked between filesystem operations. The UI remains responsive during filesystem work. Only the selected file is watched for content changes; rescanning discovers newly created files and applications without creating a watcher for every directory.

## Contributing definitions and platform code

Keep the bundled registry limited to `cfgm` for now. Additional bundled definitions or configuration options require user confirmation before implementation. Unknown applications remain discoverable without a registry contribution.

Native code and fixtures live in `internal/platform/linux/`, `internal/platform/windows/`, `internal/platform/macos/`, or shared `internal/platform/unix/`. macOS sources use Go's `_darwin.go` suffix inside the readable `macos/` folder. The facade's `select_<GOOS>.go` files only select adapters. Windows pathname spelling for cross-platform catalog validation lives under `windows/pathsyntax/`; it is portable grammar code, with no Windows API dependency. The scanner, merger, and TUI contain no runtime OS branches.
