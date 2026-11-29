# Implementation Plan — Config Manager MVP

- **Feature** `001-config-manager`
- **Working branch** `dev`
- **Date** 2026-11-29
- **Input** [Feature specification](spec.md) and [project brief](../../docs/plan.md)

## Summary

Build `cfgm`, a local Go terminal app that discovers configurations for Codex, OpenCode, Git, Fish, and Neovim, then lets users find, preview, and open those files by keyboard. Scan per-user application configuration directories asynchronously and combine unknown-file detection with an embedded declarative registry and one persistent personal config. Let users edit that catalog inside the app or with an external editor and reload saved changes through rescan and on editor return. Keep file discovery and preview read-only, use the configured external editor for edits, and refresh the selected preview when its file changes.

Group operating-system-specific implementations, tests, and fixtures under explicitly named `windows/`, `linux/`, and `macos/` folders. Put behavior shared only by Linux and macOS in `unix/`. Keep callers behind a small platform facade.

## Technical Context

| Area | Decision |
|---|---|
| Language and toolchain | Go 1.27, using stable Go 1.27.4 for the initial build and validation. |
| Primary dependencies | Bubble Tea v2, Bubbles v2, Lip Gloss v2 and fsnotify from the brief. Regex search uses Go's standard regexp package; the fuzzy dependency is removed. Use Chroma v2 for syntax lexing and `go.yaml.in/yaml/v3` for the editable catalog. Planned release pins and tradeoffs are recorded in [research](research.md). |
| Storage | One YAML catalog at the per-user platform location in the [catalog contract](contracts/catalog.md). Managed configuration files stay in their original locations. |
| Testing | Go `testing`, temporary filesystem fixtures, `go test ./...`, and `go vet ./...`. Cover behavior across the CLI startup and terminal interaction boundaries. Run [native acceptance checks](quickstart.md) on all three OSes. |
| Target | Linux, macOS, and Windows in an interactive terminal under a standard user account. |
| Platform organization | Native behavior lives in `internal/platform/windows/`, `linux/`, or `macos/`; shared Linux/macOS behavior lives in `internal/platform/unix/`. The platform facade contains shared types and orchestration plus minimal GOOS-selected adapter wiring. |
| Project type | One local CLI and terminal UI binary. |
| Performance goals | Median startup at most 1 second across 10 launches, each selected-file external update within 2 seconds, and an idle resident set at most 100 MiB after 30 seconds on the specified fixture. |
| Constraints | Finite path-based discovery, keyboard-first interaction, bounded reads for the selected preview, and direct editor handoff with no automatic rewriting of managed files. |
| Scale and scope | Only cfgm is bundled; other applications are discovered automatically or registered by the user. Validation uses five automatically discovered and 20 custom files for startup and memory. |

## Constitution Check

The initial gate passes. The planned boundaries give files, catalog persistence, and terminal state clear owners. The post-design review confirms the contracts and quickstart support the constitution checks below.

| Principle | Plan and post-design check |
|---|---|
| I. Readability First | Use named path roots, explicit catalog validation and save steps, and clear terminal messages for file and selection changes. Identify native behavior by its `windows/`, `linux/`, `macos/`, or `unix/` folder. |
| II. Maintainable Design | Keep each package tied to an MVP responsibility. Route native operations through the platform facade; platform packages must not import their callers. Share Linux/macOS rules in `unix/` when both need them. Use the existing dependency capabilities for rendering, search, watching, and highlighting. |
| III. Behavior-Based Testing | Cover discovery, catalog validation and writes, and terminal state at the lowest layer that proves each result. Exercise editor handoff, catalog persistence on relaunch, and external refresh through the CLI startup and interaction flow with real fixture files. |
| IV. Regression Verification | Add reproduction coverage for defects found during implementation. If automated reproduction is impractical, record repeatable steps and observed results before merge. |
| V. Compatibility | The repository has no shipped CLI or catalog schema. The initial contracts establish the baseline. Verify managed files stay byte-for-byte intact during read-only flows, failed editor launches, and catalog edits. |
| Engineering and review standards | Format Go sources, run tests and vet, document the implemented commands and catalog before release, and record native and acceptance results or concrete verification blockers. |

## Project Structure

### Documentation

```text
specs/001-config-manager/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
└── contracts/
    ├── catalog.md
    ├── cli.md
    └── discovery.md
```

### Source Code (planned)

```text
config.yml             # shipped discovery definitions, including platform lists
defaults.go            # embeds config.yml into the binary
go.mod
go.sum
README.md
cmd/
└── cfgm/               # portable CLI startup and entry-point tests
internal/
├── platform/           # shared facade, types, and minimal adapter selection
│   ├── select_linux.go
│   ├── select_windows.go
│   ├── select_darwin.go
│   ├── linux/          # Linux roots, catalog location, native tests/fixtures
│   ├── windows/        # AppData/Git roots, editor, native file operations/tests
│   ├── macos/         # macOS catalog location, native tests/fixtures
│   └── unix/           # shared Linux/macOS XDG, editor and permission rules
├── catalog/            # built-ins, user definitions, load and save
├── discovery/          # candidate expansion, access checks, diagnostics
├── files/              # preview, editor invocation and file change detection
└── tui/                # focus, layout, search and catalog forms
```

**Structure decision** — Put behavior tests with each owning package. Use `cmd/cfgm` for startup and integration coverage that uses the same run path as the binary. Keep terminal acquisition and operating system interactions at their package boundaries so file and catalog rules can be exercised with local fixtures.

### Platform folder rules

- All native path rules, environment conventions, fallback editors, and any OS-specific permission, link, process, or catalog-replacement operations belong in the matching platform folder. The user-approved root `config.yml` owns all declarative candidate paths and OS-specific candidate lists. Native Go packages resolve standard directory variables, home precedence, and native file/editor operations. `catalog` reads the embedded defaults and merges user registrations by ID, including replace_paths and enabled.
- `linux/` owns Linux-only behavior, `windows/` owns Windows-only behavior, and `macos/` owns macOS-only behavior. `unix/` holds rules actually shared by the two supported Unix systems. Share portable operations through Go's standard library rather than copying them into each folder.
- `cmd/cfgm`, `catalog`, `discovery`, `files`, and `tui` consume the shared `platform` facade. Keep native branches and APIs out of those packages. The only OS-specific files outside the named folders are the facade's `select_<GOOS>.go` files, which only wire the selected adapter; they contain no path, editor, or filesystem policy.
- Folder names make ownership visible but do not select files during a Go build. Use `_linux.go`, `_windows.go`, and `_darwin.go` suffixes or equivalent `//go:build` constraints for native implementations, tests, and selectors. Constrain Unix-only sources/tests with `//go:build linux || darwin`. Do not import an inactive native package. Keep leaf packages independent of the facade so selection introduces no import cycle.
- Put OS-specific tests and `testdata/` under the same named folder as their implementation. Keep portable facade/contract tests with their owning shared package. Native entry-point tests or helpers that require OS-specific setup belong in matching `windows/`, `linux/`, `macos/`, or `unix/` subfolders under `cmd/cfgm/`; exercise the supported binary entry point from those tests.
- Existing task references such as `internal/platform/paths.go` and `editor.go` describe shared facade responsibilities. Implement their native portions and native test cases in the folders above. Apply this ownership rule to discovery fixtures, access checks, editor launch, and catalog persistence throughout implementation.

**Post-design gate** — Pass: folder ownership covers all supported OSes, build selection is explicit, and shared callers retain the existing CLI, catalog, discovery, and data contracts. Validate the layout and each native build using [quickstart](quickstart.md#verify-platform-organization).

## Design and sequencing

| Stage | Work and proof |
|---|---|
| Discovery and navigation | Bootstrap the Go module, platform facade and named OS folders, build-selected adapters, and core terminal entry point. Load built-in and valid persisted catalog entries, expand the [discovery matrix](contracts/discovery.md), and show the application and file panels. Verify native root/candidate rules in their owning folders, default/override roots, permission failures, link cases, empty state, keyboard focus, and resize. Covers FR-001–006 and FR-012 for discovery and browsing. |
| Search and preview | Match full paths or whole-file contents using regex and retain file/line identity through search and layout changes. Load the selected preview on demand and highlight the selected content line. Verify regex controls/errors, full-file reads, mode switching and reset, supported formats and fallback, and read-only behavior. Covers FR-005–008 and FR-011. |
| External editor and refresh | Resolve fallback editors in the platform folders, pass the selected path as one argument, restore terminal focus when the editor returns, and watch the selected file through saves and replacements. Exercise launch failure, paths with spaces, update/replacement/removal, and unchanged bytes when nothing is saved. Covers FR-009–012. |
| Catalog updates and release checks | Add keyboard forms for catalog registration edits and confirm removal. Persist through the same YAML file used for external edits. Verify both editing routes with relaunch, invalid entries, cancellation, and save failures. Document build, test, run, editor setup, and catalog editing in the root README. Run the [acceptance targets](quickstart.md#record-the-acceptance-targets) and record results. Covers FR-003 and FR-011–013. |

## Phase outputs

- Phase 0 — [Research and decisions](research.md)
- Phase 1 — [Data model](data-model.md), [CLI contract](contracts/cli.md), [catalog contract](contracts/catalog.md), [discovery contract](contracts/discovery.md), and [quickstart](quickstart.md)

## Approved discovery configuration and shortcut follow-up

Move the source of built-in identities/candidates from Go maps to root `config.yml`, embedded with `defaults.go`. Both shipped and user records use id/name/paths, optional platform_paths, replace_paths (false by default), and enabled (true by default). Use ordinary paths and standard directory-variable names; no git_home or nvim_config placeholders. The initial exact-path matrix was subsequently extended by automatic directory scanning (see below); Windows variable fallbacks remain declared in YAML. Add Ctrl+O to initialize/open the per-user catalog in the configured editor and Ctrl+K for an independent shortcut overlay. Preserve unsaved forms and confirmation dialogs across help. The catalog form retains advanced platform lists and exposes boolean toggles.

## Executed automatic discovery extension

The approved plan replaces exact-path-only discovery with a shared cancellable scanner, catalog discovery settings, and an asynchronous TUI scan lifecycle. Registry exact paths populate the first list; unknown applications arrive in immutable scan snapshots. Naming uses directory IDs and optional configured names. Per-application disable/replacement applies after ownership resolution across sources. Platform-specific root/list/case operations stay under linux/windows/macos/unix; portable Windows path spelling is isolated under windows/pathsyntax. Root config.yml contains only cfgm; default roots are resolved by native adapters and matching rules live in shared Go code. Hidden files are always scanned. Traversal stops after three directory levels, with no depth/hidden-file settings; standalone unnamed files are checked directly. New bundled definitions or options require user confirmation. docs/automatic-discovery.md explains behavior and overrides.
