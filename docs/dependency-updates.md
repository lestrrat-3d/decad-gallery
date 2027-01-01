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

Module changes invalidate the spur generation record. Whoever bumps Decad MUST dispatch a fresh agent to regenerate the
spur Go code, following [model pipeline section 3](model-pipeline.md#3-emit-go-from-the-checked-steps):

1. Commit the manifest updates.
2. Prepare the bundle and give it to the fresh agent. NEVER edit the emitted Go by hand.
3. Validate the output, copy it into `models/spurgear/`, run the focused checks, and record it.
4. Commit the regenerated files and record as a separate commit.

Open a dedicated pull request with both commits. Changes to
`go.mod` or `go.sum` select broad and full repository CI coverage. CI also checks the spur generation record.

## Untagged revisions

Decad and Sketch currently publish untagged commits as Go pseudo-versions.
Dependabot recognizes pseudo-version syntax, but its Go version finder enumerates tagged module versions
and keeps the existing version when that list is empty. It therefore cannot discover their newer untagged commits.
The repository-owned updater resolves each `@main` through Go instead.

See GitHub's
[Dependabot options](https://docs.github.com/en/code-security/reference/supply-chain-security/dependabot-options-reference)
and the [Go module version fetcher](https://github.com/dependabot/dependabot-core/blob/main/go_modules/lib/dependabot/go_modules/package/package_details_fetcher.rb).
