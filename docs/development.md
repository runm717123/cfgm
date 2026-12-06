# Development reference

Read the sections relevant to your task before changing implementation. Start with
[AGENTS.md](../AGENTS.md) for project scope, collaboration, and required checks.
Commands below run from the repository root.

## Build and run

Use the Go version declared in [go.mod](../go.mod). From the repository root:

```sh
go build -o cfgm ./cmd/cfgm
./cfgm --version
./cfgm
```

An ordinary source build reports `cfgm dev`. Release builds inject the Git tag into `main.version` through linker flags. `--version` prints and exits without starting the TUI or loading configuration. Normal execution requires an interactive terminal and a regular user account.

Python 3 enables the Unix terminal-integration tests and measurement helper. It is not an application dependency. Linux packaging additionally requires Bash, GNU tar, gzip, and sha256sum.

## Validation details

The suite includes catalog persistence, discovery, previews, search, editor handoff, filesystem watching, and real Unix terminal scenarios. The release tests require exactly one Linux AMD64 archive and its checksum file, inspect the static ELF executable and archive contents, verify the checksum, reject invalid version tags and existing output directories, and run the binary by command name through `PATH` on an AMD64 host. Install Python 3 to exercise the PTY scenarios; tests skip those scenarios when it is unavailable.

## Security review

GitHub sends signed pull request events to the maintainer host when a PR is
opened, reopened, updated with commits, marked ready, or retargeted. The host
queues non-draft PRs from branches in this repository targeting `master` and
posts one advisory review per base/head revision. Hermes uses the maintainer's
existing ChatGPT/Codex sign-in; GitHub Actions does not need an OpenAI API key.
The reviewer reads the [security policy](SECURITY.md) from the PR's base revision
and inspects the diff as text, without checking out or running PR code. It does
not approve or block merges. Supported findings appear as inline comments on
changed lines, with an explanation and a suggested fix. The reviewer uses fixed
comment text rather than publishing raw model output or credential values. The
review flags findings that need maintainer follow-up when they cannot be safely
posted inline. Binary, large, or unavailable diffs need manual review.

To preview a review without posting, run `python3 scripts/security_review.py
--pr 123`. For automation, install trusted copies of `security_webhook.py` and
`security_review.py` together outside the checkout. Run the receiver with
`--secret-file` pointing to a private file containing the same webhook secret
configured on GitHub. Publish only the receiver's loopback port through the
tunnel and configure GitHub to send JSON pull request events to `/github`.
The host needs Python 3, an authenticated maintainer `gh` session, and Hermes.
Update the installed copies deliberately; never run code supplied by a PR.

On the current maintainer host, view details with
`journalctl --user -u cfgm-security-webhook.service`. Redeliver failed events
from GitHub if the host was offline, or run the trusted reviewer manually with
`--publish --pr 123` if the host accepted the event but the review failed.
Run the Python tests with `python3 -B -m unittest discover -s scripts`.
Set `CFGM_TEST_HERMES=1` to also check the installed Hermes CLI and subscription
with a harmless text diff, without posting to GitHub.

## Source ownership

| Location | Responsibility |
|---|---|
| [cmd/cfgm](../cmd/cfgm) | CLI startup, version reporting, and application integration tests |
| [internal/catalog](../internal/catalog) | Definition loading, personal settings, discovery defaults, validation, and catalog saves |
| [internal/discovery](../internal/discovery) | Candidate merging, directory scans, ownership, and progress updates |
| [internal/files](../internal/files) | File access, preview reads, content search, editor handoff, and watches |
| [internal/environment](../internal/environment) | Session state, persistent user variables, and literal Bash/Zsh/Fish shell integration |
| [internal/tui](../internal/tui) | Models, views, keyboard flows, and asynchronous UI updates |
| [internal/platform](../internal/platform) | Platform facade and native adapters |
| [config.yml](../config.yml), [defaults.go](../defaults.go) | Bundled cfgm definition and its build-time embedding |
| [scripts/release.sh](../scripts/release.sh), [scripts/release_test.go](../scripts/release_test.go) | Linux packaging and archive/install verification |
| [.github/workflows/release.yml](../.github/workflows/release.yml) | Version-tag release pipeline |

## Platform boundaries

Native implementations and fixtures belong in `internal/platform/linux/`, `windows/`, `macos/`, or shared `unix/`. The facade's `select_<GOOS>.go` files only select adapters; keep native filesystem, path, and editor policies in those adapters.

macOS source files use Go's `_darwin.go` suffix inside the `macos/` directory. Portable Windows pathname grammar lives in `internal/platform/windows/pathsyntax/` and imports no native APIs. Shared catalog, discovery, and TUI code stays independent of runtime OS branches. Native CLI fixtures live under `cmd/cfgm/unix/` and `cmd/cfgm/windows/`.

For deferred platform work, preserve these existing locations and defaults: macOS stores personal settings at `~/Library/Application Support/cfgm/config.yml` and uses `vi` as the editor fallback; Windows uses `${APPDATA}/cfgm/config.yml` and `notepad.exe`. Windows source builds use `go build -o cfgm.exe ./cmd/cfgm`. Consult the native adapters and catalog types for platform-specific configuration keys. These implementation details are not release-readiness claims.

## Discovery and configuration ownership

The bundled [config.yml](../config.yml) contains only the `cfgm` definition; other applications are found automatically. [defaults.go](../defaults.go) embeds the file into the executable. Changes to bundled definitions require a rebuild. Personal changes opened with Ctrl+O apply on rescan without rebuilding.

Unknown applications remain discoverable without adding a definition. The scope and approval requirements for bundled definitions are in [AGENTS.md](../AGENTS.md#current-scope).

Shared filters and exclusions are defined in [internal/catalog/discovery.go](../internal/catalog/discovery.go); native adapters resolve standard scan directories. Hidden home files/directories are always included, recursive scans stop at three levels, and standalone unnamed files are checked directly. Hidden scanning and depth have no configuration options. Consult the [consumer discovery guide](automatic-discovery.md) for the complete observable rules.

Catalog saves preserve unrelated YAML records, including advanced discovery settings. They compare the on-disk snapshot before publishing a staged write. Existing Unix modes are preserved; newly created catalogs are owner-only. Keep file discovery, preview, and search read-only; editor handoff receives the original absolute path as one argument.

Preview reads are bounded to 32 KiB pages. Content search reads beyond the preview page and has no line-length cutoff. Only the selected file and its resolved target are watched, with a one-second recovery check. Preserve scan cancellation and rejection of stale generations when changing asynchronous work.

## Environment variables

For environment-variable or shell-integration changes, read [Environment variables](../README.md#environment-variables). Session edits remain separate from cfgm's startup environment so discovery paths stay stable. Editor subprocesses receive the edited session environment. Shell integration publishes session changes only after a successful TUI exit. User values live in a separate JSON file beside the catalog, with atomic saves and stale-snapshot detection. System assignments are read-only and parsed in `internal/platform/linux/`.

Environment tests execute Bash, Zsh, and Fish scripts and exercise the launching-shell boundary through a real PTY. Have all three shells and Python 3 available when validating this feature; inspect skipped tests if a shell is missing.

`cfgm setup` previews and installs a managed initialization block after confirmation (`--yes` skips the prompt; `--dry-run` only previews). Native startup-file selection and atomic writes live in `internal/platform/linux/shell_setup_linux.go`; shell quoting lives in `internal/environment`. Preserve existing startup content, modes, symlinks, backups, and rejection of stale previews. Integration binds the selected executable's absolute path so an older installation on `PATH` cannot intercept it. Users restart their shell after setup. Keep the active/inactive indicator and cfgm-only Session save messages accurate.

## Performance measurements

On Linux, use the existing isolated fixture helper:

```sh
go build -o /tmp/cfgm ./cmd/cfgm
python3 cmd/cfgm/unix/testdata/metrics.py /tmp/cfgm .config/cfgm/config.yml
```

For future native macOS checks, the helper accepts `Library/Application Support/cfgm/config.yml` as its catalog-relative path:

```sh
python3 cmd/cfgm/unix/testdata/metrics.py /tmp/cfgm 'Library/Application Support/cfgm/config.yml'
```

Record the OS, architecture, toolchain, fixtures, and observed results. Existing measurements are host-specific evidence rather than universal performance guarantees.

## Release implementation

When packaging, publishing, or recovering a release, follow [How to release cfgm](how-to-release.md). That guide owns the step-by-step commands, version selection, GitHub prerequisites, download verification, prereleases, and failure recovery.

Builds disable CGO and use the baseline AMD64 instruction set. They set `main.version`, trim source paths and debug data, and normalize archive timestamps and ownership. Embedded discovery defaults allow installation without the source checkout. Release archives target Linux AMD64 only; other architectures, operating systems, and package-manager publishing are deferred.

Keep `README.md`, `LICENSE`, and the consumer discovery guide in release archives when modifying packaging. Default output under `build/` is ignored by Git. The packaging script's optional second argument selects a fresh destination outside that default.
