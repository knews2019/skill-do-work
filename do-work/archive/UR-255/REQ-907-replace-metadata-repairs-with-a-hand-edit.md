---
id: REQ-907
title: 'Replace `cleanup --metadata-repairs` with a short rule for repairs by hand'
status: completed
created_at: 2026-12-25T18:17:31Z
user_request: UR-255
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-action-files.md]
tdd: false
maintenance: true
impact: impact-user-visible
effort_estimate: effort-substantive
suggested_spec: refactor
batch: slop-audit-2026-12-25
claimed_at: 2026-12-26T18:39:12Z
route: A
estimate:
  p50_active_minutes: 25
  confidence: medium
  calculated_at: 2026-12-26T18:39:13Z
  basis:
    - Route A
    - 12-file write set
    - 5 acceptance criteria
    - cross-route regression gates
dispatch_at: 2026-12-26T18:39:14Z
builder_handback_at: 2026-12-26T18:47:32Z
integration_at: 2026-12-26T18:47:33Z
review_at: 2026-12-26T18:52:11Z
commit: 4986646e43d133ad3a990714eef64d16a8e5a2cd
heavy_verified_at: 2026-12-26T19:52:52Z
heavy_verified_revision: 655c2d3b361eac1ac2fec87e877d1424621efc36
completed_at: 2026-12-26T19:53:44Z
release_at: 2026-12-26T19:53:44Z
---
# Replace `cleanup --metadata-repairs` with a short rule for repairs by hand
## What
`cleanup --metadata-repairs` reads a JSON file of proposed repairs and writes missing details into old request records. Remove the option. Keep one short rule in `cleanup.md` that says how an agent makes such a repair by hand.

## Why
The option has 395 lines, and no session has run it since it was built. The user asked for the behaviour on 2026-12-07 and agreed on 2026-12-25 that a repair by hand is enough.

## Detailed Requirements
- Remove the option, its JSON format, its code in `internal/cleanup/` and `cleanup_metadata_test.go`.
- Keep the wish of the user as a rule in `cleanup.md`: an agent may derive missing details from the request, related records and git history. It shows the proposed repairs and the open cases, changes only what the evidence settles, and names the evidence in the commit message.
- Update the texts that point to the section "Historical metadata repair": `tidy-repo.md`, `capture.md`, `work-reference.md`, `cleanup-guide.md` and `docs/product-requirements/core-cli.md`.
- Remove the four runs of the option in `_dev/tests/archive-consumer-behavior.py`, which `install-suite-behavior.sh` starts.
- `internal/commandruntime/command_usage.go` holds the usage text of every command since v0.360.0. Remove the entries of deleted commands and options there too. `cmd/do-work-cli/command_usage_test.go` compares both.

## Red-Green Proof
**RED prompt/case:** `git grep -n -e "metadata-repairs" -- skills _dev | grep -v CHANGELOG`

**Why RED now:** It lists the option, its tests and five places in `cleanup.md`.

**GREEN when:** It lists nothing, `cleanup --metadata-repairs x` is refused as an unknown option, `cleanup --dry-run` works as before, and the tests of the package pass.

**Validation:** Inferred during capture from the acceptance check in the request

## Constraints
- `cleanup` without this option does not change.
- Batch: one release per REQ, so each cut can be refused or reverted alone. The changelog entry says what is gone and which version still has it.
- Batch: change the matching rule in `docs/product-requirements/` in the same commit when a cut removes what it promises.
- Batch: move a test that proves a race, a link refusal or byte-exact writing to the direct command. Do not drop it.
- Batch: when this REQ is done, `go build ./...` passes in both modules, the full gate of this repository is green, and an update from the previous release works in a scratch project, where `just do-work-cleanup` still runs. What `capture`, `run`, `clarify`, `commit`, `cleanup`, `bkb`, `ai-report`, `narrate` and the board views do for the user does not change, unless a requirement above says so.
- Batch: pushing and publishing stay with the user.

## Dependencies
None.

## Builder Guidance
Firm on the removal. The rule for repairs by hand should be a few sentences. File and line numbers come from v0.355.3 unless the text says otherwise, so search by name.

## Required Lessons — Dropped for Budget
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (10,000 tokens): its area matches, but the satellite is only partly slugged and alone exceeds the 2,000 token budget. Search it by keyword.

## Finding Provenance
- **Finding:** T11, source: `do-work/inbox/2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`, no severity given
- **Verbatim claim:** "`cleanup --metadata-repairs` | 395 | **Yes needed:** the owner asked for repairs on 2026-12-07, and nobody has run it. A hand edit with the evidence in the commit does the same"
- **Verdict:** Accept
- **Evidence:** v0.360.0: the option is in `cleanup_commands.go`, `cleanup.md`, the guide and the consumer test.
- **Surface-cost:** N/A, a direct repair or deletion
- **Queue check:** REQ-905 (foreign `do-work` folders) changes the same package and REQ-903 shortens `cleanup.md`, both with another goal. Start from the text they leave.

## Assets
- `do-work/user-requests/UR-255/assets/REQ-907-audit-notes.md`: where each part is, what breaks, and what the two reviewers corrected. Read the matching section before each cut.

## Full Context
See `do-work/user-requests/UR-255/input.md` for the complete input.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [x] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [x] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: the answers of the user on 2026-12-25 to the findings that UR-254 held back, finding T11 in `2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`*

## Implementation Summary

**Files changed:**
- `_dev/tests/archive-consumer-behavior.py` (modified)
- `docs/product-requirements/core-cli.md` (modified)
- `skills/do-work-toolbox/actions/tidy-repo.md` (modified)
- `skills/do-work/actions/capture.md` (modified)
- `skills/do-work/actions/cleanup.md` (modified)
- `skills/do-work/actions/work-reference.md` (modified)
- `skills/do-work/docs/cleanup-guide.md` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_commands.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_commands_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_identity.go` (new)
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_metadata.go` (deleted)
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_metadata_test.go` (deleted)
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_plan.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_plan_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/commandruntime/command_usage.go` (modified)

**What was done:** Removed the --metadata-repairs option of cleanup with its JSON format, its code and its tests. A short rule in cleanup.md now says how an agent fills in missing details of an old record by hand. The tests for moves, holds and rollback now run through plain cleanup.

## Decisions

- D-01: Kept the heading `### Historical metadata repair`. Seven files point to it.
- D-02: Renamed `cleanup_metadata.go` to `cleanup_identity.go`. Only the identity helpers are left in it.
- D-03: Did not drop the only tests for kept behaviour. The ownership hold cases (held, duplicate alias, mismatch, missing or active parent, collision, dirty source, dirty link) now run through plain cleanup as `TestCleanupOwnershipHoldsLeaveOriginalBytes`. The rollback and "destination appeared" cases are now `TestCleanupMoveDestinationAndRollbackKeepLinkedBytes`. Removed cases only test the deleted input.
- D-04: The rule also says to keep `archive/hold/` alone and to invent no parent. The deleted code enforced both.
  - Value: the two guards that matter most stay written down.
  - Risk: the other automatic checks (digest, status words, date shape) are gone. The user accepted this.
- D-05: Left the message in `retire_plan.go` ("use cleanup to repair metadata or placement") unchanged. The cleanup action still covers both.

## Qualification

Passed. The typed check is satisfied. The option, its JSON format and its code are gone. The two helpers that plain cleanup needs moved without a change to `cleanup_identity.go`. The hold, move and rollback tests now use plain cleanup, so no kept behaviour lost its test.

## Testing

**Tests run:**
- Repository gate `bash _dev/tests/maintainer-verify.sh` on `cb33b7c16`, which contains the last merge of this request: exit 0, 372 s. An earlier run on `84d7fb3a7` stopped only on the time limit of one test file (30.70 s of 30 s, busy machine).
- Focused: `go test ./internal/cleanup/` (exit 0)

**Result:** ✓ All passing

**Red-green validation:** `git grep -n -e "metadata-repairs" -- skills _dev | grep -v CHANGELOG`: ✗ 14 lines → ✓ none, and `cleanup --metadata-repairs x` ends with 2 and says that the option is unknown.

**Existing tests updated:** the hold, move and rollback tests now use plain cleanup, so they still prove what they proved.

**Heavy verification plan:** see `## Heavy Verification Plan`.

*Verified by work action*

## Review

NOT BLOCKING: `_dev/tests/archive-consumer-walkthrough.md:73` describes the old preview and digest checks as past observations and could say that they are replaced; the message at `internal/cleanup/retire_plan.go:260` could separate a repair by hand from an automatic move more clearly.
All requirements met. Plain cleanup plans and applies the same as before, and both identity helpers are unchanged. The installed-project archive test passes (30.8 s), with byte preservation, holds, retirement and revert. RISK: Low. ACCEPTANCE: Pass.

*Reviewed by review-work action*

## Heavy Verification Plan

- Base revision: `a54e37df003a1d6359c0de4a0aa65659e024ac93`
- Target revision: `4986646e43d133ad3a990714eef64d16a8e5a2cd`
- `queue-kanban-javascript`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — 1 changed paths, first: _dev/tests/archive-consumer-behavior.py matched subtree _dev/tests
- `queue-kanban-browser`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — 1 changed paths, first: _dev/tests/archive-consumer-behavior.py matched subtree _dev/tests
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — 11 changed paths, first: _dev/tests/archive-consumer-behavior.py matched subtree _dev/tests
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — 16 changed paths, first: _dev/tests/archive-consumer-behavior.py matched subtree _dev/tests
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — 11 changed paths, first: _dev/tests/archive-consumer-behavior.py matched subtree _dev/tests
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — 11 changed paths, first: _dev/tests/archive-consumer-behavior.py matched subtree _dev/tests

## Heavy Verification Result

- **Target revision:** `4986646e43d133ad3a990714eef64d16a8e5a2cd`
- **Execution revision:** `655c2d3b361eac1ac2fec87e877d1424621efc36`
- `queue-kanban-javascript` — exit 0, not skipped, 12 s, disposition `executed`.
- `queue-kanban-browser` — exit 0, not skipped, 116 s, disposition `executed`.
- `do-work-cli-integrations` — exit 0, not skipped, 315 s, disposition `executed`.
- `staged-skills` — exit 0, not skipped, 49 s, disposition `executed`.
- `updater` — exit 0, not skipped, 56 s, disposition `executed`.
- `installer` — exit 0, not skipped, 65 s, disposition `executed`.

One run covers all requests of this group, because all were merged before it. The lanes ran in two checkouts of the same revision at the same time.

## Timing

Observed 2026-12-26T18:39:14Z to 2026-12-26T18:47:42Z: 8m 28s total, 8m 28s attributed across 2 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 8m 18s | 1 |
| handback-merge | 10s | 1 |

Slowest stage: builder-work / builder worktree build, 8m 18s, outcome success.
