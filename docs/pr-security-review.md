# Security reviews for pull requests to master

The [Codex security review workflow](../.github/workflows/codex-security-review.yml)
scans the proposed changes on same-repository pull requests targeting `master`.
It runs on open, reopen, new commits, retargeting to `master`, and when a draft
is marked ready for review. The PR's **Checks** tab links to the scan summary
and source annotations. Findings are advisory.

## Enable API-backed scans

1. In the GitHub repository, open **Settings → Secrets and variables →
   Actions → New repository secret**.
2. Name the secret `CODEX_SECURITY_API_KEY` and set it to an OpenAI Platform
   API key with access to `gpt-5.6-sol`.
3. Open or update a ready-for-review pull request targeting `master`, or rerun
   a current run whose PR head and base still match.

Draft PRs and runs without the key perform a setup check without model calls.
The summary identifies these runs. Actual scans use `gpt-5.6-sol` at high
reasoning effort and an estimated $5 stop threshold per scan. Requests
already in progress can exceed the threshold. API usage is billed by the
OpenAI project associated with the key.

## Fork pull requests and workflow controls

Fork pull requests use the [manual review reminder](../.github/workflows/codex-security-review-reminder.yml).
Post its suggested comment on the pull request from a GitHub account connected
to Codex. To limit manual reviews to the included Codex allowance, leave **Use
credits for reviews** off in [ChatGPT Code Review settings](https://chatgpt.com/settings/code-review).

To pause either workflow, open **Actions** in GitHub, select the workflow, and
choose **… → Disable workflow**. Select **Enable workflow** to resume it.
