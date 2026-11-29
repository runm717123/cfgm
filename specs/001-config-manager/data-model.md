# Data model — Config Manager MVP

| Entity | Fields | Identity and validation |
|---|---|---|
| Application definition | ID, display name, ordered built-in candidate templates from root config.yml, ordered user paths, platform_paths, replace_paths, enabled | Built-in IDs are fixed. A custom ID is unique within the catalog. User paths under a built-in ID extend its candidates unless replace_paths is true. enabled defaults to true and can suppress an application; platform_paths selects the per-OS list within each record. A custom definition has a display name and at least one validly specified path. |
| User catalog | Resolved catalog path, YAML document, accepted entries, entry diagnostics, last loaded bytes or missing-file state | One document per user. The persisted shape and validation rules are defined in the [catalog contract](contracts/catalog.md). Keep the raw record of invalid entries so saving another entry preserves their content. |
| Discovered file | Owning application ID, normalized absolute candidate path, resolved target path, availability | Identified by the pair of application ID and candidate path. Multiple paths per application are supported. The same path can be registered under separate application IDs. Only readable regular files are listed at discovery. |
| Editor preference | Source, executable name or path | Resolved in order from nonempty `VISUAL`, nonempty `EDITOR`, and the platform fallback. Forward the selected candidate path as a separate, single argument. |
| Browser state | Application/file selection, panel focus, query, active preview page, current dialog, independent shortcut-list state | Store selection by application ID and path. Use the selection and a request generation to discard out-of-date preview results. |

## Lifecycle

- Resolve roots and load catalog on launch. Combine valid user entries with built-in templates before discovery. Report individual invalid entries and continue with the remaining definitions.
- Browsing selects a file by its candidate path. A selection can change from available to missing or inaccessible and back to available. Replace stale preview contents with its status while unavailable. A replacement at the same path retains its identity.
- Catalog edits build a proposed document, validate it, and persist it on explicit save. Promote the new snapshot after successful persistence. On cancel or failure, keep the previous snapshot. Discovery uses saved catalog changes on relaunch.
- Editor handoff starts only on an explicit command. On return, regain terminal input and re-read the current selection. Show a dismissible launch or process error when needed.

- Ctrl+O initializes a missing catalog exclusively, opens it with the configured editor, and reloads the catalog snapshot on return. Discovery continues to use its launch snapshot until relaunch. Existing files, including malformed YAML, are not rewritten before handoff.
- Ctrl+K shows a separate scrollable help state; dismissing help restores the underlying form, query, selection, or confirmation. Catalog drafts retain discovery flags and platform-specific lists.
