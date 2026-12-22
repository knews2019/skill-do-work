---
id: REQ-871
title: 'Addendum: cleanup lists old deliverables'
status: claimed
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
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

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
