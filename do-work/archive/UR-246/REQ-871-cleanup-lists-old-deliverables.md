---
id: REQ-871
title: 'Addendum: cleanup lists old deliverables'
status: completed
commit: 75f9f466e97b9d917b75cc0f2beb88c1312eb411
heavy_verified_revision: 4e2f6ae518612c6d85657304b9ef7a5fd5386f68
kb_status: pending
route: B
write_set: [skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_commands.go, skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_stale_runs.go, skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_deliverables.go, skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_deliverables_test.go, skills/do-work/actions/cleanup.md, skills/do-work/docs/cleanup-guide.md]
created_at: 2026-12-22T13:45:25Z
user_request: UR-246
addendum_to: REQ-781
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-action-files.md, _dev/primes/prime-releases.md]
required_lessons: [_dev/primes/lessons-releases.md]
tdd: true
maintenance: false
impact: impact-user-visible
effort_estimate: effort-substantive
estimate:
  p50_active_minutes: 35
  confidence: medium
  calculated_at: 2026-12-22T13:52:23Z
  basis:
    - Route B
    - 6-file write set
    - 2 new files
    - 9 acceptance criteria
    - cross-route regression gates
    - full-suite verification
claimed_at: 2026-12-22T14:02:58Z
dispatch_at: 2026-12-22T14:05:56Z
builder_handback_at: 2026-12-22T14:07:21Z
integration_at: 2026-12-22T14:07:26Z
review_at: 2026-12-22T14:09:00Z
heavy_verified_at: 2026-12-22T14:51:05Z
completed_at: 2026-12-22T14:51:10Z
release_at: 2026-12-22T14:51:10Z
---
# Addendum: Cleanup Lists Old Deliverables

## What

`cleanup` Pass 4 also lists each old entry directly under `do-work/deliverables/` with its size and the reason. An entry is old when every request named in its file or folder name has stopped (completed, cancelled or failed), no open request mentions those requests, and nothing in it changed for 14 days. The list deletes nothing.

## Why

Neither `cleanup` nor `retire` names this folder, so files written for a request stay there after the request is archived or retired. In one consumer repo on 0.342.1 the folder held 85 entries and 241 MB. The entry names carried 33 request ids, and none of those requests was still in `queue/` or `working/`. The user found out from a disk check and had to delete by hand without knowing which requests were still open.

## Prior Implementation

REQ-781 (cleanup lists and sweeps stale run directories) shipped in commit `c2413357252cf1a726a0114062f71e7fe0e8c9fa`. This request extends it.

- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_stale_runs.go` judges each run folder. `inventoryRunTree` measures age and size. `staleRunHoldReason` checks request status, queue, working and checkpoint claims. `cleanup_commands.go:51` calls it.
- Commit `98dd5f21` made a retired request count as finished. Commit `5b05a31f` (0.345.1) shortened the reason text and grouped repeated findings.
- A review fix made the report name the deleting flag only in its stop reason, never in `next_argv`.
- REQ-781 left `do-work/deliverables/` out of scope. This request lifts that limit for listing only.

## Detailed Requirements

- An entry is old when all of these are true:
  - Its name carries at least one whole `REQ-<digits>` id.
  - Every such id resolves to exactly one archived or retired request with a stopped status.
  - No request in `do-work/queue/` or `do-work/working/` names any of those ids anywhere in its file, and no checkpoint claim names them. An open follow-up keeps the files of the older request.
  - Nothing in the entry changed for 14 days.
- Report each old entry as `CLEANUP-OLD-DELIVERABLE` with its path, total bytes and reason. In Pass 4 this list comes after the stale-run report.
- Keep an entry and do not list it when its name carries no request id, or when any id in it is still queued, claimed, held or mentioned by an open request.
- Never list `do-work/deliverables/periodic-check/`.
- The report never changes the exit status and names no deleting command in `next_argv`.
- With no old entry, Pass 4 prints the same output as today.
- Update Pass 4 in `skills/do-work/actions/cleanup.md` with the rule. The note proposes wording for it.

## Constraints

- Delete nothing by default and add no deleting flag. `--sweep-stale-runs` keeps its present meaning.
- The repository walk must keep skipping `deliverables` (`skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model.go:188`). The report makes its own listing of the folder. `internal/heavyverification/fast_stage_evidence.go:64-69` says why the folder stays unread by the board walk.
- Queue rules do not change. Run folders without a root `manifest.md` stay kept.

## Builder Guidance

- The note's line numbers come from v0.342.1. In 0.348.0 Pass 4 starts at `skills/do-work/actions/cleanup.md:128`.
- "First level only" decides which entries can be listed. The size and the 14-day check still need a read inside a folder entry.
- An old entry can be a finished product the user wants to keep. `present-video` writes `do-work/deliverables/<canonical-ID>-video/`, so `REQ-NNN-video/` matches the rule. Say that the entry is old, and do not call it safe to delete.
- Reuse the request checks from the stale-run code where they fit. How to share them is the builder's choice. The mention check is new: `staleRunHoldReason` looks for the run folder's name in open requests, not for the request ids.
- REQ-872 (retire deletes the deliverables of the requests it removes) waits for this request and uses the same old-entry rule. Keep the rule callable from `retire`, which is in the same `internal/cleanup` package.
- `skills/do-work/docs/cleanup-guide.md` describes Pass 4 for users and needs the same rule.

## Red-Green Proof

**RED prompt/case:** A fixture where nothing in `do-work/deliverables/` changed for more than 14 days. It holds `REQ-090-review.md` and the folder `REQ-091-logs/`, both for archived completed requests, and `periodic-check/`. Run `cleanup --dry-run`.

**Why RED now:** Run on 2026-12-22 at 0.348.0 with this fixture. The command returned `success` with no findings, and its output never mentioned the folder.

**GREEN when:** The run lists one `CLEANUP-OLD-DELIVERABLE` for `REQ-090-review.md` and one for `REQ-091-logs/`, each with its bytes, and exits with the same status as before. An entry whose request exists only as a line in `do-work/archive/retired.md` is listed too. Every file is still there. `periodic-check/` is not listed. An entry is also not listed when its request is still in `do-work/queue/`, when its request is in `do-work/working/` or has a checkpoint claim, when another request in `do-work/queue/` or `do-work/working/` mentions its request, when its name has one finished id and one queued id, or when it changed in the last 14 days. A fixture with no old entry gives the same Pass 4 output as today. Go tests in `internal/cleanup` prove each case.

**Validation:** Inferred during capture. The review file, the queued request, `periodic-check/` and the unchanged output come from the note's acceptance check. The folder entry, the retired request, the claimed request, the two-id name and the recent change were added here from the note's rule. The open mention comes from the user's answer under Open Questions.

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (10,000 tokens, `slugged: partial`) covers condition-based classifiers and a record walker that must copy the repository model's folder skips.
- `_dev/primes/lessons-action-files.md` (10,000 tokens, `slugged: partial`) covers changes to action text and its downstream readers.

## Open Questions

- [x] When an open request mentions the number of an old request, should cleanup list the old request's files? → No. The files stay off the list while an open request mentions the number. The user accepted this as a stated condition of the follow-up question about retire. Deleting files is outside this request and is REQ-872 (retire deletes the deliverables of the requests it removes).
  Recommended: No. Keep them off the list, because follow-up work may still need them. This matches the note's words.
  Also: Yes, only the old request's own status counts.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]** Check request ownership and the rooted file inventory, then append information after the outcome is set.
- [x] **[APPLY]** Added a shared owner and age check, a read-only Pass 4 report, command tests and both cleanup guides.
- [x] **[UNIFY]** Checked the diff, formatting, Go vet and tests. Verified the files listed below against the scope and found no debug output.

## Full Context

See `do-work/user-requests/UR-246/input.md` for complete verbatim input.

*Source: do-work/inbox/2026-12-08_do-work-upstream-suggestion-cleanup-reports-old-deliverables.md*


## Answer Notes

- 2026-12-22 - [ ] When an open request mentions the number of an old request, should cleanup list the old request's files?: No. The files stay off the list while an open request mentions the number. The user accepted this as a stated condition of the follow-up question about retire. Deleting files is outside this request and is REQ-872 (retire deletes the deliverables of the requests it removes).
> ```
> Question 1, asked by the agent: Say REQ-090-review.md belongs to a finished request, REQ-090, but a request that is still open mentions REQ-090 in its text. Should cleanup list that file as old?
> Answer 1, by the user: include it to do-work retire
> Question 2, asked by the agent: What should `do-work retire` do with the files in do-work/deliverables/ that belong to an old finished request? In every option below, files stay while an open request still mentions their request number.
> Answer 2, by the user: Retire deletes, cleanup lists (Recommended)
> ```

## Triage

**Route: B** - Medium

**Reasoning:** Add a read-only Pass 4 report beside stale runs. The shared request checks and file inventory need to be identified before implementation.

## Plan

**Planning not required** - Route B: Exploration-guided implementation

## Exploration

Pass 4 sets its outcome before appending stale-run information. Its rooted inventory accepts both a file and a directory and checks nested and hidden entries. The stale-run request checks already understand collisions, claims and retired IDs. Deliverables also need an open-text mention check and the three statuses in this request. The repository walk continues to skip deliverables. The release lessons were read in full. Both partial satellites still exceed the lessons budget.

## Scope

**Files I will touch:**
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_commands.go` (modify) — append informational findings.
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_stale_runs.go` (modify) — share input checks.
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_deliverables.go` (new) — check each top-level entry.
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_deliverables_test.go` (new) — prove listing and holds.
- `skills/do-work/actions/cleanup.md` (modify) — document Pass 4.
- `skills/do-work/docs/cleanup-guide.md` (modify) — explain what readers can infer.

**Files I will NOT touch:** repository discovery, retire and sweep operations.

**Acceptance criteria (restated from REQ):**
- [x] Report each eligible entry after stale runs with exact bytes and reason.
- [x] Require every ID to be resolved, stopped, unclaimed and unmentioned in open work.
- [x] Honor the 14-day window across the tree and skip unrelated entries.
- [x] Preserve exit status and file contents, even with a sweep. Stay silent with no match.

## Pre-Flight

**Git:** Clean at claim. Only the working request changed during preparation.
**Tests baseline:** Both the cleanup package and the focused Pass 4 tests passed. No matching repository green record at this revision.
**Dependencies:** Go and Git available.

## Decisions

D-01 — Treat underscores as separators, including in open mentions. A shared file can otherwise lose its second owner. Keep older retirement rows without a status eligible, as the existing stale-run check does. Where a status is recorded, use the three values specified in What.

## Implementation Summary

**Files changed:**
- `skills/do-work/actions/cleanup.md` (modified)
- `skills/do-work/docs/cleanup-guide.md` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_commands.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_deliverables.go` (new)
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_deliverables_test.go` (new)
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_stale_runs.go` (modified)

**What was done:** Added a shared owner and age check, a read-only Pass 4 report, command tests and both cleanup guides.

## Qualification

All six implementation paths in `8ea9cdae..75f9f466` matched the declared scope. Both qualification records were satisfied. The two static-reference warnings are Go package files. The cleanup handler calls oldDeliverableReports after setting its outcome, and Go finds the new command tests by name. The three do-work paths from the separate capture at `7ae03cc2` are outside the implementation.

## Testing

**Tests run:** Go vet, focused cleanup tests (see baseline), the real CLI against a disposable Git repository, and `bash _dev/tests/maintainer-verify.sh` with `GOFLAGS=-p=2`.

**Red-green validation:**
- TestCleanupListsOldDeliverablesWithoutSweepingThem missed all three qualifying entries before implementation. It now finds their exact byte counts without changing the outcome or deleting any files, including during a stale-run sweep.
- TestCleanupProtectsDeliverablesWithOpenOrUncertainOwners initially missed the eligible control. Its added root-link case then reproduced the review defect before the fix. Both pass after remediation.
- A symlinked root must stay outside the report. The CLI fixture listed four expected entries in text and JSON, skipped the new symlink and listed none through a symlinked deliverables folder.

**Repository check:** Stopped the superseded run on 5165b872 during CLI tests (exit 130) to rerun on the symlink correction. The first run supplied no final evidence.

**Result:** The corrected merge 75f9f466 passed in 255 s (exit 0). Contracts, 448 board tests and 1,216 CLI tests passed within file limits. The focused run was green. The three capture paths from 7ae03cc2 included a reservation without a coverage rule, so the planner selected all six lanes.

**Heavy verification plan:**
- Range: `8ea9cdae2f7a3fd7f60fd3cdac90beee519f6cd4..75f9f466e97b9d917b75cc0f2beb88c1312eb411`
- `queue-kanban-javascript` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` for coverage is uncertain for: do-work/.req-reservations/REQ-873
- `queue-kanban-browser` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` for coverage is uncertain for: do-work/.req-reservations/REQ-873
- `do-work-cli-integrations` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` for coverage is uncertain for: do-work/.req-reservations/REQ-873
- `staged-skills` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` for coverage is uncertain for: do-work/.req-reservations/REQ-873
- `updater` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` for coverage is uncertain for: do-work/.req-reservations/REQ-873
- `installer` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` for coverage is uncertain for: do-work/.req-reservations/REQ-873

## Review

**Initial verdict:** 82%, partial acceptance at 5165b872. Independent review found a root symlink followed to an unrelated old target. It also found a stale comment on which report stays silent.

**Remediation:** Reproduced the extra finding in the existing command test. Reject a linked entry before inventory, compare its identity and narrow the stale-run comment. Independent recheck at 75f9f466 approved both changes. A separate CLI fixture excluded links to both files and directories and held a file on an open mention. No remaining blockers or follow-ups.

## Lessons Learned

**What worked:** Reuse the rooted inventory and append informational findings after setting the exit status.

**What didn't:** Checking links inside a WalkDir callback missed a link at the starting path. A newly created link took on the target's age.

**Worth knowing:** Check the directory entry itself before walking. Include the top-level link and a nested hidden file in age tests.

## Orientation

Cleanup shows old deliverables after stale runs. Each result names the path, total bytes and why it qualifies. This report never schedules a deletion.

## Heavy Verification Plan

- **Base revision:** `8ea9cdae2f7a3fd7f60fd3cdac90beee519f6cd4`
- **Target revision:** `75f9f466e97b9d917b75cc0f2beb88c1312eb411`
- **Lanes:**
  - `queue-kanban-javascript` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — reasons: `coverage is uncertain for: do-work/.req-reservations/REQ-873`
  - `queue-kanban-browser` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — reasons: `coverage is uncertain for: do-work/.req-reservations/REQ-873`
  - `do-work-cli-integrations` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — reasons: `coverage is uncertain for: do-work/.req-reservations/REQ-873`
  - `staged-skills` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — reasons: `coverage is uncertain for: do-work/.req-reservations/REQ-873`
  - `updater` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — reasons: `coverage is uncertain for: do-work/.req-reservations/REQ-873`
  - `installer` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — reasons: `coverage is uncertain for: do-work/.req-reservations/REQ-873`

## Heavy Verification Result

- **Target revision:** `75f9f466e97b9d917b75cc0f2beb88c1312eb411`
- **Execution revision:** `4e2f6ae518612c6d85657304b9ef7a5fd5386f68`
- `queue-kanban-javascript` — exit 0, not skipped, 6 s, disposition `executed` (reason `fingerprint_uncertain`).
- `queue-kanban-browser` — exit 0, not skipped, 48 s, disposition `executed` (reason `fingerprint_uncertain`).
- `do-work-cli-integrations` — exit 0, not skipped, 205 s, disposition `executed` (reason `fingerprint_uncertain`).
- `staged-skills` — exit 0, not skipped, 35 s, disposition `executed` (reason `fingerprint_uncertain`).
- `updater` — exit 0, not skipped, 72 s, disposition `executed` (reason `fingerprint_uncertain`).
- `installer` — exit 0, not skipped, 40 s, disposition `executed` (reason `fingerprint_uncertain`).

## Timing

Observed 2026-12-22T14:05:56Z to 2026-12-22T14:14:52Z: 8m 56s total, 8m 39s attributed across 3 events, 17s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| verification-gate | 7m 14s | 2 |
| builder-work | 1m 25s | 1 |

Slowest stage: builder-work / builder worktree build, 1m 25s, outcome success.
Slowest command: verification-gate / maintainer verification, 4m 15s, exit 0, bash (2 argv tokens).
