# Pull request security scans

Add an OpenAI Platform API key as the `CODEX_SECURITY_API_KEY` repository
secret under **Settings → Secrets and variables → Actions**. The key needs
access to `gpt-5.6-sol`.

[Codex Security](../.github/workflows/codex-security-review.yml) scans ready
pull requests from same-repository branches targeting `master`. Find advisory
findings in the PR's **Checks** tab. Draft PRs and runs without the secret
check setup only. Scans have an estimated $5 stop threshold.
