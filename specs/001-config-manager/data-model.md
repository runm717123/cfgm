# Data model — Config Manager MVP

| Entity | Fields | Identity and validation |
|---|---|---|
| Application definition | ID, display name, ordered built-in candidate templates from root config.yml, ordered user paths, platform_paths, replace_paths, enabled | Built-in IDs are fixed. A custom ID is unique within the catalog. User paths under a built-in ID extend its candidates unless replace_paths is true. enabled defaults to true and can suppress an application; platform_paths selects the per-OS list within each record. Names are optional and default to the ID. Entries may supply paths, directory ownership, a label, or enablement policy; active replace_paths requires explicit paths. |
| User catalog | Resolved catalog path, YAML document, accepted entries, entry diagnostics, last loaded bytes or missing-file state | One document per user. The persisted shape and validation rules are defined in the [catalog contract](contracts/catalog.md). Keep the raw record of invalid entries so saving another entry preserves their content. |
| Discovered file | Owning application ID, normalized absolute candidate path, discovery sources and reason | Identified by the pair of application ID and candidate path. Multiple paths per application are supported. The same path can be registered under separate application IDs. Only readable regular files are listed at discovery. File access, previews and watches resolve current targets and availability when needed; snapshots do not cache those values. |
| Editor preference | Executable name or path | Resolved in order from nonempty `VISUAL`, nonempty `EDITOR`, and the platform fallback. Forward the selected candidate path as a separate, single argument. |
| Browser state | Application/file selection, panel focus, query, active preview page, current dialog, independent shortcut-list state | Store selection by application ID and path. Use the selection and a request generation to discard out-of-date preview results. |

## Lifecycle

- Resolve roots and load catalog on launch. Combine valid user entries with built-in templates before discovery. Report individual invalid entries and continue with the remaining definitions.
- Browsing selects a file by its candidate path. A selection can change from available to missing or inaccessible and back to available. Replace stale preview contents with its status while unavailable. A replacement at the same path retains its identity.
- Catalog edits build a proposed document, validate it, and persist it on explicit save. Promote the new snapshot after successful persistence. On cancel or failure, keep the previous snapshot. Successful saves start a new background scan using the saved catalog.
- Editor handoff starts only on an explicit command. On return, regain terminal input and re-read the current selection. Show a dismissible launch or process error when needed.

- Ctrl+O initializes a missing catalog exclusively, opens it with the configured editor, and reloads the catalog snapshot on return. Returning starts a background scan with the reloaded snapshot. Existing files, including malformed YAML, are not rewritten before handoff.
- Ctrl+K shows a separate scrollable help state; dismissing help restores the underlying form, query, selection, or confirmation. Catalog drafts retain discovery flags and platform-specific lists.

## Automatic discovery extension

The personal document additionally owns optional typed discovery settings. Effective application rules retain base/custom paths, directory ownership, disabled state, and replacement allowlists. Discovered files carry one or more source labels and a matching reason, separately from availability. Scan snapshots carry directory/count/progress/completion/incomplete information and the loaded catalog. A scan generation, cancellation function, and immutable update channel keep late work from changing a newer scan. Partial results merge by ID/path while preserving selection until completion. Inferred IDs are directory names, and unassigned standalone files have no application ID.

The only bundled application ID is cfgm. Default per-user scan roots come from native adapters; matching rules and exclusions have shared Go defaults. Hidden files are always checked, and recursive scanning has a fixed three-level limit. Unnamed standalone files need no recursion. Neither hidden scanning nor depth is a configurable field. New configuration options or bundled entries require user confirmation.

## Regex search replacement

Search state owns the mode (Pathname or Content), query, file/line results, selected result, inline error, and cancellable request generation. Results retain original file identity rather than discovery-array indices. Preview state includes a first-line number for a content window. Browser selection remains separate so Esc returns to it. Query/mode changes and discovery updates replace search results through generation-checked commands; editor return and selected-file changes refresh content matches. No search configuration options are introduced.
