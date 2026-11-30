> The latest **Two-mode regex search** section records the current implementation. Earlier measurements and descriptions below are historical evidence for the preceding increments.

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

## Hybrid automatic discovery — 2026-11-29

T041–T047 implement hybrid discovery. The oversized registry/settings described in this historical section were subsequently removed or simplified in T048 below. `docs/automatic-discovery.md` explains the feature and is linked prominently from README. T035 remains open for native macOS/Windows acceptance and the human usability study.

### Implemented behavior

- Root `config.yml` embeds standard scan roots, native platform lists, matching filters, exclusions, link policy, depth/entry limits, and **30 application definitions**. Added registry paths cite primary project documentation in YAML comments. Definitions supplement scanning; unknown applications require no registry entry or Go change.
- Background scanning finds unregistered application directories and matching standalone files. Folder spelling supplies the ID and default label; `nvim` stays `nvim`. Optional configured names override labels. `.neovimconfig` remains under Unnamed configurations until an explicit registration assigns it. Older `neovim` user IDs stay separate; migration guidance explains the shipped ID change.
- Explicit personal paths take ownership before shipped paths; configured directory scopes take priority before inferred folder IDs. Source labels remain separate from availability, and duplicate candidate paths merge within each application. Disabled/replaced applications cannot be recreated by scanning.
- Personal discovery lists extend defaults unless their corresponding replacement boolean is set. Scalars override defaults. Discovery-only documents are supported, and catalog saves preserve discovery settings and unrelated/malformed records. Invalid discovery settings fall back to base settings while valid application entries remain usable.
- The scanner batches directory reads, limits depth and entries per root, checks cancellation between I/O operations, detects linked-directory cycles, and applies exclusions to candidate and resolved target directories. Missing roots are skipped; inaccessible/truncated/cancelled scans are reported as incomplete. Explicit file registrations remain usable inside excluded scan directories. Diagnostic output is bounded with an omitted count.
- TUI updates coalesce immutable snapshots and reject stale scan generations. Selection and search-result identity survive partial updates. `r`, in-app catalog saves, and Ctrl+O return reload settings and start a scan. Selected-file watching continues independently.
- Native behavior lives under `internal/platform/linux/`, `windows/`, `macos/`, and shared `unix/`; macOS sources retain `_darwin.go` build suffixes. Portable Windows pathname grammar is isolated under `windows/pathsyntax/`. Shared scanner/catalog/TUI packages have no native runtime policy branches. Binary plist previews show an explicit text-preview-unavailable message.

### Verification

All commands used `GOCACHE=/tmp/cfgm-go-cache` on this Linux/WSL2 host. No external dependencies were added.

| Check | Actual result |
|---|---|
| `go test -race -count=1 ./...` | Pass, including real Unix binary terminal/editor/watch tests and the new discovery/rescan scenario; no races reported |
| `go vet ./...` | Pass |
| `go mod tidy` / `go mod verify` | Success; all modules verified |
| `gofmt -l cmd internal` | No unformatted files |
| `git diff --check` | Pass |
| Linux amd64 build to `/tmp/cfgm-discovery-linux` | Pass |
| macOS amd64 build to `/tmp/cfgm-discovery-darwin` | Pass; cross-build only |
| Windows amd64 build to `/tmp/cfgm-discovery-windows` | Pass; cross-build only |
| `GOOS=darwin go test -c` for every selected package | All 12 packages compile; native behavior not executed |
| `GOOS=windows go test -c` for every selected package | All 11 packages compile; native behavior not executed |

Focused behavioral coverage includes unknown apps, unnamed standalone files, nvim ID/name fallback, Unicode IDs, custom ownership, exclusions, overlapping roots, depth/entry truncation, cancellation, valid directory links, cycles, access denial, discovery-only YAML round trips, malformed-setting fallback, stable partial selection, and restart/stale-generation handling. The supported startup fixture checks every selected path from all 30 built-in definitions. The real Unix binary scenario finds an unregistered app, creates another application after launch, presses `r`, selects it through search, and checks that the standalone file is unnamed. Existing editor/save/help/preview/permissions behavior remains covered.

Dependency selection includes `platform/linux` + `platform/unix` on Linux, `platform/macos` + `platform/unix` on macOS, and `platform/windows` on Windows. The portable `windows/pathsyntax` grammar package also compiles on each target and imports no native APIs. Native executable tests remain in matching CLI platform folders.

### Performance and byte preservation

Ran `python3 cmd/cfgm/unix/testdata/metrics.py /tmp/cfgm-discovery-linux .config/cfgm/config.yml` with the existing five-built-in/20-custom-file home fixture, the expanded embedded defaults, and default system-directory scanning enabled. The measurement waits for a selected preview after list availability; it does not claim complete-scan latency or a discovery coverage percentage.

```text
Startup seconds: 0.193260 0.171728 0.189269 0.159465 0.192985
                 0.166239 0.150686 0.160817 0.160365 0.193541
Median:          0.168983 seconds
Idle RSS:        22,476 KiB after 30 seconds
Byte comparison: all 25 managed fixture files and the catalog unchanged
```

These observations satisfy the startup and memory targets on this host. They do not establish native macOS/Windows performance or universal configuration detection. Native runtime acceptance and five-person usability evidence remain unavailable and tracked by T035. `.specify/extensions.yml` is absent, so no implementation hooks were registered or dispatched. The requirements checklist was read without modification: 16 total, 16 checked, 0 unchecked (PASS).

## Configuration simplification — 2026-11-29

T048 implements the user's correction. Root config.yml now contains only the cfgm application and its platform-specific file locations. Default directory resolution lives in the native platform folders; shared matching/exclusion defaults live in internal/catalog/discovery.go. Automatic discovery still finds unregistered applications without YAML entries.

Hidden home files and directories are always scanned. Recursive traversal stops at three directory levels below each scan root; standalone unnamed files are inspected directly. max_depth, scan_home_hidden_files, and scan_home_hidden_directories are removed from the supported schema. Existing personal documents using those keys must remove them; an invalid discovery section produces diagnostics and falls back to default scanning while valid application entries remain usable. New configuration options or bundled entries require user confirmation.

Behavioral checks cover detection with no settings, hidden files/directories, files at the third level, skipping a fourth level with a diagnostic, removed-setting rejection, and a base file containing only cfgm. CLI and native terminal fixtures now find/select automatically discovered files instead of depending on removed registrations. README, discovery documentation, specification and contracts reflect this behavior.

Validation on Linux/WSL2 with GOCACHE=/tmp/cfgm-go-cache:

- go test -race -count=1 ./...: pass, including the real Unix binary discovery, keyboard, editor, catalog and watch scenarios; no races reported.
- go vet ./...: pass.
- Linux build /tmp/cfgm-simplified-linux: pass.
- macOS amd64 cross-build /tmp/cfgm-simplified-macos: pass.
- Windows amd64 cross-build /tmp/cfgm-simplified-windows.exe: pass.
- Test compilation for all selected macOS packages (12) and Windows packages (11): pass; tests were not executed on those platforms.
- gofmt, git diff --check, and local README/discovery-document links: pass.

Native macOS/Windows runtime and human-usability acceptance remain outstanding under T035. Earlier performance figures are historical and were not remeasured for this correction.

## Unused code and complexity audit — 2026-11-29

T049 audits production callers and removes clear leftovers without changing the configuration schema or app behavior. The cleanup removes a net **52 lines of production Go code** relative to the preceding implementation:

- Remove duplicate search query state, unused discovered-file target/status snapshots, and unused preview binary/error fields. Access inspection, preview statuses, binary messages, and selected-file watches remain operational.
- Return the chosen editor executable directly; remove the wrapper carrying an unused preference source. Editor precedence and argument handling remain covered through startup and native binary tests.
- Remove the Builtins helper used only by tests; those tests now use the same Document.Definitions call as startup. Use WaitForScan directly in the terminal lifecycle rather than retaining an extra forwarding method.
- Remove the unused base-configuration wrapper/global, the discovery YAML marshal/decode round trip, a string-based field lookup helper, and a single-use settings-merge closure. Strict YAML validation remains in place.
- Remove duplicated application-policy checks, a redundant custom-path map, and an unreachable selection fallback. Disabled/replaced application rules and selection stability remain covered.

Audit checks:

- Typed reference analysis for Linux, macOS and Windows checks package functions and field reads. Remaining flagged fingerprint fields are used together by the watcher's whole-struct equality comparison; deleting them would break change detection. Dynamic terminal lifecycle methods were reviewed through their interface calls.
- The cached golang.org/x/tools v0.35.0 deadcode analyzer reports no unreachable application functions for macOS/Windows after cleanup. Its Linux SSA pass crashes with an unexpected ast.KeyValueExpr, so Linux conclusions also rely on typed references, manual caller tracing, and runtime tests. The temporary tool build omits telemetry startup and uses cached dependencies; no analyzer code or dependencies were added to the repository.
- go test -race -count=1 ./... and go vet ./... pass, including real Unix binary discovery, rescan, search, editor, watch, config and help scenarios.
- Linux/macOS/Windows amd64 builds pass. Test compilation for every selected macOS/Windows package passes. Native macOS/Windows runtime acceptance remains open under T035.
- gofmt and git diff --check pass.

No further unused production code was found in this audit. This is not a claim that the design is minimal: **14 optional discovery settings remain active** in internal/catalog/discovery.go. Their parser/merge code executes when supplied by a personal config; a small bundled config.yml does not remove that supported configuration complexity. This audit preserves those working settings and adds no new options. The removed hidden-file/depth options remain unsupported.

More than half the changed files are tests/fixtures or documentation/specifications. Native files also account for the requested macOS folder move and platform-specific directory handling. The existing user-owned docs/why.md was not edited.

## Per-user application discovery scope — 2026-11-29

T050 removes machine-wide locations from default automatic discovery. Linux scans XDG_CONFIG_HOME, Windows scans APPDATA/LOCALAPPDATA/XDG_CONFIG_HOME, and macOS scans user-home Application Support/Preferences plus XDG_CONFIG_HOME. The existing home hidden-file/directory scan and fixed three-level traversal are preserved. Default scans no longer add /etc, shared XDG_CONFIG_DIRS, PROGRAMDATA, or global /Library directories. No configuration key, app registry entry, or application-name classifier was added.

The native root lists caused the excess results. Before the fix, the focused regression command failed with a system D-Bus file from a fixture XDG_CONFIG_DIRS directory, /etc in the resolved scan roots, and /etc/PackageKit/PackageKit.conf appearing in the startup fixture. After changing the three native root lists, the same command passes:

`GOCACHE=/tmp/cfgm-go-cache go test ./internal/platform/linux ./cmd/cfgm -run 'TestAdditionalConfigurationDirectories|TestAutomaticDiscoverySkipsSystemConfiguration|TestStartupScansUnknownAppsWithCorrectNaming' -count=1`

The regression verifies that a per-user app config remains discoverable and a shared D-Bus config stays absent. It also verifies that deliberate file registration outside the default locations still works. Native macOS/Windows root tests constrain their defaults to per-user directories. Existing explicit custom scan rules remain intentional choices; per-user scanning does not claim to determine every program's purpose from its filename.

Validation with GOCACHE=/tmp/cfgm-go-cache:

- go test -race -count=1 ./...: pass, including real Unix binary discovery/rescan/editor/watch/config/help tests.
- go vet ./...: pass.
- Linux build /tmp/cfgm-app-scope-linux: pass.
- macOS/Windows amd64 cross-builds /tmp/cfgm-app-scope-darwin and /tmp/cfgm-app-scope-windows.exe: pass.
- Test compilation for every selected macOS/Windows package: pass. Native runtime acceptance remains open under T035.
- gofmt, git diff --check, and local README/discovery-document links: pass.

README, automatic-discovery.md, discovery contract, specification, plan, data model and acceptance guidance now describe the per-user defaults. config.yml still contains only cfgm; no personal configuration or user-owned docs/why.md was edited.

## Two-mode regex search — 2026-11-29

T051–T053 replace fuzzy search with the two approved modes and reference UI. Pathname is the default and matches complete original/home-abbreviated paths, not application display names. Tab switches to full file-content regex search while retaining the query. Regex syntax supplies case and word controls; matching is case-sensitive by default. The sahilm/fuzzy dependency and its now-unused test dependency are removed; no dependency, configuration key, or additional mode is added.

The Global Search screen includes the shared input and mode selector, counts, Results/Preview panes, and the reference shortcuts. Pathname results are paths. Content results are grouped by path with line numbers, deduplicating repeated occurrences on a line. A multiline regex is represented by its starting line. The selected result drives the adjacent preview; full selected rows/lines are highlighted without substring highlighting. Enter returns to browsing with that file selected; Ctrl+E edits the search result through the existing editor handoff; Esc restores browser selection. Narrow views can stack panes, and the usable 28x10 layout stays within its bounds.

Content matching reads each entire discovered file with cancellation checks between chunks; there is no preview-page or Scanner line-length cutoff. It retains result lines, and the selected preview retains a line window. Changing query/mode, leaving search, or closing cancels obsolete work; generations reject late search/preview results. Discovery batches refresh current results without changing the query or result identity. Editor return and selected-file changes refresh matches/preview. Regex errors appear inline; file read failures preserve other results and report the problem. Binary property lists retain their existing unavailable-text policy.

Behavioral evidence:

- File tests cover matches beyond 32 KiB, 100,000-character lines, regex word/case controls, line numbers and one result per matching line, cancellation, missing files, binary plists and byte preservation.
- Terminal model tests cover pathname-only matching, full and home-abbreviated paths, invalid regexes, exactly two modes, query preservation, live preview/selection, editor target ownership, Escape, stale requests, discovery updates, resize limits, full-row highlight coverage, and valid matches despite a missing file.
- The real Unix binary test switches modes, finds three matching lines in two files, updates the preview on selection, observes an external selected-file change, edits the selected search result with Ctrl+E, finds a match at line 5002 with preceding preview context, and displays an invalid-regex error. Existing browse/editor/watch/config/help tests continue to pass.
- Rendered ANSI model frames at 84x22 were visually inspected against both supplied references. Review artifacts are /tmp/cfgm-search-review/pathname.png and content.png (rendered model frames, not native macOS/Windows screenshots). The temporary capture test was removed.

Verification used GOCACHE=/tmp/cfgm-go-cache:

- go test -race -count=1 ./...: pass; all Linux/Unix test packages pass, including real binary keyboard/editor/watch scenarios, with no races reported.
- go vet ./... and go mod verify: pass. go mod tidy removes the fuzzy module; no dependency was added.
- Linux build /tmp/cfgm-regex-search-linux: pass.
- Existing workspace ./cfgm binary rebuilt successfully for direct use after restarting the app.
- macOS/Windows amd64 cross-builds /tmp/cfgm-regex-search-darwin and /tmp/cfgm-regex-search-windows.exe: pass.
- Test compilation for every selected macOS/Windows package: pass. Native runtime and first-time human usability acceptance remain under T035.
- gofmt, git diff --check, and local README/discovery-document links: pass.

README, specification, plan, research decisions, CLI contract, data model and acceptance guidance describe the replacement. The requirements checklist remains unchanged at 16/16 checked. No implementation extension hooks exist. User-owned docs/why.md and config.yml were not changed.

## Browse UI refresh — 2026-12-01

The browse screen follows the supplied design with a `Config Manager (cfgm)` title, build version, selected path at the upper right, numbered panel borders, application file counts, filename/source/path rows, a wider numbered preview, line-range status, and a shortcut bar. Header paths abbreviate the home directory and shorten from the left to retain filenames. Preview line numbers and totals refer to the current bounded page, with page/more indicators for paged content. Narrow terminals retain a single focused panel.

Behavior tests cover header updates on keyboard selection, long paths, wrapped preview scrolling, missing-file status, and empty/populated layouts at widths 28–140 and heights 10–40 across all three focus positions. A rendered 140×30 model frame was inspected against the reference.

Validation with Go 1.27.4 on Linux AMD64 and `GOCACHE=/tmp/cfgm-go-cache`: `go test -count=1 ./...` passed, including Unix terminal interaction tests; `go vet ./...`, `gofmt`, and `git diff --check` passed. The workspace `./cfgm` binary was rebuilt and reports `cfgm dev` with `--version`.

### Background color correction — 2026-12-01

Nested foreground styles emitted ANSI resets that cleared surrounding background colors, leaving terminal-default black patches after file paths and source labels. Browse rendering now restores the surrounding foreground/background after nested resets at the row, panel, and screen boundaries. Selected rows retain their focus-dependent highlight.

`TestBrowseFileRowsKeepPanelBackground` decodes the rendered ANSI frame into terminal cells and checks every file-panel body cell with application/file focus. Before the fix it failed on a path row with a default background; after the fix it passes. `GOCACHE=/tmp/cfgm-go-cache go test -count=1 ./...`, `go vet ./...`, and `git diff --check` pass. The workspace `./cfgm` binary was rebuilt successfully.

The highlighted preview exposed a second reset spelling: Chroma emits `ESC[0m`, while Lip Gloss emits `ESC[m`. Rendering now normalizes both before restoring surrounding colors. `TestHighlightedPreviewKeepsPanelBackground` loads real Git, JSON, TOML, Fish, and Lua files through the preview command and checks all rendered preview-body backgrounds, including a wrapped Git value. All five fixtures failed before this correction and pass afterward. The full uncached suite, `go vet ./...`, formatting, and diff checks pass; `./cfgm` was rebuilt again.

## Shared screen theme and shortcuts dialog — 2026-12-01

Ctrl+K now opens a centered, rounded shortcuts dialog matching the supplied reference: grouped navigation/actions/general shortcuts, shaded key badges, right-aligned descriptions, section dividers, and a persistent close/scroll hint. The complete search/catalog/input shortcut reference remains available by scrolling. Help preserves the underlying search, draft, or pending confirmation.

The existing browse palette now has a shared owner and also styles search, empty/populated catalog lists, add/edit forms and their inputs, diagnostics, confirmations, editor/save messages, opening/saving states, and resize guidance. Search borders and gaps have explicit backgrounds. Dialog text wraps to the card width, and scrolling can reach the final wrapped line. Tiny-terminal guidance is rendered before building screens that need a usable width.

Automated checks cover screen dimensions and painted terminal-cell backgrounds at 28×10, 35×12, 60×24, 100×30, and 140×40; help grouping/centering; long diagnostic scrolling; newly added focused paths; and tiny terminals with help open. Existing keyboard/state-preservation and real Unix terminal scenarios pass. Rendered model frames for shortcuts, the catalog, and an edit form were visually inspected at 100×30; review captures are under `/tmp/cfgm-theme-review/` and are model renders, not native screenshots.

Validation with Go 1.27.4 on Linux AMD64 and `GOCACHE=/tmp/cfgm-go-cache`: `go test -count=1 ./...`, `go vet ./...`, formatting, and `git diff --check` passed. The workspace `./cfgm` binary was rebuilt and reports `cfgm dev`.

Manual checks for the updated screens:

- Shortcuts: Ctrl+K from browsing, search, a form, and a confirmation; scroll with j/k, PgUp/PgDn, Home/End; close with Esc or Ctrl+K and check the underlying state.
- Search: /, then Tab for Pathname/Content; check results, preview, empty matches, and an invalid regex such as `[`. Esc returns.
- Catalog list: c; check both an empty catalog and saved registrations, including the selected row.
- Add/edit registration: c then a/e; move through fields and add paths with Ctrl+N. Check focus, horizontal input scrolling, option toggles, save, and cancel.
- Confirmations: d on a saved registration, or remove a saved path and press Ctrl+S. Check y/Enter/Esc behavior using disposable registrations.
- Scan diagnostics: ?; check empty diagnostics and a long message, including scrolling to its end.
- Error/success dialogs: invalid registration save, successful registration save, or an unavailable editor. Check text and dismissal.
- Loading dialogs: open settings with Ctrl+O or save a registration; these may be brief.
- Resize guidance: shrink below 28×10 and restore; also check narrow layouts while help or a form is open.

### q dismisses dialogs — 2026-12-01

q now matches Esc in shortcut/message dialogs, confirmations, and the catalog list. A dialog above a text input consumes q and closes only that dialog; search and registration fields continue to accept q as text. Browsing retains q to quit. Shortcut hints, README, and the terminal contract describe the distinction.

Regression coverage checks layered help/confirmation/draft preservation, cancellation without executing the confirmation, return from the catalog, browsing quit, and q input in search plus ID/name/path fields. Validation: `GOCACHE=/tmp/cfgm-go-cache go test -count=1 ./...`, `go vet ./...`, formatting, and `git diff --check` passed. The workspace `./cfgm` executable was rebuilt for manual testing.

## Numbered panel focus and shortcut audit — 2026-12-01

While browsing, 1 focuses Applications, 2 Files, and 3 Preview. Repeated presses keep the same focus without resetting the selected file or preview position. The narrow layout displays the requested panel. Search/form inputs keep digits as text, and overlays, catalog lists, and busy states consume them without changing the underlying browse focus. The footer, shortcut dialog, README, and terminal contract include direct panel access.

The displayed shortcut list and screen hints were audited against the application handlers and the pinned textinput implementation. Model tests exercise all 49 advertised text-editing key/context combinations, help scrolling in both directions and by page/Home/End, preview paging and its boundaries, catalog field navigation and built-in/custom selection, and direct panel focus from every initial focus. Existing tests cover search modes/results/editor handoff, catalog persistence, confirmations, q/Esc behavior, discovery/rescan, and Ctrl+O/Ctrl+K access. The real Unix browse scenario now resizes to 60 columns and sends 1, 3, and 2, verifying the corresponding panel titles appear.

The Ctrl+V clipboard command returned `exit status 1` in this environment. Its unconditional paste hint was removed; clipboard behavior was left unchanged. This is an environment-specific failure, not evidence that every clipboard provider fails. The temporary clipboard probe was removed after recording the result. No other existing shortcut implementation was repaired, and no additional failing advertised binding was found in the handler audit.

Validation with Go 1.27.4 on Linux AMD64 and `GOCACHE=/tmp/cfgm-go-cache`: `go test -count=1 ./...`, `go vet ./...`, formatting, and `git diff --check` passed. The workspace `./cfgm` executable was rebuilt and reports `cfgm dev`. For manual acceptance, press 1/2/3 repeatedly in wide/narrow browsing, type 123 in search/form inputs, and inspect Ctrl+K for the new focus shortcuts and absence of the Ctrl+V hint.
