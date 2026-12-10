---
id: REQ-864
title: 'Addendum: changelog-entry releases refuse an emit path inside the repository and drop the fence scanner'
status: claimed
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
