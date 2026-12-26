# Background Agent Durability

<!-- Load for detached, background or parallel agents in any action. -->

> When you fan work out to background or parallel sub-agents, the chat transcript
> is the worst possible place to keep the results. Make a directory on disk the
> source of truth instead. Sub-agents write their findings to files; the
> orchestrator synthesizes from those files, not from what came back into the
> conversation. The same files give you crash recovery in a fresh session.
>
> **Be honest about the ceiling.** This pattern does not *prevent* the failures
> below — some of them are harness- or API-level faults a markdown skill cannot
> reach. It makes them **survivable and recoverable**. Don't write or speak about
> it as a fix.

Save findings on disk so a lost conversation does not erase the run.

## The Durability Pattern

1. **Create the run directory before any spawn.** Make
   `do-work/runs/<action>-<YYYY-MM-DD-HHMMSS>/` first — this directory is the source
   of truth for the entire run. Derive the timestamp from the shell (e.g.
   `date +%Y-%m-%d-%H%M%S`); seconds resolution keeps two runs of the same action
   from colliding on one directory (if it somehow already exists, append a short
   numeric suffix). Record the owner as in **Recovery procedure** step 3 before
   spawning anything.

   The run directory is an ordinary **committable** path under `do-work/` (the
   Trail of Intent) — not gitignored, not added to `.git/info/exclude`. Keeping it
   trackable is what lets a run be inspected and survive across sessions while it is
   live: if the user commits their `do-work/` tree mid-run (common during long work),
   the run travels with the commit instead of sitting as untracked noise or
   being lost. It is not permanent, though — see the lifecycle in step 5: once its
   findings are consumed, the run directory is deleted, and the permanent record is the
   promoted output, never the raw scratch.

2. **Each sub-agent writes its own findings file; returns only a one-line
   status.** Give every sub-agent an output path inside the run directory (e.g.
   `<slice>.md`). The agent writes its *full* findings to that file and returns
   **only a one-line status** to the orchestrator — never the full findings
   inline. This keeps the orchestrator's assembly turn small, which both keeps
   context cheap and shrinks the window in which a large, long-lived assistant
   turn can be corrupted (see Known Failure Mode).

3. **Write a manifest per wave; spawn in bounded waves.** Maintain a
   `manifest.md` in the run directory recording each agent, its assigned slice,
   its expected output filename, and its landed status. Spawn in **bounded waves**
   sized to the harness concurrency limit — not one unbounded fan-out. Update the
   manifest as each wave's files land before launching the next wave.

4. **Synthesize from the files on disk, not from the conversation.** When all
   waves are done, read the findings files from the run directory and assemble the
   final output from them. Never synthesize from what agents "said" in chat. This
   is the property that makes the run recoverable: synthesis behaves identically in
   the original session and in a fresh recovery session that never saw the spawns.
   Persist the assembled output inside the run directory (for example `report.md`),
   then write `Status: synthesized` to the manifest. `synthesized` means no agents
   need re-spawning, but delivery/promotion is still pending — a fresh session reads
   the saved output and continues that final handoff instead of declaring the run done.

5. **Delete the run directory once its findings are consumed.** The run directory is
   working memory, not the deliverable. Consumption requires the assembled output to
   be **delivered to the user** and any durable artifact the action promises to be
   promoted — captured REQs, or files copied into `do-work/deliverables/`. A saved
   `report.md` inside the run proves synthesis only; it is not delivery and cannot
   justify deletion. Once the action's handoff is complete, the scratch is redundant,
   so the action that owns the run **deletes the directory as its final step**. This is
   the normal end of the information's lifecycle, not an optional tidy-up: it keeps
   `do-work/runs/` from growing without bound (nothing else prunes it) while the
   delivered/promoted output carries the durable record. State the trigger as this
   *condition* — "findings delivered and promised artifacts promoted" — for whatever
   action owns the run; do not tie it to a fixed list of callers. Immediately before
   deletion, write `Status: consumed` to the manifest.
   The delete is a filesystem change that rides the normal commit flow; no action
   force-commits on its own. `consumed` is the bridge for the narrow window between
   promotion and deletion — if a run is abandoned there, `actions/cleanup.md` can
   safely sweep it. On its own it never sweeps `in-progress` or `synthesized` runs: the former
   still needs work, and the latter may hold an assembled output the user never received.

## Local-ignore snippet (for genuinely-transient paths — NOT run dirs)

Run directories are committable (step 1) and must **never** be ignored. For a genuinely
transient sibling path such as a vendored engine or build artifact, apply the canonical
[Local Git ignore](../docs/prescribed-shell-primitives.md#local-git-ignore) primitive by invoking
`<skill-root>/tools/do-work-cli.sh add-local-git-exclude --probe-path '<path>' --pattern '**/<path>'`. The
caller supplies the exact path and states whether it merely wants quiet status output or
must also reject an already-tracked copy; the guide owns the worktree-safe exclude path,
root-aligned pattern, tracked-file caveat, and fail-soft shell form.

## Known Failure Mode & Recovery

**The reasoning-block corruption (reasoning-model harnesses).** On harnesses that
use a signed *thinking* / reasoning block (e.g. Claude with extended thinking), an
assistant turn that holds an open signed thinking block *and* long-running
background spawns can be corrupted if it is interrupted or re-stitched while still
open. Once the malformed turn is written to the session log, every resume replays
it and re-throws the same error — typically `HTTP 400 — "thinking blocks cannot be
modified"`. The session becomes **permanently un-resumable**. The corruption is
per-transcript: other sessions on the machine are unaffected.

This is a harness/API-level fault. This pattern cannot prevent it — it makes it
recoverable. The one-line-status rule (step 2) also shrinks the corruption window
by keeping the assembly turn small, but that is mitigation, not prevention.

**Recovery procedure:**

1. **Do NOT resume the poisoned conversation.** Resuming replays the corrupt turn
   and re-throws the error every time.
2. Start a **fresh session** and re-invoke the same action.
3. **Check ownership before automatic recovery.** For a run the user chose,
   follow the action's explicit continuation instead. Otherwise inspect
   `do-work/runs/<action>-*` newest first by timestamp. Read each manifest
   without writing. Leave consumed runs for cleanup.

   Use the tool's stable, non-secret session ID or generate a unique ID and keep
   it in session-private storage if available. After a crash or compaction recover
   it only from there or the tool, never from the run.

   A matching `Owner:` ID in `manifest.md` allows immediate recovery. Otherwise
   take the latest of the owner timestamp (if present) and the modification times
   of the directory and everything under it. If active within **60 minutes**,
   start no agents for that run, write or delete nothing there and say in one line
   `Another session is working on <run name>. I left it alone.` Check the next run.

   Apply the action's scope and fresh-start rules before any write. Resume the
   first eligible unfinished run without asking. If none remains, start fresh.

   **Record ownership** on creation or resume. Write
   `Owner: <session ID> | <UTC timestamp>` in the root manifest
   before dispatch or delivery. Refresh on manifest updates and before the hour
   expires during waits. After waiting, recheck ownership before writing or
   deleting anything. If it changed, leave the run alone.

   Resume by run status:
   - `in-progress` — continue the fan-out using step 4 below.
   - `synthesized` — do not re-spawn; read the saved assembled output and resume its
     delivery/promotion step.
   - `consumed` — never resume; cleanup may safely delete the leftover directory.
   - Legacy `complete` — treat as `synthesized`, not `consumed`. Older actions wrote
     it before delivery, so deleting it would recreate the data-loss window this
     lifecycle closes.
   - Missing/unrecognized root status — preserve the directory and reconstruct its
     manifest from disk: use `synthesized` only when the action's complete assembled
     output exists; otherwise use `in-progress`. Never guess `consumed`.
4. For an `in-progress` run, **re-spawn every agent whose findings file is absent on disk.** Verify against
   the filesystem — do not trust the manifest's per-row label, because a crashed
   orchestrator may never have updated it. Agents whose findings file already exists
   are done; do not re-run them.
5. **Synthesize from disk** as normal.
6. The poisoned transcript can be deleted once recovery succeeds.

## Match the Pattern to the Harness

One invariant holds no matter how the fan-out runs: **disk is the source of truth —
sub-agents write findings to files, the orchestrator synthesizes from those files,
and recovery reads from disk.** What changes between harnesses is only *how much of
the machinery you hand-roll*. Use the highest rung the harness supports; the
invariant above carries down all three.

1. **Native orchestration engine.** The harness exposes a deterministic fan-out
   primitive with journaled resume — a `workflow` / `pipeline`-style API that caps
   concurrency, returns structured per-agent output, and replays cached results when
   re-run. Prefer it: bounded waves (step 3) and the structured findings hand-off
   (step 2) come for free, and its journaled resume covers the *orchestration* —
   re-running replays already-completed agents instead of re-spawning them. It also
   usually runs detached from the orchestrator turn, so the reasoning-block
   corruption above is less likely to strand you in the first place. That resume is
   not a substitute for the disk files, though: still write each slice's findings to
   the run directory. The engine's journal recovers the *run*; the on-disk files
   recover the *synthesis* and keep it identical across harnesses — belt and
   suspenders, not an either/or.

2. **Manual parallel/background spawns.** The harness can spawn concurrent
   sub-agents but offers no orchestration engine. Hand-roll the pattern exactly as
   steps 1–4 describe: run directory, per-slice findings files, manifest, bounded
   waves, synthesize from disk.

3. **Sequential in-context.** No parallel or background support at all. Do not skip
   the pattern — run the slices **one at a time in the current context**, but still
   create the run directory, still write each slice's findings to its file as you
   complete it, still update the manifest, and still synthesize from disk. A
   sequential run that crashes halfway is recoverable because the completed slices
   are already on disk.

**Worktree isolation is a separate axis.** The three rungs above measure one thing —
how much orchestration the harness hands you. That axis becomes mandatory only when
two or more concurrent agents may write project files and their **explicitly declared
file lists or globs overlap**. Put each overlapping writer in a separate **git
worktree** on a separate branch before it writes. Read-only agents and concurrent
writers whose declarations are disjoint need no extra worktree; missing declarations
do not count as declared overlap. This rule does not turn `write_set` into a gate — it
remains display-only; use the ownership assigned in the fan-out brief or manifest.
`do-work run` is deliberately stronger: it isolates every builder on its own
per-REQ branch or worktree whether or not declarations overlap.

Every isolated writer commits on its own branch and hands that branch back. The
integrator attempts every completed hand-back and integrates one branch at a time,
reconciling text conflicts, integration seams, and semantic composition, then verifies
the merged state before starting the next merge. If a merge cannot be reconciled
safely, abort it; if post-merge verification fails, revert that merge to the last
verified state. In either case preserve and report the branch and worktree for
recovery — never force-merge, `git branch -D`, or `git worktree remove --force`.
For `do-work run`, follow `actions/worktree-isolation-reference.md` → **Worktree Dispatch Mode
(Step 1)** for the canonical hand-back, merge-range, verification, and cleanup flow.

**Pick each agent's model by its work.** When the harness lets you choose a model per
agent, run lookups, searches and file sweeps on the cheapest model tier that can do
them. Planning, review and build agents keep the session model unless the action
names another model. Never leave a pure lookup on the default model.

## Manifest Format

Keep it small and append-friendly. A minimal `manifest.md` (this example uses the
`code-review` action's six dimensions; your slices will differ):

```markdown
# Run Manifest — code-review-2026-05-28-143012

Run dir: do-work/runs/code-review-2026-05-28-143012/
Owner: session-maple | 2026-05-28T14:30:12Z
Concurrency: 4 (wave size)
Status: in-progress   # then `synthesized` after report.md lands; `consumed` only after delivery/promotion

| Agent | Slice | Output file | Status |
|-------|-------|-------------|--------|
| 1 | Consistency | consistency.md | done |
| 2 | Architecture | architecture.md | done |
| 3 | Security | security.md | pending |
| 4 | Performance | performance.md | done |
| 5 | Test Coverage | test-coverage.md | pending |
| 6 | Automated Checks | automated-checks.md | pending |
```

Mark a row `pending` until its file exists, then `done`. Never write `missing`. Follow recovery from disk. Cleanup deletes only `consumed` runs on its own. Only the user may request `--sweep-stale-runs`.
