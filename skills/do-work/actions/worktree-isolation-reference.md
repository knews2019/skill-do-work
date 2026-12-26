# Worktree Isolation — Reference

> Companion to `actions/work.md` for per-request branch and worktree isolation, hand-back merges, and cleanup. Read the named section when a work step points here.

---

## Worktree Dispatch Mode (Step 1)

Each builder runs on its own per-REQ branch, in its own git worktree wherever the harness supports one (*Isolation ladder*). The orchestrator merges those branches and stays the only writer of `do-work/` state (`actions/work-reference.md` → **Execution Model — Claim Anywhere, One Releaser**). Isolation changes *where* a builder writes, so it can neither touch queue state nor leave its edits in the next request’s tree, and an interrupted build leaves a branch to merge or discard rather than half-written files in the main tree. Each REQ has one `<operative_name>`, one hand-back sequence, one `<pre>..<merge_hash>` range, and one cleanup.

### Isolation ladder

Three rungs, and only the last one has no isolation. Probe `git worktree list` (a non-zero exit, or an unrecognized subcommand, means no worktree support) and confirm the harness can run an agent against a working directory you choose.

- **Both present — worktree rung.** This section applies as written: `worktree new` under *Naming*, the builder in its own directory, `git worktree remove` at cleanup.
- **Either missing — branch rung.** The second directory goes; the isolation stays. Create `worktree-agent-REQ-NNN-<suffix>` as a plain branch in the shared working tree: check it out, implement and **commit** on it, check the integration branch back out, and run the hand-back sequence unchanged. Merge, range, qualification, review, post-merge verification and cleanup are identical; cleanup is `git branch -d <operative_name>` with no worktree to remove. **Reuse that name — never invent a second prefix:** `actions/work-reference.md` → **Crash Recovery (Step 1)** and `actions/cleanup.md` → **Pass 5: Orphaned Worktrees (consent-gated)** both enumerate `git branch --list 'worktree-agent-*'` independently of worktrees, so a branch-rung leftover stays discoverable. **Builder and orchestrator are roles here, not processes:** one agent usually plays both, and the boundary is the branch. What the builder writes is committed on this REQ's branch; every `do-work/` write is made as the orchestrator, on the integration branch, and never committed on this REQ's branch (step 2's queue guard is the mechanical check). **This rung isolates committed work only.** An uncommitted edit stays in the one working tree for the next REQ, so setting a REQ aside on this rung requires the builder's edits committed on its branch first; an uncommitted set-aside is not isolated and must never be reported as one.
- **Not a git repository — no rung.** There is no branch to isolate onto, and `actions/work.md` Step 9 already skips its Commit Phase here. Say so in one progress line — `⚠ REQ-NNN: no git repository, so this implementation is not isolated; setting it aside would leave its edits in the working tree` — and continue.

Report lost isolation only on the no-rung path.

### A builder tree does not have to be a worktree

A builder has to satisfy *own tree, own branch, hands back a branch*. A spawned `git worktree`, a second local workspace, a clone, or a remote/cloud sandbox all do, and everything downstream of the merge is identical because the orchestrator integrates a branch either way. Three deltas matter:

- **Naming and cleanup mechanics are worktree-specific.** `git worktree add`/`remove` and the `worktree-agent-REQ-NNN-<suffix>` convention apply to a spawned worktree. A workspace, clone or sandbox the *user* opened is not the orchestrator's to name or delete: it hands back a branch, the orchestrator merges it under the name it arrived with, and holds that name as this REQ's operative name exactly as below.
- **A remote builder's hand-back travels on the branch.** The absolute-main-tree-path hand-back file (*Sole integrator*) works only because the builder shares a filesystem with the main tree. A builder that does not, such as a cloud sandbox or another machine, commits its manifest **on its own branch** and the orchestrator reads it after the merge. Never hand a remote builder a main-tree path.
- **A non-releaser checkout's `do-work/` snapshot is potentially stale, and never authoritative.** Where a consumer commits `do-work/`, every non-releaser checkout carries the queue as of its last sync: a `pending` REQ there may already be claimed elsewhere. Read it as a hint about what exists, never as current state, and resolve disagreements by syncing rather than by writing. This is *State stays home* widened from a worktree's snapshot to a checkout's.

### Claim conflicts between checkouts

**They are ordinary git conflicts, and `do-work/CHECKPOINT.md` is where they surface.** Two checkouts claiming the same REQ produce a plain **content** conflict on the REQ file, never a rename conflict, because both sides perform the identical `do-work/queue/` → `do-work/working/` rename and git resolves it silently. The conflict is made of the two claim writes (`claimed_at`, and whatever sections each side generated); with byte-identical claim writes the REQ file does not conflict at all, and the `writer:` label is then the *only* thing that surfaces the double claim. **Expect a `CHECKPOINT.md` conflict on every concurrent claim, including two that overlap in nothing:** two single-line appends land at the same position, so git reports `CONFLICT (add/add)` (`AA`) or `CONFLICT (content)` (`UU`). **Resolve it by keeping every entry from both sides** — the merge-time reading of `actions/work-reference.md` → **In-Progress Record (Step 1)**: every live claim survives. Taking ours strips another checkout's live claim record; taking theirs makes this checkout's own crash unrecoverable. One id under two labels needs no reconciling. On the REQ file itself only one claim survives, a human decision evidenced by which checkout actually has the work. This is observed behavior (`do-work/archive/UR-018/REQ-095-two-clone-acceptance-run.md` → `## Testing`) and holds only where the consumer **commits `do-work/`**; where it is untracked nothing syncs, and `do-work-cli doctor`'s `REQUEST-ID-COLLISION` is the only detector left.

**Red Flag — a second checkout running the release tail.** Capturing, claiming and building from another checkout are in contract. The violation is a second checkout merging integration, bumping the version, prepending to `CHANGELOG.md`, moving files into `archive/`, or closing a UR; two changelog prepends against one queue is its usual shape.

### Naming

Use `do-work-cli worktree new REQ-NNN` (optional `--from <branch>`). Keep the returned `worktree.operative_name`. On the branch-only rung use `worktree-agent-REQ-NNN-<suffix>` with the filename slug reduced to lowercase `[a-z0-9-]` before composing any shell command. Never interpolate raw request text.

On collision leave the original intact, use the next numbered suffix (`-2`, `-3`, …) and report both names. Never force or delete the original.

Prefix every builder and merge commit subject with `[REQ-NNN]` on every rung. Use `[REQ-NNN] merge builder branch <operative_name>` for the hand-back merge.

### The operative name

Keep the exact created name as `<operative_name>` for merge, cleanup, crash tracking and reporting. Retype it literally in each fresh shell. Never re-derive it from the slug, which may name a different branch.

### Where worktrees live

Outside the repo working tree: a sibling directory (`../<repo>-worktrees/worktree-agent-REQ-NNN-…`) or a scratch directory, never nested inside the repo. A nested worktree is a second checkout sitting inside the repo, so it reads as stray residue to status checks downstream.

An optional `do-work/worktree-links` file in the main tree lists repository-relative paths (one per line, such as `node_modules` or `env.vars`) that `worktree new` symlinks into each new worktree from the main tree; an existing path in the worktree is never overwritten. The ignore line must match the link itself (`node_modules`, not `node_modules/`, which matches only a directory): otherwise `worktree new` warns, a builder's `git add -A` commits the link, and `worktree merge` refuses it. `do-work-cli worktree status` lists each `worktree-agent-REQ-*` worktree with ahead/behind against the integration branch, dirty, clean or missing (its folder is gone), and its last-commit age; `worktree cleanup` still deletes a missing worktree's branch.

### State stays home

**Every path under `do-work/` exists in the main tree only and is the orchestrator's** — the queue, `working/`, `CHECKPOINT.md` and `runs/` are examples, not the extent, so a directory added later is covered the moment it exists. Builders receive their REQ brief in the dispatch prompt and never read or write queue state from inside a worktree. Where `do-work/` is untracked a builder finds nothing there; where a consumer **commits** it, the worktree carries a *stale snapshot* from the branch point. Treat that snapshot as absent: never read a status from it, never write to it. **On the branch rung there is only one tree, so this is a role boundary:** no `do-work/` path is ever committed on a builder branch, and step 2's queue guard proves it.

### Sole integrator

The builder’s only main-tree write is its own `do-work/runs/work-<YYYY-MM-DD-HHMMSS>/REQ-NNN-handback.md`, reached by the absolute path the orchestrator hands it. This hand-back survives an interrupted session (`crew-members/background-agents.md`) and is never staged, committed, or merged. The builder commits on its own branch and hands back its file manifest; the orchestrator merges. A shared file needing one line of wiring — a `<link>` in a shared template, a registry entry, an export barrel — is an **integration seam**: the builder hands back the exact line and where it goes, and the orchestrator applies it **inside the merge commit** (step 3), which keeps the seam inside this REQ's merge range.

### Merge, never rebase

Integrate with `git merge --no-ff` (the full invocation is step 2). Rebasing rewrites the builder's commits, so `git branch -d` no longer recognizes the work as merged and that free merged-ness assertion is lost. `--no-ff` also keeps the merge commit as the "integrated by orchestrator" provenance record.

### When to merge, and the range every evidence step reads

After step 0 below, use `do-work-cli worktree merge REQ-NNN --name <operative_name>` on the integration branch at hand-back, before Implementation Summary. Keep the first `<pre>` from step 1 even when a later merge reports a different parent. For seams use the manual sequence. If a merge stops on conflicts, continue at conflict resolution in step 2. Never bypass an index, queue, committed-link or empty hand-back refusal.

0. **Settle owner-written run artifacts and the index, then capture `<pre>` — in that order.** Queue-mode `advance` already committed the queue-to-working move plus `do-work/CHECKPOINT.md`; never stage either here. Read `git status --short --untracked-files=all -- do-work/` and sort every path into exactly one category:
   - **stage** the exact owner-written run artifacts (`manifest.md` and each `REQ-NNN-brief.md`);
   - **allow but never stage** each expected `REQ-NNN-handback.md` the run names;
   - **leave alone and name** every other `do-work/` path. It belongs to another session or the user: print it once in the progress output, keep it out of the stage set, and continue. It is never a stop or a blocker and never committed here, because **the pipeline commits only what this REQ declares.**

   Only a dirty path **this REQ itself owns** still stops: its run artifacts, its working REQ file and checkpoint entry, its `write_set`, its release paths. Check the index too (`git diff --cached --name-only`), because every commit in this sequence takes the whole index. A staged path outside the stage set is taken out with `git restore --staged -- <path>`, which leaves its working-tree bytes as they are, and is named with the third category; unstaging is not a stop. **One case is not lossless and the progress line must say so:** a path staged and then modified again (`MM`) loses its staged snapshot to a dangling blob reachable only through `git fsck --lost-found`, while the working tree keeps the newest bytes. Stage only the exact run-artifact paths with `git add -A -- <exact-run-artifact-paths>`, re-run the cached-name guard, then use plain `git commit`. **Never use `git commit -- do-work/`:** a path-limited commit takes tracked paths from the working tree and ignores the index the guard just inspected. If the stage set has no changes, skip the commit; where `do-work/` is untracked there is none. Step 0 ends with the index holding only this REQ's stage set and never requires a clean working tree. **Order matters:** a run-artifact commit must land *below* `<pre>`; committed after the capture it falls inside `<pre>..<merge_hash>`, where qualify and review read it as an undeclared touch of `do-work/`.

1. **Capture `<pre>`** as the first parent of this REQ's oldest merge, or `git rev-parse --short HEAD` before its first merge. Keep it through remediation.
2. **Guard the queue before merging.** Run `git diff --name-only <pre>...<operative_name> -- do-work/`. Stop for builder queue writes and correct them on the branch. Judge possible owner or sibling commits on re-merge, never auto-delete them. Run `git merge --no-ff --no-commit <operative_name>` and resolve conflicts. Stop on `Already up to date.` as an empty hand-back.
3. **Include integration seams in the merge commit.** Stage the exact seam lines and run `git commit -m "[REQ-NNN] merge builder branch <operative_name>"`. Append the reason in parentheses for remediation.
4. **Capture `<merge_hash>`** with `git rev-parse --short HEAD` immediately after committing. Finalization records this upper bound.

### Hold both endpoints as re-typed literals

Retype both captured hashes in each fresh command. Do not rely on shell variables or rediscover either from live HEAD. See [State across command blocks](../docs/prescribed-shell-primitives.md#state-across-command-blocks).

### The merge range

**The merge range is `<pre>..<merge_hash>`**, and in worktree dispatch mode it replaces the working diff wherever an evidence step reads changes: **Step 6.3** (`<skill-root>/tools/do-work-cli.sh qualify --request-path <REQ-path> --diff-range <pre>..<merge_hash> --output-rows`), **Step 7** (review's Get-the-Diff), **Step 8** (post-merge verification), and **Step 9's** finalization-allowlist validation. Use the *captured* `<merge_hash>`, never live `HEAD`: HEAD moves when finalization commits, and `<pre>..HEAD` would misattribute that commit to this REQ. `<pre>` is `<merge_hash>`'s first-parent ancestor, so `merge-base(<pre>, <merge_hash>) == <pre>` and this is already the merge-base form.

**Remediation re-merges: the range is cumulative.** A review that blocks under `actions/review-work.md` → **Blocking bar** sends the REQ back to Step 6 and the fix branch is merged again. Repeat steps 2–4 but **not step 1**: keep the first `<pre>` and re-capture only `<merge_hash>`, giving `<pre₁>..<merge_hash₂>`, which covers the original work *and* the fix. Re-capturing `<pre>` would cover only the fix delta, so review would read the fix in isolation and every originally-touched file would WARN as listed-but-not-in-the-diff. **Step 9 records the latest `<merge_hash>`** in `commit:`. The cost is over-inclusion: an orchestrator commit landing between the two merges falls inside the range and surfaces as an undeclared touch for judgment. That is the safe direction; under-inclusion would hide the REQ's own work.

### Post-merge verification, before finalization

The builder verified its own branch; nobody has verified the merged result. Re-run the REQ's acceptance checks — the `## Red-Green Proof` GREEN condition, the project's test command, whatever `## Scope` named — against the merged main tree **before** Step 9 finalizes anything. **The unit you verify is the unit you roll back:** a red merged state is not an archive-plus-follow-up. Stop, revert to the last verified state, and re-dispatch.

### Cleanup — happy path (Step 9, after typed finalization success)

Run `do-work-cli worktree cleanup REQ-NNN --name <operative_name>` from the integration branch only after `cleanup_complete`. Remove only owned links (never targets), the clean worktree and merged branch. On the branch-only rung use `git branch -d <operative_name>`. Report any refusal and stop. **Never `-D`, never `--force`.**

### Cleanup — crash path

`actions/work-reference.md` → **Crash Recovery (Step 1)** sweeps leftovers from an interrupted run: only a clean, merged leftover whose exact REQ is positively settled outside `do-work/working/` is removed mechanically. Dirty, unmerged, still-working, absent, ambiguous, malformed, or unreadable cases are reported and never auto-deleted; discarding one belongs to `actions/cleanup.md` → **Pass 5: Orphaned Worktrees (consent-gated)**, which asks first.

### Run directory, briefs and hand-backs

When a builder runs in the background or detached, use the durable run directory in `crew-members/background-agents.md` with these work-specific artifacts.

| Artifact | Use |
| --- | --- |
| run directory | `do-work/runs/work-<YYYY-MM-DD-HHMMSS>/`, created before any spawn |
| per-builder input | `REQ-NNN-brief.md` — REQ body, worktree path, branch name, never-touch list, the commit subject rule (*Naming*), hand-back format |
| per-builder output | `REQ-NNN-handback.md` — branch, file manifest, integration seams, and **every `##` section the builder would have written into the REQ file** (today `## Discovered Tasks` and `## Decisions`, each under its own heading), because readers take them from here when the REQ lacks them (`actions/work-reference.md` → **Reading a Builder-Authored Section (any step)**). This row and `actions/work.md` Step 6's routed sections are one set: a section Step 6 tells the builder to author and this row does not carry is lost silently. The only main-tree path the builder may write (*Sole integrator*) |
| `manifest.md` | REQ id → builder, `<operative_name>`, hand-back path, status, this attempt’s accepted dispatch instant, the run’s latest `continuation_argv` when present and the run's hand-back emphasis note when the user sent one (*Mid-Run Messages (any step)*) — **the orchestrator's**, never written by a builder |

**The brief and the hand-back path reach the builder as prompt content or an absolute main-tree path.** A repo-relative path resolves inside the worktree, against its stale tracked copy of `do-work/`, so the builder reads a snapshot or nothing. In the return direction it is worse: the write succeeds, lands in the builder's branch, and the orchestrator reads nothing.

Read the hand-back from disk.

## Mid-Run Messages (any step)

A user message can arrive at any step. It never stops the run: route it, keep the loop going, and say in one progress line where it went. Two rules hold on every branch: carry the user's own words, never a paraphrase, because meaning is lost in restatement; and route the message to every REQ it affects, not only the one the user named. The orchestrator records the message according to what it changes.

- **It asks about progress or state.** Answer from disk: the REQ files, the run manifest, the hand-backs, read through `actions/status.md`. Never answer from conversation memory, which does not see work agents did out of sight.
- **It changes an in-flight REQ whose builder has not handed back yet.** Write a `## Addendum (mid-run)` section on the working REQ: one framing line saying which requirement the message extends, narrows, or corrects, then the user's words under `actions/clarify.md` Step 4's **Outside-text containment**. A REQ carries one such section: a later message appends a new entry under its own timestamp line inside it, never a second heading of the same name, because `advance` refuses a REQ whose section name appears twice. Where the harness can message a running agent, also forward the words to the builder; otherwise say in the progress output that the builder will not see them and review will judge the build against them, since `actions/review-work.md` reads `## Addendum` sections as requirements. The section is user intent, not a generated section, so a takeover reset keeps it.
- **It changes an in-flight REQ whose builder already handed back.** Use capture's in-flight path, a new REQ with `addendum_to` (`actions/capture.md` → **Immutability Rule**), and report it as queued for the next loop.
- **It changes a queued REQ, or asks for new work.** Use capture's existing paths (`actions/capture.md`).
- **It changes only what the hand-back shows first.** When the run has a run directory, write it as the hand-back emphasis note in the run manifest, not in memory; the Decision Brief reads it there (`actions/work-reference.md` → **Decision Brief (hand-back format)**). When the run has no run directory, the session that received the message also renders the Decision Brief, so it holds the note itself and says so in one progress line. Do not create a run directory or any other file for this case.
