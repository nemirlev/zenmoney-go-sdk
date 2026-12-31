# Releasing the Go SDK

## Before merging a change

Open a pull request against `main`. CI tests the proposed merge, then tests
the actual commit on `main` after the merge. Pushes to other branches do not
start a second build. Update the branch if GitHub reports that it is behind.

Required checks are `Lint`, `Test (ubuntu-latest)`, `Test (macos-latest)`,
`Test (windows-latest)`, `API compatibility`, `Vulnerabilities`,
`Analyze (go)` and `Analyze (actions)`. The last two come from GitHub's
default CodeQL setup. `Coverage` reports upload failures separately and does
not block a merge or release.

Use a Conventional Commit subject for the change. When merging a feature PR,
prefer a squash with one descriptive subject to avoid duplicate release notes.
Retain any breaking change footer. Use a regular merge for the bot's release PR.

## Compatibility

Run the following from the repository root with Go, Bash, jq and the full Git
history including tags. For a shallow clone, first run
`git fetch --unshallow --tags`.

```sh
go mod tidy -diff
go vet ./...
go test -race ./...
go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...
bash .github/scripts/check-api.sh
bash .github/scripts/test-api.sh
```

The check compares public declarations from the Go compiler with the highest
stable version tag reachable from the checkout. It checks exported fields,
methods, functions, types, constants and variables. Additions are allowed on
feature branches but require at least a minor bump in the release PR. Removing
or changing a declaration requires a new major version. Review JSON formats,
runtime behavior and platform-specific APIs separately. The comparison uses
the Linux build in CI and is intentionally conservative about type changes.

For a new major version, prepare the new module path, SDK imports, examples,
documentation and matching release manifest together. For example, a v4
release must declare `github.com/nemirlev/zenmoney-go-sdk/v4`. Coordinate
these changes in the major release PR. Keep old tags intact.

## Publishing

1. After CI passes on `main`, open the release PR created by Release Please.
   A normal push only prepares the PR. It cannot publish a previous failed
   release.
2. If GitHub shows **Approve workflows to run**, check the diff and approve
   the run. A PR created or updated using the built-in `GITHUB_TOKEN` can
   require this step. No additional token is required.
3. Review the proposed version in `.release-please-manifest.json` and the
   first section of `CHANGELOG.md`. Check that release notes mention every
   migration step. If the version is wrong, correct the release proposal
   before merging.
4. As the code owner, select **Files changed → Review changes → Approve**.
   Wait for all required checks. Merge the bot PR without bypassing review.
5. Under **Actions → Build and Test**, open the run for the merge commit.
   The release job checks the pending PR's merge SHA and waits for both
   CodeQL analyses on that SHA. Verify the tag and release under **Releases**.

## Recovery

- For a transient failure, rerun the failed jobs on the original merge commit.
  If CodeQL failed, rerun CodeQL first. A newer push cannot authorize publishing
  the failed commit.
- If the release commit itself is broken, do not publish it. Close out the
  failed proposal by removing its `autorelease: pending` label after verifying
  that no tag was created. Revert the unreleased manifest and changelog changes
  via PR, fix the code and let Release Please prepare a fresh proposal.
- If multiple merged PRs still have `autorelease: pending`, compare their
  merge commits with the published tags and remove the label only from stale
  or already published proposals before retrying.
- Correct a published release with a new version. Published tags and assets
  are immutable for releases created after the repository setting was enabled.
