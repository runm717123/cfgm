# Implementation validation — Config Manager MVP

Validated 2026-11-29 using Go 1.27.4, linux/amd64, Linux 6.18.33.2-microsoft-standard-WSL2, uid 1000. Terminal integration used an isolated Python PTY with `TERM=xterm-256color`, 140 × 40 cells, including resize to 20 × 3. Fixtures live in temporary directories; no personal configuration was edited.

## Status

T001–T034 are complete, including the verification results/blocker record required by T034. T035 remains incomplete: this environment supplies neither native macOS/Windows runtimes nor five first-time human participants. Cross-compilation does not establish native behavioral acceptance. No first-time usability observations are claimed.

All four implementation increments are present:

- Finite discovery of five built-ins, all distinct readable candidate paths, user registrations, access diagnostics, keyboard selection, and empty-state catalog guidance.
- Fuzzy application/filename search, result ownership, resize-safe selection, control-safe highlighted previews, and selected-file 32 KiB paging.
- Direct editor invocation with preference order and terminal handoff, dismissible errors, selected-file refresh, parent/target watches, and one-second watch recovery.
- Keyboard catalog add/edit/remove, explicit save and removal confirmation, relaunch persistence, YAML record preservation, staged publication, and snapshot conflict rejection.

## Commands and outcomes

This workspace makes the default Go build-cache directory read-only. Verification used `GOCACHE=/tmp/cfgm-go-cache`; normal installations can use their default cache. Dependency download required network permission. All planned dependency pins resolved successfully.

| Check | Actual result |
|---|---|
| `gofmt -l cmd internal` | No unformatted sources |
| `go mod tidy` | Success; final module/checksum files reconciled |
| `go mod verify` | All modules verified |
| `go test ./...` / uncached `go test -count=1 ./...` | Pass on native Linux, including standard-account permissions and real binary integration |
| `go test -race -cover ./...` | Pass on Linux; no reported data races |
| `go vet ./...` | Pass on Linux |
| `git diff --check` | Pass |
| `GOOS=linux GOARCH=amd64 go build -o /tmp/cfgm-final-linux ./cmd/cfgm` | Pass |
| `GOOS=darwin GOARCH=amd64 go build -o /tmp/cfgm-final-darwin ./cmd/cfgm` | Pass; cross-build only |
| `GOOS=windows GOARCH=amd64 go build -o /tmp/cfgm-final-windows ./cmd/cfgm` | Pass; cross-build only |
| `go test -c` for each package selected by `GOOS=darwin go list ./...` | All 10 selected packages compile, including Unix binary tests; not executed |
| `go test -c` for each package selected by `GOOS=windows go list ./...` | All 9 selected packages compile, including Windows binary tests; not executed |

Package-local coverage: catalog 77.0%, discovery 85.7%, files 77.5%, Linux policy 100%, Unix policy 87.5%, TUI 27.8%, and CLI startup 45.0%. These counters do not instrument calls made by other packages' tests or the independently built binary. The low TUI counter therefore excludes the CLI interaction and PTY coverage. The specification establishes behavioral scenarios but no numerical coverage threshold. Unexecuted native branches remain explicit verification gaps.

## Platform placement review (T033)

- Native roots and candidate matrices live under `internal/platform/linux`, `darwin`, and `windows`; shared XDG rules, Unix editor fallback, permissions, and replacement live under `unix`.
- Native sources/tests use GOOS suffixes. Every Unix-only Go source/test has `//go:build linux || darwin`.
- `select_linux.go`, `select_darwin.go`, and `select_windows.go` only bind adapters. They contain no path/editor/filesystem policy.
- Shared CLI/catalog/discovery/files/TUI packages contain no runtime OS branches or native API imports. Portable regular-file, permission, and link checks use standard-library operations in `files`; no additional native access implementation was necessary.
- Leaf production packages import only shared helpers and the neutral roots type, never the facade. The facade selects native packages with one-way imports.
- Native CLI helpers and fixtures live under `cmd/cfgm/unix` and `cmd/cfgm/windows`. Generated filesystem fixtures use each owning test's temporary directory. The shared Unix PTY helper receives its catalog path from the facade and embeds no macOS/Linux catalog-selection policy.
- Windows staged publication uses native replacement with `MoveFileEx`; Unix uses a same-directory rename. The catalog stages, syncs, closes, and compares snapshots before publication.

Actual `go list -deps ./cmd/cfgm`, with each GOOS selected, includes:

```text
linux:   platform/types, platform/unix, platform/linux, platform
darwin:  platform/types, platform/unix, platform/darwin, platform
windows: platform/types, platform/windows, platform
```

Only the Linux dependency list was executed on its native OS. Darwin/Windows dependency lists describe cross-build selection; native confirmation remains pending.

## Behavioral evidence

Portable tests cover missing/invalid catalogs, custom definitions, built-in extensions, duplicate IDs, malformed records alongside valid records, document-level errors, strict string fields, snapshot conflicts, failed saves, and malformed/unrelated YAML preservation. Discovery tests check explicit candidates, per-app deduplication, multiple paths, ignored out-of-matrix files, and all five built-ins through startup. File-access tests cover regular/nonregular/missing paths and valid/broken/cyclic links. Standard-account Unix tests check permission denial, catalog modes, denied writes, and target-parent watch events. Windows symlink tests explicitly skip if the native account lacks link privileges; Windows execution was unavailable here.

The supported startup/model flow covers catalog add, edit, final-path removal, confirmed removal, cancellation, saved-state promotion, relaunch discovery, and unchanged managed bytes. Async tests reject stale preview and watch results after selection changes. YAML scalar coercion, final-path removal, and access to all diagnostics defects found during implementation have reproduction tests.

Native Linux binary tests under `cmd/cfgm/unix` use real keyboard bytes and verify:

- `/nvm` finds Neovim, Enter selects its preview, resizing to 20 × 3 shows guidance, and enlargement restores the selected preview.
- `c` → `a`, printable ID/name/path input (including shortcut characters), and Ctrl+S persist the catalog without changing managed bytes.
- A real editor executable whose path contains spaces receives a configuration path containing spaces, saves, returns terminal input, and updates the preview.
- An editor that exits without saving leaves bytes intact. A nonexistent editor produces a dismissible error and leaves bytes intact.
- External in-place write, replacement, removal, recreation, permission denial, and restoration update the selected preview. A separate test covers watch recovery when the parent directory initially does not exist.

The PTY harness waits for newly rendered text rather than unchanged title prefixes, because Bubble Tea performs incremental screen updates. Earlier harness failures caused by matching complete reused titles were corrected; the interaction scenarios pass with the corrected harness.

Windows binary tests are implemented under `cmd/cfgm/windows` and compile. They use piped keyboard input and an actual helper executable to test native editor invocation, failure, updates, replacement, and removal. Actual Windows console suspension/restoration still needs an interactive native acceptance session.

## Acceptance targets (T035)

| Criterion | Linux evidence | Outstanding work |
|---|---|---|
| SC-001: all supported fixtures discovered | Startup integration creates the selected native matrix: five applications and six files, including both Git candidates; counts match. Absolute/relative XDG rules, permission denial, and link handling have focused tests. | Repeat on native macOS/Windows, including Windows home/AppData cases. |
| SC-002: ≥80% of five first-time users finish within 60 seconds | Automated keyboard flow passes; this is not human usability evidence. | Recruit at least five first-time terminal users and record full find/preview/editor completion times. |
| SC-003: startup median ≤1 second | 10 process launches with five built-in and 20 custom files: median **0.155463 seconds**. Timing waits for the first selected preview, which follows list availability. | Repeat on native macOS/Windows. |
| SC-004: every update ≤2 seconds | Representative binary trials: write **0.014 s**, replacement **0.016 s**, removal **0.017 s**, restoration **0.016 s**. Automated trials enforce a 1.95-second bound, including permission changes. | Repeat on native macOS/Windows and record timings. |
| SC-005: byte preservation | All 25 files and the catalog match SHA-256 snapshots after 10 launches/idle browsing. Preview, search, failed/no-save editor, and catalog tests also compare managed bytes. | Repeat native platform scenarios. |
| SC-006: idle RSS ≤100 MiB | **20,488 KiB**, measured with `ps -o rss= -p PID` after 30 seconds idle on the 25-file fixture. | Repeat on native macOS/Windows. |

Recorded startup samples in seconds:

```text
0.150126 0.175457 0.163759 0.219415 0.146727
0.147954 0.143543 0.147366 0.182976 0.160799
```

These are observations from this WSL2 host, with other verification work running during measurement; they are not results for all supported systems. Reproduce with the commands in the root README and `cmd/cfgm/unix/testdata/metrics.py`. Windows performance measurements follow the PowerShell instructions in quickstart.

## Remaining native checks

On native macOS and Windows, run `go test ./...`, `go vet ./...`, `go build ./cmd/cfgm`, and `go list -deps ./cmd/cfgm`, then complete the quickstart keyboard/editor/filesystem and performance scenarios. Confirm actual Windows replacement/ACL/link behavior and interactive console handoff. Record test skips and account limitations. Complete the five-person first-time usability study. T035 stays unchecked until that evidence exists.

## Extension hooks

`.specify/extensions.yml` is absent. No before/after implementation hooks were registered; none were dispatched. Checklist markers were read without modification.

## Follow-up: h/l panel navigation

Added `l` as an alias for Tab and `h` as an alias for Shift+Tab during browsing, including wraparound. Updated both help layouts, README, and the CLI contract. Tests verify forward/backward navigation, preserved file selection in a narrow layout, existing Tab bindings, and literal h/l input in search and catalog forms. `go test ./internal/tui ./cmd/cfgm`, `go vet ./internal/tui ./cmd/cfgm`, and `git diff --check` pass on Linux with the cache override above.

## Follow-up: root discovery config, Ctrl+O, and Ctrl+K

The user approved a repository-root `config.yml` as the built-in discovery source, `replace_paths: boolean` (false extends defaults), `enabled`, Ctrl+O to initialize/open the per-user catalog, and Ctrl+K to list shortcuts. T036–T040 implement and verify this scope. T035's native acceptance/usability gaps remain open.

### Result and compatibility

- Root `config.yml` now owns all shipped IDs, display names, ordered candidate templates, and platform-specific lists. `defaults.go` embeds that exact file. Production candidate maps/wrappers were removed; adding a declarative definition no longer requires a Go registry edit.
- The same record shape supports common paths and `platform_paths` for `linux`, `macos`, and `windows`. These are public configuration names; Go's native macOS sources still use the required `darwin` folder/GOOS suffix. A platform-only user entry has no path effect on other systems.
- Only standard directory variables are exposed: HOME, XDG_CONFIG_HOME, USERPROFILE, APPDATA, LOCALAPPDATA. No application-specific aliases were added. The Windows fallback choices are visible in the YAML using documented `${NAME:-fallback}` expressions. Native Go packages still own environment/home validation, editor fallback, permissions, and replacement. Windows' canonical YAML Git directory spelling is `git`, equivalent to `Git` on standard case-insensitive Windows filesystems; the native test compares that path accordingly.
- Existing catalogs extend built-in paths by default. `replace_paths: true` replaces the selected candidates. `enabled: false` disables discovery; a built-in can use `enabled: true` without paths to restore its defaults. Disabled shipped definitions can also be enabled by a user entry. No managed files are removed or rewritten.
- Boolean options must be actual YAML booleans. Unknown application fields, unsupported variables, malformed templates, and invalid path lists produce entry diagnostics. Saving unrelated entries retains malformed YAML records. Literal dollar signs in ordinary filenames remain supported. Platform-specific lists may contain paths written for other supported systems without causing host-path validation errors; selected paths still undergo native validation.
- Catalog drafts retain discovery options and advanced platform lists; Ctrl+R toggles replacement and Ctrl+D toggles enablement. The configured built-in choices in the form come from the embedded catalog.
- Ctrl+O creates a commented empty starter catalog using exclusive creation only if absent, then hands the original absolute path to the configured editor. It opens existing malformed YAML for repair without rewriting it first. Initialization/editor failures produce dismissible errors. On return, the catalog document and save snapshot reload; discovery changes still require relaunch. Active drafts must be saved/cancelled before external catalog editing.
- Ctrl+K is an independent, scrollable help state. It works over search, forms, and confirmations without modifying them. Help keys cannot confirm an underlying removal. Startup and empty-state help show the new shortcuts.

### Verification

Using `GOCACHE=/tmp/cfgm-go-cache` on the same native Linux/WSL2 account:

- `go test ./...`, `go test -race ./...`, and `go vet ./...`: pass.
- Focused catalog tests: default append versus replacement, disabling/re-enabling, embedded config validation, native template/fallback selection, platform-only overrides, strict booleans/unknown fields, foreign-platform path syntax, and round-trip metadata preservation pass.
- Template tests cover nested fallback, unused fallback with unset variables, malformed/unknown variables, home paths, and literal dollar filenames.
- Startup/model tests cover empty-state catalog initialization, exact editor argument, snapshot reload, failed creation with preserved bytes, draft option preservation, help scrolling, and restoration of an underlying confirmation/draft.
- Native Linux binary PTY tests pass for new/existing catalog opening and shortcut help, catalog editor failure, and all prior browse/search/resize/editor/watch scenarios. Before handing an existing file to the editor, a helper snapshots its bytes and verifies they are unchanged. Missing catalogs contain the commented starter. The helper verifies the original path (including spaces) and writes valid YAML; discovery-managed fixture bytes remain unchanged. The child runs from its fixture home, proving the binary does not depend on the repository's working directory/config file.
- Linux, macOS, and Windows amd64 builds pass. `go test -c` succeeds for every package selected by cross-platform `go list ./...`: 11 packages on macOS, 10 on Windows. These commands compile but do not execute native behavior. Windows has an additional binary-level Ctrl+O/Ctrl+K test and helper; it compiles but was not run here.
- `go mod tidy`, `go mod verify`, `gofmt`, and `git diff --check`: pass. No new external dependency was introduced.

The updated binary's five-built-in/20-custom-file measurement recorded startup samples (seconds):

```text
0.213692 0.149122 0.159391 0.150414 0.152482
0.149701 0.146019 0.157698 0.152850 0.151209
```

Median startup was **0.151845 seconds**; RSS after 30 seconds idle was **20,264 KiB**. All 25 managed fixture files and the catalog matched their before/after byte hashes. These are native Linux/WSL2 observations, not native macOS/Windows performance claims. The approved README, contracts, plan, data model, specification follow-up, quickstart, and task list were updated together. Native macOS/Windows runtime acceptance and five-person usability testing remain unavailable in this environment.
