---
id: REQ-781
title: 'Cleanup lists and sweeps stale run directories'
status: claimed
route: B
created_at: 2026-12-03T22:02:51Z
user_request: UR-202
related: [REQ-775, REQ-776, REQ-777, REQ-778, REQ-779, REQ-780]
batch: retire-behind-baseline
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-action-files.md]
write_set: [skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_commands.go, skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_plan.go, skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply.go, skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_stale_runs.go, skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_stale_runs_test.go, skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model.go, skills/do-work/actions/cleanup.md, skills/do-work/docs/cleanup-guide.md, skills/do-work/tools/do-work-cli/lessons-do-work-cli.md]
impact: impact-user-visible
effort_estimate: effort-substantive
estimate:
  p50_active_minutes: 40
  confidence: medium
  basis:
    - Route B
    - 8-file write set
    - 2 new files
    - 6 acceptance criteria
    - async lifecycle behavior
    - cross-route regression gates
  calculated_at: 2026-12-03T22:45:46Z
tdd: true
maintenance: false
claimed_at: 2026-12-03T22:42:07Z
dispatch_at: 2026-12-03T22:51:10Z
builder_handback_at: 2026-12-03T23:00:11Z
---
# Cleanup Lists and Sweeps Stale Run Directories

## What

Cleanup Pass 4 also reports each stale run directory under `do-work/runs/` with its size, and deletes stale ones only when the user passes an explicit flag. A run directory is stale when no REQ in `queue/` or `working/` names it, every REQ it names is terminal, no live session holds it, and nothing in it changed for 14 days.

## Why

Pass 4 sweeps only a run whose manifest status is exactly `consumed` (`skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_plan.go:180`). `manifestStatus` (`skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model.go:337-344`) keeps the whole value after the colon, so `Status: consumed  # REQ-625 integrated…` never matches. In this repo, 67 run directories exist, 14 say consumed with a note, and `cleanup --dry-run` sweeps none. Runs whose session ended without the stamp stay forever (`skills/do-work/actions/cleanup.md:126`). The consumer repo has 35 run directories holding 5.2 GB; one is 4.1 GB.

## Detailed Requirements

- Stale condition: no REQ in `do-work/queue/` or `do-work/working/` names the run directory; every REQ the run names is terminal; no live session holds it (reuse the suite's existing live-session evidence, the same source the checkout-lease and run-ownership checks read); nothing in it changed for 14 days.
- No stale runs: Pass 4's output is unchanged from today.
- Default (automatic cleanup): report only. List each stale run with its size and the reason it qualifies.
- Deletion happens only with an explicit flag (name chosen by the builder) given by the user, never in the automatic end-of-loop cleanup.
- Untracked scratch has no git recovery: revalidate the condition and the file inventory immediately before deleting, as Pass 4 already does for consumed runs (`skills/do-work/actions/cleanup.md:130`).
- The existing exact-`consumed` sweep keeps working as today.
- Update Pass 4's prose in `skills/do-work/actions/cleanup.md` to state the stale condition and the flag.

## Constraints

- Work items are still never deleted by cleanup; run scratch is not a work item.
- Tracked deliverables under `do-work/deliverables/` are out of scope (dropped at triage: git keeps them).
- Do not grow the status parser to accept free-form trailing notes; the stale condition makes the manifest wording irrelevant.

## Builder Guidance

Time alone is not authorization: the 14-day age is one of four conditions, never sufficient alone. When live-session evidence cannot be read, treat the run as held. Name the run-to-REQ link by the condition "a REQ id written in the run directory's manifest", and say in the action what happens to a run with no manifest.

## Red-Green Proof

**RED prompt/case:** A fixture with four run directories, each unchanged for 20 days: run A names only an archived completed REQ; run B names a REQ in `do-work/queue/`; run C names an archived REQ and has `Status: consumed  # note`; run D names only an archived completed REQ but is held by a live session. Run `cleanup --dry-run`.
**Why RED now:** Pass 4 reports nothing sweepable for any of them.
**GREEN when:** A and C are listed as stale with their sizes; B and D are kept, each with its reason. With the explicit flag, A and C are deleted and B and D stay. Without the flag, nothing is deleted. A fixture with no stale runs gives the same Pass 4 output as today. Proven by Go tests in `internal/cleanup` (names pinned in D-05).
**Verify repair (2026-12-03):** added the input's "no live session holds it" condition, run D, and the unchanged-output case.
**Validation:** Inferred during capture

## Finding Provenance

Finding 8, source: `do-work/inbox/2026-12-03_do-work-upstream-suggestion-retire-requests-behind-baseline.md`

- **Verbatim claim:** "**C8, run scratch and deliverables** (`actions/cleanup.md:125-126`): retire unconsumed run directories and old deliverables with proof that the run ended."
- **Original severity:** none given.
- **Evidence:** `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_plan.go:180`; `skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model.go:337-344`; this repo: 67 run directories, 14 consumed-with-note, 0 swept by `cleanup --dry-run`.
- **Surface-cost:** Earned — incident: 67 unswept run directories here and 5.2 GB in the consumer; cost: one predicate in the existing Pass 4; test: the fixture above.
- **Verdict:** Accept, narrowed (cleanup Pass 4 instead of `retire --runs`; deliverables dropped).
- **Remedy:** when a run directory is stale, cleanup lists it with its size, and deletes it only with an explicit flag.

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 27553 tokens, `slugged: partial` — matches "cleanup classifiers" (families `time-is-not-authorization`, `ignored-path-is-expendable`).
- `_dev/primes/lessons-action-files.md` — 8851 tokens, `slugged: partial` — matches "changing cleanup action prose and its downstream summaries".

## AI Execution State (P-A-U Loop)

- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

## Full Context

See `do-work/user-requests/UR-202/input.md` for complete verbatim input.

*Source: C8 of the upstream suggestion "retire finished request records behind a product-requirements baseline"*

## Triage

**Route: B** - Medium

**Reasoning:** The request extends one existing cleanup pass. The implementation needs exploration of its reporting and deletion boundaries and the repository model's request and ownership evidence.

**Planning:** Not required

## Decisions

- **D-01 (DECIDE & STATE)** — A run names each distinct, whole `REQ-<digits>` ID in its root `manifest.md`, including IDs in prose, links, slugs and notes. A queue or working REQ names the run when its text contains the exact repo-relative run path or a whole occurrence of the directory basename. A manifest ID found in queue or working also blocks on that location, even when the REQ does not mention the run in return. Resolve each named ID uniquely against the repository model with a recognized stopped status, including `failed`. Hold missing, damaged, collided or explicitly held archive records. Value — the rule works on existing manifest layouts and catches references from either direction. Risk — incidental prose can defer deletion, and artifact filenames alone cannot establish membership.
- **D-02 (ESCALATE)** — Treat a matching working claim or a structural CHECKPOINT claim for any manifest ID as a hold, including a supported legacy claim without a writer label. A missing checkpoint is normal. Unreadable or ambiguous checkpoint, queue or working evidence holds the affected run, as does uncertainty about the manifest or file inventory. Apply the 14-day inactivity check independently. Value — reuse the suite's evidence without adding an ownership mechanism. Risk — these are durable claims, and can outlast their sessions. A live session with no recorded claim and no recent writes is invisible to the suite. The external checkout-lease hook has no portable suite interface.
- **D-03 (ESCALATE)** — A missing or unreadable root manifest, or a manifest with no recognizable REQ IDs, keeps the directory out of the stale sweep. Value — absence of membership data cannot satisfy the terminal check. Risk — older and non-REQ run scratch may require manual recovery or disposal.
- **D-04 (DECIDE & STATE)** — Use bare `--sweep-stale-runs` as explicit consent. `--dry-run` still forbids deletion even with the flag. Keep the flag incompatible with `--commit` so a stale sweep never enters commit mode. Value — one opt-in covers eligible run scratch, and callers can preview the same selection. Risk — an explicit invocation may cover several directories, so show the exact paths and byte counts in the preview.
- **D-05 (DECIDE & STATE)** — The probe pins `TestCleanupReportsStaleRunsWithoutDeleting`, `TestCleanupSweepsStaleRunsOnlyWithExplicitConsent`, `TestCleanupRevalidatesStaleRunsBeforeDeletion`, and `TestCleanupKeepsPass4OutputWithoutStaleRuns`. Value — the integrator can prove each behavior by test name. Risk — a renamed test requires updating the probe.
- **D-06 (DECIDE & STATE)** — Emit an informational Pass 4 entry per stale run, with its path, logical file bytes and eligibility reason. Append these reports after cleanup determines its outcome so reporting keeps a successful exit. In a scan with a stale candidate, also give the held reasons for old companions. With no stale candidate, keep historical Pass 4 output. Value — explains B and D in the acceptance fixture while preserving no-op output. Risk — a scan containing only held runs offers no new Pass 4 diagnostics.
- **D-07 (DECIDE & STATE)** — Use 14 elapsed days at inclusive cutoff, measured by modification times of the run directory and all entries, including nested directories. Route clean tracked targets through the existing guarded transaction and all-untracked targets through rooted scratch deletion, retaining dirty/mixed refusal. At deletion, read fresh eligibility and compare the planned and current inventory before the first removal. Value — a stale decision cannot silently survive a new owner or tree change. Risk — the final read and filesystem mutation cannot provide a lease, and retaining doubtful paths may leave old data on disk.

<!-- D-XX counter: last used D-07. Next decision: D-08. -->

## Plan

**Planning not required** - Route B: Exploration-guided implementation

*Skipped by work action*


## Exploration

The existing path at main `e2eda962`:

- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_plan.go:179-188` creates Pass 4 `SWEEP-RUN-` groups only for the exact parsed `consumed` status. `planDirectoryDelete` at lines 265-287 rejects symlinks and special files and plans regular-file deletions. Keep exact-consumed runs on their existing branch. Derive potential stale runs through one shared predicate and emit a separate group only with consent.
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply.go:46-69` admits wholly untracked Pass 4 scratch only after the Git target check. Lines 106-134 show where guarded tracked mutations run. `applyConsumedScratch` at lines 457-510 re-reads the exact status and inventory before deletion. Stale groups need an explicit direct-child run path and fresh ownership, age, directory and file evidence at either mutation boundary. Inferring the root from the first file breaks when the first file is nested. Remove validated empty directories deepest first, including leaf directories with no files. Refuse paths redirected through a symlink, Git classification errors, or changed paths or identities. Report a pre-mutation refusal as a hold and partial untracked removal as risk.
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_commands.go:15-41,53-88` owns flag parsing and the plan/apply call. Append informational stale reports after legacy outcome classification, following the shared result renderer's finding format. Reserve distinct machine-readable codes for candidate and held entries. Keep the report independent of recorded deletions.
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model.go:33-44,68-75,102-118,209-233,263-303,337-376` already holds request content bytes, exact identity and collision evidence, and structural checkpoint claims. Preserve the manifest bytes already read through contained discovery, alongside its exact status. Represent unreadable checkpoint and live queue/working discovery explicitly if needed to distinguish an absent input from failed evidence. Preserve the status parser. `skills/do-work/tools/do-work-cli/internal/schemanormalization/schema_normalization.go:227-232` provides the stopped-status predicate. REQ-781 has no dependency on the upcoming retired-ID parser. Until the suite supplies terminal evidence for an otherwise missing ID, the run stays held.
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git.go:361-394` shows how Pass 5 reuses typed claim and collision evidence. Existing checkpoint claims are keyed by REQ ID and have an optional writer label. The current checkpoint has claim IDs and writer labels but no run path, so join through manifest IDs. The suite has no portable session-liveness or checkout-lease reader. The filesystem clock check is separate from the ownership test.
- A read-only count found 68 direct run directories, 62 root manifests, a REQ ID in every manifest, 14 consumed-with-note statuses, and zero exact consumed statuses. Six directories lack manifests. `work-2026-12-03-222020/manifest.md` lists IDs in argv and a table, while `2026-11-05-req711/manifest.md` uses a prose request path. Five run directories have additional REQ-named files omitted from the manifest, for example `work-2026-11-18-191126` has REQ-748 artifacts. The manifest is the membership record. The queue/working backlink scan and structural claims are independent guards.
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply_test.go:554-710`, `cleanup_plan_test.go:15-38,228-259`, and `cleanup_commands_test.go:14-34` show the existing consumed, fixture and JSON handler patterns. Use a fixed clock passed to the stale evaluator where both planning and revalidation can use it. Set fixture mtimes with `os.Chtimes` after populating each tree. Discovery's existing clock test is `skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model_test.go:69-88`.
- Consulted `do-work/lessons-index.md` and the matching prime stakes. Both matching satellites are `slugged: partial` and exceed the 2,000-token cap, so the drop section records their current costs. Read the CLI's targeted time and ignored-path lessons as exploration background, the cleanup scoped contract at line 238, and the archived `## Lessons Learned` for REQ-409, REQ-432, REQ-489, REQ-660, REQ-693, REQ-722, REQ-769 and REQ-772. Apply the key constraints here: recheck the final object at the destructive boundary, keep the target guard authoritative, and preserve independent group outcomes.

*Generated by Explore agent*

## Scope

**Files I will touch:**

- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_commands.go` — route consent and carry informational reports to the existing renderer.
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_plan.go` — wire stale classification into Pass 4 alongside the consumed planner.
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply.go` — enforce consent and revalidate at the tracked and untracked deletion boundaries.
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_stale_runs.go` — evaluate stale evidence, inventory and sizes through one shared predicate.
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_stale_runs_test.go` — pin reporting, explicit deletion, revalidation and the no-candidate result.
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model.go` — project source bytes and unreadable evidence for run eligibility.
- `skills/do-work/actions/cleanup.md` — explain the Pass 4 rule, consent and reporting.
- `skills/do-work/docs/cleanup-guide.md` — keep the linked walkthrough aligned with the action.
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — align the current Scoped command contracts entry for untracked Pass 4 deletion.

The frozen estimate counted eight files. The ninth is the CLI's current scoped command contract, which independently states that only exact-consumed scratch can use non-rollback deletion.

**Files I will NOT touch:** Other cleanup passes, the status vocabulary, the retired-ID allocator/parser, lease hooks, tracked deliverables, and release files. The integrator owns release files.

**Acceptance criteria (restated from REQ):**

- [ ] Report each eligible run and logical byte total in both the normal and dry-run entry points, with the concrete reason it qualifies.
- [ ] Require explicit sweep consent for stale deletion. Dry-run still preserves the tree. Automatic cleanup continues to sweep exact-consumed scratch through the established path.
- [ ] Keep old runs with a queue or working reference, a nonterminal or unresolved manifest ID, or a structural ownership claim. Missing or unreadable evidence holds. Only runs idle for at least 14 elapsed days qualify.
- [ ] Re-read eligibility and compare the directory and file inventory at deletion. Keep a changed run intact and continue independent eligible work.
- [ ] Preserve Pass 4 output when no stale candidates exist. Preserve the existing Git and rollback rules.
- [ ] Document the stale condition, missing manifest and opt-in flag in Pass 4 and its linked summaries.

## Pre-Flight

**Git:** ✓ Clean outside `do-work/` at `70b214c6` (main HEAD; includes the REQ-775 merge `48498f1a` from the integrator running beside this REQ); only claimed working files, `baseline.json`, the run directory and the untracked `do-work/inbox/` suggestion are changed
**Tests baseline:** ✓ Focused probe green (`bash do-work/runs/work-2026-12-03-222020/REQ-781-preflight-probe.sh`: nine existing cleanup and repository-model tests, about 2s); repository gate `bash _dev/tests/maintainer-verify.sh` exit 0 (169s) at `e2eda962`, from the detached checkout `.git/work-run-2026-12-03-222020/drain-head` (stage reuse off). HEAD moved after that gate only by REQ-775's merge (a new knowledge action and its CLI command) and run records; REQ-775's integrator gates that revision itself.
**Dependencies:** ✓ None added

*Checked by work action (orchestrator, before dispatch)*
