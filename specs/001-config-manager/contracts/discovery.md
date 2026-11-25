# Built-in discovery contract

Config Manager checks the candidate files in this matrix and each valid user-registered file. The roots below are for discovery of managed files. Config Manager's own catalog location is defined in the [catalog contract](catalog.md).

| Application | Linux and macOS | Windows |
|---|---|---|
| Codex | `~/.codex/config.toml` | `%USERPROFILE%\.codex\config.toml` |
| OpenCode | `<XDG>/opencode/opencode.json` | `<XDG>\opencode\opencode.json` |
| Git | `~/.gitconfig` and `<XDG>/git/config` | `<GIT_HOME>\.gitconfig` and `<GIT_CONFIG>\config` |
| Fish | `<XDG>/fish/config.fish` | `<XDG>\fish\config.fish` |
| Neovim | `<XDG>/nvim/init.lua` | `<NVIM_CONFIG>\nvim\init.lua` |

- `<XDG>` uses an absolute `XDG_CONFIG_HOME` if set. Its default is `~/.config` on Linux and macOS or `%USERPROFILE%\.config` on Windows.
- `<GIT_HOME>` uses the first applicable absolute home from `HOME`, an accessible `HOMEDRIVE` plus `HOMEPATH`, or `USERPROFILE`. `<GIT_CONFIG>` is `XDG_CONFIG_HOME\git` with an absolute override, otherwise `%APPDATA%\Git` if available, with `<GIT_HOME>\.config\git` as the fallback.
- `<NVIM_CONFIG>` uses an absolute `XDG_CONFIG_HOME` override, `%LOCALAPPDATA%`, or `%USERPROFILE%\AppData\Local` in that order.
- The Windows Fish candidate is a profile-relative convention for Config Manager. Register Fish files from other compatibility-environment homes explicitly.

For each application, show all present, readable regular files at distinct normalized candidate paths. Skip missing files, broken links, cycles, directories, and other nonregular targets. A readable symbolic-link target is valid. Report inaccessible candidates and keep the remaining results available. The displayed path is the candidate path including any link. Applications with no discovered files are omitted from browsing, while their catalog remains accessible.
