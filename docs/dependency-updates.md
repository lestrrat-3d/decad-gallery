# Decad dependency updates

Run `python3 scripts/update_decad.py` from a dependency update worktree when Gallery needs new Decad or Sketch revisions.
The command asks Go to resolve the `main` branch of Decad and of Sketch directly from their VCS sources once each, then
uses those versions for the root module, which includes `tools/render`. Go updates and tidies `go.mod` and `go.sum`.
Only the revision lookup uses `GOPROXY=direct`; immutable module downloads retain the caller's proxy configuration.
The command verifies the declared and selected versions of both modules, rejects local Decad or Sketch replacements,
and checks the checksums.
If a Go command or verification fails, it restores `go.mod` and `go.sum` to their previous contents.
Use `--revision <published-commit-or-version>` and `--sketch-revision <published-commit-or-version>` to reproduce a
specific dependency update.

## Automated bump

`.github/workflows/update-decad.yml` runs daily and on demand. When Decad `main` differs from the pin, it updates the
module files, runs the spur step, renders every model with the old and the new version on one runner, and opens or
updates one pull request on the `auto-bump/decad` branch. The pull request's own checks run the tests.

The pull request is a draft titled `STOPPED: ...`, without regenerated images, when a model or the spur step fails, or
when a body reading changes: volume or area by more than both stated error bounds plus 1e-9 of the value, a bounds
coordinate by more than 1e-6 mm, or the face count, solid flag or an error. The description also lists renders that
became more than 1.5 times and 30 s slower. Readings cover rendered bodies only.

The spur step, `scripts/ci/decad_bump_spur.py`, keeps the checked-in spur Go files and records them against the new
module files when they build and pass the spur tests. It does not emit new code, so for these pull requests the record
does not mean that the Go files were emitted against the new Decad. Replace that script to change this.

The workflow needs a GitHub App installed on this repository with read and write access to contents and pull requests,
and the secrets `DECAD_BUMP_APP_CLIENT_ID` and `DECAD_BUMP_APP_PRIVATE_KEY`. A push made with the default workflow
token would start no pull request checks. Without the secrets the first job fails and nothing else runs.

## Manual dependency pull requests

Module changes invalidate the spur generation record. Follow the
[model pipeline](model-pipeline.md#3-emit-go-from-the-checked-steps) to prepare a fresh spur emission, validate the emitted
Go files, and record them after the focused checks pass.

Open a dedicated pull request with the manifest updates and the regenerated spur files and records. Changes to
`go.mod` or `go.sum` select broad and full repository CI coverage. CI also checks the spur generation record.

## Untagged revisions

Decad and Sketch currently publish untagged commits as Go pseudo-versions.
Dependabot recognizes pseudo-version syntax, but its Go version finder enumerates tagged module versions
and keeps the existing version when that list is empty. It therefore cannot discover their newer untagged commits.
The repository-owned updater resolves each `@main` through Go instead.

See GitHub's
[Dependabot options](https://docs.github.com/en/code-security/reference/supply-chain-security/dependabot-options-reference)
and the [Go module version fetcher](https://github.com/dependabot/dependabot-core/blob/main/go_modules/lib/dependabot/go_modules/package/package_details_fetcher.rb).
