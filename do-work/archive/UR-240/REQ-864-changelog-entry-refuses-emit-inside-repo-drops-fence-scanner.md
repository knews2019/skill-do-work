---
id: REQ-864
title: 'Addendum: changelog-entry releases refuse an emit path inside the repository and drop the fence scanner'
status: completed
created_at: 2026-12-10T15:27:26Z
user_request: UR-240
domain: backend
prime_files: [_dev/primes/prime-releases.md, skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
required_lessons: [_dev/primes/lessons-releases.md]
impact: impact-user-visible
effort_estimate: effort-mechanical
tdd: true
maintenance: false
addendum_to: REQ-859
estimate:
  p50_active_minutes: 5
  confidence: high
  calculated_at: 2026-12-10T15:31:02Z
  basis:
    - trivial short-circuit
claimed_at: 2026-12-10T15:30:48Z
route: A
review_at: 2026-12-10T15:53:08Z
remediation_at: 2026-12-10T15:58:24Z
re_review_at: 2026-12-10T15:58:24Z
kb_status: pending
heavy_verified_at: 2026-12-10T16:05:00Z
heavy_verified_revision: 7b01d929b3fa783799ce88582f4b647f7e06eabc
commit: 7b01d929b3fa783799ce88582f4b647f7e06eabc
completed_at: 2026-12-10T16:10:33Z
release_at: 2026-12-10T16:10:33Z
---
# Addendum: Changelog-Entry Releases Refuse an Emit Path Inside the Repository and Drop the Fence Scanner

## What

Two fixes to REQ-859 (`finalize --auto-manifest --changelog-entry` builds the release payloads from one entry file). F1: refuse an `--emit` path inside the repository before anything is written, so the payload folder can never land in the repository and stop `recover`. F2: delete the fenced-code-block scanner from the release-heading search, because it is the last open review finding and this repository's changelog has no fenced blocks.

## Detailed Requirements

The user picked both fixes after a code review on 2026-12-10:

> F1 emit guard (Recommended), F2 delete fence scanner

The question named them as:

> F1 = refuse an --emit path inside the repository; F2 = delete the fenced-code-block scanner.

### Capturer's notes, not the user's words

- **F1 evidence.** `containedOrAbsolute` (`internal/finalization/finalization_journal.go:358`) resolves a relative `--emit` inside the repository. `buildReleaseFromChangelogEntry` then creates `<emit>.release-<random>/` beside it (`finalization_auto_manifest.go`, the `os.MkdirTemp` call). REQ-859's Sol review (`do-work/runs/work-2026-12-08-115857/REQ-859-review-sol.md`, F5) reproduced it: with `--emit do-work/working/manifest.json` the command succeeds, then `recover` refuses with `FINALIZATION-DISCOVERY-AMBIGUOUS`, and the generated payload files alone still trigger it. `actions/work-reference.md` (Changelog Entry Procedure) and `actions/work-finalization-reference.md` Step 8 item 5 already say `--emit` goes outside the repository; the code does not check it.
- **F1 shape (a suggestion, the builder decides).** With `--changelog-entry`, refuse an `--emit` whose folder is the repository root or inside it, as one more case in `judgedInputProblem` or at the top of `buildReleaseFromChangelogEntry`, before any write. Compare symlink-resolved paths (`filepath.EvalSymlinks` on the emit folder and the repository root), because on macOS `/tmp` resolves to `/private/tmp`. Whether a hand-built `--release-manifest` run gets the same guard is the builder's call; record it in `## Decisions`.
- **F2 evidence.** `releaseHeadingOffsets` toggles a fence on any line that starts with three backticks or tildes. Sol's fix check (`do-work/runs/work-2026-12-08-115857/REQ-859-recheck-sol.md`) still found unusual fences it mis-reads. `CHANGELOG.md` has zero fenced lines (checked 2026-12-10).
- **F2 shape.** Delete the fence handling and match `## X.Y.Z` heading lines directly. An entry file with a second heading line, fenced or not, is then refused, which is the safe direction. Delete the tests that pin the fence behavior and keep one test that a second heading in the entry file is refused.
- Keep everything else REQ-859 built: mirror discovery through the planner, the per-run release folder, the refusals.

## Red-Green Proof

**RED prompt/case:** A Go test in `internal/finalization/` runs `finalize --auto-manifest REQ-NNN --transition complete --terminal-status completed … --changelog-entry <entry.md> --emit <path inside the fixture repository>`.
**Why RED now:** The command succeeds and writes `<emit>.release-*/` inside the repository.
**GREEN when:** The command refuses with a typed finding that names the emit path, and no release folder exists afterwards. The same call with an `--emit` outside the repository still emits a manifest that finalizes to `cleanup_complete`. An entry file holding a second `## X.Y.Z` line inside a fenced block is refused.
**Validation:** Inferred during capture.

## Decisions

- **D-01** (DECIDE & STATE, builder): the in-repository `--emit` guard applies only to `--changelog-entry`. Reason: only that route creates the release payload folder beside the emitted manifest; a hand-built `--release-manifest` run uses payloads the caller already supplied.
- **D-02** (DECIDE & STATE, builder): both folders are resolved with `filepath.EvalSymlinks`, and the emit folder and its ancestors are compared with the repository root by filesystem identity. Reason: a test showed that on macOS a differently capitalized path names the same folder, so resolved path strings can differ.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** Red-green plan from the request: a test per fix, then the smallest guard and the scanner deletion (hand-back D-01, D-02).
- [x] **[APPLY]:** Two files changed in commit 6fe7aecd, inside the request's named package.
- [x] **[UNIFY]:** git diff --stat main...HEAD reviewed; go build, go vet, gofmt and the focused finalization tests passed.

## Full Context

See `do-work/user-requests/UR-240/input.md` for complete verbatim input.

## Implementation Summary

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest_test.go` (modified)

**What was done:** `finalize --auto-manifest --changelog-entry` now refuses an `--emit` folder that is the repository root or inside it, before any write, with a finding that names the path. The fenced-block scanner is deleted, so a second `## X.Y.Z` line in an entry file is refused whether fenced or not. Builder: `gpt-6.2-astra` (effort high), hand-back `do-work/runs/work-2026-12-10-150622/REQ-864-handback.md`, merge range `19dd12c3..6f56e936`.

## Qualification

Passed — qualify record satisfied for merge range `19dd12c3..6f56e936`. Route A: no Scope comparison.

## Testing

**Focused tests:** `bash do-work/runs/work-2026-12-10-150622/REQ-864-probe.sh` (`go test -p 1 ./internal/finalization/ -run 'AutoManifest|ChangelogEntry|Release'`, about 21 s) passed in the builder's worktree and in the test-gate probe. The builder's red-green record: both new tests failed before the change and pass after it.

**Repository gate:** `bash _dev/tests/maintainer-verify.sh` at `0ce78415` (merge `6f56e936` plus run artifacts), from the detached drain-head checkout. First run: exit 1, 157 s, only on a per-file time budget (`internal/finalization/finalization_recovery_test.go` 30.74 s against 30 s, a file this change does not touch) while both reviewers ran Go tests. Retry: exit 0, 151 s.

**After the fix round (merge `7b01d929`):** the same focused probe passed in the builder's worktree and in Sol's fix check. Repository gate at `7b01d929` from the detached drain-head checkout: runs 5 and 6 exit 1 only on a per-file time budget for `internal/gittransaction/exact_commit_test.go` (39.07 s, then 32.46 s, against 30 s; a file this change does not touch) at load 4.7 to 7.3. Run 7 after the load fell below 4: exit 0, 136 s.

## Review

**Overall: 77% (Carbon), 60% (Sol)** | 2026-12-10T15:53:08Z

Reviewers, both blind: `gemini-4-carbon` (effort high; provider reported `gemini-4-carbon-high`) REQUEST-CHANGES, and `gpt-6.2-sol` (effort high, second review because this code writes release files) REQUEST-CHANGES. Full reports: `do-work/runs/work-2026-12-10-150622/REQ-864-review-carbon.md` and `REQ-864-review-sol.md` in the same folder.

| Dimension | Carbon | Sol |
|-----------|-------|-----|
| Requirements | 85% | 78% |
| Code Quality | 82% | 72% |
| Test Adequacy | 80% | 82% |
| Scope | 100% | 100% |
| Risk | Low | Critical |
| Acceptance | Partial | Partial |

**Parent decision under the Blocking bar:** B1 blocks. Both reviewers reproduced it independently, and it meets the bar twice: the request names the repository root as a refused `--emit`, and a symlinked output file writes a manifest inside the repository and then stops `recover`, the exact harm the request exists to prevent. Everything else is below the bar and stays report only with the reviewers' ratings kept.

**Important findings:**
- B1 (Carbon F1, Sol F1 and F2): the guard in `internal/finalization/finalization_auto_manifest.go` checks only the emit path's parent folder. `--emit <repositoryRoot>` writes temporary folders beside the repository and fails late with an untyped "is a directory"; a symlinked `--emit` file pointing into the repository writes the manifest there and `recover` then refuses — impact-critical (Sol's rating; Carbon rated it impact-user-visible). Blocking, sent to one remediation round.

**Minor findings:**
- Carbon F2: `containedOrAbsolute` refuses a relative `..` emit path that points outside the repository (pre-existing) — impact-user-visible → report only
- Carbon F3: tests omit a `..` subcase and an unfenced-plus-fenced pair — impact-negligible → report only
- Sol F3: insertion can land inside a fenced example in a consumer changelog whose fence precedes the first real release; the Changelog Entry Procedure (`skills/do-work/actions/work-reference.md:733`) and a code comment still describe the old behaviour — impact-user-visible → report only

**Acceptance:** Partial — both reviewers confirmed the named refusal cases, the fence-scanner deletion, and an outside emit finalizing to `cleanup_complete`; B1 fails the pre-write refusal for the repository root and a symlinked output file.
**Restatement sweep:** the emit rule was already stated in `work-finalization-reference.md` and `work-reference.md`; Sol F3 lists the stale insertion wording.
**Suggested testing:** regression cases for `--emit <repositoryRoot>`, `--emit .` and a symlinked output file, with assertions that catch a write followed by cleanup.
**Follow-ups created:** None (B1 goes to remediation; 3 findings report only)

**Fix check (2026-12-10T15:58:24Z):** `gpt-6.2-sol` (effort high), blind, range `85037952..7b01d929`: VERDICT FIXED, no findings (`do-work/runs/work-2026-12-10-150622/REQ-864-recheck-sol.md`). B1 is closed; no blocking finding remains.

*Reviewed by review-work action (gemini-4-carbon and gpt-6.2-sol), Blocking bar applied by the coordinator*

## Remediation

**Attempt 1 (first build):** `gpt-6.2-astra` (high), commits `6fc7f0f1` and `6fe7aecd`, merged `19dd12c3..6f56e936`. Carbon and Sol reviews: REQUEST-CHANGES with one blocking finding (B1, the guard checked only the emit path's parent folder, so the repository root and a symlinked emit file slipped past it).

**Attempt 2 (one fix round):** the same Astra builder thread in the same worktree, commit `6784d511`, re-merged `85037952..7b01d929` (cumulative range `19dd12c3..7b01d929`). The guard now refuses a directory or symlink emit target with `FINALIZATION-AUTO-INPUT` before any write, and resolves the path before the ancestor walk. Sol fix check: FIXED. Result: no blocking finding remains, so the request completes as `completed`.

## Heavy Verification Plan

- **Base revision:** `19dd12c37489e75230e4c9ad503eac48932d1a59`
- **Target revision:** `7b01d929b3fa783799ce88582f4b647f7e06eabc`
- **Planned per merge commit and unioned:** the cumulative range also holds sibling commits from other sessions, so each REQ-864 merge was planned on its own first-parent range: `19dd12c3..6f56e936` and `85037952..7b01d929`. Both select the same four lanes.
- **Lanes:**
  - `do-work-cli-integrations` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — reasons: the two changed Go files match subtree `skills/do-work/tools/do-work-cli`
  - `staged-skills` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — reasons: the two changed Go files match subtree `skills`
  - `updater` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — reasons: the two changed Go files match subtree `skills/do-work/tools/do-work-cli`
  - `installer` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — reasons: the two changed Go files match subtree `skills/do-work/tools/do-work-cli`

## Heavy Verification Result

- **Target revision:** `7b01d929b3fa783799ce88582f4b647f7e06eabc`
- **Execution revision:** `7b01d929b3fa783799ce88582f4b647f7e06eabc` (detached drain-head checkout, 2026-12-10)
- `do-work-cli-integrations`: exit 0, 98 s, executed, not skipped
- `staged-skills`: exit 0, 41 s, executed, not skipped
- `updater`: exit 0, 73 s, executed, not skipped
- `installer`: exit 0, 40 s, executed, not skipped

## Lessons Learned

**What worked:** Two blind reviewers on different model families reproduced the same escape (B1) on their own, which made the blocking call easy to justify. The fix round stayed in the same builder thread and worktree and took one commit.
**What didn't:** The first guard checked only the parent folder of the `--emit` path. A path that is itself the repository root, or a symlink into the repository, passed the check and wrote files before failing late.
**Worth knowing:** A guard on a write target must judge the target itself: refuse a directory or symlink with `os.Lstat`, resolve the path with `filepath.EvalSymlinks`, and only then walk ancestors. A parent-folder check alone misses the root and every link.

## Orientation

`buildReleaseFromChangelogEntry` in `skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest.go` refuses an `--emit` path inside the repository with `FINALIZATION-AUTO-INPUT` before any release folder, planner scratch or manifest is written. It rejects a directory or symlink target, resolves the path, and walks its ancestors with `os.SameFile` against the repository root. New changelog entries insert above the first release heading; the old fence scanner is gone.
