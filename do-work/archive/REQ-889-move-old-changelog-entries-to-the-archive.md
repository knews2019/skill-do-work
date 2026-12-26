---
id: REQ-889
title: '[impact-negligible] The installed changelog keeps only the newest 30 entries'
status: completed
created_at: 2026-12-25T18:13:17Z
user_request: UR-254
domain: general
prime_files: [_dev/primes/prime-releases.md]
tdd: false
maintenance: false
impact: impact-negligible
effort_estimate: effort-mechanical
suggested_spec: refactor
batch: slop-audit-2026-12-25
required_lessons: [_dev/primes/lessons-releases.md]
claimed_at: 2026-12-26T18:34:46Z
route: A
estimate:
  p50_active_minutes: 5
  confidence: high
  calculated_at: 2026-12-26T18:36:01Z
  basis:
    - trivial short-circuit
dispatch_at: 2026-12-26T18:36:58Z
builder_handback_at: 2026-12-26T18:38:47Z
integration_at: 2026-12-26T18:38:48Z
review_at: 2026-12-26T18:44:50Z
remediation_at: 2026-12-26T18:44:50Z
re_review_at: 2026-12-26T18:45:21Z
commit: 4163dfc8b1139e3d9f908e081f0c389f7da08bf7
heavy_verified_at: 2026-12-26T19:52:48Z
heavy_verified_revision: 655c2d3b361eac1ac2fec87e877d1424621efc36
completed_at: 2026-12-26T19:53:23Z
---
# The installed changelog keeps only the newest 30 entries
## What
`skills/do-work/CHANGELOG.md` carries 341 entries, back to 0.303.7, into each project. Move the entries after the newest 30 to a new file under `docs/changelog/`, as was done five times before.

## Why
The file has 341 entries and 2,652 lines in v0.360.0. The update command shows only the newest few.

## Detailed Requirements
- Cut both copies, the root `CHANGELOG.md` and `skills/do-work/CHANGELOG.md`, in the same commit. They must stay identical, because `release_mirrors.go` and the package contract test check it.
- Name the archive like the others (`CHANGELOG-<date>-up-to-v<version>.md`) and add its link to the header list.
- Write the condition for the next cut in one sentence in `_dev/primes/prime-releases.md`.

## Red-Green Proof
**RED prompt/case:** `grep -c "^## 0\." skills/do-work/CHANGELOG.md`

**Why RED now:** It prints 341.

**GREEN when:** It prints about 30, every removed entry is byte for byte in the new archive file, and `_dev/tests/shipped-package-reference-contract.sh` passes.

**Validation:** Inferred during capture from the acceptance check in the request

## Constraints
- Do not add an automatic cut to the release command. The request proposed one, but both reviewers advised against it: that command checks exact old bytes and mirrors, and the one-time cut does not need new code.
- Known small loss: the check for a reused title sees only the live file.
- Batch: one release per REQ, so each cut can be refused or reverted alone. The changelog entry says what is gone and which version still has it.
- Batch: change the matching rule in `docs/product-requirements/` in the same commit when a cut removes what it promises.
- Batch: move a test that proves a race, a link refusal or byte-exact writing to the direct command. Do not drop it.
- Batch: when this REQ is done, `go build ./...` passes in both modules, the full gate of this repository is green, and an update from the previous release works in a scratch project, where `just do-work-cleanup` still runs. What `capture`, `run`, `clarify`, `commit`, `cleanup`, `bkb`, `ai-report`, `narrate` and the board views do for the user does not change, unless a requirement above says so.
- Batch: pushing and publishing stay with the user.

## Dependencies
None.

## Builder Guidance
Firm on the move. The number 30 is approximate. File and line numbers come from v0.355.3 unless the text says otherwise, so search by name.

## Finding Provenance
- **Finding:** C3, source: `do-work/inbox/2026-12-25_do-work-upstream-suggestion-remove-unused-features.md`, no severity given
- **Verbatim claim:** "336 old entries. The update shows only the newest"
- **Verdict:** Accept
- **Evidence:** v0.360.0: 341 entries, both copies identical.
- **Surface-cost:** N/A, a direct repair or deletion
- **Queue check:** REQ-880 to REQ-885 were queued at capture. None of them shares this root cause.

## Assets
- `do-work/user-requests/UR-254/assets/REQ-889-audit-notes.md`: where each part is, what breaks, and what the two reviewers corrected. Read the matching section before each cut.

## Full Context
See `do-work/user-requests/UR-254/input.md` for the complete input.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [x] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [x] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: "turn the five suite requests into tickets", finding C3 in `2026-12-25_do-work-upstream-suggestion-remove-unused-features.md`*

## Implementation Summary

**Files changed:**
- `CHANGELOG.md` (modified)
- `_dev/primes/prime-releases.md` (modified)
- `docs/changelog/CHANGELOG-2026-12-18-up-to-v0.346.0.md` (new)
- `skills/do-work/CHANGELOG.md` (modified)

**What was done:** Both changelog copies keep the newest 30 entries. The older 318 entries stand byte for byte in a new archive file under `docs/changelog/`, which the header list links. `prime-releases.md` says when to cut again.

## Decisions

- **D-01:** The archive's date is the date of its newest entry (2026-12-18), not today's date (2026-12-26). The five existing archives follow this rule, so the name matches them. Value: a reader can match the name to the newest entry it holds. Risk: none; a later cut with the same newest date would need a different name, which the name rule already handles.
- **D-02:** The cut point comes from the heading of the 31st entry (`## 0.346.0`), not the line numbers in the audit notes. The audit's line numbers are from v0.355.3 and are stale. Value: the cut stays right if the top of the file changes again. Risk: none.
- **D-03:** No automatic rotation was added to the release command. The request asked for it, but both reviewers and the coordinator advised against it. Value: no new code inside the exact-bytes release transaction. Risk: the file grows back past 30 entries until someone does a manual cut, which the new prime sentence now describes.
- **D-04:** The count in the request (341) is replaced by the live count (348). Value: the cut keeps exactly 30 entries. Risk: none.
- **D-05:** The prime sentence names the condition (more than 30 release entries), the action (move older entries to a dated archive with a link at the top), and the commit rule (both copies in one commit). Value: the next cut needs no reading of this REQ. Risk: none.

## Discovered Tasks

- **Reused-title check sees only the live file.** The release duplicate check and the board's verify check read only `CHANGELOG.md`. An old title could be reused without a warning. This is the known small loss in the request. `impact-negligible` → report only.
- **Automatic changelog rotation in the release command.** Proposed in the request, advised against by the reviewers, left out here. `impact-negligible` → report only.

## Remediation

Round 1, one blocking finding, repaired.

- F1: the new "Changelog cut" section in `_dev/primes/prime-releases.md` named an example file as a full path. `audit-lockins.sh` reads such a path as a real file, so it failed. The sentence now names the file and its folder separately.
- Found by the coordinator's own check, not by the reviewer. All nine builder places were in use, so the coordinator made this one-word repair on the builder's branch (`31d36d00a`) and merged it (`4163dfc8b`).
- Check: `bash _dev/tests/audit-lockins.sh` on `main` exits 0. No second review, because only one sentence for maintainers changed.

## Qualification

Passed after one repair, see `## Remediation`. The typed check is satisfied on `248570f4c..98b82c2dd`. Own byte check: the 348 old entries are the 30 kept plus the 318 archived ones, in the same order and with the same text. Both changelog copies are identical.

## Testing

**Tests run:**
- Repository gate `bash _dev/tests/maintainer-verify.sh` on `cb33b7c16`, which contains the last merge of this request: exit 0, 372 s. An earlier run on `84d7fb3a7` stopped only on the time limit of one test file (30.70 s of 30 s, busy machine).
- Focused: `shipped-package-reference-contract.sh`, `audit-lockins.sh` (exit 0)

**Result:** ✓ All passing

**Red-green validation:** `grep -c "^## 0\." skills/do-work/CHANGELOG.md`: ✗ 348 → ✓ 30. The archive holds the other 318 entries byte for byte.

**New tests added:** none, only old text moved.

**Heavy verification plan:** see `## Heavy Verification Plan`.

*Verified by work action*

## Review

NOT BLOCKING: `git diff --check` reports a blank line at the end of the archive. Keeping it preserves the original bytes.
All requirements met. A byte comparison found all 348 old entries in order: 30 live and 318 archived. RISK: Low. ACCEPTANCE: Pass.

Coordinator, after the review, one blocking finding:
- F1 `_dev/primes/prime-releases.md` (new section "Changelog cut") names `docs/changelog/CHANGELOG-<date>-up-to-v<version>.md` in backticks. `bash _dev/tests/audit-lockins.sh` reads that as a path, finds no such file and exits 1, so the full gate is red. The reviewer did not run this check. impact-critical for the release, one fix round.

*Reviewed by review-work action*

## Heavy Verification Plan

- Base revision: `248570f4cc21ac4a445b0668747747437679d342`
- Target revision: `4163dfc8b1139e3d9f908e081f0c389f7da08bf7`
- `queue-kanban-javascript`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — 1 changed paths, first: coverage is uncertain for: justfile
- `queue-kanban-browser`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — 1 changed paths, first: coverage is uncertain for: justfile
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — 1 changed paths, first: coverage is uncertain for: justfile
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — 1 changed paths, first: coverage is uncertain for: justfile
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — 1 changed paths, first: coverage is uncertain for: justfile
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — 1 changed paths, first: coverage is uncertain for: justfile

## Heavy Verification Result

- **Target revision:** `4163dfc8b1139e3d9f908e081f0c389f7da08bf7`
- **Execution revision:** `655c2d3b361eac1ac2fec87e877d1424621efc36`
- `queue-kanban-javascript` — exit 0, not skipped, 12 s, disposition `executed`.
- `queue-kanban-browser` — exit 0, not skipped, 116 s, disposition `executed`.
- `do-work-cli-integrations` — exit 0, not skipped, 315 s, disposition `executed`.
- `staged-skills` — exit 0, not skipped, 49 s, disposition `executed`.
- `updater` — exit 0, not skipped, 56 s, disposition `executed`.
- `installer` — exit 0, not skipped, 65 s, disposition `executed`.

One run covers all requests of this group, because all were merged before it. The lanes ran in two checkouts of the same revision at the same time.

## Timing

Observed 2026-12-26T18:36:58Z to 2026-12-26T18:38:48Z: 1m 50s total, 1m 50s attributed across 2 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 1m 49s | 1 |
| handback-merge | 1s | 1 |

Slowest stage: builder-work / builder worktree build, 1m 49s, outcome success.
