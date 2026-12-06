# REQ-826 hand-back

Route B. Branch t3/preserve-staged-missing-files at 546e3a144629690f2c1a7c64df3f9e79b2ad8849, based on 3bc1facd. Builder worktree is clean.

## Commits

- RED 9df30cd05fb4416ebc162c346584837ba21ae269 pins both refusal paths and confirms already-staged deletions succeed.
- GREEN 546e3a144629690f2c1a7c64df3f9e79b2ad8849 checks for cached additions before staging a deletion.

## Files

- skills/do-work/tools/do-work-cli/internal/corehelpers/git_helpers.go
- skills/do-work/tools/do-work-cli/internal/corehelpers/git_helpers_test.go
- Proposed working REQ, preflight and focused probes, and command logs are in /tmp/work-2026-12-06-123947/826/.

## Scope changes

None.

## Red-green evidence

On RED, dry-run reported success and mutation removed the index entry. On GREEN, both refused and the staged bytes matched after each call. Normal tracked and already-staged deletion cases passed.

## Verification

- Preflight passed and was recorded by advance in the private scratch clone. Its baseline and gate record are scoped to that clone. The canonical gate at 43736577 was supplied by the coordinator, exit 0 in 141 seconds.
- REQ-826-probe.sh, go test -count=1 ./internal/corehelpers/..., quiet grep audit and git diff --check passed.
- The integrator owns the next canonical gate run.

## Decisions

Keep the extra check in the shared precheck and disable rename detection in the cached additions diff so that a staged rename destination is treated as an addition. No commit trailer was supplied.

## Discovered Tasks

None.

## Proposed CHANGELOG entry

**Protect staged additions from deletion.**

Installed copies of stage-exact-deletion preserve staged additions when their working copies disappear, in both dry-run and mutation modes.

## Proposed lesson

- A worktree deletion describes a change relative to the index. Check for a cached addition before removing that index entry.
