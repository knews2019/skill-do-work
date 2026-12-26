# Cleanup Action

> **Part of the do-work skill.** Invoked when routing determines the user wants to tidy the archive, or automatically at the end of the work loop. Consolidates loose files and ensures the archive is well-organized. User-facing walkthrough: [`docs/cleanup-guide.md`](../docs/cleanup-guide.md).

Use `actions/forensics.md` for diagnostics and `actions/retire.md` to remove old finished work. Cleanup never deletes work items, processes requests or rewrites valid history. Under `do-work/` it deletes only eligible run scratch.

## Steps

Resolve the project root once, then invoke the canonical deterministic command:

```bash
<skill-root>/tools/do-work-cli.sh --repo-root <project-root> cleanup
```

Pass `--dry-run` for an evidence-only plan, `--commit` for one exact-path cleanup commit, `--sweep-stale-runs` to delete the stale runs Pass 4 lists, and repeat exact consent tokens as `--restore-blanked <repo-relative-path>` or `--discard-worktree <worktree-agent-* branch>`. `--commit` is refused beside `--discard-worktree` or `--sweep-stale-runs`: a Git commit cannot roll back a forceful worktree discard or include the deletion of untracked scratch. The automatic end-of-loop run never passes `--sweep-stale-runs`. Global `--format json` goes before `cleanup`. A missing launcher, build failure, nonzero exit, or malformed result stops mechanical apply with an actionable finding; inspect metadata holds using the repair rule below. Apart from that repair by hand, do not fall back to free-form file or Git mutation. The command owns discovery, Passes 0–6, link repointing, target guards, mutation, rollback, and optional commit. The pass descriptions below remain the human policy contract the command implements.

### Historical metadata repair

An agent repairs missing details in an archived record by hand, during deliberate archive maintenance. Derive them from the request, related records and Git history; a day without a time is enough for a date. Show the proposed repairs and the open cases, and ask only when an open case would change ownership, completion status or retirement eligibility. Change only what the evidence settles: keep existing values and the original text, invent no parent, and leave `archive/hold/` alone. Commit the edit with the evidence in the commit message, then run cleanup.

A record with intact old prose but no frontmatter is an old record: add the header above the text. An empty, truncated or malformed record needs restoration (Pass 6), not guessed text. Installation, hooks and the automatic end-of-loop run never repair metadata.

Check every pass even when the archive looks tidy.

### Pass 0: Sweep Finished Queue Items

The command normalizes status aliases under the **Schema Read Contract** in `actions/work-reference.md` and archives only stopped REQs from `queue/` and `working/`. Never touch active or claimed work. A move from `working/` removes only this checkout's own checkpoint entry, preserving foreign claims. Report any terminal records left behind.

### Pass 1: Close Completed User Requests

Membership comes from `user_request:` across queue, working and the recursive archive outside `archive/hold/`. Never decide closure from the capture-time `requests:` array. Report missing non-retired IDs from that array without blocking closure.

Only completed, completed-with-issues and cancelled members count as resolved. Duplicates hold the UR open. Report both paths for manual resolution. When only failures remain, name each and suggest `do-work abandon REQ-NNN`. A successful follow-up leaves the original failure unresolved.

### Pass 2: Consolidate Archived Members

Members join their explicit parent's archive folder. Parentless root records go to `archive/legacy/`. Never invent a parent or touch `archive/hold/`. Report holds, including ambiguous identities, missing or active parents, collisions and dirty targets. Leave retired references in place. Check unexpected empty UR folders against membership, never delete them.

### Pass 3a: Foreign `do-work` Directories Elsewhere in the Repo

Report each `CLEANUP-FOREIGN-DO-WORK-DIR` path. Leave the entire nested tree untouched.

### Pass 3b: Misplaced Folders Within the Archive

The command moves misplaced `archive/user-requests/UR-NNN/` contents into `archive/UR-NNN/` subject to collision checks.

### Pass 4: Sweep Consumed and Stale Run Directories

Only a root `manifest.md` marked `Status: consumed` permits automatic deletion of run scratch. Synthesis or legacy `complete` does not prove delivery. Other runs qualify as stale only when all four checks pass:

1. The root manifest names at least one REQ. Each ID identifies one stopped archived record outside hold, or a retired ID with no remaining file.
2. No queued or working REQ names the run or has one of those IDs.
3. No checkpoint claim holds any of the IDs.
4. The entire tree, including hidden files and directories, has been unchanged for 14 days.

Report stale and held runs with paths, sizes and reasons. Only the user may supply `--sweep-stale-runs`. Never add it yourself. Missing evidence, unsafe entries, dirty tracked files or changed claims or inventory prevent deletion. Report non-rollback untracked deletions and any recovery command for tracked files.

Report `CLEANUP-OLD-DELIVERABLE` with path, bytes and reason. A safe top-level entry under `do-work/deliverables/` outside `periodic-check/` must be unchanged throughout for 14 days. Its name must contain REQ IDs, each uniquely archived or retired as completed, cancelled or failed (older retirement records may lack status). Holds, checkpoint claims and mentions in queued or working requests exclude it. Never delete deliverables, even with `--sweep-stale-runs`.

### Pass 5: Orphaned Worktrees (consent-gated)

Inspect every registered secondary Git worktree, including detached checkouts. Also inspect local `t3/*` and `worktree-agent-*` branches whose checkout is already gone. Protect the primary and invoking checkouts, the integration branch, the branch named `main` (even when the primary checkout is on another branch), and locked checkouts.

1. Keep a candidate unless merging it into the integration branch, the branch checked out in the primary checkout, would change no file. This covers squash and cherry-pick delivery.
2. Require a clean checkout, including staged, unstaged, untracked and ignored files. Account for the owned links created by `worktree new`. Preserve checkouts with Git operations in progress. Protect named do-work lanes whose request is in progress or whose existing records are unreadable or ambiguous. A missing request record alone does not prevent cleanup when Git proves the candidate has nothing to merge.
3. Preview with `--dry-run`. On apply, remove the verified checkout and its local branch. Recheck the checkout and the observed branch and integration tips during removal. Report the deleted tip or the reason a candidate was retained.

<a id="interactivity-test"></a>A retained do-work builder lane can be explicitly discarded with its exact `--discard-worktree` name in a separate run. Ask before discarding it. Unattended cleanup only reports consent-required cases.

### Pass 6: Restore Blanked Archived REQs (consent-gated)

Check archived REQs and URs for lost content even when correctly filed. Never repair a blanked file or its `commit:` by hand.

**Runs last, after the passes above have moved files.** A blanked REQ that Pass 1 or Pass 2 just consolidated into a UR folder is scanned at its final path, so the restore writes where the file now lives and the Commit section stages one path per file rather than a move plus an edit.

**The window is finite.** The lost content lives only in unreferenced git objects until a `git gc` collects them, so a detected-but-deferred restore can become unrecoverable. Report that alongside any finding the user declines.

**Non-interactive runs report only, never write.** Same interactivity test as Pass 5 above (*Non-interactive runs report only*); an ambiguous result counts as non-interactive. The automatic end-of-work-loop invocation (`actions/work.md` Step 10) is that case.

1. **Detect.** The `cleanup --dry-run` result reports each blanked archived REQ or UR file as a `BLANKED-RECORD-REQUIRES-CONSENT` finding. The finding names the path, the commit its content would be recovered from, and the byte count. It writes nothing. No such finding → the pass is done, report nothing. `doctor` (and its other name `blanked-req-scan`) reports the same files as `BLANKED-RECORD` findings, but it only diagnoses and never restores.

2. **Ask.** First distinguish intact legacy prose using **Historical metadata repair** above. Load `crew-members/clear-questions.md` and ask with your environment's ask-user prompt whether to restore the listed files. State what a *yes* does: each file's content is overwritten with the recovered blob, so any edit made to the file since it was blanked is discarded. Restore only what the user approves.

3. **Restore.** On approval, run `cleanup --restore-blanked <path>`, repeating the flag once per approved path. Each restore writes the recovered content and re-applies the recorded `commit:` hash in the same write. When the hash cannot be applied, the command reports `BLANKED-COMMIT-RECORD-FAILED` and writes nothing for that file. A path that is not a blanked archived record is refused with `RESTORE-TARGET-NOT-BLANKED`. Report each restored path: `Restored <path> (<N> bytes from <sha>)`.

4. **A file with no recovery source is reported, not restored.** Git may hold no earlier content for a file (never committed non-empty, or history rewritten past it). The result then reports a `BLANKED-RECORD-UNRECOVERABLE` finding. For a genuinely truncated record, say that Git has no recovery source and the user should check backups. Missing frontmatter alone does not prove content loss.

### Repoint Documentation Links

The command updates relative and repository blob links for every move. Verify that tracked Markdown outside `do-work/` has no stale paths, anchors are intact and bare filename mentions are unchanged.

## Reporting

Summarize moves, cancellations, remaining holds with reasons, and the exact paths of run deletions. For example:

```
Archive cleanup complete:
  - Swept: 3 finished REQs from do-work/queue/, 1 from working/
  - Archived: UR-011 (3 REQs), UR-004 (8 REQs)
  - Consolidated: 5 loose REQs into their UR folders
  - Legacy: 24 REQs moved to archive/legacy/
  - Foreign do-work/ folder: reported exp/g3-segment-anything/do-work/ (not moved)
  - Fixed: 1 misplaced UR folder in archive
  - Swept runs: 2 consumed run directories
  - Stale runs: 1 listed (do-work/runs/work-2026-10-02-101500, 4.1 GB); swept only with --sweep-stale-runs
  - Worktrees: removed 2 clean, merged, settled worktree-agent-* leftovers; 1 unfinished or unattributed leftover reported (awaiting consent)
  - Restored: 2 blanked archived REQs (REQ-1282, REQ-1287); 1 unrecoverable reported
  - Repointed: 39 doc links in 5 files
  - Still open: UR-015 (2/4 REQs complete)
```

When files were moved but no referrers were found, still print `Repointed: none` — the line is evidence the repoint step ran.

If nothing needed fixing:
```
Archive is clean. No loose files or pending closures found.
```

For each checkout or branch that Pass 5 removed or kept, say what work it held and give the exact branch name. The user needs the name to check it, or to bring it back.

Print the "Archive is clean" line only when Passes 5 and 6 also came back empty. A clean archive says nothing about worktrees or blanked content — a well-organized archive full of 0-byte REQs satisfies every other pass. When Pass 5 found leftovers, or Pass 6 found damage, each reports it even if every other pass was a no-op.

## Commit (Git repos only)

Use the canonical command's `--commit` option for one guarded commit of the exact eligible move, repair and link paths. It refuses overlapping dirty targets, leaves unrelated staged changes in the index, and rolls back a failure before the commit. Do not reproduce its staging or commit with a broad directory command. Non-rollback scratch/worktree operations retain the separate-run restrictions stated above.
