# How to release cfgm

Create and publish cfgm releases through the GitHub website. Publishing a release starts GitHub Actions, which tests the tagged commit, builds the downloads, and attaches them to that existing release. The current pipeline builds **Linux AMD64 (`x86_64`) only**. Linux ARM64, macOS, Windows, and package-manager publication are deferred.

The normal release flow is:

1. Commit, validate, and push the changes you want to ship.
2. Create the version tag and publish its release on the GitHub website.
3. Wait for **Linux AMD64 release** in Actions to succeed, then verify the downloads.

For an already published release such as `v1.0.0` that failed with `a release with the same tag name already exists`, follow [Attach downloads to an existing release](#attach-downloads-to-an-existing-release).

Run the local preparation commands below from the repository root in the same shell session. The examples use `v0.1.0`; choose a new, unused version for each new release. Tag creation and release publication happen in the browser in step 4; GitHub CLI is optional.

## 1. Prepare the release commit

You need permission to push commits and publish releases in the repository. For local validation, use Linux AMD64 with Git, the Go version specified in [go.mod](../go.mod), Python 3, Bash, GNU tar, gzip, and sha256sum. Python enables the terminal-integration tests. GitHub CLI is needed only for the optional inspection commands below.

Review and commit the changes you want to ship using `git add` with the intended file paths and `git commit`:

```sh
git status --short
git diff --stat
```

For the first release, ensure the commit includes the [release workflow](../.github/workflows/release.yml), [packaging script](../scripts/release.sh), [installer and upgrader](../installations/), CLI version support, `README.md`, `AGENTS.md`, `LICENSE`, and the relevant tests and documentation. Include all intended application changes as well.

The workflow builds the **tagged commit**. Uncommitted files are excluded. Continue after the intended release changes are committed; keep unrelated work out of the release commit.

Choose the version:

```sh
release_tag=v0.1.0
```

Use `vMAJOR.MINOR.PATCH`, for example `v0.1.0`. Prerelease suffixes such as `v0.2.0-rc.1` are also accepted. There is no version file to update: release builds embed the tag, and `cfgm --version` prints it. Ordinary source builds report `cfgm dev`.

## 2. Validate locally

```sh
go test -count=1 ./...
go vet ./...
git diff --check
```

All checks must pass before continuing. If your environment makes the default Go build cache read-only, prefix Go commands with `GOCACHE=/tmp/cfgm-go-cache` as described in [AGENTS.md](../AGENTS.md#validate-changes).

Package the release into a fresh temporary directory, then verify its checksum and version:

```sh
package_dir=$(mktemp -d)
bash scripts/release.sh "$release_tag" "$package_dir/assets"
(
  cd "$package_dir/assets" || exit 1
  sha256sum --check SHA256SUMS &&
    tar -xzf "cfgm_${release_tag}_linux_amd64.tar.gz" &&
    ./cfgm --version
)
```

The checksum should report `OK`, and the binary should print `cfgm v0.1.0` for the example version. Packaging locally does not create a Git tag or publish anything. The script requires a destination that does not already exist; the `assets` subdirectory above satisfies that requirement.

The release includes these three assets.

```text
cfgm_v0.1.0_linux_amd64.tar.gz
SHA256SUMS
install.sh
```

The archive contains `cfgm`, `README.md`, `LICENSE`, and `docs/automatic-discovery.md`.

## 3. Push the release commit

Push the branch containing the committed, validated changes:

```sh
git push -u origin HEAD
```

Use the branch you intend to release; the workflow runs from the tagged commit. GitHub Actions must be enabled, and repository or organization policy must permit the release job's `contents: write` permission. The workflow uses the built-in `GITHUB_TOKEN`; no personal access token or extra release secret is required.

The automatic upload after publication requires mutable releases. GitHub's [immutable releases](https://docs.github.com/en/code-security/concepts/supply-chain-security/immutable-releases) require assets to be attached before publication and need a draft-first workflow instead.

## 4. Create and publish the release on GitHub

1. Open [GitHub Releases](https://github.com/runm717123/cfgm/releases) and click **Draft a new release**.
2. In **Choose a tag**, enter your version, for example `v0.1.0`, and choose to create that tag on publish. Choose a new, unused version for each release.
3. Set **Target** to the branch or commit containing the validated changes, including this updated workflow. If you select an existing tag instead, confirm that it points to the intended release commit; changing Target does not move an existing tag.
4. Enter the release title and notes. You can use GitHub's **Generate release notes** button.
5. For a version such as `v0.2.0-rc.1`, select **Set as a pre-release** and leave **Set as the latest release** unchecked.
6. Click **Publish release** to start the workflow.

Saving a draft or pushing a tag alone does not start this workflow. The release becomes visible before its downloads are ready; wait for Actions to succeed before announcing it. The workflow uploads assets without changing your title, notes, prerelease status, or Latest selection.

## 5. Check the workflow and published download

Open the repository's [Actions page](https://github.com/runm717123/cfgm/actions) and find the **Linux AMD64 release** run for your release. It checks out the release tag, runs the tests and `go vet`, builds the AMD64 archive, and uploads it with `SHA256SUMS` and `install.sh` to your existing release.

After the run succeeds, open [GitHub Releases](https://github.com/runm717123/cfgm/releases) and confirm your version has the three application assets listed above. For the manual check, download the AMD64 archive and `SHA256SUMS` into an empty directory. GitHub's automatically generated **Source code** archives contain the source; choose `cfgm_<version>_linux_amd64.tar.gz` for the executable.

On Linux AMD64, open a terminal in the download directory. Set `release_tag` to the version you downloaded, replacing `v0.1.0` below with the actual release tag, then verify the published download:

```sh
release_tag=v0.1.0
sha256sum --check SHA256SUMS &&
  tar -xzf "cfgm_${release_tag}_linux_amd64.tar.gz" &&
  ./cfgm --version
```

The printed version must match the tag. Run the extracted `./cfgm` in an interactive terminal and check browsing, search, and editor handoff before announcing the release.

For a stable release marked **Latest**, also run the [README curl command](../README.md#installation) from a regular Linux AMD64 test account and check `~/.local/bin/cfgm --version`. The curl command follows the repository's Latest release, so use the manual check above for prereleases.

If you use an authenticated GitHub CLI, these commands also help inspect the result:

```sh
gh run list --repo runm717123/cfgm --workflow release.yml
gh release view "$release_tag" --repo runm717123/cfgm
```

## Prereleases

Use the same steps with a version such as `v0.2.0-rc.1`, selecting **Set as a pre-release** in GitHub and leaving **Set as the latest release** unchecked. The workflow runs when either a normal release or a prerelease is published; it preserves the settings you chose in GitHub. Once ready for a normal release, repeat the process with a new tag such as `v0.2.0`.

## Attach downloads to an existing release

For a release such as `v1.0.0` that was already published before this workflow update:

1. Commit and push this updated workflow to the repository's default branch.
2. Open **Actions → Linux AMD64 release → Run workflow**.
3. Select the branch containing the updated workflow and enter the existing release tag, for example `v1.0.0`.
4. Click **Run workflow** and wait for the new run to succeed.
5. Open the existing release and confirm that `cfgm_v1.0.0_linux_amd64.tar.gz` and `SHA256SUMS` are attached. Download them and follow step 5 above, setting `release_tag=v1.0.0` for verification.

This runs the updated workflow while building the source at the supplied tag. The existing tag must contain `scripts/release.sh` and the application source. Tags that package the installer also get `install.sh`. Keep the release and tag in place; rerunning an old failed workflow run uses its original workflow definition and will still attempt to create a duplicate release.

## If a release fails

- **No workflow run:** Check that you published the release rather than saving a draft, the tagged commit contains this updated `.github/workflows/release.yml`, and Actions is enabled. Use the manual workflow above for a release that was already published.
- **Invalid tag:** Use a complete semantic version such as `v0.1.0`; packaging rejects incomplete labels such as `v0.1`.
- **Tests or packaging fail:** Read the failing step's logs, fix and validate the source, then release the corrected commit with a new version tag.
- **Local output directory already exists:** Use a fresh temporary directory or a new second argument to `scripts/release.sh`.
- **Permission denied during upload:** Check repository/organization Actions policy and whether `contents: write` is allowed for the release job.
- **A release already exists:** This is expected. If an old run reports that as an error, use **Run workflow** with the updated workflow and existing tag as described above.
- **An upload fails after attaching only some assets:** Inspect the release. For an incomplete, unused release, remove only its partial application assets in GitHub, then re-run the failed jobs. Keep the release and Git tag. The workflow refuses to overwrite existing assets; preserve a successful release and use a new version for corrections.
- **Manual run cannot find the release or tag:** Check that the tag exists remotely and has a GitHub release. The manual workflow attaches downloads to an existing release; create it through GitHub first.

Keep published version tags fixed. Corrections to a published release should use a new version.

For upload behavior, see the [GitHub CLI release upload reference](https://cli.github.com/manual/gh_release_upload). For workflow triggers, see [GitHub's release event documentation](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#release). For repository release management, see [GitHub's release documentation](https://docs.github.com/en/repositories/releasing-projects-on-github/managing-releases-in-a-repository).
