# User catalog contract

## Location

| Platform | Catalog file |
|---|---|
| Linux | `$XDG_CONFIG_HOME/cfgm/config.yml` if the root is absolute, otherwise `~/.config/cfgm/config.yml` |
| macOS | `~/Library/Application Support/cfgm/config.yml` |
| Windows | `%APPDATA%\cfgm\config.yml` |

The catalog screen and empty-state guidance show the resolved path. A missing file represents an empty catalog. The app creates it only on an explicit catalog save.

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
- `paths` is a nonempty list of strings. Each names a specific file using a native absolute path or `~/` followed by a path relative to the current user's home. Single-quoted YAML strings work for paths containing spaces or Windows backslashes.
- Report invalid entries with their record location and reason. Duplicate ID records are invalid and other entries still load. Missing configuration files are valid registrations and are skipped during discovery.

## Editing the shared file

- The catalog screen offers keyboard actions to add, edit, and remove custom applications or registered paths. Removing the final registered path removes the user entry. Built-in paths and managed files are preserved. Confirm removal of a saved catalog entry or path and identify the target in the confirmation.
- The app persists edits only on explicit save or confirmed removal. After saving, it shows the saved entry state. Relaunch to discover using the newly saved catalog, whether edited inside the app or externally.
- A malformed entry is excluded from discovery while valid entries still load. Saving an unrelated entry preserves the malformed record. For document-level syntax or shape errors, show the problem, retain the built-in catalog, and keep the existing file intact until the document is repaired.
- If the catalog bytes changed since they were loaded, reject the save and ask the user to relaunch before editing again. A save failure keeps the previous catalog view and reports the path and reason. Catalog serialization may normalize YAML formatting.
