# User catalog contract

## Location

| Platform | Catalog file |
|---|---|
| Linux | `$XDG_CONFIG_HOME/cfgm/config.yml` if the root is absolute, otherwise `~/.config/cfgm/config.yml` |
| macOS | `~/Library/Application Support/cfgm/config.yml` |
| Windows | `%APPDATA%\cfgm\config.yml` |

The catalog screen and empty-state guidance show the resolved path. A missing file represents an empty catalog. The app creates it on an explicit catalog save or Ctrl+O. Ctrl+O creates a commented empty starter catalog only if absent, then opens the original path with the configured editor. Existing bytes are preserved before editor handoff, including malformed documents being repaired.

## YAML format

```yaml
applications:
  - id: git
    paths:
      - '~/fixtures/git work.conf'
  - id: example-tool
    name: Example Tool
    paths:
      - '~/fixtures/example.toml'
      - '~/fixtures/example.json'
```

- The root is a single mapping with an `applications` list. An empty document or empty list is valid.
- `id` is a lowercase identifier made up of ASCII letters, digits, and hyphens, starting with a letter or digit. Built-in IDs are `codex`, `opencode`, `git`, `fish`, and `neovim`. Use a built-in ID to append user paths to that application.
- `name` is required for a custom application and must be nonblank. Built-ins use their built-in display names and omit `name` in the catalog.
- `replace_paths` is a boolean, default `false`: append user paths to built-ins. `true` replaces that application's built-in candidates.
- `enabled` is a boolean, default `true`: `false` disables discovery without removing managed files. Disabled entries may omit paths. Built-ins may use `enabled: true` alone to restore their default discovery.
- `platform_paths` optionally maps `linux`, `macos`, or `windows` to nonempty path lists. The selected list overrides that entry's `paths` before the user entry is merged with built-ins. A platform-only entry has no path effect on other systems.
- `paths` is a nonempty list of strings for active custom applications and path-based overrides. Each names a specific file using a native absolute path, `~/` followed by a home-relative path, or a supported `${NAME}` directory variable. `${NAME:-fallback}` selects an explicit fallback for an unset/relative directory variable. Supported names and native defaults are defined in the discovery contract. Single-quoted YAML strings work for paths containing spaces or Windows backslashes.
- Report invalid entries with their record location and reason, including unknown fields, invalid templates, and non-boolean options. Duplicate ID records are invalid and other entries still load. Missing configuration files are valid registrations and are skipped during discovery.

## Editing the shared file

- The catalog screen offers keyboard actions to add, edit, and remove custom applications or registered paths. Removing the final registered path removes the user entry. Built-in paths and managed files are preserved. Confirm removal of a saved catalog entry or path and identify the target in the confirmation.
- The app persists edits only on explicit save or confirmed removal. After saving, it shows the saved entry state. Relaunch to discover using the newly saved catalog, whether edited inside the app or externally.
- A malformed entry is excluded from discovery while valid entries still load. Saving an unrelated entry preserves the malformed record. For document-level syntax or shape errors, show the problem, retain the built-in catalog, and keep the existing file intact until the document is repaired.
- If the catalog bytes changed since they were loaded, reject the save and ask the user to relaunch before editing again. A save failure keeps the previous catalog view and reports the path and reason. Catalog serialization may normalize YAML formatting.

## Built-in definitions

The repository root `config.yml` is the source of shipped identities, paths, and platform-specific candidate lists, using the same entry format. `defaults.go` embeds it into the executable. No working-directory config is read implicitly. User records are merged by application ID; removal of a user override restores the shipped definition on relaunch. In-app edits retain `replace_paths`, `enabled`, and `platform_paths`; Ctrl+R and Ctrl+D toggle the two booleans in the form. Ctrl+O opens the per-user catalog, not the repository source file. On editor return, reload its document/snapshot and show relaunch guidance without automatically rediscovering managed files.
