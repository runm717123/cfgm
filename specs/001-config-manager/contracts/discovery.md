# Automatic discovery contract

Automatic directory discovery is a core feature. The authoritative user/developer explanation is [docs/automatic-discovery.md](../../../docs/automatic-discovery.md); root [config.yml](../../../config.yml) contains only the `cfgm` definition. Native adapters supply standard directories; shared Go code supplies matching rules and exclusions.

## Inputs and configuration

The embedded base config supplies the `cfgm` application. The personal config may supply `discovery` and `applications`. Either section may appear alone in a personal file. Native adapters resolve home, directory variables, path-list variables, case comparisons, and native file/editor operations. Shared scanning contains no runtime OS branches.

The scanner combines platform-specific per-user application configuration directories, home hidden entries, explicitly declared application directories, and exact registered paths. Directory trees are traversed in bounded batches, in the background. Known paths provide initial results without delaying terminal acquisition.

Default directory roots include only XDG_CONFIG_HOME on Linux/WSL; APPDATA, LOCALAPPDATA, and XDG_CONFIG_HOME on Windows; user-home Application Support, Preferences, and CLI XDG locations on macOS. Do not automatically include /etc, shared XDG_CONFIG_DIRS, PROGRAMDATA, or machine-wide /Library paths. Users can deliberately register files or scan directories through existing custom rules. Native environment fallbacks and platform path lists remain declarative/native according to their owners.

## Selection and naming

A file qualifies for automatic detection when its filename, extension, or configured basename pattern matches. Roots and filters are user-configurable; explicit paths bypass automatic traversal exclusions. All displayed files must resolve to readable regular files. Valid links retain candidate identity; broken/cyclic links and nonregular targets are skipped. Directory-link cycles and inaccessible/depth/entry-limited traversals report incomplete scans.

Directory-derived IDs use the first application directory below the scan root; a hidden home application directory loses its leading dot. An explicit configured file or directory can assign an ID. User path ownership takes priority over base path ownership, then the longest configured application-directory match, then the inferred directory ID. A name is used only when configured; otherwise the ID is shown. No filename similarity, fuzzy matching, or application-binary probing assigns a name.

Without an explicit assignment, a standalone file under a scan root belongs to `Unnamed configurations` (no application ID). In particular, `~/.neovimconfig` is not guessed to belong to nvim; `~/.config/nvim/init.lua` uses nvim by default. Explicit registrations may associate both files with the same ID, but neither file is rewritten or selected as an application's effective configuration by cfgm.

## Merge and policies

File identity is the application ID plus normalized native candidate path. Merge discovery sources for that identity while preserving separate registered alias paths. Source labels are Recognized for base exact paths, Detected for scanning, and Custom for user exact paths; the visible priority is Custom, Recognized, Detected. Availability remains a separate state.

User application `enabled: false` applies across all sources and prevents an automatically detected fallback group from recreating the application. `replace_paths: true` restricts its results to the specified paths across all sources. Explicit application directory declarations remain ownership information even while paths are replaced/disabled. Name-only entries can customize a detected directory ID. Platform-only overrides have no path effect on other OSes.

## Progress and lifecycle

Background updates are immutable snapshots with source config, diagnostics, counts, current directory, completion, and incomplete flags. New scans cancel older work; generations discard stale results. Partial updates retain existing selections/results until completion, then unavailable entries can be removed. `r` reloads saved settings and rescans. Returning from Ctrl+O or an in-app save starts a scan. Existing selected-file preview watching continues independently.

Each root has a fixed maximum of three directory levels and an existing budget of 50,000 examined entries. Hidden home files/directories are always scanned. Neither hidden scanning nor depth is configurable. Standalone unnamed files are checked directly, without recursion. Limit/access/cycle/cancellation reasons are visible, and the UI must not describe a truncated scan as complete. Diagnostic storage is bounded, with an omitted-message count. No claim of universal configuration detection or application-installation coverage is made. Matches may include ordinary application data; source labels describe how a file was found.
