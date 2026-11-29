# Research — Config Manager MVP

## Platform folder ownership

**Decision** — Group native implementations, tests, and fixtures in `internal/platform/linux/`, `windows/`, and `macos/`. Put rules shared by Linux and macOS in `internal/platform/unix/`. Shared callers use the parent platform facade. Allow only thin `select_<GOOS>.go` adapter wiring outside those folders. Use Go filename constraints or explicit build tags on native sources/tests and `//go:build linux || darwin` on Unix-only code. Keep imports directed from the facade to the selected OS package and then to shared helpers; native packages must not import the facade. [Go build constraints](https://pkg.go.dev/cmd/go#hdr-Build_constraints), [Go import declarations](https://go.dev/ref/spec#Import_declarations)

**Rationale** — The requested folder names make OS-specific behavior visible during navigation and review. Folders alone do not select GOOS, and `_unix.go` is not an implicit OS constraint. Build-selected wiring keeps native APIs out of unrelated builds. This covers path and discovery defaults, editor fallbacks, and native permission, link, process, or catalog-replacement operations without moving portable catalog, discovery, file, or terminal behavior. OS-specific entry-point tests/helpers use matching named subfolders under `cmd/cfgm/` and exercise the supported binary.

**Alternatives considered** — Scattering native files among feature packages would require searching filenames and conditionals to find OS behavior. One mixed platform folder would hide the distinction the user requested. Duplicating shared Linux/macOS rules in both folders would create two owners for the same behavior. A runtime switch importing every native package would complicate compilation when native APIs are introduced.

## Toolchain and terminal UI

**Decision** — Bootstrap with Go 1.27.4 and use the stable v2 Charm modules together: Bubble Tea v2.1.3, Bubbles v2.2.2, and Lip Gloss v2.1.1. Pin tested dependencies in `go.mod` and `go.sum`. Use Bubble Tea messages for file-operation results and window changes, Bubbles for keyboard input and scrolling, and Lip Gloss for focus and layout. Keep the logical selection independent of terminal dimensions. [Go release history](https://go.dev/doc/devel/release), [Charm v2 release](https://charm.land/blog/v2/), [Bubble Tea v2.1.3](https://github.com/charmbracelet/bubbletea/releases/tag/v2.1.3), [Bubbles v2.2.2](https://github.com/charmbracelet/bubbles/releases/tag/v2.2.2), [Lip Gloss v2.1.1](https://github.com/charmbracelet/lipgloss/releases/tag/v2.1.1)

**Rationale** — The brief selects these libraries. The v2 family works together and supplies the model, input, viewport, and styling needed for the three panels.

**Alternatives considered** — A custom terminal renderer or a mixed v1/v2 stack would introduce terminal and compatibility work for the same scope.

## Built-in discovery

**Decision** — Use the finite, per-app platform matrix in the [discovery contract](contracts/discovery.md). Treat a nonempty absolute `XDG_CONFIG_HOME` as the XDG root where specified. Keep the normalized candidate path as the displayed identity and resolve links when checking the target. Skip missing, broken, or cyclic candidates. Check that the resolved target is regular and readable before listing it. [XDG Base Directory Specification](https://specifications.freedesktop.org/basedir/latest/), [Codex config](https://learn.chatgpt.com/docs/config-file/config-basic), [OpenCode config](https://opencode.ai/docs/config/), [Git config files](https://git-scm.com/docs/git-config#FILES), [Git for Windows AppData handling](https://github.com/git-for-windows/git/pull/5030), [Fish config files](https://fishshell.com/docs/current/language.html#configuration-files), [Fish on Windows](https://fishshell.com/#windows), [Neovim paths](https://neovim.io/doc/user/starting/), [Neovim path resolution source](https://github.com/neovim/neovim/blob/master/src/nvim/os/stdpaths.c)

**Rationale** — The matrix gives each platform a testable baseline and lets discovery run without installed application binaries. Stable candidate paths allow a preview selection to survive replacement at the same location.

**Alternatives considered** — Probing application binaries adds installation and startup dependencies. Recursive walking adds unbounded work and contradicts the spec. Deduplicating through a resolved target would hide separate registered paths that the user can select independently.

## Shared catalog storage and updates

**Decision** — Use `cfgm/config.yml` under the native user configuration directory. Use the XDG home default on Linux if its override is relative. Declare user entries in one YAML document and use `go.yaml.in/yaml/v3` v3.0.6 to validate entries individually and retain unrelated YAML nodes during app edits. Refuse to save a structurally unreadable document. Compare the catalog with the loaded snapshot before publishing a UI edit. Write, sync, and close a temporary sibling before replacing the file, preserve existing Unix permissions and use owner-only permissions on first creation. Treat failures as explicit save errors and leave the previous in-memory view in place. Verify replacement on Windows directly, where Go's rename lacks a general atomicity guarantee. [Go user configuration directories](https://pkg.go.dev/os#UserConfigDir), [YAML node API](https://pkg.go.dev/go.yaml.in/yaml/v3@v3.0.6#Node), [Go rename semantics](https://pkg.go.dev/os#Rename)

**Rationale** — A single platform-native location makes first-run guidance unambiguous and fits the user's example of an editable YAML file. Entry-level validation isolates bad definitions. Comparing the saved bytes catches external changes that happened before the check. The local single-user contract makes an additional synchronization service unnecessary.

**Alternatives considered** — A fixed `~/cfgm/config.yml` on every OS would bypass native per-user directories. Direct truncation risks losing the original catalog on failed writes. A database would make external catalog editing harder.

## Search and preview

**Decision** — Use Go's standard regexp package for the two approved search modes: full pathname by default, or complete file contents. Regex syntax supplies case and whole-word behavior; no separate toggles or modes are added. Show results beside a live preview, group content results by file and line number, and highlight complete selected rows/lines. Read one file at a time through cancellable commands and retain matching lines rather than a full corpus index. Content preview retains a line window. Ordinary browsing continues to use Chroma v2.27.0 for supported syntax and bounded preview pages. Escape file-supplied control characters before rendering. The fuzzy dependency is removed.

**Rationale** — The standard regex implementation covers the approved syntax without another dependency. Generations discard stale query/preview results. Full-file matching finds content beyond the byte-paged browse preview. Keeping the preview separate from matching avoids retaining rendered contents for every file.

**Alternatives considered** — Keeping the fuzzy implementation would leave an unwanted third search behavior. Extra case/word controls, configurable result limits, and a persistent content index would expand the approved scope.

## Editor and external changes

**Decision** — Run the selected editor directly with the selected absolute path as one argument and hand the terminal over via Bubble Tea `ExecProcess`. Resolve `VISUAL`, `EDITOR`, then `vi` on Linux/macOS or `notepad.exe` on Windows. Refresh the selected file on return. Use fsnotify v1.10.1 on the selected path's parent and the resolved target's parent when different. Filter and coalesce relevant filesystem events, revalidate selection and access before reading, ignore stale work from previous selections, and re-establish lost watches. While a watch is unavailable, check the selected path once a second and attempt to restore the watch. [Bubble Tea ExecProcess](https://pkg.go.dev/charm.land/bubbletea/v2#ExecProcess), [Go command execution](https://pkg.go.dev/os/exec#Command), [fsnotify watch guidance](https://github.com/fsnotify/fsnotify/tree/v1.10.1#watching-a-file-doesnt-work-well)

**Rationale** — Direct execution preserves paths containing spaces. Watching parents covers save-by-replacement, which changes the underlying file object. Watching only the selected path and its target keeps work bounded. A one-second fallback leaves room for UI refresh under the two-second acceptance threshold.

**Alternatives considered** — A shell adds quoting and shell interpretation to a single editor invocation. Watching the file object misses replacement by rename. Watching or polling every known path adds work irrelevant to the open preview.
