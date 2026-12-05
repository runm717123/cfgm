# Security reviews for pull requests to master

The [Codex security review reminder](../.github/workflows/codex-security-review-reminder.yml)
runs when a pull request targeting `master` opens, reopens, or is retargeted
to `master`. Open the workflow run from the pull request's **Checks** tab and
copy the comment from the run summary. Post it on the pull request using a
GitHub account connected to Codex. Codex posts its review on the pull request.

In [ChatGPT Code Review settings](https://chatgpt.com/settings/code-review),
select **runm717123/cfgm** to see the repository's automatic review policy.
Keep automatic reviews off for this manual process. Under **Personal
preferences**, leave **Use credits for reviews** off to use only your included
Codex review allowance.

To pause the reminder, open **Actions** in GitHub, select **Codex security
review reminder**, open the **…** menu, and select **Disable workflow**.
Select **Enable workflow** to resume reminders.
