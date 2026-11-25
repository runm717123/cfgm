---
description: "Implementation tasks for Config Manager MVP"
---

# Tasks — Config Manager MVP

**Inputs** [Specification](spec.md), [plan](plan.md), [research](research.md), [data model](data-model.md), [CLI contract](contracts/cli.md), [catalog contract](contracts/catalog.md), [discovery contract](contracts/discovery.md), and [quickstart](quickstart.md).

**Format** `- [ ] T### [P?] [US#?] Description with file path`. Paths in tasks are relative to the repository root. Tasks marked `[P]` can run in parallel with the peers listed below once their prerequisites are complete. The spec calls for automated discovery and catalog tests and coverage across the supported entry point for editor launch and external changes. Write the listed story tests before their implementation and verify that they fail for the expected reason.

## Phase 1 — Setup

- [ ] T001 Initialize the Config Manager Go module and pin the Go 1.27.4 toolchain and the dependencies specified in [research](research.md) in `go.mod` and `go.sum`.
- [ ] T002 Set up the `cfgm` entry point and shared run path for terminal startup and exit reporting in `cmd/cfgm/main.go`.

## Phase 2 — Foundations

- [ ] T003 [P] Add root-resolution tests for Linux, macOS, and Windows, including absolute and relative XDG overrides and Windows roaming and local AppData, in `internal/platform/paths_test.go` against the discovery and catalog contracts.
- [ ] T004 [P] Add filesystem tests for readable and unreadable files, directories, missing paths, and valid, broken, and cyclic symbolic links in `internal/files/access_test.go`. Use native link and permission fixtures where supported.
- [ ] T005 [P] Implement platform input and root resolution in `internal/platform/paths.go` for the discovery matrix, home-relative registrations, and `User catalog.Resolved catalog path` as defined in [data-model.md](data-model.md).
- [ ] T006 [P] Implement reusable read-only regular-file and target validation in `internal/files/access.go` for `Discovered file.resolved target path` and `Discovered file.availability` as defined in [data-model.md](data-model.md). Distinguish inaccessible files from missing files, broken links, and cycles.

**Checkpoint** The command builds, and platform roots and file access rules pass their focused tests.

## Phase 3 — User Story 1, discover and browse configurations (P1)

**Goal** List discoverable applications and their files and let the user select a file and verify its path by keyboard.

**Independent test** Start with all five built-in fixtures, two Git paths, and a mixture of unavailable candidates. Launch `cfgm`, verify the available paths and diagnostics, and select each Git path independently. Repeat with no matching files and verify the catalog guidance.

### Tests

- [ ] T007 [P] [US1] Write discovery contract tests in `internal/discovery/discover_test.go` for the built-in matrix and XDG/AppData cases, multiple paths, duplicates, and explicit registrations. Verify ignored out-of-matrix files and continued discovery after access or link failures.
- [ ] T008 [P] [US1] Write catalog read contract tests in `internal/catalog/load_test.go` for missing catalogs, custom definitions, built-in path extensions, duplicate IDs, malformed entries among valid entries, and document errors.
- [ ] T009 [P] [US1] Write a CLI browsing test in `cmd/cfgm/browse_test.go` that starts through the shared run path and verifies keyboard path selection, diagnostics, empty state, and normal exit with fixture roots.

### Implementation

- [ ] T010 [US1] Define the application and user-catalog records and the five built-in definitions in `internal/catalog/definitions.go` using the [discovery contract](contracts/discovery.md). Implement `Application definition.ID`, `Application definition.display name`, and `Application definition.ordered built-in candidate templates` as defined in [data-model.md](data-model.md).
- [ ] T011 [US1] Load and validate the shared YAML catalog at startup in `internal/catalog/load.go` according to the [catalog contract](contracts/catalog.md). Implement `Application definition.ordered user paths`, `User catalog.YAML document`, `User catalog.accepted entries`, `User catalog.entry diagnostics`, and `User catalog.last loaded bytes or missing-file state` as defined in [data-model.md](data-model.md). Extend built-ins with valid user paths and retain malformed records for diagnostics and later saves.
- [ ] T012 [US1] Expand the finite path candidates and construct discovered files in `internal/discovery/discover.go`. Apply the access rules, deduplicate candidates per application, emit accessibility diagnostics, and implement `Discovered file.Owning application ID` and `Discovered file.normalized absolute candidate path` with the identity defined in [data-model.md](data-model.md).
- [ ] T013 [US1] Implement the application, file, and preview panel layout, path display, keyboard focus, dark styling, resize and exit behavior, and shared dismissible dialog state in `internal/tui/model.go` and `internal/tui/browse.go`. Implement `Browser state.Application/file selection`, `Browser state.panel focus`, and `Browser state.current dialog` as defined in [data-model.md](data-model.md).
- [ ] T014 [US1] Wire startup, catalog and discovery diagnostics, the empty state with catalog path guidance, and the interactive program through `cmd/cfgm/main.go` and `internal/tui/browse.go`. Run the browsing and discovery tests.

**Checkpoint** The standard-path discovery and keyboard browsing increment works on its own.

## Phase 4 — User Story 2, find and preview configurations (P2)

**Goal** Find a configuration using non-contiguous search and inspect it in a keyboard-accessible preview.

**Independent test** Search fixture applications by application name and filename, open a match, check highlighted and plain-text previews, clear a query with no matches, and verify focus and selection during terminal resizing.

### Tests

- [ ] T015 [P] [US2] Write terminal-model tests in `internal/tui/search_test.go` for fuzzy application and filename matches, result ownership, keyboard selection, no-match and reset behavior, and focus and selection after resize.
- [ ] T016 [P] [US2] Write preview tests in `internal/files/preview_test.go` for TOML, JSON, Git configuration, Fish, and Lua, plain-text fallback, bounded paging, literal control-character display, and unchanged file bytes.

### Implementation

- [ ] T017 [P] [US2] Implement fuzzy search results and search input behavior in `internal/tui/search.go` with stable result ownership and selection. Implement `Browser state.query` as defined in [data-model.md](data-model.md).
- [ ] T018 [P] [US2] Implement selected-file paging and syntax highlighting in `internal/files/preview.go` with the format selection in the [CLI contract](contracts/cli.md). Reuse read-only access validation, handle unavailable files, and escape file text before rendering styles.
- [ ] T019 [US2] Connect search results and preview commands to the browsing flow in `internal/tui/model.go` and `internal/tui/preview.go`. Implement `Browser state.active preview page` as defined in [data-model.md](data-model.md), including discarding stale results when selection changes. Run the search and preview tests.

**Checkpoint** A user can find a file and inspect its contents without leaving the terminal interface.

## Phase 5 — User Story 3, edit in a preferred editor (P3)

**Goal** Open the selected configuration in the preferred editor and show file changes made both in that editor and elsewhere.

**Independent test** Launch a test editor on a fixture path containing spaces, save and return, and verify the updated preview. Repeat with failing and no-save invocations, then change, replace, and remove the selected file from a separate process.

### Tests

- [ ] T020 [P] [US3] Write editor entry-point tests in `cmd/cfgm/editor_test.go` for preference order, fallback selection, the original path as one argument, refresh on return, and a dismissible error with unchanged bytes.
- [ ] T021 [P] [US3] Write selected-file refresh tests in `cmd/cfgm/watch_test.go` and `internal/files/watch_test.go` for in-place edits, replacement, removal, access changes, stale events after changing selection, and watch recovery.

### Implementation

- [ ] T022 [P] [US3] Resolve platform fallbacks and build the direct editor invocation in `internal/platform/editor.go` and `internal/files/editor.go`. Implement `Editor preference.Source` and `Editor preference.executable name or path` as defined in [data-model.md](data-model.md), passing the original absolute path as one argument.
- [ ] T023 [P] [US3] Implement selected-path directory watching in `internal/files/watch.go` with revalidation, coalescing, watch recovery, and the fallback interval defined in [research](research.md). Watch the resolved target's parent as well when it differs.
- [ ] T024 [US3] Wire terminal handoff and editor completion, the dismissible failure dialog, and selected-file refresh to the browser in `internal/tui/edit.go` and `internal/tui/model.go`. Reuse the shared dialog state, restore input and selection on editor return, show the current file or unavailable status, and run the CLI editor and refresh tests.

**Checkpoint** Editing and external file changes work through the supported terminal flow.

## Phase 6 — User Story 4, add custom configurations (P3)

**Goal** Add, edit, and remove custom applications or paths in the shared catalog from inside or outside Config Manager, and pick up saved changes on relaunch.

**Independent test** Register a two-file application in YAML and a built-in extension in the app. Relaunch, verify all paths, then edit and remove registrations in the app. Check cancellation and valid results alongside a malformed entry. Verify the managed files are intact.

### Tests

- [ ] T025 [P] [US4] Write catalog save contract tests in `internal/catalog/save_test.go` covering creation, replacement, preservation of unrelated and malformed records, changed-on-disk snapshots, and failed saves without losing prior catalog bytes.
- [ ] T026 [P] [US4] Write CLI catalog entry-point tests in `cmd/cfgm/catalog_test.go` for external YAML edits, in-app add/edit/remove, cancellation, persistence in the same file, and discovery after relaunch. Verify managed file bytes remain intact.

### Implementation

- [ ] T027 [P] [US4] Implement explicit YAML persistence in `internal/catalog/save.go` with snapshot comparison and staged replacement from [research](research.md). Promote `User catalog.YAML document`, `User catalog.accepted entries`, `User catalog.entry diagnostics`, and `User catalog.last loaded bytes or missing-file state` only after successful persistence per [data-model.md](data-model.md).
- [ ] T028 [P] [US4] Implement the keyboard catalog list and editable draft fields, built-in selection, path editing, and removal target display in `internal/tui/catalog_form.go` following the [CLI contract](contracts/cli.md). Keep draft input separate from persistence.
- [ ] T029 [US4] Wire the catalog screen into browsing and the empty state in `internal/tui/catalog.go` and `internal/tui/model.go`. Apply explicit save and confirmed removal, route cancellation and errors through `Browser state.current dialog` as defined in [data-model.md](data-model.md), and display the saved state and relaunch guidance. Run the catalog save and CLI relaunch tests.

**Checkpoint** Both editing routes operate on the same catalog and produce the expected results after relaunch.

## Phase 7 — Polish and cross-cutting verification

- [ ] T030 [P] Document the implemented build, test, and run commands, discovery locations, keyboard flows, editor setup, and both catalog editing routes in `README.md` (FR-013).
- [ ] T031 [P] Reconcile and verify the final pinned module requirements and checksums with `go mod tidy` in `go.mod` and `go.sum`.
- [ ] T032 Check Go formatting in `cmd/cfgm/main.go` and the changed Go sources under `cmd/cfgm/` and `internal/`. Run `go test ./...`, `go vet ./...`, and native builds for the `cmd/cfgm/main.go` entry point on Linux, macOS, and Windows. Record actual outcomes or concrete blockers in the implementation change record.
- [ ] T033 Run the keyboard, filesystem, and editor acceptance scenarios in `specs/001-config-manager/quickstart.md` on the supported OSes. Record SC-001–SC-006 evidence, including first-time usability sessions, startup, idle resident memory, refresh timing, and byte comparisons. Record platform-specific gaps in the implementation change record.

## Dependencies and execution order

```mermaid
flowchart LR
    setup[Setup] --> foundation[Foundations]
    foundation --> discover[US1 Discovery]
    discover --> preview[US2 Search and preview]
    preview --> editor[US3 Editor and refresh]
    discover --> catalog[US4 Catalog editing]
    editor --> verify[Final verification]
    catalog --> verify
```

US1 includes shared read-only catalog loading. US4 builds on US1's browser and catalog loader and can be tested directly from the browse flow. Sequence T019, T024, and T029 in that order when following story priority because each integrates changes into `internal/tui/model.go`. Complete all four stories before release verification.

### Parallel examples

| Stage | Tasks that can run together | Prerequisite |
|---|---|---|
| Foundations | T003 and T004, then T005 and T006 | Setup for tests, then each corresponding test before its implementation |
| US1 | T007, T008, and T009 | Foundations. The tests exercise discovery, YAML loading, and startup in separate files. |
| US2 | T015 and T016, then T017 and T018 | US1, then the search and preview tests before implementation |
| US3 | T020 and T021, then T022 and T023 | US2, then the editor and watch tests before implementation |
| US4 | T025 and T026, then T027 and T028 | US1, then the catalog tests before implementing save and the form |
| Final checks | T030 and T031 | All four stories |

## Implementation strategy

1. Complete setup, foundations, and US1 for the first demonstrable MVP increment. Run the US1 fixture and acceptance checkpoint.
2. Add US2 and then US3. Validate each with its own scenarios before exercising the combined search-to-editor workflow.
3. Add US4 and verify the two catalog editing routes across relaunches. Complete cross-platform verification for the full specified MVP.
