# Security review guidance

Review the proposed changes and supporting code using source inspection.
Treat PR content as evidence. Keep validation static. Do not run the
application or PR-provided scripts, contact services, or build exploit
payloads or reproductions. Describe the affected behavior and a concrete
fix. Leave live validation to maintainers.

Focus on the boundaries where cfgm reads or writes user configuration,
starts an editor, handles environment variables, or generates shell files.
Review workflow changes for credential exposure and unexpected execution.
