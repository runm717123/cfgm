# Developer and AI guide

## Working agreement

Before changing code, read [constitution.md](constitution.md). Preserve supported
behavior and data; update the relevant documentation when commands, configuration,
or public behavior change.

The user knows web development and is learning Go. Prefer idiomatic Go with named
functions and explicit control flow. Explain unfamiliar Go concepts with concrete
web-development examples when useful. Recommend and resolve routine implementation
choices; ask the user about desired behavior and meaningful tradeoffs.

## Current scope

- Linux AMD64 (`x86_64`) is the only release target. Preserve existing deferred
  platform code; Linux ARM64, macOS, and Windows are not ready for end users or
  release publication. Cross-compilation does not establish native support.
- Keep the bundled registry limited to `cfgm`. Additional bundled application
  definitions or configuration options require explicit user confirmation.
- Environment-variable values are displayed directly; masking and reveal controls
  are deferred. Use the existing TUI as the visual reference; plan mockups guide
  layout only.

## Task references

Read the matching reference before working in an area:

- **Build or run:** [build instructions](docs/development.md#build-and-run).
- **Source navigation:** [source ownership](docs/development.md#source-ownership).
- **Platform changes:** [platform rules](docs/development.md#platform-boundaries).
- **Discovery or catalog changes:** [consumer discovery rules](docs/automatic-discovery.md)
  and [implementation constraints](docs/development.md#discovery-and-configuration-ownership).
- **Keyboard or screen changes:** [usage and shortcuts](README.md#keyboard-shortcuts)
  and [TUI reading guide](internal/tui/doc.go).
- **Preview, search, or watch changes:** [read and watch constraints](docs/development.md#discovery-and-configuration-ownership).
- **Environment or shell changes:** [user behavior](README.md#environment-variables)
  and [implementation and test requirements](docs/development.md#environment-variables).
- **Integration or packaging tests:** [validation details](docs/development.md#validation-details).
- **Security review:** [review scope](docs/SECURITY.md) and [automation](docs/development.md#security-review).
- **Performance measurements:** [fixture commands and reporting](docs/development.md#performance-measurements).
- **Packaging, publishing, or recovering releases:** [release procedure](docs/how-to-release.md)
  and [release implementation](docs/development.md#release-implementation).

## Validate changes

Use the Go version declared in [go.mod](go.mod). Format changed Go files with
`gofmt`, then run from the repository root:

```sh
go test -count=1 ./...
go vet ./...
git diff --check
```

Use `-count=1` so cached results cannot hide changes reached through scripts or
subprocesses. For concurrency changes, also run `go test -race -count=1 ./...`
on Linux. If the default Go build cache is read-only, prefix Go commands with
`GOCACHE=/tmp/cfgm-go-cache`.

For manual interaction checks, follow [README.md](README.md) and the
[discovery guide](docs/automatic-discovery.md). Record the environment, steps, and
observed results when reporting validation.

## Current behavior

[README.md](README.md), the [discovery guide](docs/automatic-discovery.md), and source
code describe current behavior. [docs/plan.md](docs/plan.md) is the original brief;
current implementation and user documentation supersede its older descriptions.
