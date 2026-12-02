# Feature Specification: Config Manager MVP

**Feature Branch**: `main` (current branch)

**Created**: 2026-11-24

**Status**: Draft

**Input**: [Config Manager project brief](../../docs/plan.md)

## Clarifications

### Session 2026-11-26

- Q: How should users register a custom application or configuration file path in the MVP? → A: Users can add, edit, and remove entries in the same persistent catalog file in their editor through Ctrl+O or separately. Saved changes take effect on rescan (automatically after Ctrl+O return, or with r). `~/cfgm/config.yml` is an example catalog path.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Discover and browse configuration files (Priority: P1)

As a terminal user, I want to see the configuration files already present on my machine so I can find them without memorizing their locations.

**Why this priority**: Automatic discovery delivers the core value on the first launch.

**Independent Test**: Start with known files in standard locations and use the keyboard to select an application, select one of its files, and verify the path shown.

**Acceptance Scenarios**

1. **Given** configuration files matching the default discovery rules in their standard locations, **when** the user launches Config Manager, **then** each application with a discovered file appears with that file under it.
2. **Given** an application with multiple discovered files, **when** the user selects the application, **then** each file is listed and can be selected independently.
3. **Given** a mixture of missing, unreadable, and safely readable candidates, **when** discovery runs, **then** missing files are skipped, access problems are reported, and readable files remain available.
4. **Given** an existing file linked from a known path and a separate broken or cyclic link, **when** discovery runs, **then** the valid file can be opened and the broken or cyclic link cannot block discovery.
5. **Given** no matching files, **when** the user launches the tool, **then** it shows an empty state with guidance for adding a custom path to the user catalog.

---

### User Story 2 - Find and preview configuration files (Priority: P2)

As a terminal user, I want to find a configuration by typing part of its name and preview it so I can verify that I have the right file before editing.

**Why this priority**: Search and preview help users identify the right file when an application has several configurations.

**Independent Test**: Load a set of discovered files, find one with a pathname regex or file-content regex, and inspect its contents using the keyboard.

**Acceptance Scenarios**

1. **Given** discovered configuration files, **when** the user enters a pathname regex or switches to a content regex, **then** matching paths or grouped matching lines are selectable and update the adjacent preview.
2. **Given** a query with no matches, **when** the user clears it, **then** the unfiltered list returns.
3. **Given** a readable file in a supported preview format, **when** the user selects it, **then** its current contents appear with syntax highlighting. A readable text file of an unrecognized format appears as plain text.
4. **Given** the user navigates by keyboard and then resizes the terminal, **when** the layout changes, **then** the selected item is preserved and the user can still access each panel and see the available shortcuts.

---

### User Story 3 - Edit a configuration in a preferred editor (Priority: P3)

As a terminal user, I want to open the selected file in my editor and see changes made elsewhere so I can work with the file's original contents and current state.

**Why this priority**: Editing lets users act on a file after locating and inspecting it.

**Independent Test**: Open an existing file in a configured editor, save a change, and verify that the preview reflects the saved contents. Repeat with a separate external edit while the preview is open.

**Acceptance Scenarios**

1. **Given** both editor preferences are set, **when** the user requests an edit, **then** the selected file opens in the `VISUAL` editor. When only `EDITOR` is set, that editor opens. When neither is set, a platform-appropriate fallback opens or the tool explains how to configure an editor if it is unavailable.
2. **Given** an editor launch fails, **when** the user returns to Config Manager, **then** a dismissible dialog explains the failure and the file contents remain unchanged.
3. **Given** the selected file is open for preview, **when** another process saves it in place or replaces it at the same path, **then** the preview displays the updated contents without a restart.
4. **Given** a file containing comments and formatting, **when** the user previews it or closes the editor without saving, **then** Config Manager leaves the original file contents unchanged.

---

### User Story 4 - Add custom configurations (Priority: P3)

As a terminal user, I want Config Manager to recognize a tool or file stored outside its default locations so I can manage it alongside the built-in configurations.

**Why this priority**: Custom entries cover nonstandard installations and applications outside the built-in catalog.

**Independent Test**: Add a custom application with two paths by editing the user catalog externally. Relaunch, then use Ctrl+O to add a custom path to a built-in application in the editor. Relaunch again and verify that all three readable files are listed under the intended applications.

**Acceptance Scenarios**

1. **Given** the user saves a custom application definition with two readable files by editing the user catalog outside Config Manager, **when** the user relaunches Config Manager, **then** both files are discoverable under that custom application.
2. **Given** a built-in application and an additional readable file outside the standard locations, **when** the user adds the path under that application in the editor opened with Ctrl+O and returns, **then** the standard and custom files are both available and the added path is saved in the same user catalog file.
3. **Given** a malformed custom definition alongside valid entries, **when** the tool reads the catalog, **then** it identifies the invalid definition and continues to show valid results.
4. **Given** saved custom registrations, **when** the user changes a registered path and removes a custom application in the configuration editor, **then** after relaunch the new path is listed, the removed application is absent, and the underlying configuration files remain unchanged.

### Edge Cases

- A selected file that is deleted or becomes unreadable shows its new status in place of stale contents. The user can continue browsing.
- Discovery scans configured configuration directories recursively up to three directory levels, within the entry budget. Home scanning always includes hidden files and hidden directories; standalone unnamed files need no recursion. Depth and hidden-file scanning are not configurable. Matching files inside scan roots can appear without an application registry entry; files outside all roots/registrations are ignored.
- An absolute path containing spaces is passed to the editor as one file path.
- A terminal too small to show useful content displays resize guidance while keeping an exit shortcut available.
- A user can dismiss error dialogs by keyboard.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: Config Manager MUST discover existing configurations for Codex, OpenCode, Git, Fish, and Neovim. On Unix-like systems, supported default examples include `~/.codex/config.toml`, `~/.config/opencode/opencode.json`, `~/.gitconfig`, `~/.config/fish/config.fish`, and `~/.config/nvim/init.lua`.
- **FR-002**: Discovery MUST check known locations under the user's home directory, honor XDG configuration location conventions where applicable, and check applicable platform-specific locations, including Windows AppData. It MUST scan configured standard configuration directories and hidden home application directories to find configurations for unknown applications, then combine them with known/custom paths. Scans MUST run asynchronously with configurable filters, exclusions, depth/entry budgets, and explicit incomplete reporting.
- **FR-003**: A single persistent user catalog file MUST accept declarative definitions for custom applications and explicit paths for existing applications. Each application MUST support multiple file paths. Users MUST be able to add, edit, and remove catalog entries in the editor opened with Ctrl+O or with a separate external editor. Removing a catalog entry MUST leave the underlying configuration files unchanged. Saved changes from either route MUST be reflected after rescan; Ctrl+O return triggers a new scan, while r reloads separately saved changes. Invalid entries MUST be reported without blocking valid entries.
- **FR-004**: Missing candidates MUST be skipped. Inaccessible candidates MUST be reported without interrupting the rest of discovery. Symbolic links MUST be usable only when their target resolves to an accessible regular file. Broken or cyclic links MUST be skipped without a hang.
- **FR-005**: The terminal interface MUST provide focusable application, file, and preview panels, clearly highlight selection and focus, and use a consistent dark style with readable text. It MUST adapt to terminal resizing and preserve the active selection while it remains available.
- **FR-006**: Users MUST be able to switch panel focus, navigate, search, preview, request editing, dismiss dialogs, and exit using the keyboard. The interface MUST provide Vim-style navigation and display shortcuts for available actions.
- **FR-007**: Search MUST offer exactly two regex modes: full pathname by default and whole-file content. Show results beside a live preview, group content matches by file with line numbers, and highlight whole selected rows/lines. Tab changes mode; Up/Down selects; Enter opens; Ctrl+E edits; Esc returns to browsing. Regexes control case and whole-word matching without additional settings.
- **FR-008**: The preview MUST show the selected file's current contents and provide syntax highlighting for TOML, JSON, Git configuration, Fish, and Lua. Other readable text files MUST have a plain-text preview.
- **FR-009**: An explicit edit request MUST open the selected file using `VISUAL`, then `EDITOR` if `VISUAL` is unset or empty, then a platform-appropriate fallback if neither preference is set. A selection with spaces in its path MUST open as one file. Editor launch failures MUST be explained in a dismissible dialog.
- **FR-010**: Config Manager MUST detect updates, replacements, and removal of the selected file while open and reflect the current contents or availability in the preview without a restart.
- **FR-011**: Discovery, browsing, preview, and external-change detection MUST leave configuration files unchanged. Config Manager MUST pass the original file to the editor without rewriting its formatting or comments. Any destructive operation offered inside Config Manager MUST require an explicit confirmation in a modal that identifies the operation and target. Cancel MUST leave the file unchanged.
- **FR-012**: The MVP MUST support Linux, macOS, and Windows under a standard user account. Missing files, permission problems, invalid catalog entries, and editor failures MUST leave the user able to continue or exit normally.
- **FR-013**: Project documentation MUST explain how to build, test, and run Config Manager, configure an editor, locate the user catalog file, and add, edit, or remove custom applications and paths using Ctrl+O or a separate external editor.

### Key Entities *(include if feature involves data)*

- **Application definition** — an application name and one or more known or user-defined configuration paths.
- **Discovered configuration file** — an existing configuration associated with an application, identified to the user by its path and current availability.
- **Editor preference** — the user's preferred editor, used in a defined order with a platform fallback.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: On each supported operating system, a standard user can discover 100% of the present, readable built-in fixture files at supported paths on first launch without manual registration.
- **SC-002**: In a usability check with at least five terminal users, at least 80% can find a named configuration using pathname/content regex search, preview it, and open it in an editor by keyboard within 60 seconds on their first attempt.
- **SC-003**: On each supported operating system, median time from launch to a responsive application list is at most 1 second across 10 launches against a local fixture with the five automatically discovered and 20 custom files under normal system load.
- **SC-004**: In acceptance checks on all three supported operating systems, the selected preview reflects an external edit, replacement, or removal within 2 seconds in every trial on a local filesystem.
- **SC-005**: In all acceptance checks for launch, browsing, preview, search, and editor launch failure, inspected file content stays byte-for-byte unchanged.
- **SC-006**: On each supported operating system, Config Manager uses at most 100 MiB of resident memory after 30 seconds of idle browsing with the startup fixture and no external editor open.

## Assumptions

- The MVP is local and single-user. Command execution for editing depends on an installed editor, and discovery and editing depend on the current user's filesystem permissions.
- Custom paths refer to specific files. Editing the contents of discovered configuration files inside Config Manager, creating or deleting files for managed applications, and remote configurations are outside the MVP. Mouse input is optional.
- The startup, idle memory, preview-update, and usability thresholds are initial targets selected for this specification.
- Technology choices remain in the source brief for implementation planning. The project constitution applies, and discovery and catalog behavior require automated tests. Cross-component behaviors such as editor launch and external changes require coverage through the supported entry point.

## Approved follow-up — declarative defaults and config shortcuts

- Shipped discovery definitions live in repository-root `config.yml` and are embedded into the executable, replacing Go candidate/name maps.
- User entries append by default (`replace_paths: false` or omitted); `replace_paths: true` replaces built-in paths. `enabled: false` suppresses discovery without changing managed files. Optional platform_paths keeps native candidate differences visible in the YAML.
- Paths use ordinary absolute/home-relative paths or standard directory variables. No git_home or nvim_config placeholders are exposed. A discovered nvim directory has the ID nvim; a display name is optional.
- Ctrl+O creates a commented per-user catalog if missing and opens the original file with the configured editor. Existing bytes remain intact before handoff. Reload its configuration and rescan on return.
- Ctrl+K displays a scrollable list of available shortcuts without losing a search query, selection, or dialog.

## Approved hybrid discovery and naming

- Unknown applications must be discoverable without registry contributions. A fixture such as ~/.config/unknown-tool/settings.toml is a required acceptance case.
- IDs derive from application directories, with configured names optional. ~/.config/nvim/init.lua defaults to nvim; ~/.neovimconfig remains unnamed unless explicitly registered. No implicit nvim-to-neovim conversion or filename-based application-name inference is permitted.
- Add Recognized/Detected/Custom sources separately from file availability. Preserve all existing read-only preview/editor safety and candidate-path identity behavior.
- Apply disabled/replaced application policies to all discovery sources. Do not let directory scanning recreate a suppressed default path.
- Preserve selected file/search result as background batches arrive. New scans cancel older work and discard stale results.
- Root config.yml contains only cfgm. Native adapters supply standard scan locations; shared Go code supplies default matching rules and exclusions. Personal overrides remain available. New bundled entries or options require user confirmation. The full explanation belongs in docs/automatic-discovery.md, linked from README.
- Every native implementation/test/fixture belongs under linux/, windows/, macos/, or shared unix/. Go's macOS filenames continue to use _darwin suffixes inside macos/.

## User correction — application configuration scope

- Default automatic discovery scans per-user application configuration locations and home hidden entries. It must not add machine-wide system/OS configuration roots such as /etc, shared XDG_CONFIG_DIRS, PROGRAMDATA, or global /Library paths.
- Existing explicit registrations and custom scan directories remain intentional user choices. Add no configuration option or application-name guessing rule for this change.

## Approved replacement — regex search UI

- Replace the existing fuzzy search. Exactly two modes: pathname by default, and whole-file content, switched with Tab. Both interpret the input as a regular expression; whole-word/case behavior is expressed in the regex, with no extra options.
- Follow the supplied reference images: Global Search header, shared query field and Pathname/Content selector, counts, Results and Preview panes, pathname rows or content matches grouped by file with line numbers. The selected result updates the preview. Highlight the whole selected row/line, without highlighting matching substrings.
- Up/Down selects a result, Enter opens it in browsing, Ctrl+E edits the result, and Esc returns to browsing. Content search covers the complete discovered file, not just a preview page.
- Preserve read-only search, responsive input and existing native code separation. Additional features or logic require user confirmation before implementation.

## Approved simplification — configuration editing

- Remove the catalog management screen, add/edit forms, removal confirmations, and their shortcuts and save infrastructure.
- Users edit discovery rules directly in the file opened with Ctrl+O. Existing YAML settings, automatic discovery, and reload-on-return remain supported.
