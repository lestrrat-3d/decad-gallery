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

## Dependency pull requests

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
