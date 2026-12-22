---
id: UR-246
title: 'Cleanup lists old entries in do-work/deliverables'
created_at: 2026-12-22T13:45:25Z
requests: [REQ-871]
word_count: 753
---
## Summary

The maintainer ran `do-work capture-request: do-work/inbox/2026-12-08_do-work-upstream-suggestion-cleanup-reports-old-deliverables.md`. The verbatim section below is that note. A consumer repo wrote it against v0.342.1. It asks `cleanup` to list old entries in `do-work/deliverables/`, as it already lists stale run folders. The list deletes nothing.

This extends REQ-781 (cleanup lists and sweeps stale run directories). Its parent request, UR-202, dropped the deliverables half "because git already keeps tracked files". That half was about deleting files. This request only lists them, so the earlier decision not to delete still stands.

## Extracted Requests

| Part of the note | Request | Outcome |
| --- | --- | --- |
| Request items 1 and 2, option A | REQ-871 (cleanup lists old deliverables) | Captured. |
| Option B: `--sweep-stale-runs` also deletes the listed entries | None | Not captured. The note recommends option A. |

## Batch Constraints

- Report only. Nothing in `do-work/deliverables/` is deleted, moved or changed.
- This capture stops before implementation.

## Full Verbatim Input
> ```
> # Upstream suggestion for `knews2019/skill-do-work` — cleanup reports old `do-work/deliverables/` entries, as it reports stale runs
> 
> **How to use this file:** paste everything below the horizontal rule into a Claude Code session opened in a
> clone of `knews2019/skill-do-work`. It is written to be actionable cold, with no reference back to the
> consumer repo it was authored in. Observed against **v0.342.1**; all line numbers are from that tag. Still
> present in v0.342.10.
> 
> ---
> 
> ## Request
> 
> Since 0.335.8 `cleanup` lists each stale run directory under `do-work/runs/` with its size and a reason, and
> deletes only on request. That works. The sibling folder `do-work/deliverables/` has no owner at all: neither
> `cleanup` nor `retire` names it. Builders and reviewers write per-request files there (review reports,
> hand-backs, lint and gate logs). When the request is archived, and later when it is retired, those files stay.
> The user finds out only when a disk check shows the folder, and then deletes by hand without knowing which
> requests are still open.
> 
> Please make `cleanup` report this folder, in the same report-only way as stale runs:
> 
> 1. **`actions/cleanup.md`, Pass 4** (`actions/cleanup.md:133-142`): after the stale-run report, list each
>    entry directly under `do-work/deliverables/` whose name carries request ids that all resolve to archived
>    or retired requests with a stopped status, with its size and the reason.
> 2. **CLI, the board walk** (`tools/do-work-cli/internal/repositorymodel/repository_model.go:188`): the walk
>    skips the `deliverables` section on purpose. Keep that. The new report needs its own listing of the
>    folder's first level only.
> 
> Nothing here changes queue semantics or deletes anything: the report never changes the exit status, and an
> entry whose name carries no request id, or an id that is still queued, claimed or held, is kept and not listed.
> 
> ## What happened, in one consumer repo (timeline)
> 
> A consumer repo that runs coordinated queue runs most days, on 0.342.1.
> 
> | When (UTC) | Suite | REQ | Event |
> | --- | --- | --- | --- |
> | Dec 8, 13:40 | 0.342.1 | 33 requests | A count after a long coordinated run: `do-work/deliverables/` holds 85 first-level entries, 241 MB. 33 distinct request ids appear in the entry names. None of the 33 is in `do-work/queue/` or `do-work/working/`. |
> | Dec 8, 13:40 | 0.342.1 | the same | `grep -c -i deliverables actions/cleanup.md actions/retire.md` prints 0 for both files. |
> 
> Cost: no data loss. The folder grows with every run, and a `retire` pass that removes the request files of
> old requests leaves their deliverables behind with no record that points at them.
> 
> ## Where the behaviour lives today
> 
> - `actions/cleanup.md:142` (Pass 4): "Time alone never qualifies a run. A run with no root `manifest.md`, or
>   a manifest that names no REQ id, is never stale, because cleanup cannot tell which requests it serve[s]".
>   The same reasoning fits deliverables better than runs: the entry names already carry the request ids
>   (`REQ-<digits>`, `REQ-<digits>-review.md`, `REQ-<digits>-handback.md`), so cleanup can tell.
> - `tools/do-work-cli/internal/repositorymodel/repository_model.go:188`: `if topSection == "deliverables" ||
>   directoryEntry.Name() == "assets" {` skips the folder in the repository model.
> - `tools/do-work-cli/internal/toolboxcommands/periodic_check.go:25`:
>   `const periodicHistoryDirectory = "do-work/deliverables/periodic-check"`. This entry carries no request id
>   and must never be listed.
> - `actions/retire.md`: no mention of deliverables.
> 
> ## Proposed direction
> 
> Option A (smaller, recommended): report only. Option B: also let `--sweep-stale-runs` delete the listed
> entries after the same fresh re-check. A matches the suite's own contract for a first step: 0.335.8 also
> reported first.
> 
> **`actions/cleanup.md:142`, append to Pass 4:**
> 
> > Pass 4 also lists old deliverables. An entry directly under `do-work/deliverables/` is old when its name
> > carries at least one whole `REQ-<digits>` id, every such id resolves to exactly one archived or retired
> > request with a stopped status, no queue or working request and no checkpoint claim names those ids, and
> > nothing in the entry changed for 14 days. Each is reported as `CLEANUP-OLD-DELIVERABLE` with its path,
> > total bytes and reason. An entry with no request id in its name is kept and not listed. The report never
> > changes the exit status and names no deleting command in `next_argv`.
> 
> ## Acceptance check
> 
> - A fixture with `do-work/deliverables/REQ-090-review.md` (request archived, stopped, older than 14 days)
>   lists one `CLEANUP-OLD-DELIVERABLE`; the same fixture with the request still in `do-work/queue/` lists none.
> - `do-work/deliverables/periodic-check/` is never listed.
> - `cleanup` without any old deliverable prints the same Pass 4 output as today.
> 
> ## Out of scope
> 
> - Run folders without a root `manifest.md` stay kept, as 0.335.8 decided. The consumer writes a manifest for
>   its own coordinated runs instead.
> - Deleting anything by default.
> ```
