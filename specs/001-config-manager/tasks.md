---
description: "Implementation tasks for Config Manager MVP"
---

# Tasks — Config Manager MVP

**Inputs** [Specification](spec.md), [plan](plan.md), [research](research.md), [data model](data-model.md), [CLI contract](contracts/cli.md), [catalog contract](contracts/catalog.md), [discovery contract](contracts/discovery.md), and [quickstart](quickstart.md).

**Format** `- [ ] T### [P?] [US#?] Description with file path`. Paths in tasks are relative to the repository root. Tasks marked `[P]` can run in parallel with the peers listed below once their prerequisites are complete. The spec calls for automated discovery and catalog tests and coverage across the supported entry point for editor launch and external changes. Write the listed story tests before their implementation and verify that they fail for the expected reason.

**Platform ownership** Follow the [platform folder rules](plan.md#platform-folder-rules). Native behavior, tests, and `testdata/` belong in `internal/platform/linux/`, `windows/`, or `macos/`; behavior shared only by Linux/macOS belongs in `unix/`. Native entry-point tests/helpers use the same named subfolders under `cmd/cfgm/` and exercise the supported binary. Shared packages use the platform facade. Only thin `internal/platform/select_<GOOS>.go` wiring may sit outside these folders. Use GOOS filename suffixes or explicit build constraints on native sources/tests, and `//go:build linux || darwin` on Unix-only files. Keep leaf packages independent of the facade; use simple values or a neutral shared types package only when needed to avoid import cycles.

## Phase 1 — Setup

- [X] T001 Initialize the Config Manager Go module and pin the Go 1.27.4 toolchain and the dependencies specified in [research](research.md) in `go.mod` and `go.sum`.
- [X] T002 Set up the `cfgm` entry point and shared run path for terminal startup and exit reporting in `cmd/cfgm/main.go`.

## Phase 2 — Foundations

- [X] T003 Establish shared platform inputs and result types in `internal/platform/platform.go` and scaffold the named package directories from `plan.md`. Define the boundary for root resolution and native operations without importing the facade from leaf packages; retain portable operations in their owning feature packages.
- [X] T004 [P] Add native root-resolution tests in `internal/platform/linux/paths_linux_test.go`, `internal/platform/windows/paths_windows_test.go`, `internal/platform/macos/paths_darwin_test.go`, and `internal/platform/unix/paths_test.go` against the discovery and catalog contracts. Cover absolute/relative XDG overrides, macOS catalog location, Windows home precedence and roaming/local AppData, with fixtures under each owning folder's `testdata/`.
- [X] T005 [P] Add portable file-access tests in `internal/files/access_test.go` for regular files, directories, missing paths, and valid/broken/cyclic links. Put native permission/link tests and setup in `internal/platform/unix/access_test.go` and `internal/platform/windows/access_windows_test.go`; keep any Linux/macOS-only variants in their own named folders. Record native fixture limitations rather than weakening the portable contract.
- [X] T006 Implement shared path orchestration in `internal/platform/paths.go`, native roots in `internal/platform/linux/paths_linux.go`, `internal/platform/windows/paths_windows.go`, and `internal/platform/macos/paths_darwin.go`, and shared XDG rules in `internal/platform/unix/paths.go`. Wire adapters through `internal/platform/select_linux.go`, `internal/platform/select_windows.go`, and `internal/platform/select_darwin.go` without embedding policy there. Resolve home-relative registrations and `User catalog.Resolved catalog path` as defined in [data-model.md](data-model.md); run T004 and cross-build `./cmd/cfgm` for all three GOOS targets.
- [X] T007 After T006, implement reusable read-only regular-file and target validation in `internal/files/access.go` for `Discovered file.resolved target path` and `Discovered file.availability` as defined in [data-model.md](data-model.md). Use portable standard-library operations where sufficient; put any required native permission/link operations in `internal/platform/unix/access.go` and `internal/platform/windows/access_windows.go`, exposed through `internal/platform/access.go`. Distinguish inaccessible files from missing files, broken links, and cycles, then run T005.

**Checkpoint** The command cross-builds for all three supported GOOS targets, native folders are selected through the facade, and platform roots and file access rules pass focused tests on the host. Native-only tests remain scheduled on each supported OS during final verification. No story work starts before these foundations are complete.

## Phase 3 — User Story 1, discover and browse configurations (P1)

**Goal** List discoverable applications and their files and let the user select a file and verify its path by keyboard.

**Independent test** Start with all five built-in fixtures, two Git paths, and a mixture of unavailable candidates. Launch `cfgm`, verify the available paths and diagnostics, and select each Git path independently. Repeat with no matching files and verify the catalog guidance.

### Tests

- [X] T008 [P] [US1] Write portable discovery contract tests in `internal/discovery/discover_test.go` for selected candidates, multiple paths, duplicates, explicit registrations, ignored out-of-matrix files, and continued discovery after access/link failures. Test native candidate matrices and XDG/AppData cases in `internal/platform/linux/candidates_linux_test.go`, `internal/platform/windows/candidates_windows_test.go`, `internal/platform/macos/candidates_darwin_test.go`, and `internal/platform/unix/candidates_test.go`, with fixtures in the corresponding named folders.
- [X] T009 [P] [US1] Write catalog read contract tests in `internal/catalog/load_test.go` for missing catalogs, custom definitions, built-in path extensions, duplicate IDs, malformed entries among valid entries, and document errors.
- [X] T010 [P] [US1] Write a CLI browsing test in `cmd/cfgm/browse_test.go` that starts through the shared run path and verifies keyboard path selection, diagnostics, empty state, and normal exit with fixture roots.

### Implementation

- [X] T011 [US1] Define application identities and user-catalog records in `internal/catalog/definitions.go`. Supply OS-specific discovery candidates from `internal/platform/linux/candidates_linux.go`, `internal/platform/windows/candidates_windows.go`, and `internal/platform/macos/candidates_darwin.go`, reusing shared Unix candidates in `internal/platform/unix/candidates.go` through the facade in `internal/platform/candidates.go`. Implement `Application definition.ID`, `Application definition.display name`, and `Application definition.ordered built-in candidate templates` as defined in [data-model.md](data-model.md) and the [discovery contract](contracts/discovery.md); keep OS policy out of `catalog` and `discovery`.
- [X] T012 [US1] Load and validate the shared YAML catalog at startup in `internal/catalog/load.go` according to the [catalog contract](contracts/catalog.md). Implement `Application definition.ordered user paths`, `User catalog.YAML document`, `User catalog.accepted entries`, `User catalog.entry diagnostics`, and `User catalog.last loaded bytes or missing-file state` as defined in [data-model.md](data-model.md). Extend built-ins with valid user paths and retain malformed records for diagnostics and later saves.
- [X] T013 [US1] Expand the finite path candidates and construct discovered files in `internal/discovery/discover.go`. Apply the access rules, deduplicate candidates per application, emit accessibility diagnostics, and implement `Discovered file.Owning application ID` and `Discovered file.normalized absolute candidate path` with the identity defined in [data-model.md](data-model.md).
- [X] T014 [US1] Implement the application, file, and preview panel layout, path display, keyboard focus, dark styling, resize and exit behavior, and shared dismissible dialog state in `internal/tui/model.go` and `internal/tui/browse.go`. Implement `Browser state.Application/file selection`, `Browser state.panel focus`, and `Browser state.current dialog` as defined in [data-model.md](data-model.md).
- [X] T015 [US1] Wire startup, catalog and discovery diagnostics, the empty state with catalog path guidance, and the interactive program through `cmd/cfgm/main.go` and `internal/tui/browse.go`. Run the browsing and discovery tests.

**Checkpoint** The standard-path discovery and keyboard browsing increment works on its own.

## Phase 4 — User Story 2, find and preview configurations (P2)

**Goal** Find a configuration using non-contiguous search and inspect it in a keyboard-accessible preview.

**Independent test** Search fixture applications by application name and filename, open a match, check highlighted and plain-text previews, clear a query with no matches, and verify focus and selection during terminal resizing.

### Tests

- [X] T016 [P] [US2] Write terminal-model tests in `internal/tui/search_test.go` for fuzzy application and filename matches, result ownership, keyboard selection, no-match and reset behavior, and focus and selection after resize.
- [X] T017 [P] [US2] Write preview tests in `internal/files/preview_test.go` for TOML, JSON, Git configuration, Fish, and Lua, plain-text fallback, bounded paging, literal control-character display, and unchanged file bytes.

### Implementation

- [X] T018 [P] [US2] Implement fuzzy search results and search input behavior in `internal/tui/search.go` with stable result ownership and selection. Implement `Browser state.query` as defined in [data-model.md](data-model.md).
- [X] T019 [P] [US2] Implement selected-file paging and syntax highlighting in `internal/files/preview.go` with the format selection in the [CLI contract](contracts/cli.md). Reuse read-only access validation, handle unavailable files, and escape file text before rendering styles.
- [X] T020 [US2] Connect search results and preview commands to the browsing flow in `internal/tui/model.go` and `internal/tui/preview.go`. Implement `Browser state.active preview page` as defined in [data-model.md](data-model.md), including discarding stale results when selection changes. Run the search and preview tests.

**Checkpoint** A user can find a file and inspect its contents without leaving the terminal interface.

## Phase 5 — User Story 3, edit in a preferred editor (P3)

**Goal** Open the selected configuration in the preferred editor and show file changes made both in that editor and elsewhere.

**Independent test** Launch a test editor on a fixture path containing spaces, save and return, and verify the updated preview. Repeat with failing and no-save invocations, then change, replace, and remove the selected file from a separate process.

### Tests

- [X] T021 [P] [US3] Write portable editor entry-point tests in `cmd/cfgm/editor_test.go` for preference order, the original path as one argument, refresh on return, and a dismissible error with unchanged bytes. Test native fallback selection in `internal/platform/windows/editor_windows_test.go` and `internal/platform/unix/editor_test.go`; put native binary-launch tests/helpers in `cmd/cfgm/windows/editor_windows_test.go` and `cmd/cfgm/unix/editor_test.go`, with native fixtures beneath those folders.
- [X] T022 [P] [US3] Write portable refresh tests in `cmd/cfgm/watch_test.go` and `internal/files/watch_test.go` for in-place edits, replacement, removal, stale events after selection changes, and watch recovery. Put native permission/replacement scenarios and helpers in `cmd/cfgm/windows/watch_windows_test.go` and `cmd/cfgm/unix/watch_test.go`; exercise the supported binary, adding `linux/` or `macos/` variants only when behavior differs.

### Implementation

- [X] T023 [P] [US3] Resolve shared editor preferences in `internal/platform/editor.go`, native fallback policy in `internal/platform/windows/editor_windows.go` and `internal/platform/unix/editor.go`, and direct invocation in `internal/files/editor.go`. Delegate Linux/macOS fallbacks from their selected adapters to the Unix helper. Implement `Editor preference.Source` and `Editor preference.executable name or path` as defined in [data-model.md](data-model.md), passing the original absolute path as one argument. Keep native launch policy in the named platform folders if needed.
- [X] T024 [P] [US3] Implement selected-path directory watching in `internal/files/watch.go` with revalidation, coalescing, watch recovery, and the fallback interval defined in [research](research.md). Watch the resolved target's parent as well when it differs. Use fsnotify's portable API and the existing access facade without adding OS policy branches to `files`.
- [X] T025 [US3] Wire terminal handoff and editor completion, the dismissible failure dialog, and selected-file refresh to the browser in `internal/tui/edit.go` and `internal/tui/model.go`. Reuse the shared dialog state, restore input and selection on editor return, show the current file or unavailable status, and run the CLI editor and refresh tests.

**Checkpoint** Editing and external file changes work through the supported terminal flow.

## Phase 6 — User Story 4, add custom configurations (P3)

**Goal** Add, edit, and remove custom applications or paths in the shared catalog from inside or outside Config Manager, and pick up saved changes on relaunch.

**Independent test** Register a two-file application in YAML and a built-in extension in the app. Relaunch, verify all paths, then edit and remove registrations in the app. Check cancellation and valid results alongside a malformed entry. Verify the managed files are intact.

### Tests

- [X] T026 [P] [US4] Write portable catalog save tests in `internal/catalog/save_test.go` covering creation, replacement, preservation of unrelated/malformed records, changed-on-disk snapshots, and failed saves without losing prior bytes. Test native staged replacement and save failures in `internal/platform/windows/save_windows_test.go` and Unix permissions/replacement in `internal/platform/unix/save_test.go`, with fixtures in those folders, according to the [catalog contract](contracts/catalog.md).
- [X] T027 [P] [US4] Write CLI catalog entry-point tests in `cmd/cfgm/catalog_test.go` for external YAML edits, in-app add/edit/remove, cancellation, persistence in the same file, and discovery after relaunch. Verify managed file bytes remain intact.

### Implementation

- [X] T028 [P] [US4] Implement shared YAML persistence and snapshot comparison in `internal/catalog/save.go`. Expose staged publication through `internal/platform/save.go`, keeping Windows replacement behavior in `internal/platform/windows/save_windows.go` and shared Unix permission/replacement rules in `internal/platform/unix/save.go`, delegated by Linux/macOS adapters. Follow [research](research.md) and preserve prior bytes on failure. Promote `User catalog.YAML document`, `User catalog.accepted entries`, `User catalog.entry diagnostics`, and `User catalog.last loaded bytes or missing-file state` only after successful persistence per [data-model.md](data-model.md).
- [X] T029 [P] [US4] Implement the keyboard catalog list and editable draft fields, built-in selection, path editing, and removal target display in `internal/tui/catalog_form.go` following the [CLI contract](contracts/cli.md). Keep draft input separate from persistence.
- [X] T030 [US4] Wire the catalog screen into browsing and the empty state in `internal/tui/catalog.go` and `internal/tui/model.go`. Apply explicit save and confirmed removal, route cancellation and errors through `Browser state.current dialog` as defined in [data-model.md](data-model.md), and display the saved state and relaunch guidance. Run the catalog save and CLI relaunch tests.

**Checkpoint** Both editing routes operate on the same catalog and produce the expected results after relaunch.

## Phase 7 — Polish and cross-cutting verification

- [X] T031 [P] Document the implemented build, test, and run commands, discovery locations, keyboard flows, editor setup, and both catalog editing routes in `README.md` (FR-013).
- [X] T032 [P] Reconcile and verify the final pinned module requirements and checksums with `go mod tidy` in `go.mod` and `go.sum`.
- [X] T033 Review source, tests, and fixtures under `internal/` and `cmd/cfgm/` against `specs/001-config-manager/plan.md#platform-folder-rules`. Check native folder ownership, GOOS constraints, Unix build tags, one-way imports, and wiring-only selectors. Run the three cross-builds and native `go list -deps ./cmd/cfgm` checks from `specs/001-config-manager/quickstart.md#verify-platform-organization`; correct misplaced policy or inactive imports and record results in `specs/001-config-manager/implementation-validation.md`.
- [X] T034 Check Go formatting in `cmd/cfgm/main.go` and the changed Go sources under `cmd/cfgm/` and `internal/`. Run `go test ./...`, `go vet ./...`, and native builds of `./cmd/cfgm` on Linux, macOS, and Windows, including the native test packages under each named platform/CLI folder. Record actual outcomes or concrete blockers in `specs/001-config-manager/implementation-validation.md`; cross-builds alone do not satisfy native behavior verification.
- [ ] T035 Run the keyboard, filesystem, and editor acceptance scenarios in `specs/001-config-manager/quickstart.md` on the supported OSes. Record SC-001–SC-006 evidence, including first-time usability sessions, startup, idle resident memory, refresh timing, and byte comparisons. Record results and platform-specific gaps in `specs/001-config-manager/implementation-validation.md`.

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

Setup precedes T003. Then T004 and T005 can run together; T006 follows T004, and T007 follows T005 and T006 because access may extend the facade and selectors. Complete the foundation checkpoint before any story.

US1 includes shared read-only catalog loading. US4 builds on US1's browser and catalog loader and can be tested directly from the browse flow. US2 depends on US1; US3 depends on US2. US4 may proceed alongside US2/US3 only when edits to shared terminal files and platform selectors are serialized. Sequence T020, T025, and T030 in that order when following story priority because each integrates changes into `internal/tui/model.go`. Complete all four stories before release verification. Run T031 and T032 in parallel, then T033, T034, and T035 in order; fix layout/build problems before native tests and acceptance.

### Parallel examples

| Stage | Tasks that can run together | Prerequisite |
|---|---|---|
| Foundations | T004 and T005 | T003. Implement T006, then T007 after their corresponding tests; both can extend facade wiring. |
| US1 | T008, T009, and T010 | Foundations. The tests exercise discovery, YAML loading, and startup in separate files. |
| US2 | T016 and T017, then T018 and T019 | US1, then the search and preview tests before implementation |
| US3 | T021 and T022, then T023 and T024 | US2, then the editor and watch tests before implementation |
| US4 | T026 and T027, then T028 and T029 | US1, then the catalog tests before implementing save and the form |
| Final checks | T031 and T032 | All four stories |

## Implementation strategy

1. Complete setup, foundations, and US1 for the first demonstrable MVP increment. Run the US1 fixture and acceptance checkpoint.
2. Add US2 and then US3. Validate each with its own scenarios before exercising the combined search-to-editor workflow.
3. Add US4 and verify the two catalog editing routes across relaunches. Complete cross-platform verification for the full specified MVP.

## Implementation verification status

T001–T034 are implemented and verified to the extent available on this Linux host. See [implementation-validation.md](implementation-validation.md) for actual commands, native Linux results, cross-build/test-compilation results, and concrete macOS/Windows blockers. T035 remains open for native macOS/Windows acceptance and the five-participant usability study; Linux performance, byte-preservation, keyboard, editor, and refresh evidence is recorded there.

## Approved follow-up — root config and keyboard access

- [X] T036 Move shipped identities, candidate templates, and per-platform lists into root config.yml and embed them with defaults.go; remove production Go candidate maps and keep native variable resolution in the platform folders.
- [X] T037 Support replace_paths (default false), enabled (default true), platform_paths, and standard directory templates; validate malformed entries and preserve settings in YAML saves and catalog drafts.
- [X] T038 Add Ctrl+O to initialize/open the per-user catalog using editor handoff, retaining existing bytes and reloading the catalog snapshot on return.
- [X] T039 Add Ctrl+K for a scrollable shortcut list that preserves forms and confirmations; show the new actions in startup help.
- [X] T040 Validate the follow-up with catalog/template/startup tests, native binary shortcut/editor tests, race/vet checks, cross-builds, and updated documentation; record native runtime gaps.


## Approved follow-up — hybrid automatic discovery

- [X] T041 Add behavioral coverage for unknown application directories, optional display names, unnamed standalone files, merged sources, exclusion/scan limits, and application disable/replace rules in internal/discovery/scan_test.go and internal/catalog/discovery_test.go.
- [X] T042 Implement default scan roots/rules and personal overrides while retaining unrelated YAML. The initial oversized base config is superseded by T048: only cfgm remains bundled.
- [X] T043 Implement cancellable, bounded recursive scanning, link-cycle detection, deterministic ownership, source labels, deduplication, and incomplete diagnostics in internal/discovery/scan.go. Keep app IDs derived from folders without implicit name/alias conversion.
- [X] T044 Integrate background snapshots, stable selection, progress, r rescan, and refresh after Ctrl+O/catalog saves through cmd/cfgm/main.go and internal/tui/scan.go; cover the supported entry point and real Unix binary.
- [X] T045 Separate native scanning/root/path behavior into internal/platform/linux/, windows/, macos/, and shared unix/; preserve GOOS constraints and keep shared feature packages free of native policy.
- [X] T046 Document automatic discovery as a main feature in docs/automatic-discovery.md, link from README.md, and reconcile specification, contracts, acceptance steps, and verification evidence.
- [X] T047 Run final Linux tests/race/vet and performance/byte-preservation checks, cross-build and compile selected test packages for macOS/Windows, and record actual outcomes in implementation-validation.md. Native runtime and human-usability checks remain tracked separately by T035.

## User correction — keep configuration simple

- [X] T048 Keep only cfgm in root config.yml, preserve automatic discovery through native/shared defaults, always scan hidden files, and fix traversal at three directory levels with no hidden/depth options. Check standalone unnamed files directly. Update behavioral coverage, native fixtures, docs and contracts; run race tests, vet and cross-builds. Obtain user confirmation before adding any configuration options or bundled entries.

## User follow-up — unused code and complexity audit

- [X] T049 Audit production callers across Linux/macOS/Windows, remove unused fields/test-only helpers and redundant parsing/scan branches without changing configuration or behavior, verify race tests/vet/native and cross-builds, and record remaining active complexity and analysis limits.

## User correction — omit system/OS configurations

- [X] T050 Restrict default scan roots to per-user application config locations on Linux/macOS/Windows. Reproduce unwanted D-Bus/system discovery with a failing fixture, retain explicit custom registrations, update discovery docs/contracts, and verify tests and supported builds. Add no configuration setting.

## Approved follow-up — two-mode regex search

- [X] T051 Replace fuzzy matching with pathname (default) and whole-file content regex search. Add behavioral tests for full paths, regex controls/errors, complete-file reads, matching-line results, cancellation and read-only behavior.
- [X] T052 Implement the reference search screen: input with Pathname/Content selector, Tab switching, result counts, results beside a live preview, content results grouped by pathname with line numbers, and whole-line selection highlighting. Keep arrows, Enter, Ctrl+E and Esc as shown; remove the old fuzzy implementation/dependency.
- [X] T053 Integrate search with discovery updates, editor return, selected-file watches and resize; cover keyboard/preview behavior through terminal tests, update docs and verify race tests/vet/platform builds. Add no configuration or extra search options; confirm any added feature/logic with the user first.
