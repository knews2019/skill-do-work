---
id: REQ-815
title: 'stage-exact-deletion checks the path before it stages anything'
status: completed
created_at: 2026-12-05T10:19:49Z
user_request: UR-219
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
tdd: true
route: A
maintenance: false
impact: impact-user-visible
effort_estimate: effort-mechanical
write_set: [skills/do-work/tools/do-work-cli/internal/corehelpers/git_helpers.go, skills/do-work/tools/do-work-cli/internal/corehelpers/git_helpers_test.go, docs/product-requirements/core-cli.md, skills/do-work/actions/commit.md]
estimate:
  p50_active_minutes: 10
  confidence: medium
  calculated_at: 2026-12-05T10:55:08Z
  basis:
    - Route A
    - 3-file write set
    - 4 acceptance criteria
claimed_at: 2026-12-05T10:52:35Z
dispatch_at: 2026-12-05T10:52:54Z
builder_handback_at: 2026-12-05T12:04:49Z
integration_at: 2026-12-05T12:05:11Z
review_at: 2026-12-05T12:20:07Z
kb_status: pending
commit: 620ec97242ba6250522d2e4cd29ee90237b9a29b
heavy_verified_at: 2026-12-05T12:23:40Z
heavy_verified_revision: 620ec97242ba6250522d2e4cd29ee90237b9a29b
completed_at: 2026-12-05T12:24:04Z
release_at: 2026-12-05T12:24:04Z
---
# Stage-exact-deletion Checks the Path Before it Stages Anything
## What
A real `stage-exact-deletion` run calls `git add -u -- <path>` first and checks the result afterwards (`internal/corehelpers/git_helpers.go`, near lines 134-140). When the path is a modified file or a folder, Git stages that content, the command reports `DELETION-STAGE-VERIFY-FAILED`, and the staged content stays. Only `--dry-run` checks first.
## Requirements
- The real run checks `exactWorktreeDeletion` before `git add`. A path that is not one exact unstaged tracked deletion is refused with the index unchanged.
- The real run stages with a command that can only record the deletion of that one path (for example `git rm --cached --quiet -- <path>` under `--literal-pathspecs`), so a race between the check and the stage still cannot stage content.
- Lock-in tests: a modified tracked file and a folder of tracked files are each refused, and `git diff --cached --name-only` stays empty.
- When this REQ completes, update the Known gap line of the rule `### stage-exact-deletion stages one exact deletion` in `docs/product-requirements/core-cli.md`. If no Known gap line remains in that file, set the `core-cli` row of `docs/product-requirements/areas.md` to `covered`.
## Why
`prescribed-shell-primitives.md` calls it cached-metadata-only deletion staging, and `commit.md` says protected paths are never staged by any command. The owner ruled on 2026-12-05 to fix the code.
## Red-Green Proof
**RED prompt/case:** In `git_helpers_test.go`, modify a tracked file and run `stage-exact-deletion --path` on it.
**Why RED now:** `git add -u` stages the modification before the check fails.
**GREEN when:** The command refuses and the index is unchanged.
**Validation:** Checked during the core-cli baseline on 2026-12-05.
## Required Lessons — Dropped for Budget
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — cost 10,000 tokens (over the 2,000 budget; `slugged: partial`, so no targeted form). Matching reason: its index row covers do-work-cli internals, alternate writers and exact-basename authority.

## Capture Decisions
- `effort-mechanical`: a focused change in the named files.
- No `depends_on`, no `priority`.
## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [x] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [x] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: see `do-work/user-requests/UR-219/input.md` (owner answers from the core-cli baseline).*

## Decisions

- **D-01** Use `TestStageExactDeletionRefusesModifiedFile` and `TestStageExactDeletionRefusesTrackedDirectory` for the focused probe. Each test checks the refusal and the cached diff.
- **D-02** Run the literal worktree deletion check before either mode can stage anything. On a real run, use nonrecursive `git rm --cached` without force, so Git removes only an index entry and retains its staged-content safeguard. Disable the worktree diff's implicit index refresh and keep the existing refusal codes.
- **D-03** Remove the REQ-815 Known gap line from `docs/product-requirements/core-cli.md` as required by the REQ. The capture-time write set listed only the Go files. The coordinator owns the area status.
- **D-04** (integrator, review fix) Fix review F2 and F3 on the builder branch (`926d0c9d`, re-merged at `620ec972`): add `TestStageExactDeletionRefusalLeavesIndexBytesUnchanged` so the read-only precheck is pinned, and correct the stale `git add` wording in `docs/product-requirements/core-cli.md` and `skills/do-work/actions/commit.md`. Both are small and make the shipped prose match the code.
- **D-05** (integrator) Keep the review F1 behaviour: a path not in the index now reports `DELETION-STAGE-VERIFY-FAILED` instead of `HELPER-USAGE`, same exit 2. The new code is more accurate, so only the Implementation Summary and the changelog say it. F4 (a `git rm --cached` failure reports `HELPER-USAGE`) was there before this change and is now reachable only by a race -> report only.

## Implementation Summary

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/corehelpers/git_helpers.go` (modified) — `handleStageDeletion` runs the literal worktree deletion check (`exactWorktreeDeletion`) before either mode can stage anything, then stages with nonrecursive `git --literal-pathspecs rm --cached --quiet -- <path>` instead of `git add -u`. The check runs `git diff` with `diff.autoRefreshIndex=false`, so it never writes the index. Both checks read the path with `--literal-pathspecs`. Finding codes are unchanged except one: a path that is not in the index (never tracked, untracked, or missing) now gets `DELETION-STAGE-VERIFY-FAILED` where the old `git add -u` failure gave `HELPER-USAGE`; the exit code stays 2 (review F1).
- `skills/do-work/tools/do-work-cli/internal/corehelpers/git_helpers_test.go` (modified) — new `TestStageExactDeletionRefusesModifiedFile` and `TestStageExactDeletionRefusesTrackedDirectory`; each asserts the refusal and an empty `git diff --cached --name-only`. Review fix D-04: new `TestStageExactDeletionRefusalLeavesIndexBytesUnchanged` touches a tracked file without changing it and asserts a refused stage leaves `.git/index` byte-identical.
- `docs/product-requirements/core-cli.md` (modified) — removes the REQ-815 Known gap line under `### stage-exact-deletion stages one exact deletion`. Review fix D-04: the rule says the already-staged case succeeds "without changing the index" (not "without running `git add`"), names `git rm --cached`, and the Proof line lists the three new tests.
- `skills/do-work/actions/commit.md` (modified, review fix D-04) — the Step 5 sentence about the exact-deletion guard no longer mentions `git add -u` and says a refused path leaves the index unchanged.

**What was done:** a real `stage-exact-deletion` run now refuses a path that is not one exact unstaged tracked deletion before the index changes, and stages with a command that can only remove one index entry. Built on `worktree-agent-REQ-815-stage-exact-deletion-checks-before-staging` (RED `04a9f22b`, GREEN `465ddac4`), merged at `11fa09c0`; the review fix (`926d0c9d`) re-merged at `620ec972` (cumulative range `f31277c4..620ec972`).

**Builder decisions:** D-01 to D-03 are already in this file's `## Decisions` section (the builder wrote them there, and ticked the P-A-U boxes); the hand-back repeats them in short form and adds nothing new.

## Discovered Tasks

None (from the builder hand-back).

## Qualification

**Passed** — `advance --diff-range f31277c4..11fa09c0` recorded the `qualify` gate record as satisfied (no findings).

**Requirement trace against the diff** (`git diff f31277c4..11fa09c0 --stat`: 3 files, +63/-13):
- "The real run checks `exactWorktreeDeletion` before `git add`" — `git_helpers.go:129` runs `exactWorktreeDeletion` after the already-staged short cut and before the `dryRun` branch, so both modes refuse a path that is not one exact unstaged tracked deletion before any index write. The real run keeps `DELETION-STAGE-VERIFY-FAILED`, the dry run keeps `DELETION-DRY-RUN-NOT-DELETED`.
- "A path that is not one exact unstaged tracked deletion is refused with the index unchanged" — the check is `git -c diff.autoRefreshIndex=false --literal-pathspecs diff --name-status -z`, which reads only; `exactCachedDeletion` uses `diff --cached`, which does not refresh the index.
- "stages with a command that can only record the deletion of that one path" — `git_helpers.go:140` runs `git --literal-pathspecs rm --cached --quiet -- <path>`: no `-r`, so a folder is refused by Git itself, and no `-f`, so Git keeps its staged-content safeguard. `git rm --cached` only removes an index entry, so a race cannot stage file content.
- "Lock-in tests: a modified tracked file and a folder of tracked files are each refused, and `git diff --cached --name-only` stays empty" — `TestStageExactDeletionRefusesModifiedFile` and `TestStageExactDeletionRefusesTrackedDirectory` in `git_helpers_test.go`.
- "update the Known gap line ... in `docs/product-requirements/core-cli.md`" — the REQ-815 Known gap line is removed; the REQ-814 line stays, so `areas.md` is not touched here (REQ-816 sets the `core-cli` row, per the brief).

**Entry paths:** the only caller of `stage-exact-deletion` is `skills/do-work/scripts/stage-exact-deletion.sh`, which `skills/do-work/actions/commit.md:117` runs; both reach the one handler `handleStageDeletion`.

**Red-green check (integrator):** the RED commit `04a9f22b` (archive extract to scratch) fails both tests with "refusal changed index: \"first.txt\n\"" and "refusal changed index: \"tracked/first.txt\ntracked/second.txt\n\"", the stated reason.

**Scope comparison:** declared `write_set` = `git_helpers.go`, `git_helpers_test.go`, `docs/product-requirements/core-cli.md` (the last added by the builder, D-03, because the REQ requires the Known gap edit); touched = the same three files. No drift, no debug artifacts.

**After the review fix (D-04):** `qualify --diff-range f31277c4..620ec972` returned success. `scope-drift` does not apply: this Route A REQ has no `## Scope` list. The added file `skills/do-work/actions/commit.md` is now in `write_set`; it changes one sentence. The new test was checked by mutation: with `-c diff.autoRefreshIndex=false` removed from `exactWorktreeDeletion`, it fails with "refusal rewrote the index"; restored, it passes.

## Testing

**Tests run:** `bash _dev/tests/maintainer-verify.sh` at the merge `11fa09c0` (in the run's detached checkout, via `_dev/coordinated-runs/helpers/gate.sh`), then `advance --gate-arg bash --gate-arg _dev/tests/maintainer-verify.sh --gate-exit-status 0 -- --probe-file do-work/runs/work-2026-12-05-103058/REQ-815-probe.sh`. The same again at the review-fix merge `620ec972`. The shell case file `_dev/tests/prescribed-shell-cases/stage-exact-deletion.sh` is not run by any heavy lane, so the integrator ran it once by hand at `11fa09c0` with `DO_WORK_MAINTAINER_TIER=heavy`: "2 cases, 0 failures" (the review fix does not touch the Go code it drives).
**Result:** ✓ Gate exit 0 at `11fa09c0`, wall 152 s, load about 3.9 at the start. Gate exit 0 at `620ec972`, wall 151 s, load about 2.9. The focused probe passed at both merges (both `--- PASS` lines); the green-gate and run-blocked-check records are satisfied.

**Red-green validation (tdd):**
- `TestStageExactDeletionRefusesModifiedFile` — before (RED `04a9f22b`): FAIL, "refusal changed index: \"first.txt\n\"". After (GREEN `465ddac4`, merge `11fa09c0`): PASS.
- `TestStageExactDeletionRefusesTrackedDirectory` — before (RED `04a9f22b`): FAIL, "refusal changed index: \"tracked/first.txt\ntracked/second.txt\n\"". After: PASS.
- Both RED failures were seen by the builder and re-run by the integrator from an archive extract of `04a9f22b`.
- `TestStageExactDeletionRefusalLeavesIndexBytesUnchanged` (review fix D-04) — checked by mutation: FAIL "refusal rewrote the index" with `-c diff.autoRefreshIndex=false` removed; PASS with the code as merged. `go test -count=1 ./internal/corehelpers/` and `go vet` pass.

**New/updated tests:** `skills/do-work/tools/do-work-cli/internal/corehelpers/git_helpers_test.go` — three new tests (above). No other test changed.

**Heavy verification plan:** range `f31277c468a5b6c5ab811567b9f634fbb7ce00fb..620ec97242ba6250522d2e4cd29ee90237b9a29b` (first planned at `11fa09c0`, same lanes); selected lanes `do-work-cli-integrations`, `staged-skills`, `updater`, `installer` (argv and reasons in `## Heavy Verification Plan`).

## Review

**Overall: 94%** | 2026-12-05T12:20:07Z | Reviewer: Claude, the native Agent tool (general-purpose, foreground, no model override), because the builder was OpenAI Codex. Quick scan (Route A). Full report: `do-work/runs/work-2026-12-05-103058/REQ-815-review.md`.

| Dimension | Score |
|-----------|-------|
| Requirements | 98% |
| Code Quality | 96% |
| Test Adequacy | 85% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Verdict:** Approve.

**Asked checks:**
- Entry-path sweep: the only way in is `skills/do-work/scripts/stage-exact-deletion.sh` → `commands.go:62` → `handleStageDeletion`, run from `skills/do-work/actions/commit.md:117`. Other code that stages deletions (`exact_commit.go`, `git_transaction.go` finalization staging, `finalization_discovery.go` with a temporary index, `bkb_init.go`, the cleanup action) stages paths the caller already chose and never stages content that must stay out of the index, so none has this flaw. The integrator confirmed the single caller by grep.
- (a) In throwaway repos every refused path left `.git/index` byte-identical: modified file, tracked folder (two shapes), missing path, untracked file, a `:(glob)*` literal that is not deleted, a literal `*`, and two stat-only cases. (b) A clean deleted file stages only `D <path>` (exit 0); an already-staged deletion returns `DELETION-ALREADY-STAGED` (exit 0). (c) The precheck never writes the index, and `git rm --cached --quiet` has no `-r` and no `-f`, uses `--literal-pathspecs` and takes one path. (d) Exit codes are unchanged; finding codes are unchanged except F1.
- Anti-bloat count: 0 helpers, options or files beyond the REQ; the two builder tests are the ones the REQ named.

**Findings:**
- F1 (minor): `git_helpers.go:129` — a path not in the index now reports `DELETION-STAGE-VERIFY-FAILED` instead of `HELPER-USAGE` (exit 2 both), while the summary said codes were unchanged. Kept (D-05): the new code is more accurate; the Implementation Summary and the changelog now say it.
- F2 (minor): `docs/product-requirements/core-cli.md:621` said "without running `git add`" and its Proof line missed the new tests; `skills/do-work/actions/commit.md:120` said "without `git add -u`". Verified and fixed (D-04): builder-branch commit `926d0c9d`, re-merged at `620ec972`.
- F3 (minor): `git_helpers.go:152` — no test pinned the read-only precheck. Verified and fixed (D-04): `TestStageExactDeletionRefusalLeavesIndexBytesUnchanged`, which fails when the `diff.autoRefreshIndex=false` setting is removed. Gate and all four heavy lanes re-run at `620ec972`. Delta re-review by the integrator: one test and two prose sentences, all match the code.
- F4 (minor, pre-existing): `git_helpers.go:141` — a `git rm --cached` failure reports `HELPER-USAGE`; now reachable only by a race -> report only.

**Hand-back check:** both claimed tests exist and pass at `620ec972` (probe); the RED commit `04a9f22b` fails for the stated reason (integrator re-run). The builder's shell-case and stat-only CLI claims were re-confirmed by the reviewer.

## Heavy Verification Plan

Base `f31277c468a5b6c5ab811567b9f634fbb7ce00fb`, target `620ec97242ba6250522d2e4cd29ee90237b9a29b` (re-planned after the review fix; the first plan at `11fa09c0` selected the same lanes) (`plan-heavy-verification`, manifest `_dev/tests/heavy-lanes.json`, not forced, not uncertain, no uncovered paths).

- `do-work-cli-integrations` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — the changed Go files matched subtree `skills/do-work/tools/do-work-cli`.
- `staged-skills` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — `skills/do-work/actions/commit.md` and the changed Go files matched subtree `skills`.
- `updater` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — the changed Go files matched subtree `skills/do-work/tools/do-work-cli`.
- `installer` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — the changed Go files matched subtree `skills/do-work/tools/do-work-cli`.

No selected lane runs `_dev/tests/prescribed-shell-cases/stage-exact-deletion.sh`; it was run by hand (see `## Testing`).

## Heavy Verification Result

Target `620ec97242ba6250522d2e4cd29ee90237b9a29b`; execution revision `620ec97242ba6250522d2e4cd29ee90237b9a29b` (the run's detached checkout, `QUEUE_KANBAN_BROWSER` set by `heavy.sh`). Drain 2026-12-05T12:19:45Z to 12:23:29Z, `HEAVY-EXIT=0`, no `HEAVY-RUN-LANE-SKIPPED`.

- `do-work-cli-integrations` — executed, exit 0, 79 s
- `staged-skills` — executed, exit 0, 33 s
- `updater` — executed, exit 0, 74 s
- `installer` — executed, exit 0, 36 s

The first drain at `11fa09c0` (before the review fix) also passed all four lanes: 73 s, 33 s, 71 s, 32 s.

## Lessons Learned

**What worked:** the REQ named the function, the line range and the failing setup, so the fix was one reordered check and one safer staging command. Re-running the RED commit from an archive extract kept every checkout untouched, and the reviewer's throwaway repos compared `.git/index` bytes for each refused shape instead of trusting `git diff --cached`.

**What didn't:** the first merge had no test for the read-only precheck, and the rule text and `commit.md` still described `git add`. The review caught both, which cost one re-merge, one gate and one heavy drain.

**Worth knowing:** a plain `git diff` (worktree against index) is not read-only. When a file's stat changed but its content did not, Git refreshes the index and writes it back (`diff.autoRefreshIndex`, default true). The base `--dry-run` did exactly this. A check that must leave the index byte-identical runs `git -c diff.autoRefreshIndex=false diff`, and a test that compares `.git/index` bytes, not `git diff --cached`, is what proves it. Pair the check with a mutation that can only make the intended change (`git rm --cached` on one literal path), so a race after the check still cannot stage content. A path that is not in the index now gets a typed refusal instead of a usage error, so check finding codes for every refused shape before writing "codes unchanged".

## Orientation

Exact-path Git helpers (`skills/do-work/tools/do-work-cli/internal/corehelpers/git_helpers.go`): `handleStageDeletion` behind `stage-exact-deletion` (called only from `skills/do-work/actions/commit.md` Step 5) now checks `exactWorktreeDeletion` before either mode stages, and stages with `git rm --cached`; both predicates read the path with `--literal-pathspecs`.

## Timing

Observed 2026-12-05T10:53:30Z to 2026-12-05T12:23:41Z: 1h 30m 11s total, 1h 28m 45s attributed across 7 events, 1m 26s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 1h 11m 22s | 1 |
| verification-gate | 9m 26s | 3 |
| review | 6m 15s | 1 |
| planning | 1m 12s | 1 |
| handback-merge | 30s | 1 |

Slowest stage: builder-work / builder worktree build, 1h 11m 22s, outcome success.
Slowest command: review / review (Claude general-purpose agent), 6m 15s, exit 0, .
