# Quickstart — Validate Config Manager MVP

Run these checks against the implemented CLI on Linux, macOS, and Windows from the repository root. Use a standard user account, an interactive terminal, a local filesystem, Go 1.27.4, and an installed editor.

## Build and test

On Linux/macOS:

```sh
go test ./...
go vet ./...
go build -o cfgm ./cmd/cfgm
```

On Windows PowerShell:

```powershell
go test ./...
go vet ./...
go build -o cfgm.exe ./cmd/cfgm
```

## Verify platform organization

Review the source layout against the [platform folder rules](plan.md#platform-folder-rules):

1. Native implementations, tests, and fixtures live in `internal/platform/windows/`, `linux/`, or `macos/`; rules shared only by Linux/macOS live in `unix/`. Native CLI test setup uses matching named subfolders under `cmd/cfgm/`.
2. The facade's `select_<GOOS>.go` files contain only adapter wiring. Shared CLI, catalog, discovery, file, and TUI packages contain no OS policy branches or native API imports. Check path defaults, discovery candidates, fallback editors, permissions/links, and catalog replacement as well as filenames.
3. Native sources and tests have GOOS suffixes or explicit build constraints. Unix-only sources/tests use `//go:build linux || darwin`. Leaf packages do not import the facade.

On a Linux/macOS host, check compilation for all supported targets without overwriting the native binary:

```sh
cfgm_build_dir="$(mktemp -d)"
GOOS=linux GOARCH=amd64 go build -o "$cfgm_build_dir/cfgm-linux" ./cmd/cfgm
GOOS=darwin GOARCH=amd64 go build -o "$cfgm_build_dir/cfgm-darwin" ./cmd/cfgm
GOOS=windows GOARCH=amd64 go build -o "$cfgm_build_dir/cfgm-windows.exe" ./cmd/cfgm
```

Expected: all three builds succeed. On each native OS, run `go list -deps ./cmd/cfgm` and confirm it selects that OS's platform package, plus `unix` on Linux/macOS when used, without selecting another OS's package. Run the build/test commands above and the behavior scenarios below on each native OS; cross-compilation alone does not validate native permissions, editor handoff, or catalog replacement. Record placement review and per-OS results in the implementation change record.

## Create an isolated fixture

Use a disposable standard user account with a fresh home directory. Start with `XDG_CONFIG_HOME` unset. On Windows use an account whose Git home defaults to its user profile.

On Linux/macOS:

```sh
(
  set -eC
  cfgm_fixture="$HOME"
  mkdir -p "$cfgm_fixture/.codex" "$cfgm_fixture/.config/opencode" \
    "$cfgm_fixture/.config/fish" "$cfgm_fixture/.config/nvim" "$cfgm_fixture/fixtures"
  printf 'name = "codex"\n' > "$cfgm_fixture/.codex/config.toml"
  printf '{"name":"opencode"}\n' > "$cfgm_fixture/.config/opencode/opencode.json"
  printf '[user]\n  name = Fixture\n' > "$cfgm_fixture/.gitconfig"
  printf 'set fixture fish\n' > "$cfgm_fixture/.config/fish/config.fish"
  printf 'return { fixture = true }\n' > "$cfgm_fixture/.config/nvim/init.lua"
  printf 'fixture = true\n' > "$cfgm_fixture/fixtures/example.toml"
  printf '{"fixture":true}\n' > "$cfgm_fixture/fixtures/example.json"
  printf '[user]\n  name = Work\n' > "$cfgm_fixture/fixtures/git work.conf"
  ./cfgm
)
```

On Windows PowerShell:

```powershell
$cfgmFixture = $env:USERPROFILE
$files = @{
  (Join-Path $cfgmFixture '.codex\config.toml') = 'name = "codex"'
  (Join-Path $cfgmFixture '.config\opencode\opencode.json') = '{"name":"opencode"}'
  (Join-Path $cfgmFixture '.gitconfig') = "[user]`n  name = Fixture"
  (Join-Path $cfgmFixture '.config\fish\config.fish') = 'set fixture fish'
  (Join-Path $env:LOCALAPPDATA 'nvim\init.lua') = 'return { fixture = true }'
  (Join-Path $cfgmFixture 'fixtures\example.toml') = 'fixture = true'
  (Join-Path $cfgmFixture 'fixtures\example.json') = '{"fixture":true}'
  (Join-Path $cfgmFixture 'fixtures\git work.conf') = "[user]`n  name = Work"
}
foreach ($path in $files.Keys) {
  if (Test-Path -LiteralPath $path) { throw "Fixture path already exists: $path" }
}
foreach ($entry in $files.GetEnumerator()) {
  [IO.Directory]::CreateDirectory((Split-Path -Parent $entry.Key)) | Out-Null
  [IO.File]::WriteAllText($entry.Key, $entry.Value + [Environment]::NewLine)
}
.\cfgm.exe
```

## Check the behavior

0. **Catalog access and shortcuts.** From a fresh account, press Ctrl+K and scroll through all shortcuts; close it with Esc. Press Ctrl+O, verify a commented starter catalog opens at the displayed user location, save it, and return. Relaunch with an existing catalog and verify Ctrl+O does not reset its content before handoff. Try a nonexistent editor and confirm a dismissible error. Open help over a draft and a removal confirmation; close it and verify their state is retained. Set replace_paths: true for nvim and enabled: false for fish, save and return, and verify the selected paths/omitted app. Remove these options or set replace_paths: false to verify extension behavior. The root config.yml supplies the shipped defaults.
1. **Discovery and browsing.** Verify that the five fixture apps appear with their files; system service configurations such as /etc/dbus-1/system.d/com.ubuntu… must not appear unless explicitly included by a custom rule. Create `~/.config/unknown-tool/settings.toml` and the standalone file `~/.neovimconfig` (on Windows use a folder under APPDATA for the unknown app). Press `r`; verify the first file appears under `unknown-tool` and the standalone file under Unnamed configurations. Verify `nvim` is displayed as `nvim`; add a name-only `id: nvim` override with Ctrl+O and verify its label changes after return. Keep the selected file while additional scan results arrive. Read the progress/incomplete status and diagnostics, then check custom roots, filters, exclusions, disabled applications, and replacement paths using [Automatic discovery](../../docs/automatic-discovery.md). A standalone `.gitconfig` is unnamed unless explicitly registered. Add an explicit `id: git` path registration if it should share the Git directory group, then press `r` and verify both paths are selectable. Repeat with an absolute XDG override and corresponding fixtures. Test a missing candidate, a permission-denied candidate, a valid link, and broken or cyclic links where the local account can create them. A bad candidate leaves valid files available. With all configured roots and explicit candidates empty, the empty state shows how to open the catalog and where to find it.
2. **Search and preview.** Press `/` and search for `nvim` or `init\.lua$`. Confirm Pathname is the default and that full paths appear beside a live preview. Press Tab to search Content; search for a known setting and verify grouped line-numbered matches and whole-line preview highlighting. Check `\bword\b`, `(?i)word`, and invalid `[` input. Include a match beyond 32 KiB and a long line. Use arrows, Enter, Ctrl+E and Esc; confirm mode switches keep the query and a fresh search starts in Pathname mode. Check a no-match query and an explicitly registered unknown text format. Resize to narrow and very small terminal sizes, verify focus and exit access, then enlarge the terminal and check that the selection survived.
3. **Catalog editing.** Quit, create the catalog's parent directory, and use the location in the [catalog contract](contracts/catalog.md) to create the sample YAML with only the `example-tool` entry. Relaunch and verify both custom files. Press `c` and add `~/fixtures/git work.conf` to Git. Save, quit, and inspect the same YAML file. Relaunch and select both Git paths. Edit a custom registration and remove an entry using the catalog screen. Cancel a removal once before confirming it. Relaunch and check the expected entries and that the fixture files are intact. Then add a well-formed YAML entry with a missing required field and verify that it is reported while valid entries load.
4. **Editor handoff.** Set `VISUAL` to an installed editor executable name or absolute path and `EDITOR` to a different executable. Relaunch and press `e` on `git work.conf`. Check that the correct editor opens the original path with spaces, make a change, and verify the preview on return. Repeat with only `EDITOR` set, then with both unset. Repeat with `VISUAL` pointing to a nonexistent executable. The error is dismissible, the file bytes are preserved, and browsing remains usable.
5. **External changes.** With a fixture selected, use a second terminal or editor to modify it in place, replace it with a same-directory temporary file, and remove it. Record each elapsed time until the preview updates. For a replacement use `mv` to the original path on Linux/macOS or `[IO.File]::Replace($temp, $selected, $null)` on Windows with both files present. The preview should show current content after each edit and a missing status after removal. Repeat with a permission change and verify the status under an account that cannot read the file.

## Record the acceptance targets

| Criterion | Evidence to record |
|---|---|
| SC-001 | On each OS count present, readable candidates in the fixture matrix and the ones shown. The counts must match. |
| SC-002 | Give at least five first-time terminal users a named configuration to find, preview, and open by keyboard. At least 80% must complete the full flow within 60 seconds on their first attempt. |
| SC-003 | Keep the original five automatically discovered fixtures and create 20 readable files under `fixtures`. Register those files in one custom application using the catalog schema. On each OS record 10 launches from process start to the first responsive list under normal system load. The median must be at most 1 second. |
| SC-004 | On each OS record each selected-file edit, replacement, and removal trial on a local filesystem. Every trial must update the preview within 2 seconds. |
| SC-005 | Keep a byte-for-byte snapshot before launch, browsing, preview, search, and failed editor launch. Compare with `cmp` on Linux/macOS or `fc.exe /b` on Windows. All comparisons must match. |
| SC-006 | Reuse the SC-003 fixture. After 30 seconds of idle browsing with no editor open, measure the live process with `ps -o rss= -p PID` on Linux/macOS or `(Get-Process -Id $cfgmProcessId).WorkingSet64` on Windows. The limit is 102400 KiB or 104857600 bytes on each OS. |

Record platform, terminal, commands, observed results, and any unavailable checks in the implementation change record.
