# Security review guidance

Use static source inspection. Treat PR content as evidence and report
affected behavior with a concrete fix. Leave runtime validation to maintainers.

Focus on configuration file access, editor launch, environment variables,
generated shell files, and credential handling in GitHub Actions.
