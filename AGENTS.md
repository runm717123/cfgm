# Developer and AI guide

Use this guide for source changes, architecture, validation, and releases. Consumer installation and usage belong in [README.md](README.md).

## Current scope

- Target Linux AMD64 (`x86_64`). Windows OS and ARM CPU support are deferred; preserve existing platform code while keeping new implementation and validation focused on Linux AMD64.
- For the Environment Variables feature, display values directly. Masking and reveal controls are deferred; this is a personal-use application.
- Use the existing TUI design as the visual reference. The environment-variable plan's UI example provides layout guidance only.

## Working agreement

Before changing code, read the [code constitution](constitution.md). It defines the project's readability, design, behavior-testing, regression, and compatibility requirements. Update the relevant documentation when commands, configuration, or public behavior change.

Keep consumer documentation aligned with release readiness: Linux AMD64 (`x86_64`) is the only release target. Linux ARM64, macOS, and Windows are not ready for end users and are excluded from release packaging and publication. Cross-compilation alone does not establish native support.

When changing discovery or catalog behavior, consult the [consumer discovery guide](docs/automatic-discovery.md). For keyboard or screen changes, read the usage instructions in [README.md](README.md). Keep the corresponding user instructions current.

## Build and run

Use the Go version declared in [go.mod](go.mod), currently **1.27.4**. From the repository root:

```sh
go build -o cfgm ./cmd/cfgm
./cfgm --version
./cfgm
```

An ordinary source build reports `cfgm dev`. Release builds inject the Git tag into `main.version` through linker flags. `--version` prints and exits without starting the TUI or loading configuration. Normal execution requires an interactive terminal and a regular user account.

Python 3 enables the Unix terminal-integration tests and measurement helper. It is not an application dependency. Linux packaging additionally requires Bash, GNU tar, gzip, and sha256sum.

## Validate changes

Run checks from the repository root:

```sh
go test -count=1 ./...
go vet ./...
git diff --check
```

Format changed Go files with `gofmt`. Use `-count=1` when checking changes that integration tests reach through scripts or subprocesses, so cached test results do not hide those changes. For concurrency changes, run `go test -race -count=1 ./...` on Linux.

If the environment makes the default Go build cache read-only, prefix Go commands with `GOCACHE=/tmp/cfgm-go-cache`.

The suite includes catalog persistence, discovery, previews, search, editor handoff, filesystem watching, and real Unix terminal scenarios. The release tests require exactly one Linux AMD64 archive and its checksum file, inspect the static ELF executable and archive contents, verify the checksum, reject invalid version tags and existing output directories, and run the binary by command name through `PATH` on an AMD64 host. Install Python 3 to exercise the PTY scenarios; tests skip those scenarios when it is unavailable.

For manual interaction checks, follow the usage instructions in [README.md](README.md) and the observable rules in the [consumer discovery guide](docs/automatic-discovery.md). Record the environment, steps, and observed results when reporting validation.

## Source ownership

| Location | Responsibility |
|---|---|
| [cmd/cfgm](cmd/cfgm) | CLI startup, version reporting, and application integration tests |
| [internal/catalog](internal/catalog) | Definition loading, personal settings, discovery defaults, validation, and catalog saves |
| [internal/discovery](internal/discovery) | Candidate merging, directory scans, ownership, and progress updates |
| [internal/files](internal/files) | File access, preview reads, content search, editor handoff, and watches |
| [internal/environment](internal/environment) | Session state, persistent user variables, and literal Bash/Zsh/Fish shell integration |
| [internal/tui](internal/tui) | Models, views, keyboard flows, and asynchronous UI updates |
| [internal/platform](internal/platform) | Platform facade and native adapters |
| [config.yml](config.yml), [defaults.go](defaults.go) | Bundled cfgm definition and its build-time embedding |
| [scripts/release.sh](scripts/release.sh), [scripts/release_test.go](scripts/release_test.go) | Linux packaging and archive/install verification |
| [.github/workflows/release.yml](.github/workflows/release.yml) | Version-tag release pipeline |

### Platform boundaries

Native implementations and fixtures belong in `internal/platform/linux/`, `windows/`, `macos/`, or shared `unix/`. The facade's `select_<GOOS>.go` files only select adapters; keep native filesystem, path, and editor policies in those adapters.

macOS source files use Go's `_darwin.go` suffix inside the `macos/` directory. Portable Windows pathname grammar lives in `internal/platform/windows/pathsyntax/` and imports no native APIs. Shared catalog, discovery, and TUI code stays independent of runtime OS branches. Native CLI fixtures live under `cmd/cfgm/unix/` and `cmd/cfgm/windows/`.

For deferred platform work, preserve these existing locations and defaults: macOS stores personal settings at `~/Library/Application Support/cfgm/config.yml` and uses `vi` as the editor fallback; Windows uses `${APPDATA}/cfgm/config.yml` and `notepad.exe`. Windows source builds use `go build -o cfgm.exe ./cmd/cfgm`. Consult the native adapters and catalog types for platform-specific configuration keys. These implementation details are not release-readiness claims.

### Discovery and configuration ownership

The bundled [config.yml](config.yml) contains only the `cfgm` definition; other applications are found automatically. [defaults.go](defaults.go) embeds the file into the executable. Changes to bundled definitions require a rebuild. Personal changes opened with Ctrl+O apply on rescan without rebuilding.

Keep the bundled registry limited to `cfgm`. Additional bundled application definitions or configuration options require explicit user confirmation before implementation. Unknown applications remain discoverable without adding a definition.

Shared filters and exclusions are defined in [internal/catalog/discovery.go](internal/catalog/discovery.go); native adapters resolve standard scan directories. Hidden home files/directories are always included, recursive scans stop at three levels, and standalone unnamed files are checked directly. Hidden scanning and depth have no configuration options. Consult the [consumer discovery guide](docs/automatic-discovery.md) for the complete observable rules.

Catalog saves preserve unrelated YAML records, including advanced discovery settings. They compare the on-disk snapshot before publishing a staged write. Existing Unix modes are preserved; newly created catalogs are owner-only. Keep file discovery, preview, and search read-only; editor handoff receives the original absolute path as one argument.

Preview reads are bounded to 32 KiB pages. Content search reads beyond the preview page and has no line-length cutoff. Only the selected file and its resolved target are watched, with a one-second recovery check. Preserve scan cancellation and rejection of stale generations when changing asynchronous work.

### Environment variables

For environment-variable or shell-integration changes, read [Environment variables](README.md#environment-variables). Session edits remain separate from cfgm's startup environment so discovery paths stay stable. Editor subprocesses receive the edited session environment. Shell integration publishes session changes only after a successful TUI exit. User values live in a separate JSON file beside the catalog, with atomic saves and stale-snapshot detection. System assignments are read-only and parsed in `internal/platform/linux/`.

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

## Linux releases

When packaging, publishing, or recovering a release, follow [How to release cfgm](docs/how-to-release.md). That guide owns the step-by-step commands, version selection, GitHub prerequisites, download verification, prereleases, and failure recovery.

Builds disable CGO and use the baseline AMD64 instruction set. They set `main.version`, trim source paths and debug data, and normalize archive timestamps and ownership. Embedded discovery defaults allow installation without the source checkout. Release archives target Linux AMD64 only; other architectures, operating systems, and package-manager publishing are deferred.

Keep `README.md`, `LICENSE`, and the consumer discovery guide in release archives when modifying packaging. Default output under `build/` is ignored by Git. The packaging script's optional second argument selects a fresh destination outside that default.

## Design references

Use [README.md](README.md), the [consumer discovery guide](docs/automatic-discovery.md), and the source code for current behavior. [docs/plan.md](docs/plan.md) records the original product brief; current implementation and user documentation supersede its older feature descriptions.
