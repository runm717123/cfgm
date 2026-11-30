# Terminal interface contract

## Launch and browse

Run `cfgm` in an interactive terminal. It discovers explicit paths, starts background directory scanning, and opens focusable application, file, and preview panels. Visible help shows the shortcuts available in the current panel or dialog. A narrow terminal can show one focused panel at a time while preserving selection and panel access. Below the usable size the app shows resize guidance and an exit shortcut.

The browse header displays `Config Manager (cfgm)` with the build version and the selected path aligned to the right. Home-relative paths use `~/`; long header paths are shortened from the left to retain the filename. Numbered, bordered Applications/Files/Preview panels use a wider preview area. Application rows include file counts. Each file shows its filename and source label with the path below it. Preview includes a filename/format header, line numbers, and a visible line range beneath the panels. Line numbers and totals are relative to the current 32 KiB preview page; paged content includes the page number and indicates when more content remains. The status row retains discovery progress and diagnostics, and the bottom shortcut bar includes config and shortcut-list access.

| Action | Keyboard behavior |
|---|---|
| Open cfgm config | `Ctrl+O` creates the per-user catalog if absent and opens it in the configured editor; existing bytes are preserved before handoff. |
| Show shortcuts | `Ctrl+K` opens/closes a scrollable list of all application shortcuts, preserving the underlying form/dialog. |
| Focus another panel | `Tab` or `l` moves forward; `Shift+Tab` or `h` moves backward, wrapping between panels. |
| Focus a panel directly | `1` focuses Applications, `2` Files, and `3` Preview while browsing. Repeated presses preserve focus, selection, and preview scroll position. Digits remain text in search/form inputs and do not change focus behind other screens or dialogs. |
| Move selection or scroll preview | `j` and `k`, or the arrow keys |
| Global regex search | `/` opens Pathname mode. Tab switches Pathname/Content. Up/Down updates the selected result and preview; Enter opens it in browsing, Ctrl+E edits it, and Esc returns. |
| Edit selected configuration file | `e` from browsing |
| Manage the catalog | `c` opens the catalog screen |
| Dismiss or cancel | `Esc` or `q` closes the current dialog or leaves the catalog list. Either cancels a confirmation without applying the change. In search and catalog form text fields, `q` remains input text; a dialog above an input consumes `q` to close only that dialog. |
| Exit | `q` from browsing. An exit shortcut remains visible in the resize state. |

In the catalog screen, offer `a` to add, `e` to edit, and `d` to remove. Use a keyboard form to select a built-in application or enter a custom application's ID and name, and to enter or edit its paths. Show the save and cancel actions in the form. Ctrl+R toggles `replace_paths` and Ctrl+D toggles `enabled`; preserve these settings and platform-specific paths on save. Printable characters in text inputs are input text. Ctrl+K remains available inside forms; Ctrl+O asks the user to finish/cancel an active draft first. The catalog is usable even when no configuration files are discovered.

## Preview and editing

- Preview uses syntax highlighting for `.toml`, `.json`, `.fish`, `.lua`, and Git configuration files. Recognize Git's built-in paths and use Git configuration highlighting for paths registered under Git when no other supported extension identifies the format. Other readable text uses plain text. Missing and inaccessible selections show their status in place of stale contents.
- Search has exactly two regex modes: full pathname by default, and full file contents. The input row includes both mode labels, a result count appears below it, and Results/Preview panes appear side by side or stack when narrow. Content matches are grouped by pathname with line numbers; only the selected row/line is highlighted. Regex syntax supplies whole-word/case behavior (case-sensitive by default; `(?i)` ignores case). Invalid regexes appear inline. Content search covers the entire discovered file, not only the preview page. Repeated matches on a line appear once; multiline matches use their starting line. Empty pathname input lists files; empty content input waits for a regex. Changing queries, modes, or leaving cancels stale work. No fuzzy matcher or additional search settings remain.
- The edit shortcut runs the executable named by nonempty `VISUAL`, then nonempty `EDITOR` if `VISUAL` is unset or empty. With neither set, it tries `vi` on Linux and macOS or `notepad.exe` on Windows. Each preference names one executable or an executable path. Config Manager passes the original absolute file path as one argument.
- Editor launch or process failure returns the user to a dismissible error in the terminal UI. If the fallback is unavailable, the error explains how to set `VISUAL` or `EDITOR`.
- Config Manager refreshes the selected preview on editor return and when an external process changes, replaces, or removes the selected file.

## Shortcut list and catalog editor

The shortcut list is a centered, rounded dialog with key badges, right-aligned descriptions when space permits, accent section headings, dividers, and a persistent close/scroll hint. It supports j/k, arrows, PgUp/PgDn, Home/End, and Enter/Esc/q; Ctrl+K also closes it. It never confirms an underlying destructive operation. Long descriptions wrap in narrow terminals. Show Ctrl+O and Ctrl+K in startup/empty-state help. Ctrl+O shares VISUAL/EDITOR/fallback preference and terminal handoff with file editing. Initialization/editor errors are dismissible. Reload the catalog document and snapshot on return, report malformed YAML, and start a new background scan while retaining the current selection where possible. Existing malformed catalogs may be opened for repair.

All application screens use the browse palette: dark background and panel surfaces, blue accents, muted secondary text, and colored selections. Catalog lists and add/edit forms use rounded frames with persistent action hints; diagnostics, confirmations, editor errors, save notifications, and loading states use centered dialogs. Long diagnostic messages wrap and scroll through their final line. Resize guidance retains the palette, and help or dialogs never exceed the usable terminal bounds.

## Background discovery

Startup performs automatic directory scanning while browsing remains responsive. Show progress, source labels, and incomplete scan reasons. r reloads settings and rescans; in-app save and Ctrl+O return also start a scan. Preserve selection and search-result ownership as batches arrive, and reject stale generations. Disabled applications and replaced paths must stay suppressed. The shortcut help includes r. Name-only application entries use the configured label; without a name, show the directory ID. Unassigned standalone files appear under Unnamed configurations.
