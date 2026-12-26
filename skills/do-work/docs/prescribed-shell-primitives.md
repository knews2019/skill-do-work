# Prescribed Shell Primitives

Use `<skill-root>/tools/do-work-cli.sh help <command>` for flags. Stop on missing, failed or malformed tooling. Never replace a failed operation with hand-written commands.

## Lifecycle timing

Use `record-timing-event` for a completed interval or `run-timed-command` to time a child. Keep tokens, secrets and user-controlled paths out of `--operation`, `--agent` and `--revision`. These fields are stored unredacted. The REQ's Timing section prints `--operation` verbatim.

## Per-file untracked inventory

Any step that inspects untracked paths individually must receive individual files. Plain `git status --porcelain` may collapse a wholly untracked directory into one directory row, hiding every file beneath it.

- Prefer `git ls-files --others --exclude-standard` when only untracked, non-ignored files are needed.
- Use `git status --porcelain --untracked-files=all` (`-uall`) when tracked and untracked states must share one inventory.
- When filenames may contain spaces, quotes, newlines, or rename/copy provenance, consume `git ... -z`; never store NUL-delimited output in command substitution, and consume the second path carried by rename/copy records.
- A check for tracked files that should be ignored is separate: feed tracked paths to `git check-ignore --no-index`. Do not apply an untracked skip list before a tracked-artifact check.

## Protected inventory

Use `<skill-root>/tools/do-work-cli.sh protected-inventory start --output-rows` for `<tag>\t<path>` rows and `protected-inventory associate --output-rows` for `<owner>\t<path>` matches. If either cannot run, stop and report the failure. Never inventory or associate by hand. Keep each run's quarantine across both calls. A missing match never clears a quarantined path.

Tag legend:

- **M** — modified (a renamed path is tagged M too: read its diff, don't re-read it as new content)
- **A** — added, covering both staged-new and untracked
- **D** — deleted
- **X** — non-deleted excluded path: secret-shaped, secret-derived, or an ambiguous addition beside `X`/`XD`
- **XD** — deleted excluded path: secret-shaped, or derived from a secret-shaped origin

Secret-shaped matching is case-insensitive and applies to the basename only: `.env*` or `*.env`, `*credential*`, `*.pem`/`*.key`/`*.p12`/`*.pfx`, and `*secret*`. Thus `.ENV`, `credential.txt`, `AuthCredentials.json`, `private.PEM`, and `UPPER-SECRET.txt` are all secret-shaped, while an ordinary file beneath a directory named `secrets/` is not classified from the directory name alone.

Request records are never secret-shaped by name when their repository-relative path is beneath `do-work/queue/`, `do-work/working/`, `do-work/archive/`, or `do-work/user-requests/` and their basename matches `REQ-<digits>-<nonempty-slug>.md`. Check the root and the basename case-sensitively, including for records nested under an archived UR. The exception applies to each path's own name. A secret-shaped rename or copy origin still protects its destination, and the ambiguity rule still protects additions beside any `X` or `XD` row.

Read each tag class this way, and no other way:

- **Modified files**: Read the `git diff` for each file. Understand what changed and why.
- **New/untracked files**: Read the file contents. Skip binary files (detect by extension: images, compiled assets, archives). For large files (>500 lines), read the first 100 lines and last 50 lines to understand purpose.
- **Deleted files (`D`)**: Note the path and what the file likely was (infer from path and name).
- **Excluded files (`X`)**: Note the path and the tag only. Do not read, diff, stage, or commit the file, and do not relax that because the name looks ordinary — an addition promoted by the ambiguity rule carries the same prohibition as a secret-shaped one.
- **Deleted excluded files (`XD`)**: Note only the path and that it is deleted. Do not run `git diff`, `git show`, `git log -p`, or any equivalent that reads, reconstructs, or displays former contents.

With any X or XD, remaining additions are ambiguous and count as X. Only a writing action may stage a verified XD deletion. Association includes in-flight work and normalized terminal successes, excludes queue metadata and keeps partial matches. Report unparseable summaries.

## Merge-aware commit diff

Before treating a REQ's `commit:` hash as a diff source, invoke `<skill-root>/tools/do-work-cli.sh show-commit-diff --commit <commit>`. It resolves the argument with `git rev-parse --verify <commit>^{commit}`, tests for a second parent with `git rev-parse --verify -q <commit>^2` — both handed to `git` as argv, with no shell in between to quote for — and emits `git show --first-parent -m` for a merge or ordinary `git show` otherwise. A normal show of a merge produces a combined view that is commonly empty, so it cannot be used as evidence that the REQ changed nothing.

An orchestrated worktree build is different: the owner passes `<pre>..<merge_hash>` and the reader uses that range. Do not rediscover an endpoint from `HEAD`.

## Commit file listing

When command output will be consumed strictly as paths, start from:

```bash
git diff-tree --no-commit-id --name-only -r -m <commit>
```

This prints no commit header and no message, so message text cannot become a phantom filename, and `-m` is what makes it list a merge's paths at all — without it a merge prints nothing. Two inputs need more than the form above: the repository's first commit prints nothing without `--root`, and a filename carrying a double quote, a backslash, a control character or (under the default `core.quotePath`) a non-ASCII byte comes back C-quoted without `-z`; a plain space does not trigger quoting. On a merge, `-m` prints a path once per parent that changed it, so a path changed on both sides appears twice — de-duplicate before counting. `git show --name-only --format=` is acceptable for a commit known to have one parent when a caller genuinely needs `show`, and it lists a root commit's paths without extra flags; never point it at a merge, where it prints the combined diff — nothing for a conflict-free merge, only the conflict-resolved paths otherwise — and a path-only consumer reads either as the whole truth. No shipped file runs the form above as printed; the three Go readers each carry what their own input needs: gate evidence walks every commit after a green gate with `-m -z`, the Git transaction reads back the commit it just made with `--root -z` and no `-m`, and finalization matches candidate commits against a recorded diff digest with neither.

## Local Git ignore

For genuinely transient paths that must stay local to the consuming checkout, invoke the shipped helper rather than editing the project's committed `.gitignore`:

```bash
<skill-root>/tools/do-work-cli.sh add-local-git-exclude --probe-path '<path>' --pattern '**/<path>'
```

Use `git rev-parse --git-path`; constructing `<repo>/.git/info/exclude` breaks linked worktrees and submodules. The `**/` prefix keeps an interior-slash pattern and a cwd-relative `git check-ignore` probe aligned from subdirectories. The command makes an untracked path ignorable, not a tracked path safe: a caller whose requirement is “must never be committed” also checks `git ls-files -- <path>` and asks the user to untrack it when necessary. A mere build artifact can skip that tracked-file check.

## Verified exact publication

Verify the exact destination and its contents before claiming success or removing a staged source. Check for collisions first. Both `ln` and `mv` can succeed by placing the payload inside an existing directory. Never overwrite another owner’s files or remove their staging area.

## Atomic download publication

Never download incrementally into the final path when presence or size is later treated as success. The shipped helper downloads to a private adjacent temporary file, publishes by rename only after the transfer succeeds, and preserves failures:

```bash
<skill-root>/tools/do-work-cli.sh atomic-download --source-url "$source_url" --target-path "$target_path"
```

The helper retries transient failures itself (`--retry 3 --retry-delay 2 --retry-max-time 60`), so a rate-limited host — a sustained codeload 429, for instance — does not fail a caller that would have succeeded a moment later. Plain `--retry` has treated 429 as transient since curl 7.51.0; `--retry-all-errors` is deliberately not used because it would raise the required curl version to 7.71 without adding anything here.

When `GH_TOKEN` or `GITHUB_TOKEN` is non-empty, automatic bearer authentication is limited to HTTPS on `github.com`, `api.github.com`, `codeload.github.com`, and `raw.githubusercontent.com`, on the default port or port 443 and without URL user information. `GH_TOKEN` takes precedence. Other destinations, including configured upstream mirrors, receive no GitHub token. Authenticated downloads use the shared Go downloader, which removes authorization on redirects outside that trust boundary; anonymous downloads continue to use curl. Both paths retain transient retries and private staging. The upstream archive downloader applies the same credential and redirect policy.

Cleanup never converts a failed download into success. When review occurs between download and publication, later command blocks must re-derive the deterministic reviewed path and verify it exists; they must not silently download again.

The downloader refuses occupied destinations except interrupted zero-byte regular files.

## Report image batch publication

Use `tools/do-work-cli.sh --repo-root <project-root> generate-report-image-batch <report-directory> <style-brief> <target-name>:<prompt> …` with bare filenames and an absent `generated/` directory. Use the verified directory from the typed result. Only the explicit all-failed fallback calls for hand-authored diagrams. Never infer freshness from file presence or run a replacement batch by hand.

## Raw text before shell quoting

Never place raw user or imported text inside a shell command string. Derive a sanitized token as a text operation first, then substitute only that safe token into the command. An apostrophe is enough to break naïve single-quote interpolation; command syntax inside the text can then execute rather than remain data.

## Diff output filtering

Do not use a bare `diff -x NAME` to hide one generated file: `-x` matches file and directory basenames, so a same-named source directory disappears too. Run the diff without that exclusion and filter the emitted artifact path specifically.

## State across command blocks

Prescribed command blocks are independent invocations. Shell variables, traps, and random `mktemp` paths from an earlier block are unavailable later. Every block re-derives deterministic paths and re-validates inherited artifacts. When a value cannot be derived (for example a captured merge endpoint), the action carries the literal in its durable/context record and re-types it; it never expands a variable assumed to survive.
