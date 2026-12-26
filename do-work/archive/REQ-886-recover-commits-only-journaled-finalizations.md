---
id: REQ-886
title: '`recover` stops committing edits that it only guesses about'
status: completed
created_at: 2026-12-25T18:13:17Z
user_request: UR-254
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-releases.md]
tdd: true
maintenance: false
impact: impact-user-visible
effort_estimate: effort-substantive
suggested_spec: bug-fix
batch: slop-audit-2026-12-25
required_lessons: [_dev/primes/lessons-releases.md]
claimed_at: 2026-12-26T18:34:39Z
route: A
estimate:
  p50_active_minutes: 30
  confidence: medium
  calculated_at: 2026-12-26T18:36:01Z
  basis:
    - Route A
    - 14-file write set
    - 6 acceptance criteria
    - cross-route regression gates
dispatch_at: 2026-12-26T18:36:58Z
builder_handback_at: 2026-12-26T18:50:47Z
integration_at: 2026-12-26T18:50:48Z
review_at: 2026-12-26T19:01:17Z
commit: ff8c98fb2e05d3cdd4e71058e79ef0f4779f5221
heavy_verified_at: 2026-12-26T19:52:46Z
heavy_verified_revision: 655c2d3b361eac1ac2fec87e877d1424621efc36
completed_at: 2026-12-26T19:53:46Z
release_at: 2026-12-26T19:53:46Z
---
# `recover` stops committing edits that it only guesses about
## What
`recover` finishes a finalization that stopped halfway. With a journal it knows what to commit, and that stays. Without a journal it guesses which open edits belong to an old finished request and commits them there. Delete the guess.

## Why
In the git history of all consumer projects on one computer the guess fired five times and was wrong all five times. Each time it committed a fresh, unrelated edit under a request that had finished one to seven months earlier. It also stops work: 61 of 195 recovery runs in 30 days were refused with a `FINALIZATION-DISCOVERY-*` code.

## Detailed Requirements
- Delete `discoverFinalizationJournals` in `internal/finalization/finalization_discovery.go` and everything only it uses.
- Remove `--discover` and `--assume-sole-releaser` in `finalization_commands.go`, and stop passing them in `internal/lifecycleadvance/recovery_commands.go:42`.
- Print `recover-finalization` without the option in `doctor_scan.go:253`, `advance_commands.go:285` and `:291`, `finalization_commands.go:121` and `finalization_apply.go:735`. These are strings, so the compiler does not find them.
- `doctor` reports an archived finished request that has no `commit:` key at all, not only one with an empty key (`internal/doctor/doctor_scan.go:110-113`).
- Keep what other files use: `headReleaseImage`, `preparedCommitIdentity`, `gitLines`, `enumerateTrackedReleasePaths`, `sharedFinalizationPath` and the small reader of files at HEAD.
- Keep the refusal of foreign staged files. It is not a guess: `actions/commit.md` runs `git add` and then a commit without paths.
- Align the prose: `actions/commit.md:51`, `next-steps.md` and `actions/run-with-recovery.md`. The request holds a ready sentence for `commit.md`.
- `internal/commandruntime/command_usage.go` holds the usage text of every command since v0.360.0. Remove the entries of deleted commands and options there too. `cmd/do-work-cli/command_usage_test.go` compares both.

## Red-Green Proof
**RED prompt/case:** In a scratch repository with one archived request (`status: completed`, no `commit:` key, an Implementation Summary that names `README.md`), add one private line to `README.md` and run `do-work-cli recover`.

**Why RED now:** Run on a build of v0.360.0 on 2026-12-25: it made the commits "finalize recovered legacy tail" and "record commit hash" with the private line in them.

**GREEN when:** A new test in `internal/lifecycleadvance` or `internal/finalization` runs this case and finds no new commit and an unchanged working tree. `doctor` names the archived request with a manual next step. `git grep -n -e "--discover" -e "legacy tail" -- skills` finds only the changelog. A `finalize` that is killed after it wrote its journal is still completed by the next `recover`.

**Validation:** Inferred during capture from the acceptance check in the request

## Constraints
- The journal format, `finalize`, claim recovery and `--assume-sole-authority` do not change.
- v0.360.0 added `deletedReservationMarker` to the same file. It serves only the guess, so check it and remove it when nothing else calls it.
- Batch: one release per REQ, so each cut can be refused or reverted alone. The changelog entry says what is gone and which version still has it.
- Batch: change the matching rule in `docs/product-requirements/` in the same commit when a cut removes what it promises.
- Batch: move a test that proves a race, a link refusal or byte-exact writing to the direct command. Do not drop it.
- Batch: pushing and publishing stay with the user.

## Dependencies
None.

## Builder Guidance
Firm. Trial deletions took the file from 1,696 lines to about 165, and the remaining tests of the package passed. About 40 tests exist only for the guess and go with it. File and line numbers come from v0.355.3 unless the text says otherwise, so search by name.

## Required Lessons — Dropped for Budget
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (10,000 tokens): its area matches, but the satellite is only partly slugged and alone exceeds the 2,000 token budget. Search it by keyword.

## Finding Provenance
- **Finding:** R1, source: `do-work/inbox/2026-12-25_do-work-upstream-suggestion-recover-stops-guessing.md`, no severity given
- **Verbatim claim:** "`recover` finishes a finalization that stopped halfway. [...] When no journal exists it guesses: it looks for a finished request without a commit hash, takes changed files which that request names, and commits them under it."
- **Verdict:** Accept
- **Evidence:** Reproduced on v0.360.0 (`6e3c5c62b`). `recovery_commands.go:42` still passes `--discover` on every run.
- **Surface-cost:** N/A, a direct repair or deletion
- **Queue check:** REQ-880 to REQ-885 were queued at capture. None of them shares this root cause.

## Assets
- `do-work/user-requests/UR-254/assets/REQ-886-audit-notes.md`: where each part is, what breaks, and what the two reviewers corrected. Read the matching section before each cut.

## Full Context
See `do-work/user-requests/UR-254/input.md` for the complete input.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [x] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [x] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: "turn the five suite requests into tickets", finding R1 in `2026-12-25_do-work-upstream-suggestion-recover-stops-guessing.md`*

## Implementation Summary

**Files changed:**
- `_dev/tests/session-start-hook-behavior.sh` (modified)
- `docs/decisions/records/adr-022-one-broken-pipe-does-not-stop-the-factory.md` (modified)
- `docs/product-requirements/core-cli.md` (modified)
- `docs/product-requirements/suite-releases.md` (modified)
- `docs/product-requirements/work-pipeline.md` (modified)
- `skills/do-work/actions/commit.md` (modified)
- `skills/do-work/actions/run-with-recovery.md` (modified)
- `skills/do-work/actions/work-reference.md` (modified)
- `skills/do-work/docs/work-guide.md` (modified)
- `skills/do-work/next-steps.md` (modified)
- `skills/do-work/tools/do-work-cli/internal/commandruntime/command_runtime_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/commandruntime/command_usage.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/corehelpers/inventory.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/doctor/doctor_scan.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/doctor/doctor_scan_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_apply.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_commands.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_commands_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_discovery.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_recovery_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_req499_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_req512_test.go` (deleted)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_req560_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_req565_test.go` (deleted)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_types.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_unowned_notes_test.go` (deleted)
- `skills/do-work/tools/do-work-cli/internal/hookcommands/session_start.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/hookcommands/session_start_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/advance_commands.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/advance_commands_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/finalization_gate_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/recovery_commands.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/recovery_commands_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/publication/release_mirrors.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/releaseownership/release_ownership.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/resultmodel/result_model.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/resultmodel/result_model_test.go` (modified)
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (modified)
- `skills/do-work/tools/do-work-cli/prime-do-work-cli.md` (modified)

**What was done:** recover now finishes only a finalization that left its own journal. The code that guessed which edits belong to an old request is gone, with its options --discover and --assume-sole-releaser. doctor names an archived request without a commit hash and points to the Git history.

## Decisions

D-01. Report a missing commit key even on a committed archive. Continue suppressing an explicitly blank key on a clean tracked record, as required by the existing product rule. A matching journal takes precedence.
Value: The exact reported case is now visible and gets a manual history check.
Risk: Older records with no key may now appear in doctor and SessionStart.

D-02. Apply the extra staged-file refusal to public recover before claim handling. Direct recover-finalization retains its original journal semantics. Keep the two existing staged refusal codes. Their result-only phase is `index_refused`.
Value: The commit preflight rejects unrelated staged work while journal replay can still recognize a landed commit.
Risk: Consumers of the old discovery result must stop expecting `discovered` or the synthetic `discovery_refused` phase.

D-03. Kept the explicitly requested sharedFinalizationPath helper even though its last caller was inside the removed inference path. Removed discovery-only optional fields that ordinary journals never serialized.
Value: Existing finalize journals retain the same on-disk fields, version and phases.
Risk: Strict journal decoding rejects unfinished journals created by the old guessing mode with discovery-specific fields. The audit found none. I did not inspect outside consumer repositories.

## Qualification

Passed. The typed check is satisfied on `45641a2f3..ff8c98fb2`. One lesson file conflicted with REQ-888. The merge keeps both edits: the reworded lesson and the deleted one. The guessing code, its two options and the tests that covered only the guess are gone. Replay of a journal, the check of staged files and claim recovery stay.

## Testing

**Tests run:**
- Repository gate `bash _dev/tests/maintainer-verify.sh` on `cb33b7c16`, which contains the last merge of this request: exit 0, 372 s. An earlier run on `84d7fb3a7` stopped only on the time limit of one test file (30.70 s of 30 s, busy machine).
- Focused: `go test -p 2 ./internal/lifecycleadvance/ ./internal/finalization/ ./internal/doctor/` (builder and reviewer, exit 0)

**Result:** ✓ All passing

**Red-green validation:** `TestRecoverDoesNotCommitAPrivateEditNamedByAnArchivedRequest`: ✗ "recover committed unrelated work" → ✓ after. With a fresh build, `recover`, `recover --assume-sole-authority` and `recover-finalization` left the user's edit alone. A `finalize` that was killed while its journal existed was completed by `recover`.

**New tests added:** `TestRecoverDoesNotCommitAPrivateEditNamedByAnArchivedRequest` in `recovery_commands_test.go`.

**Heavy verification plan:** see `## Heavy Verification Plan`.

*Verified by work action*

## Review

NOT BLOCKING: `sharedFinalizationPath` (`finalization_discovery.go:66`) has no caller any more, but the request asked to keep it; some names and one comment (`corehelpers/inventory_test.go:44`) still say "discovery"; for an archived request without a hash and without a journal, `advance` prints `recover-finalization` as the next command, which changes nothing there; `doctor` now reports every old committed record without a `commit:` key as an error, and a committed blank `commit:` silences it; already there before: a `finalize` killed inside the pre-commit hook leaves its own files staged, and `recover` then refuses with an empty list of paths.
All requirements met. The old build put the private line into two commits, the new build commits nothing. A real `finalize`, killed at two points, was completed exactly once by the next `recover`. No kept behaviour lost its only test. RISK: Low. ACCEPTANCE: Pass.

*Reviewed by review-work action*

## Heavy Verification Plan

- Base revision: `45641a2f3fd332a312bca7dca0b84e04790545c4`
- Target revision: `ff8c98fb2e05d3cdd4e71058e79ef0f4779f5221`
- `queue-kanban-javascript`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — 1 changed paths, first: _dev/tests/session-start-hook-behavior.sh matched subtree _dev/tests
- `queue-kanban-browser`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — 1 changed paths, first: _dev/tests/session-start-hook-behavior.sh matched subtree _dev/tests
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — 30 changed paths, first: _dev/tests/session-start-hook-behavior.sh matched subtree _dev/tests
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — 35 changed paths, first: _dev/tests/session-start-hook-behavior.sh matched subtree _dev/tests
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — 30 changed paths, first: _dev/tests/session-start-hook-behavior.sh matched subtree _dev/tests
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — 30 changed paths, first: _dev/tests/session-start-hook-behavior.sh matched subtree _dev/tests

## Heavy Verification Result

- **Target revision:** `ff8c98fb2e05d3cdd4e71058e79ef0f4779f5221`
- **Execution revision:** `655c2d3b361eac1ac2fec87e877d1424621efc36`
- `queue-kanban-javascript` — exit 0, not skipped, 12 s, disposition `executed`.
- `queue-kanban-browser` — exit 0, not skipped, 116 s, disposition `executed`.
- `do-work-cli-integrations` — exit 0, not skipped, 315 s, disposition `executed`.
- `staged-skills` — exit 0, not skipped, 49 s, disposition `executed`.
- `updater` — exit 0, not skipped, 56 s, disposition `executed`.
- `installer` — exit 0, not skipped, 65 s, disposition `executed`.

One run covers all requests of this group, because all were merged before it. The lanes ran in two checkouts of the same revision at the same time.

## Timing

Observed 2026-12-26T18:36:58Z to 2026-12-26T18:50:52Z: 13m 54s total, 13m 54s attributed across 2 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 13m 49s | 1 |
| handback-merge | 5s | 1 |

Slowest stage: builder-work / builder worktree build, 13m 49s, outcome success.
