# Cleanup Action

> **Part of the do-work skill.** Invoked when routing determines the user wants to tidy the archive, or automatically at the end of the work loop. Consolidates loose files and ensures the archive is well-organized. User-facing walkthrough: [`docs/cleanup-guide.md`](../docs/cleanup-guide.md).

The archive holds self-contained UR folders and standalone legacy records. Each UR folder contains its original input and related REQs; standalone work does not need an invented parent. Over time, REQ files can end up loose in the archive root — either from intermediate archival (when not all REQs were done yet) or from legacy requests predating the UR system. This action fixes that.

## When to Use

**Use when:**
- User wants to tidy the archive — organize loose REQs into UR folders
- User says "cleanup", "clean up", "tidy", or "consolidate"
- Automatically at the end of the work loop

**Do NOT use when:**
- User wants *diagnostics* on pipeline health — route to actions/forensics.md instead
- User wants to *delete* or discard work — cleanup only reorganizes work items (URs, REQs), never deletes them. Three narrow exceptions: Pass 4 sweeps *consumed* run scratch (a `Status: consumed` directory under `do-work/runs/`) after its findings have been promoted, and *stale* run scratch only when the user passes `--sweep-stale-runs` — spent scratch, not work; Pass 5 removes stale linked Git worktrees and builder branches using the file-merge proof below; and Pass 6 *restores* content to archived REQs that were blanked by an unguarded write-back — it writes work back in rather than reorganizing it, which is why it asks first. To remove old finished work items from the working tree, route to `actions/retire.md`; it is the one action that removes work items.

## When This Runs

- **Automatically** at the end of every work loop (after all pending REQs are processed)
- **Manually** when the user invokes it (e.g., `do-work cleanup`, `do-work tidy`)

## Steps

Resolve the project root once, then invoke the canonical deterministic command:

```bash
<skill-root>/tools/do-work-cli.sh --repo-root <project-root> cleanup
```

Pass `--dry-run` for an evidence-only plan, `--commit` for one exact-path cleanup commit, `--sweep-stale-runs` to delete the stale runs Pass 4 lists, and repeat exact consent tokens as `--restore-blanked <repo-relative-path>` or `--discard-worktree <worktree-agent-* branch>`. `--commit` is refused beside `--discard-worktree` or `--sweep-stale-runs`: a Git commit cannot roll back a forceful worktree discard or include the deletion of untracked scratch. The automatic end-of-loop run never passes `--sweep-stale-runs`. Global `--format json` goes before `cleanup`. A missing launcher, build failure, nonzero exit, or malformed result stops mechanical apply with an actionable finding; inspect metadata holds using the procedure below. Do not fall back to free-form file or Git mutation. The command owns discovery, Passes 0–6, link repointing, target guards, mutation, rollback, and optional commit. The pass descriptions below remain the human policy contract the command implements.

### Historical metadata repair

During deliberate archive maintenance, inspect records with missing metadata before choosing restoration. Derive only what their contents, related records or Git history reasonably support; no particular source or exact historical timestamp is mandatory. A commit that completes the work can support `completed_at: 2026-11-01` when only that day is known. Describe the inference and cite the commit and relevant contents. Preserve valid fields and original intent. A standalone REQ stays standalone unless evidence establishes an existing parent.

Show proposed fields, values, evidence and destination alongside remaining holds. Ask only when unresolved conflicting or missing evidence would materially change ownership, completion status or retirement eligibility; otherwise state the supported inference or leave the field missing with a reason. Missing optional history is not a reason to manufacture a value. Cleanup does not choose those judgments for the agent.

Pass a transient JSON array to `cleanup --metadata-repairs <file>`. Each entry binds one exact repository-relative archive path to the lowercase SHA256 of its current bytes, proposed scalar fields and nonempty evidence. The supported fields are historical identity/ownership (`id`, `user_request`), `status`, `created_at`, `completed_at` and `commit`; status values come from the schema. Omit existing values. Dates use the supported timestamp shapes, including date-only inference. Example (replace the digest and evidence with observations from this repository):

```json
[
  {
    "path": "do-work/archive/legacy/REQ-042-export.md",
    "expected_sha256": "<64 lowercase hex characters from the original file>",
    "fields": {"id": "REQ-042", "status": "completed", "user_request": "UR-012", "completed_at": "2026-11-01"},
    "evidence": ["REQ body names UR-012; its input confirms export scope. Commit abc1234 completes that export on 2026-11-01; completion day inferred, exact time unknown."]
  }
]
```

Run `cleanup --dry-run --metadata-repairs <file>`, review its changes and holds, then apply the same input with `cleanup --metadata-repairs <file> --commit`. Keep the output with the maintenance report: both preview and apply name every changed field and its evidence. The input is disposable, not a new archive index. The command preserves original body bytes, initializes genuinely missing headers, rejects conflicting existing values and checks the original digest again during apply. A needed move and its metadata repair share one transaction group, including documentation link repointing; a blocked destination cannot leave a partial repair. Holds, ambiguous REQ/UR identities, missing or active parents, collisions and dirty targets remain guarded.

Empty, truncated, unclosed or malformed records need inspection and the existing restoration procedure, not guessed replacement text. Run `--restore-blanked` separately from metadata repair. A frontmatter-less record with intact historical prose may be a legacy record even when the ordinary scan calls it blanked; a successfully planned metadata repair supersedes that restore finding. Installation and hooks never infer or repair archive metadata. The automatic end-of-loop invocation remains ordinary cleanup without repair input.

Seven passes, in order:

### Pass 0: Sweep Finished Queue Items

Scan `do-work/queue/` and the working directory for REQs with terminal statuses that should have been archived but weren't — typically from manual work, different agents, or legacy sessions that completed outside the standard work pipeline.

**Safe because it sweeps only terminal statuses.** A REQ carrying `completed`, `failed`, `cancelled` or any of their variants is finished by definition, so moving it out of `working/` takes nothing away from anyone. **Do not argue this pass's safety from the Execution Model's ownership rule**: that rule is about who *releases* (`actions/work-reference.md` → **Execution Model — Claim Anywhere, One Releaser**), and it does not say a claimed `working/` file is this session's — any checkout may have claimed it — `actions/work-reference.md` → **Crash Recovery (Step 1)** exists precisely because it may not be. Pass 0 never touches a `claimed` REQ (step 4 below), which is what keeps the two rules from colliding. When cleanup runs at the end of a work loop (`actions/work.md` Step 10), Step 8 has already moved out every REQ that run finished, so no in-flight REQ sits terminal-in-`working/` for Pass 0 to sweep out from under a builder.

1. **Glob `do-work/queue/REQ-*.md`**
2. **Read each REQ's frontmatter** `status` field
3. **If status is a canonical terminal value or a documented status alias** — normalize the alias under the Schema Read Contract before moving, then treat its canonical terminal value as the archival decision:
   - **Normalize non-standard statuses** before moving according to the Schema Read Contract's `status` row; do not maintain a second alias list here
   - Move the REQ to `do-work/archive/` root (Pass 1 and Pass 2 will then consolidate it into the correct UR folder)
   - Report: `Swept REQ-NNN from do-work/queue/ (was status: {original}) → archive`
4. **Leave `pending`, `pending-answers`, `blocked`, and `claimed` REQs untouched** — those are active queue items (`blocked` waits on an external condition)
5. **Also check `do-work/working/`** — if any REQ there has a canonical terminal status or a documented status alias, it was finished but never moved out (a crashed prior run). Apply the same Schema Read Contract normalization, move it to `do-work/archive/` root, and report it. Moving it out of `working/` also drops its `## In Progress (interrupted)` entry from `do-work/CHECKPOINT.md` — **this checkout's own-label entry only; one carrying another checkout's `writer:` label records a claim held elsewhere and is left alone.** `actions/work-reference.md` → **In-Progress Record (Step 1)** states when that removal is owed, how the label is derived, and why the removal is part of the move rather than a later sweep.

### Pass 1: Close Completed User Requests

Check `do-work/user-requests/` for UR folders that are ready to archive.

**The closure condition, stated — not a stored list.** A UR is ready to archive only when **every REQ carrying `user_request: UR-NNN` in its frontmatter, wherever it currently sits, is terminally resolved.** Membership is derived by scanning that field; it is never read off the UR's `requests:` array. That array is the capture-time record of the REQs capture itself created (`actions/capture.md` Step 5) and nothing maintains it afterward — review-spawned follow-ups, addendum REQs, and clarify-derived REQs all carry `user_request:` without ever being appended to it. Keying on the array archives a UR whose follow-ups are still queued and strands their UR reference. This is the same predicate `actions/work.md` Step 8 evaluates on its archive path; the two readers must not drift apart.

For each UR folder in `do-work/user-requests/`:

1. **Collect the UR's REQs** by scanning `user_request` throughout `do-work/queue/`, `do-work/working/` and `do-work/archive/`, including misplaced and legacy members. Exclude `archive/hold/`.
2. **Normalize each collected REQ's status, then check the terminal-resolved set** (see `actions/work-reference.md`'s Schema Read Contract → Terminal-resolved status set; don't restate or fork either list here). Any status outside it holds the UR open, **`failed` included** (how a `failed` REQ is resolved so it leaves this held-open state is defined at that canonical statement — do not re-derive it here).
   If the same REQ-ID is found in **both** `do-work/archive/` root and `do-work/archive/UR-NNN/`, flag it and leave the UR in `user-requests/` untouched: `⚠ Duplicate: REQ-NNN found in both archive/ root and archive/UR-NNN/. Resolve manually, then re-run cleanup.`
3. If **ALL** collected REQs are terminally resolved (and no duplicates flagged):
   - Gather any loose completed/cancelled REQ files from their archived locations into the UR folder
   - Move the entire UR folder to `do-work/archive/UR-NNN/`
   - Report: `Archived UR-NNN (all N REQs resolved)` — when any were cancelled, say so: `(N-K complete, K cancelled)`
4. If **NOT all** collected REQs are terminally resolved:
   - Leave the UR folder in `user-requests/` — it's not ready yet
   - Report: `UR-NNN still open (X/Y REQs complete)`. When the only unresolved members are `failed` REQs, also name them and the exit: cancel each with `do-work abandon REQ-NNN` (`actions/abandon.md`), which flips it to `cancelled` in place so the UR closes on the next cleanup. This is the one transition out of `failed` — a completed follow-up REQ does the recovery work but never resolves the original, so the failed REQ must be cancelled either way. Without this line a UR held open by a failure looks stuck with no stated way out.
5. **Report-only cross-check against the array.** Any REQ id listed in the UR's `requests:` array that the scan in step 1 found in nowhere in those trees is a missing file, not an open REQ: report `⚠ REQ-NNN listed in UR-NNN's requests: array but found nowhere`. Skip ids with a `- REQ-N` record line in `do-work/archive/retired.md`. It must never hold the UR open — a stale array entry that wedges closure is the failure this pass was rewritten to avoid.

### Pass 2: Consolidate Archived Members

For each archived REQ outside `archive/hold/`, use its explicit `user_request` to consolidate a misplaced member into its existing parent's `archive/UR-NNN/` folder, including members under `legacy/` or another archive folder. A missing, held or ambiguous parent is reported; an active parent waits until its members resolve and Pass 1 can close it. A reference to an already retired parent stays in place. Matching numeric REQ/UR aliases do not make duplicate records safe: ambiguous identity and filename/header disagreement are held.

Parentless files loose in the archive root move to `archive/legacy/`; already stored standalone records remain where they are. Never invent a UR to make a move possible. Destination collisions and dirty paths refuse the affected operation group without stopping independent safe groups.

### Pass 3a: Misplaced do-work Directories Elsewhere in the Repo

Scan for `do-work/` directories created inside utility subdirectories instead of the project root. This happens when an agent's working directory drifts into a subdirectory (e.g., during a refactor) and the next capture creates `do-work/` relative to that location. Once the misplaced directory exists, subsequent sessions keep writing there — silently diverging from the canonical queue.

1. **Detect directories, not file patterns.** Search for any directory named `do-work/` anywhere in the repo EXCEPT the project root. Look for the directory itself — don't rely on specific file patterns inside it, since a misplaced tree may contain only `user-requests/`, only `working/`, only assets, or any partial subset of the normal structure.
2. For each misplaced `do-work/` found, inspect its known subtrees (`archive/`, `user-requests/`, `working/`, and `queue/` REQ files). Relocate preserving internal structure:
   - **Queue REQ files** (`do-work/queue/REQ-*.md`): move to canonical `do-work/queue/REQ-*.md`. **Before moving**, check if a REQ with the same number already exists at the canonical location (Pass 0 sweeps terminal-status REQs, but a misplaced `do-work/` may have a REQ with a status Pass 0 doesn't touch, such as `pending`). Conflict = same REQ number exists at both locations — report and leave the misplaced copy in place for manual resolution.
   - **`user-requests/UR-NNN/`**: move entire folder to canonical `do-work/user-requests/UR-NNN/`. Conflict = same UR number exists at both locations.
   - **`archive/UR-NNN/`**: move entire folder to canonical `do-work/archive/UR-NNN/`. Conflict = same UR number exists at both locations.
   - **`working/REQ-*.md`**: move to canonical `do-work/working/REQ-*.md`. Conflict = same REQ number exists at both locations.
   - **Other files/dirs**: move to matching path under canonical `do-work/`. Conflict = same path already exists.
   - **Conflict handling**: when the same item exists at both locations, do NOT overwrite — report the conflict with both paths and leave the misplaced copy in place for manual resolution.
   - Report: `Found misplaced do-work/ at {path} — relocated {N} items to project root` (and list any conflicts separately)
3. After relocating all non-conflicting contents, remove the misplaced `do-work/` directory if empty. If conflicts remain, leave it in place.

### Pass 3b: Misplaced Folders Within the Archive

Check for UR folders that ended up in wrong locations within the archive.

1. Check if `do-work/archive/user-requests/` exists (this is a common mistake — the entire `user-requests/` dir got moved instead of individual UR folders)
2. If it exists, for each `UR-NNN/` folder inside it:
   - If `do-work/archive/UR-NNN/` does NOT already exist: move it up to `do-work/archive/UR-NNN/`
   - If `do-work/archive/UR-NNN/` DOES already exist: merge contents (move files from the misplaced folder into the correct one)
   - Report: `Fixed misplaced UR-NNN (was in archive/user-requests/)`
3. If `do-work/archive/user-requests/` is now empty, remove it

Also check for and consolidate any loose CONTEXT-*.md files:
- Move to `do-work/archive/legacy/` alongside legacy REQs

### Pass 4: Sweep Consumed and Stale Run Directories

Actions using the durable background-agent pattern (for example code-review and deep-explore — see `crew-members/background-agents.md`) each delete their own `do-work/runs/<action>-<ts>/` directory once its findings are consumed. This pass is the **safety net** for the narrow case where an owner recorded `Status: consumed` after delivery/promotion but the session ended before the following deletion. Synthesis alone never qualifies.

1. **Glob `do-work/runs/*/`** (each is one run directory).
2. **Read each run's `manifest.md`** and check its `Status:` line.
3. **If `Status: consumed`** — the run's findings were delivered/promoted and the directory is spent scratch. **Delete it.** Record the exact deleted path for the Commit section and report: `Swept run dir do-work/runs/{name} (Status: consumed)`.
4. **If the manifest is missing, or `Status:` is anything other than `consumed`** (`in-progress`, `synthesized`, or the legacy `complete`) — **leave it untouched** and report its actual status. An in-progress run may need missing work; a synthesized/legacy-complete run may contain an assembled output the user never received. See `crew-members/background-agents.md` for the recovery branches; never infer consumption from synthesis.
5. **Check every other run for staleness.** A run whose status is not exactly `consumed` is *stale* when all four conditions hold:
   - Every REQ id written in its root `manifest.md` (each whole `REQ-<digits>`, in a table, a list or prose) resolves to exactly one archived REQ with a stopped status (`completed`, `completed-with-issues`, `cancelled` or `failed`) outside `archive/hold/`. An id with no request file anywhere also counts when a readable `do-work/archive/retired.md` lists it.
   - No REQ in `do-work/queue/` or `do-work/working/` names the run directory, and none of the manifest's REQ ids is in either folder.
   - No claim in `do-work/CHECKPOINT.md` holds one of those REQ ids. The checkpoint is the suite's recorded live-session evidence. A session that recorded no claim shows only through its writes, which the next condition covers.
   - Nothing in the run tree (files and directories, nested and hidden) changed for 14 days.

   Time alone never qualifies a run. A run with no root `manifest.md`, or a manifest that names no REQ id, is never stale, because cleanup cannot tell which requests it served; it stays until its owner or the user removes it. Any input that cannot be read (the manifest, the checkpoint, a queue or working REQ, or a symlink or special file in the tree) holds the run.

   Every cleanup call, including the automatic end-of-loop run and `--dry-run`, lists each stale run as `CLEANUP-STALE-RUN` with its path, its total file bytes and the reason it qualifies. When at least one stale run exists, old runs that stay are listed as `CLEANUP-STALE-RUN-HELD` with the reason. These reports never change the exit status, and with no stale run this step stays silent. **Delete a stale run only when the user passes `--sweep-stale-runs`;** the report names the flag only in its stop reason, never in `next_argv`, so an agent never adds it on its own. `--dry-run --sweep-stale-runs` previews the deletion. Before the deletion starts, the command reruns the four conditions on a fresh read and compares the planned file and directory inventory and which files are tracked. A run that changed, gained a claim or changed what is tracked stays whole and is reported refused; other stale runs are still swept. A run with a dirty tracked file is listed as `CLEANUP-STALE-RUN-HELD`, never offered.

6. **List old deliverables after the run reports.** Report each `CLEANUP-OLD-DELIVERABLE` with its path, total bytes and reason. Only the name of a file or folder directly under `do-work/deliverables/` supplies its whole `REQ-<digits>` IDs. It must name at least one. Each must resolve to one archived or retired request with status `completed`, `cancelled` or `failed`. Older retirement records without a status also count. Skip held requests, checkpoint claims and IDs mentioned anywhere in a queued or working request. Require 14 days without changes, including nested and hidden files and directories. Skip unsafe or unreadable entries and `periodic-check/`.

   These findings leave the exit status unchanged and offer no deleting command. An old entry can be a finished product such as a video. Cleanup never deletes deliverables, even with `--sweep-stale-runs`.

This is the only pass that deletes anything **under `do-work/`** rather than reorganizing it, and it is scoped strictly to **run scratch** — a `Status: consumed` directory under `do-work/runs/`, or a stale run the user swept with `--sweep-stale-runs`. URs, REQs, and every other `do-work/` artifact are still only ever moved, never deleted. (Pass 5 also deletes, but its objects are git worktrees and branches outside `do-work/`, and it only discards unmerged work with the user's explicit consent.)

Tracked run files use the normal Git transaction and rollback. An entirely untracked consumed run cannot be restored from Git, so the command revalidates the exact file inventory and `Status: consumed` immediately before deleting it and labels those changes `non-rollback spent-scratch deletion`. Stale runs follow the same split: a stale run's tracked files use the Git transaction, and its untracked files (a wholly untracked run, or the untracked part of a mixed run) are removed after it and labeled `non-rollback stale-run deletion`. Immediately before that removal the command checks that the run's remaining files still match the plan; if they do not, the untracked files stay and the refusal names the `git restore` command that brings back the tracked files the transaction already deleted. This narrow exception follows the spent-scratch invariant above and does not weaken the dirty-target rule for any durable group or any mixed tracked/untracked consumed run.

### Pass 5: Orphaned Worktrees (consent-gated)

Inspect every registered secondary Git worktree, including detached checkouts. Also inspect local `t3/*` and `worktree-agent-*` branches whose checkout is already gone. Protect the primary and invoking checkouts, the integration branch, the branch named `main` (even when the primary checkout is on another branch), and locked checkouts.

1. Keep a candidate unless merging it into the integration branch, the branch checked out in the primary checkout, would change no file. This covers squash and cherry-pick delivery.
2. Require a clean checkout, including staged, unstaged, untracked and ignored files. Account for the owned links created by `worktree new`. Preserve checkouts with Git operations in progress. Protect named do-work lanes whose request is in progress or whose existing records are unreadable or ambiguous. A missing request record alone does not prevent cleanup when Git proves the candidate has nothing to merge.
3. Preview with `--dry-run`. On apply, remove the verified checkout and its local branch. Recheck the checkout and the observed branch and integration tips during removal. Report the deleted tip or the reason a candidate was retained.

<a id="interactivity-test"></a>A retained do-work builder lane can be explicitly discarded with its exact `--discard-worktree` name in a separate run. Ask before discarding it. Unattended cleanup only reports consent-required cases.

### Pass 6: Restore Blanked Archived REQs (consent-gated)

Recovers archived REQ and UR files whose content was destroyed by an unguarded `commit:` write-back — the file survives as 0 bytes or with its frontmatter gone, so the decision trail it held is only in git history. (Origin incident: six archived REQs, 8 KB to 26 KB each, were truncated to nothing in a consumer repo; each blanking commit reported `1 file changed, N deletions(-)` and nothing read that number.) `tools/checks/record-commit-hash.sh` is the guard that prevents new damage; this pass repairs damage that already happened.

**Runs last, after the passes above have moved files.** A blanked REQ that Pass 1 or Pass 2 just consolidated into a UR folder is scanned at its final path, so the restore writes where the file now lives and the Commit section stages one path per file rather than a move plus an edit.

**The window is finite.** The lost content lives only in unreferenced git objects until a `git gc` collects them, so a detected-but-deferred restore can become unrecoverable. Report that alongside any finding the user declines.

**Non-interactive runs report only, never write.** Same interactivity test as Pass 5 above (*Non-interactive runs report only*); an ambiguous result counts as non-interactive. The automatic end-of-work-loop invocation (`actions/work.md` Step 10) is that case.

1. **Detect.** The `cleanup --dry-run` result reports each blanked archived REQ or UR file as a `BLANKED-RECORD-REQUIRES-CONSENT` finding. The finding names the path, the commit its content would be recovered from, and the byte count. It writes nothing. No such finding → the pass is done, report nothing. `doctor` (and its other name `blanked-req-scan`) reports the same files as `BLANKED-RECORD` findings, but it only diagnoses and never restores.

2. **Ask.** First distinguish intact legacy prose using **Historical metadata repair** above. Load `crew-members/clear-questions.md` and ask with your environment's ask-user prompt whether to restore the listed files. State what a *yes* does: each file's content is overwritten with the recovered blob, so any edit made to the file since it was blanked is discarded. Restore only what the user approves.

3. **Restore.** On approval, run `cleanup --restore-blanked <path>`, repeating the flag once per approved path. Each restore writes the recovered content and re-applies the recorded `commit:` hash in the same write. When the hash cannot be applied, the command reports `BLANKED-COMMIT-RECORD-FAILED` and writes nothing for that file. A path that is not a blanked archived record is refused with `RESTORE-TARGET-NOT-BLANKED`. Report each restored path: `Restored <path> (<N> bytes from <sha>)`.

4. **A file with no recovery source is reported, not restored.** Git may hold no earlier content for a file (never committed non-empty, or history rewritten past it). The result then reports a `BLANKED-RECORD-UNRECOVERABLE` finding. For a genuinely truncated record, say that Git has no recovery source and the user should check backups. Missing frontmatter alone does not prove content loss.

Restoration replaces historical content, which is why it asks: the recovered blob is the pre-blanking commit's version, so it silently discards anything written to the file afterward.

### Repoint Documentation Links

Durable docs outside `do-work/` may link to files the passes above just moved (e.g. a prime doc's `## Lessons` section linking `[REQ-987](../do-work/archive/REQ-987-slug.md)`). The move is the only moment both the old and new path are known, so repointing is part of cleanup — not a separate "find broken links" sweep afterward.

1. **As any pass moves a file, record its old → new repo-relative path.** This applies to every move cleanup makes, whichever pass makes it — the passes above are the current set, not a closed list.
2. **After all passes**, for each moved file, search the repo's tracked markdown outside `do-work/` for references to it. Match on the **filename** — REQ filenames are unique, and referrers use relative paths, so matching the full old path would miss them:

   ```bash
   git grep -l -F 'REQ-987-slug.md' -- '*.md' ':(exclude)do-work'
   ```

   `-F` because filenames contain dots; `git grep` searches tracked files only, so untracked noise and `do-work/` internals are excluded by construction.
3. **For each hit, rewrite the link target** to the correct relative path from the linking file's directory to the file's new location, using the old → new mapping from step 1. A link written as this repository's own GitHub blob URL (`https://github.com/<owner>/<repo>/blob/main/<path>`, owner and repo from the `origin` remote) stays a blob URL and gets the new path. Three guards:
   - **Preserve anchors.** A link like `REQ-987-slug.md#lessons-learned` keeps its `#fragment` suffix — rewrite only the path portion of the target.
   - **Rewrite path occurrences, not bare mentions.** The filename grep also hits prose that mentions `REQ-987-slug.md` with no path component. Rewrite occurrences of the old path (any relative spelling of it); leave a bare filename with no path component alone — never graft a path onto a prose mention.
   - **Tracked files only, by design.** `git grep` won't see an untracked, not-yet-committed doc that links to a moved file. That scope is deliberate (link-checking tests validate tracked files); the repoint does not guarantee zero broken links in untracked drafts.

Risk note: a bad rewrite could mangle a doc, but it's git-reversible, the change is reviewable in the cleanup commit diff, and any link-checking test the repo runs doubles as the regression detector.

## Reporting

Print a summary at the end:

```
Archive cleanup complete:
  - Swept: 3 finished REQs from do-work/queue/, 1 from working/
  - Archived: UR-011 (3 REQs), UR-004 (8 REQs)
  - Consolidated: 5 loose REQs into their UR folders
  - Legacy: 24 REQs moved to archive/legacy/
  - Misplaced do-work/: relocated 7 REQs, 6 URs from exp/g3-segment-anything/do-work/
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

## Archive Structure After Cleanup

```
do-work/archive/
├── UR-001/                    # Self-contained: input + all REQs
│   ├── input.md
│   ├── assets/
│   ├── REQ-018-feature.md
│   └── REQ-019-feature.md
├── UR-002/
│   ├── input.md
│   └── REQ-024-feature.md
├── legacy/                    # REQs and CONTEXT docs without UR references
│   ├── REQ-001-old-task.md
│   ├── REQ-002-old-task.md
│   └── CONTEXT-001-batch.md
└── hold/                      # Items on hold (paused by user — cleanup skips these)
```

**Every safe loose record is consolidated; records with unresolved holds stay in place and are reported.** Structure is not the only property worth checking: a correctly-placed REQ can still be a 0-byte file, which is what Pass 6 looks for.

## Commit (Git repos only)

Use the canonical command's `--commit` option for one guarded commit of the exact eligible move, repair and link paths. It refuses overlapping dirty targets, leaves unrelated staged changes in the index, and rolls back a failure before the commit. Do not reproduce its staging or commit with a broad directory command. Non-rollback scratch/worktree operations retain the separate-run restrictions stated above.

## What This Action Does NOT Do

- Delete work items — only run scratch is deleted outright (`Status: consumed`, or stale with the user's `--sweep-stale-runs`); URs, REQs, and other durable artifacts are moved. Pass 5 removes stale Git worktrees and branches under its checks above. Removing old finished work items is the separate `actions/retire.md` action.
- Rewrite historical intent or valid metadata. Supported missing-field inference follows **Historical metadata repair** above. Other content changes are limited to: Pass 0 normalizes non-standard terminal statuses (`done` → `completed`, etc.) in frontmatter before moving; the Repoint Documentation Links step rewrites link targets in docs that reference moved files; and Pass 6, with the user's consent, rewrites a blanked file's whole content from git history and re-applies its `commit:` field through `tools/checks/record-commit-hash.sh`.
- Touch **active** files in `do-work/queue/` (the queue) or `do-work/working/` — `pending`, `pending-answers`, `blocked`, and `claimed` REQs are actions/work.md's responsibility. Exceptions: Pass 0 sweeps REQs with terminal statuses (`completed`, `done`, `failed`, etc.) from `do-work/queue/` and working/ to archive — that's recovering stranded finished work, not queue processing. Pass 3a relocates queue and working items from **misplaced** `do-work/` trees (created in the wrong directory) back to the canonical root — that's error recovery. Pass 5 reads exact REQ identity and location as deletion evidence but never changes a REQ file; finding the REQ in `working/` forbids automatic removal.
- Archive UR folders that still have pending/in-progress REQs
- Process any REQ files (use actions/work.md for that)

## Common Rationalizations

Guard against these during cleanup:

| If you're thinking... | STOP. Instead... | Because... |
|---|---|---|
| "This REQ is probably done" | Check the actual status in frontmatter and verify against git history | Premature archival loses in-progress work |
| "Close enough to completed — archive it" | Only archive REQs with terminal status (completed, failed, cancelled) | Non-terminal REQs belong in the queue, not the archive |
| "This UR folder looks empty, delete it" | Check if REQs reference it via `user_request` field | Empty UR folders may have REQs still in the queue or working/ |
| "The archive structure is fine, skip reorganization" | Run all 7 passes even if the archive looks clean | Loose files, consumed run scratch, orphaned worktrees, and blanked REQ content accumulate independently — any of them can need cleanup, and a tidy archive of 0-byte files looks clean to every pass but Pass 6 |
| "That archived REQ is empty, so it must have been an empty REQ" | Run Pass 6's scanner before believing it | A 0-byte archived REQ is the signature of an unguarded `commit:` write-back, not of an empty request — six real REQs of 8–26 KB were lost that way, and their content is recoverable only until `git gc` runs |

## Red Flags

- REQ with terminal status (completed/failed/cancelled) still in `do-work/queue/` or `do-work/working/`
- UR archived but some of its REQs still pending in the queue — Pass 1 keyed on the UR's `requests:` array (a capture-time record) instead of scanning `user_request:` frontmatter, so review-spawned and addendum follow-ups were invisible to it
- Duplicate REQs found in multiple locations (queue + archive, or working + archive)
- UR folder in archive with no REQ files inside
- A UR whose REQs are all `completed-with-issues` never closes (stays in `user-requests/`) — Pass 1 is filtering on the literal `completed` instead of the terminal-resolved set (`completed`, `completed-with-issues`, or `cancelled`; see `actions/work-reference.md`)
- A UR held open forever by a `cancelled` REQ — same bug class: `cancelled` is terminally resolved and must count toward UR closure
- A moved file still referenced by its old path in tracked markdown after cleanup — the repoint step was skipped or missed a referrer
- A 0-byte or frontmatter-less REQ in `do-work/archive/` after cleanup reported a clean archive — Pass 6 was skipped, or it ran non-interactively and its report was not read
- A restored REQ whose `commit:` field was hand-edited rather than written by `tools/checks/record-commit-hash.sh` — the repair bypassed the very guard that exists because free-form edits at this step caused the damage

## Verification Checklist

- [ ] All 7 cleanup passes attempted (Passes 0–6; Pass 3 includes 3a and 3b)
- [ ] No terminal-status REQs remain in `do-work/queue/` or `do-work/working/`
- [ ] Every safely movable archived member is inside its explicit UR folder; remaining holds name their reason
- [ ] No empty UR folders remain in archive (unless REQs are still pending elsewhere)
- [ ] Every UR Pass 1 closed had its membership derived from the `user_request:` frontmatter scan across `do-work/queue/`, `do-work/working/`, `do-work/archive/` recursively outside hold — never from `input.md`'s `requests:` array
- [ ] Every moved file's old path greps to zero hits in tracked markdown outside `do-work/`
- [ ] Every `do-work/runs/` directory deleted by Pass 4 had `Status: consumed`, or was listed stale and swept with the user's `--sweep-stale-runs`; every other run, including missing-manifest runs, remains
- [ ] Every tracked run deletion is staged by its exact path
- [ ] Pass 6's scanner was run, and every file it restored was approved by the user first, written by `--restore` (not by hand), and staged by its exact path; every unrecoverable file was reported as a permanent loss
