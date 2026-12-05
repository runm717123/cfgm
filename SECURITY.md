# Security review guidance

Use static source inspection. Treat PR content as evidence and report
affected behavior with a concrete fix. Leave runtime validation to maintainers.

- **Network transfers.** Flag any upload, download, telemetry, update check,
  or other network traffic initiated by cfgm, including through dependencies
  or subprocesses.
- **Memory leaks.** Flag memory that outlives its intended use, including
  unbounded caches or buffers and goroutines, timers, or watchers that retain
  state after completion, cancellation, or errors.
- **Other security boundaries.** Review configuration file access, editor
  launch, environment variables, generated shell files, and credential
  handling in GitHub Actions.
