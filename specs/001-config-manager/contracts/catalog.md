# User catalog contract

## Location

| Platform | Catalog file |
|---|---|
| Linux | `$XDG_CONFIG_HOME/cfgm/config.yml` if the root is absolute, otherwise `~/.config/cfgm/config.yml` |
| macOS | `~/Library/Application Support/cfgm/config.yml` |
| Windows | `%APPDATA%\cfgm\config.yml` |

The empty-state guidance offers Ctrl+O to open the configuration. A missing file represents an empty catalog. The app creates it on Ctrl+O. Ctrl+O creates a commented empty starter catalog only if absent, then opens the original path with the configured editor. Existing bytes are preserved before editor handoff, including malformed documents being repaired.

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

- The root is a single mapping containing `applications`, `discovery`, or both. An empty document or empty applications list is valid.
- `id` is a nonempty directory-style identifier without path separators, control characters, or leading/trailing whitespace; spelling and Unicode are preserved. The only bundled ID is `cfgm`, declared in root `config.yml`. Other application IDs come from discovered directories or personal registrations.
- `name` is optional; a nonempty value must contain more than whitespace. A configured name overrides the label; otherwise the application ID is shown. Name-only entries may customize a detected directory ID.
- `replace_paths` is a boolean, default `false`: append user paths to built-ins. `true` replaces that application's built-in candidates.
- `enabled` is a boolean, default `true`: `false` disables discovery without removing managed files. Disabled entries may omit paths. Built-ins may use `enabled: true` alone to restore their default discovery.
- `platform_paths` optionally maps `linux`, `macos`, or `windows` to nonempty path lists. The selected list overrides that entry's `paths` before the user entry is merged with built-ins. A platform-only entry has no path effect on other systems.
- `paths`, when used, lists explicit files; label-only or directory-only entries may omit it. Each names a specific file using a native absolute path, `~/` followed by a home-relative path, or a `${NAME}` environment variable containing an absolute path. `${NAME:-fallback}` selects an explicit fallback for an unset/relative directory variable. Supported names and native defaults are defined in the discovery contract. Single-quoted YAML strings work for paths containing spaces or Windows backslashes.
- Report invalid entries with their record location and reason, including unknown fields, invalid templates, and non-boolean options. Duplicate ID records are invalid and other entries still load. Missing configuration files are valid registrations and are skipped during discovery.

## Editing the shared file

- Ctrl+O opens the personal configuration in the configured editor. Add, edit, or remove application entries directly in YAML. Returning from the editor starts a fresh scan. Press `r` to reload changes made separately.
- Removing a user registration does not delete the application's files. Removing an override restores the shipped definition on the next scan.
- A malformed entry is excluded from discovery while valid entries still load. For document-level syntax or shape errors, show the problem and retain the built-in catalog. Ctrl+O opens the existing file for repair.

## Built-in definitions

The repository root `config.yml` is the source of shipped identities, paths, and platform-specific candidate lists, using the same entry format. `defaults.go` embeds it into the executable. No working-directory config is read implicitly. User records are merged by application ID; removal of a user override restores the shipped definition on the next scan. Ctrl+O opens the per-user catalog, not the repository source file. On editor return, reload its document and start a new background scan.

## Automatic discovery settings

A personal document may contain discovery, applications, or both. Directory lists, native platform lists, filters, exclusions, and link following are documented in [docs/automatic-discovery.md](../../../docs/automatic-discovery.md). Settings are validated independently so a malformed discovery section can fall back to base rules while valid application entries remain usable.

Application entries additionally accept directories/platform_directories to declare ownership and scan roots. Built-in/user names are no longer discarded. replace_paths requires an explicit file list for an active application. Its allowlist and enabled:false apply across exact and scanned sources. A discovered nvim directory uses the ID nvim; explicit neovim IDs are not silently converted. Hidden files are always scanned, and traversal is fixed at three levels with no configuration option. New bundled entries or options require user confirmation.
