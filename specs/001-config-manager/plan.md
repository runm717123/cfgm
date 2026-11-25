# Implementation Plan — Config Manager MVP

- **Feature** `001-config-manager`
- **Working branch** `dev`
- **Date** 2026-11-26
- **Input** [Feature specification](spec.md) and [project brief](../../docs/plan.md)

## Summary

Build `cfgm`, a local Go terminal app that discovers configurations for Codex, OpenCode, Git, Fish, and Neovim, then lets users find, preview, and open those files by keyboard. Merge a finite built-in discovery catalog with one persistent user catalog. Let users edit that catalog inside the app or with an external editor and load saved changes on relaunch. Keep file discovery and preview read-only, use the configured external editor for edits, and refresh the selected preview when its file changes.

## Technical Context

| Area | Decision |
|---|---|
| Language and toolchain | Go 1.27, using stable Go 1.27.4 for the initial build and validation. |
| Primary dependencies | Bubble Tea v2, Bubbles v2, Lip Gloss v2, fsnotify, and sahilm/fuzzy from the brief. Use Chroma v2 for syntax lexing and `go.yaml.in/yaml/v3` for the editable catalog. Planned release pins and tradeoffs are recorded in [research](research.md). |
| Storage | One YAML catalog at the per-user platform location in the [catalog contract](contracts/catalog.md). Managed configuration files stay in their original locations. |
| Testing | Go `testing`, temporary filesystem fixtures, `go test ./...`, and `go vet ./...`. Cover behavior across the CLI startup and terminal interaction boundaries. Run [native acceptance checks](quickstart.md) on all three OSes. |
| Target | Linux, macOS, and Windows in an interactive terminal under a standard user account. |
| Project type | One local CLI and terminal UI binary. |
| Performance goals | Median startup at most 1 second across 10 launches, each selected-file external update within 2 seconds, and an idle resident set at most 100 MiB after 30 seconds on the specified fixture. |
| Constraints | Finite path-based discovery, keyboard-first interaction, bounded reads for the selected preview, and direct editor handoff with no automatic rewriting of managed files. |
| Scale and scope | Five built-in applications with multiple candidate files and user additions. Validation uses five built-in and 20 custom files for startup and memory. |

## Constitution Check

The initial gate passes. The planned boundaries give files, catalog persistence, and terminal state clear owners. The post-design review confirms the contracts and quickstart support the constitution checks below.

| Principle | Plan and post-design check |
|---|---|
| I. Readability First | Use named path roots, explicit catalog validation and save steps, and clear terminal messages for file and selection changes. |
| II. Maintainable Design | Keep each package tied to an MVP responsibility. Use the existing dependency capabilities for rendering, search, watching, and highlighting. |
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
go.mod
go.sum
README.md
cmd/
└── cfgm/                # CLI startup and entry-point tests
internal/
├── platform/           # home, XDG, AppData, fallback editor
├── catalog/            # built-ins, user definitions, load and save
├── discovery/          # candidate expansion, access checks, diagnostics
├── files/              # preview, editor invocation and file change detection
└── tui/                # focus, layout, search and catalog forms
```

**Structure decision** — Put behavior tests with each owning package. Use `cmd/cfgm` for startup and integration coverage that uses the same run path as the binary. Keep terminal acquisition and operating system interactions at their package boundaries so file and catalog rules can be exercised with local fixtures.

## Design and sequencing

| Stage | Work and proof |
|---|---|
| Discovery and navigation | Bootstrap the Go module and core terminal entry point. Load built-in and valid persisted catalog entries, expand the [discovery matrix](contracts/discovery.md), and show the application and file panels. Verify default/override roots, permission failures, link cases, empty state, keyboard focus, and resize. Covers FR-001–006 and FR-012 for discovery and browsing. |
| Search and preview | Match names and filenames across the discovered list and retain file identity through search and layout changes. Load and style the selected preview on demand. Verify non-contiguous match and reset, supported formats and fallback, and read-only behavior. Covers FR-005–008 and FR-011. |
| External editor and refresh | Pass the selected path as one argument, restore terminal focus when the editor returns, and watch the selected file through saves and replacements. Exercise launch failure, paths with spaces, update/replacement/removal, and unchanged bytes when nothing is saved. Covers FR-009–012. |
| Catalog updates and release checks | Add keyboard forms for catalog registration edits and confirm removal. Persist through the same YAML file used for external edits. Verify both editing routes with relaunch, invalid entries, cancellation, and save failures. Document build, test, run, editor setup, and catalog editing in the root README. Run the [acceptance targets](quickstart.md#record-the-acceptance-targets) and record results. Covers FR-003 and FR-011–013. |

## Phase outputs

- Phase 0 — [Research and decisions](research.md)
- Phase 1 — [Data model](data-model.md), [CLI contract](contracts/cli.md), [catalog contract](contracts/catalog.md), [discovery contract](contracts/discovery.md), and [quickstart](quickstart.md)
