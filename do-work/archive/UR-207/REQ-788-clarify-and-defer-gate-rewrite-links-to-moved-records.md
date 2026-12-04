---
id: REQ-788
title: 'Clarify answers and the defer gate rewrite links to the records they move'
status: completed
created_at: 2026-12-04T10:30:02Z
user_request: UR-207
related: [REQ-789]
batch: req-785-link-rewrite-gaps
domain: backend
suggested_spec: bug-fix
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-releases.md]
required_lessons: [_dev/primes/lessons-releases.md#canonical-link-outlives-its-target]
impact: impact-user-visible
effort_estimate: effort-substantive
tdd: true
maintenance: false
write_set: [skills/do-work/tools/do-work-cli/internal/markdownlinks/move_rewrites.go, skills/do-work/tools/do-work-cli/internal/requeststate/state_plan.go, skills/do-work/tools/do-work-cli/internal/requeststate/state_types.go, skills/do-work/tools/do-work-cli/internal/publication/publication_manifest.go, skills/do-work/tools/do-work-cli/internal/publication/answer_test.go, skills/do-work/tools/do-work-cli/internal/publication/defer_gate_test.go]
claimed_at: 2026-12-04T10:34:29Z
route: B
estimate:
  p50_active_minutes: 25
  confidence: medium
  calculated_at: 2026-12-04T10:38:17Z
  basis:
    - Route B
    - 6-file write set
    - 3 subsystems involved
    - 5 acceptance criteria
dispatch_at: 2026-12-04T10:42:13Z
builder_handback_at: 2026-12-04T10:49:19Z
integration_at: 2026-12-04T10:49:34Z
review_at: 2026-12-04T10:59:54Z
heavy_verified_at: 2026-12-04T11:00:09Z
heavy_verified_revision: 2d7254c1050bc19cc50f72ae0e682d48055d033e
kb_status: pending
commit: 2d7254c1050bc19cc50f72ae0e682d48055d033e
completed_at: 2026-12-04T11:00:39Z
release_at: 2026-12-04T11:00:39Z
---
# Clarify Answers and the Defer Gate Rewrite Links to the Records They Move

## What
REQ-785 (lifecycle moves rewrite links to the moved records, 0.335.18) made every request-state move repoint links in the same commit. Three movers in the publication package still move tracked `do-work/` records without that rewrite, so a tracked document that links a moved record keeps a dead link. Every code path that moves a tracked record must plan the same link rewrite, through one shared planner.

## Context
Verified at capture against `main` at `e34cd856`:

- `skills/do-work/tools/do-work-cli/internal/publication/answer.go:400`: a clarify answer that finishes a REQ moves it to its archive path (`MutationMove`, request path to destination path).
- `skills/do-work/tools/do-work-cli/internal/publication/answer.go:988`: `appendUserRequestClosure` moves every file of `do-work/user-requests/UR-NNN/` to `do-work/archive/UR-NNN/` when the answer closes the UR.
- `skills/do-work/tools/do-work-cli/internal/publication/defer_gate.go:200`: the defer gate moves the parent REQ from `do-work/working/` back to `do-work/queue/`.
- None of the three calls `markdownlinks`. A search for `MutationMove`, `os.Rename` and `git mv` across `skills/*/tools` found no other mover of a tracked record: request-state moves already go through `planLinkRewrites` (`internal/requeststate/state_plan.go:493`), and cleanup and retire already call `markdownlinks.RewriteTargets`. Other `os.Rename` calls are atomic temp-file replaces, not record moves.
- The full lifecycle behavior lives in `planLinkRewrites` (`state_plan.go:493-565`): list tracked `*.md` outside `do-work/`, rewrite relative and first-party blob links with `markdownlinks.RewriteTargets`, refresh the `do-work/lessons-index.md` Tokens cell of each rewritten satellite, and refuse `LINK-REWRITE-BLOCKED` naming each dirty or unreadable document. The publication package does not import `requeststate`, and `requeststate` does not import `publication`, so either can host a shared planner without an import cycle.

## Detailed Requirements
- Key the rule on the condition "the plan moves a tracked file", not on a list of commands. Any publication plan that holds a `MutationMove` plans the link rewrite from its moves, the same way `planLinkRewrites` builds its move map.
- Use one planner. Lift the document scan, rewrite, lessons-index refresh and dirty check out of `requeststate` into one shared function (for example in `internal/markdownlinks` or a small sibling), and call it from request-state planning and from publication planning. Do not copy the scan into the publication package.
- Each rewritten document and the refreshed index join the publication plan as replace mutations with their expected bytes, so the answer or defer-gate commit carries them in the same commit as the move.
- A dirty or unreadable document that needs the rewrite refuses `LINK-REWRITE-BLOCKED` before any write, and the refusal names each such path (publication refusals already carry `Paths` into the finding's `affected_paths` at `publication_commands.go:457`).
- Record bodies under `do-work/` are never edited, the same exclusion `planLinkRewrites` uses.

## Constraints
- Do not widen scope to retire's stale lessons-index tokens (REQ-785 builder note D-04). The maintainer did not select that finding.
- REQ-789 (closing finalization names, and accepts, dirt it will commit) depends on this REQ, because both work on the shared link-rewrite planner.

## Red-Green Proof
**RED prompt/case:** In a temporary Git repository, commit `docs/notes.md` linking `../do-work/user-requests/UR-001/input.md` and a queued REQ, then publish a clarify answer that archives the last REQ and closes UR-001. Separately, commit a document linking a `do-work/working/REQ-NNN-*.md` parent and run the defer gate.
**Why RED now:** the publication plans hold only the moves, so `docs/notes.md` still links the old paths after the commit.
**GREEN when:** new tests in `internal/publication/answer_test.go` and `internal/publication/defer_gate_test.go` show the document rewritten to `do-work/archive/UR-001/...` (and to the queue path for the defer gate) inside the same plan and commit, a dirty linking document refuses `LINK-REWRITE-BLOCKED` with its path in `affected_paths` and changes nothing, and a search finds one link-rewrite planner called from both packages.
**Validation:** Inferred during capture

## Builder Guidance
- Capture decision (one planner): the maintainer's guidance asks for "one rewriter". `RewriteTargets` is already the one rewriter, so the remaining duplication risk is the planner around it. Capture reads the intent as one planner.
- Capture decision (ordering): `capture-reference.md` says shared files alone never imply `depends_on`. The coordinator explicitly asked to chain REQs that touch the same files, which counts as an explicitly requested serial order. This REQ goes first because REQ-789 builds on the planner this REQ moves.

## Required Lessons — Dropped for Budget
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 28933 tokens, `slugged: partial` so it cannot be narrowed — matched family `guard-on-one-entry-path` (a rule added on one entry path and missed on another, the exact shape of this gap).
- `_dev/primes/lessons-shell-commands.md` — 9341 tokens, `slugged: partial` — matched family `guard-on-one-entry-path`.

## Full Context
See `do-work/user-requests/UR-207/input.md` for complete verbatim input. Source evidence: `do-work/runs/work-2026-12-04-091316/REQ-785-review.md` (F1) and `do-work/archive/UR-205/REQ-785-ur-closure-rewrites-links-to-moved-records.md` (`## Review`, F1).

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** Follow the brief's Design (D-01 to D-04). Lift the scan and the index refresh into `markdownlinks/move_rewrites.go` behind a caller-supplied dirt closure. Rewire requeststate with a type alias. Hook publication at the single `finalizePlan` chokepoint. Write the RED tests first, on the existing fixtures (a git-init clarify fixture, and the defer-gate template plus one two-call commit).
- [x] **[APPLY]:** The RED commit holds only the tests. The GREEN commit holds the planner, the requeststate rewiring and the publication hook. No other file changed.
- [x] **[UNIFY]:** `git diff --stat main...HEAD` lists exactly the six Scope files (366 insertions, 127 deletions). `git status --short` in the worktree is empty after both commits. I read the branch diff: it has no debug output, no stray files and no edits under `do-work/`. The mover search (Discovered Tasks) found no other record mover that bypasses the planner.
*Source: F1: clarify's UR closure and defer-gate (`internal/publication/answer.go:400,988`, `defer_gate.go:200`) move records without the rewriter.*

---

## Triage

**Route: B** - Medium

**Reasoning:** The outcome is fully specified (publication plans that move records carry the same link rewrite as request-state moves, through one planner, or refuse LINK-REWRITE-BLOCKED), and REQ-785 already built the planner and the rewriter. What needed discovery is where the shared planner lives, how the publication package expresses dirt and untracked targets, and which single publication chokepoint keys the rule on "the plan holds a move". Exploration below settles that, so no separate plan agent is needed.

**Planning:** Not required

## Open Questions

No `## Open Questions` section was captured. Choices made during pre-dispatch are recorded as decisions:

- [~] Where the one shared planner lives → **D-01**: Pre-dispatch chose: a new file `skills/do-work/tools/do-work-cli/internal/markdownlinks/move_rewrites.go` in the existing leaf package, exporting one function named PlanMoveRewrites (the GREEN probe searches for this name in both callers). It holds the document scan (tracked Markdown outside do-work/), the RewriteTargets call per document, the lessons-index Tokens refresh (moved from requeststate), the dirty check and the refusal, plus the DocumentRewrite type and the LINK-REWRITE-BLOCKED code constant. requeststate keeps DocumentRewrite as a type alias, so state_apply.go is not edited. Reasoning: markdownlinks already imports only the standard library and is imported by both requeststate and cleanup; publication can import it with no cycle. Value: one planner, one code string. Risk: low; a package-internal move pinned by the two REQ-785 requeststate tests.
- [~] How each caller's dirt policy reaches the shared planner → **D-02**: Pre-dispatch chose: the planner takes one caller function that returns, from the documents it wants to rewrite, the ones that block (dirty and not accepted). requeststate passes its existing existingDirtyTrackedPaths minus preimageProvenDirtyPaths (journal-proven dirt stays accepted, as today); publication passes the paths classifyGatePreimages reports dirty against HEAD, and an error from it blocks every path. The planner owns the refusal and its wording. Reasoning: acceptance legitimately differs per caller (finalization resume accepts journal-proven bytes; REQ-789 will widen acceptance to documents listed in commit_paths), while the scan, rewrite, index refresh and refusal stay in one place. Moving the git-status parser itself would also move its unit test (`TestBatchedExistingUntrackedAndDirtyTrackedPaths`), outside this REQ. Value: one planner, no second git-status parser, and the seam REQ-789 needs. Risk: low; a caller that passes a lister which under-reports dirt would rewrite over uncommitted bytes, but the transaction's own dirty-target guard still refuses that at apply time.
- [~] Where publication calls the planner → **D-03**: Pre-dispatch chose: inside `finalizePlan` (`internal/publication/publication_manifest.go`), before targets are computed, whenever the plan has a repository root and at least one move mutation. The move map is every move mutation's Path to DestinationPath. Each rewrite becomes a replace mutation with ExpectedBytes and Contents. answer.go and defer_gate.go are not edited. Reasoning: finalizePlan is the one function every publication plan passes through, so the rule is keyed on the condition "the plan moves a tracked file" and covers clarify, stakeholder answers, UR closure, the defer gate and any future mover. Value: no per-command list. Risk: low; plans without moves (capture, release) take an early return and do no I/O; plain-folder unit tests take the not-a-work-tree path (REQ-785 D-08) and plan nothing.
- [~] An untracked lessons index in publication → **D-04**: Pre-dispatch chose: a rewrite whose path is not tracked (only `do-work/lessons-index.md` can be, in a project that does not track do-work/) gets AllowUntracked on its replace mutation, using the existing gitPathTracked helper. Reasoning: publication refuses an untracked target unless the mutation allows it; requeststate handles the same case through its untracked-target list. Value: consumer projects keep working. Risk: none known.
- [~] A rewrite target that another mutation already plans → **D-05**: Pre-dispatch chose: no special handling; finalizePlan's existing PUBLICATION-DUPLICATE-TARGET refusal stops it. Reasoning: today no publication plan both moves a record and edits a tracked document outside do-work/ (reports are created, not replaced; release plans have no moves). Value: no new code. Risk: a future operation that does both would refuse instead of composing; the refusal names the path.
- [~] Test names → **D-06**: Pre-dispatch chose the exact names in `## Scope` and in the builder brief; the GREEN probe names them. Value: probe and code agree. Risk: none.

<!-- D-XX counter: last used D-06. Next decision: D-07. -->

## Plan

**Planning not required** - Route B: Exploration-guided implementation

*Skipped by work action*

## Exploration

All pointers are at main HEAD `8bb3b002`, paths relative to `skills/do-work/tools/do-work-cli/`. Done by the pre-dispatch agent directly (the run forbids nested subagents).

**Required-lessons consult.** Read `_dev/primes/lessons-releases.md#canonical-link-outlives-its-target` (4 bullets, lines 5-11): closing a UR is a link-breaking event (0.303.1), and the 0.335.18 REQ-785 bullet records that one shared link model now covers lifecycle moves. No new index match fits the budget: `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (28933 tokens) and `_dev/primes/lessons-shell-commands.md` (9341) stay dropped, as the existing dropped-for-budget section says. Read anyway by grep in `lessons-do-work-cli.md`: line 9 and line 79 (`guard-on-one-entry-path`: call the shared helper, never re-derive; a rule on one entry path is not a rule), line 114 and 116 (`publication-target-topology-classification`: classify every target of a multi-path publication plan before admitting it), line 166 (`fixture-cost-is-subprocess-spawning`: defer-gate fixtures copy a template built once in TestMain). REQ-785 Lessons Learned: declaring the rewritten documents as transaction targets let finalization carry them with no extra code; a whole-package test run caught 12 plain-folder tests the RED tests did not (its D-08).

**The planner to lift (REQ-785).**
- `internal/requeststate/state_plan.go:96` calls `planLinkRewrites(&plan)` after the closure-collision checks.
- `state_plan.go:488-567` `planLinkRewrites`: builds the move map from SourcePath→DestinationPath and every AdditionalMoves entry; lists tracked Markdown with `git ls-files -z -- '*.md' ':(exclude)do-work/**'`; outside a work tree plans nothing (D-08 of REQ-785), inside one a listing error refuses; reads the blob prefix (`markdownlinks.BlobPrefixFromOrigin`); skips deleted files and non-regular files; refuses an unreadable document; calls `markdownlinks.RewriteTargets`; adds the lessons-index refresh; refuses dirty documents not proven by `preimageProvenDirtyPaths`; sets `plan.DocumentRewrites`.
- `state_plan.go:569-615` `lessonsIndexRefresh` and `state_plan.go:486` `lessonsIndexPath` (also read by `planTargets` at line 466 for the change detail).
- `state_plan.go:617-660` `existingDirtyTrackedPaths` (also used at 479 and 481 by `planTargets`, and unit-tested by `TestBatchedExistingUntrackedAndDirtyTrackedPaths`, `state_plan_test.go:219`) and `state_plan.go:662-683` `preimageProvenDirtyPaths` (also used at 481). Both stay in requeststate (D-02).
- `internal/requeststate/state_types.go:88-95` `DocumentRewrite{Path, ExpectedBytes, Bytes}`; read by `state_apply.go:108, 221, 767`. A type alias to the markdownlinks type keeps state_apply.go untouched (D-01).
- `internal/requeststate/state_targets.go:50` `refuse(code, reason, paths...)`.
- `internal/markdownlinks/markdown_links.go`: standard library only; `ResolveTarget` (44), `ScanLinks` (68), `RewriteTargets` (99), `BlobPrefixFromOrigin` (134). The new planner goes in a sibling file of this package (D-01).

**The publication movers.**
- `internal/publication/answer.go:400`: a terminal clarify or stakeholder answer plans `MutationMove` request path → `do-work/archive/[UR-NNN/]<file>`; `answer.go:419-423` appends `appendUserRequestClosure` (`answer.go:946-992`, every file of the UR folder, moves at 988); `answer.go:424` calls `finalizePlan`.
- `internal/publication/defer_gate.go:198-202`: the defer gate plans the move `do-work/working/REQ-NNN-*.md` → `do-work/queue/...` plus the checkpoint replace; `defer_gate.go:210` calls `finalizePlan`; 215-222 classify the parent, checkpoint and repair preimages and overwrite `ExistingDirtyTargetPaths` with the accepted dirty inputs.
- `internal/publication/publication_manifest.go:143-205` `finalizePlan`: sorts mutations, refuses `PUBLICATION-PATH-UNSAFE` and `PUBLICATION-DUPLICATE-TARGET`, computes `TargetPaths`, `ExistingUntrackedTargetPaths` (from `AllowUntracked`) and `Changes`. Every publication plan passes through it (`answer.go:424`, `defer_gate.go:210`, `capture_files.go:160`, `release.go:124`), so it is the one place to key the rule on "the plan holds a move" (D-03). `refusedPlan` is at 239.
- `internal/publication/defer_gate.go:513-536` `classifyGatePreimages` (dirty = differs from HEAD, staged included; untracked listed apart; returns an error otherwise) and `defer_gate.go:551` `gitPathTracked`: the publication dirt lister (D-02) and tracked check (D-04).
- Apply needs nothing new: `publication_commands.go:185-191` writes a `MutationReplace` with an ExpectedBytes check and `RecordTouched`; `publication_commands.go:418-436` `verifyPublicationPlan` re-reads every mutation's Contents; `publication_commands.go:453-458` `refusalResult` copies `Refusal.Paths` into the finding's `affected_paths`.
- Import graph: publication imports neither requeststate nor cleanup; markdownlinks imports only the standard library, so publication → markdownlinks has no cycle. finalization imports publication only for release plans (`finalization_prepare.go:158`, `finalization_apply.go:86`), so no finalization journal ever replays an answer or defer-gate plan: publication passes no accepted-preimage set.

**Test fixtures to reuse.**
- Answer: `internal/publication/answer_test.go:16-32` (clarify `builder_decided: true` REQ in `do-work/queue/`, `CloseUserRequest`, archive paths) and `answer_test.go:193-219` (active UR folder closure); `writeFixture` is at `capture_files_test.go:477`. Answer tests use a plain `t.TempDir()`, so the new tests must `git init`, configure a user and commit (pattern: `requeststate/state_link_rewrite_test.go:22-37`).
- Defer gate: `defer_gate_test.go:840` `newDeferGateRepository` copies a git template built once in `TestMain` (`publication_commands_test.go:355`) and leaves the claimed parent dirty; `defer_gate_test.go:880` `deferGateManifest`; `defer_gate_test.go:891` `runGitOutputFixture`. Commit only the new linking document by exact path.

*Generated by pre-dispatch agent (no Explore agent: nested subagents are not allowed in this run)*

## Scope

**Files I will touch:**
- `skills/do-work/tools/do-work-cli/internal/markdownlinks/move_rewrites.go` (new) — the one move-link planner: tracked-Markdown scan outside do-work/, rewrite per document, lessons-index Tokens refresh, caller-supplied dirt check and the LINK-REWRITE-BLOCKED refusal (D-01, D-02)
- `skills/do-work/tools/do-work-cli/internal/requeststate/state_plan.go` (modify) — the link-rewrite step builds its move map and calls the shared planner with its dirt policy; the scan and the lessons-index refresh are deleted here
- `skills/do-work/tools/do-work-cli/internal/requeststate/state_types.go` (modify) — the document-rewrite type becomes an alias of the shared type
- `skills/do-work/tools/do-work-cli/internal/publication/publication_manifest.go` (modify) — the plan finalizer plans the link rewrite for every plan holding a move and adds each rewrite as a replace mutation, or refuses LINK-REWRITE-BLOCKED (D-03, D-04)
- `skills/do-work/tools/do-work-cli/internal/publication/answer_test.go` (modify) — clarify UR-closure rewrite case and the dirty-document control
- `skills/do-work/tools/do-work-cli/internal/publication/defer_gate_test.go` (modify) — defer-gate rewrite case

**Files I will NOT touch:** `skills/do-work/tools/do-work-cli/internal/publication/answer.go` and `skills/do-work/tools/do-work-cli/internal/publication/defer_gate.go` (the finalizer covers both, D-03), `skills/do-work/tools/do-work-cli/internal/requeststate/state_apply.go` (the alias keeps it compiling), `skills/do-work/tools/do-work-cli/internal/markdownlinks/markdown_links.go` (the rewriter is unchanged), the cleanup package (its documentation-link enrichment is a separate apply-time planner, out of scope), retire's lessons-index tokens (REQ-785 builder D-04, excluded by Constraints), any archived record body under `do-work/`, `VERSION`, `skills/do-work/CHANGELOG.md`.

**New tests (exact names, D-06):**
- TestClarifyAnswerClosingURRewritesLinksToMovedRecords in `skills/do-work/tools/do-work-cli/internal/publication/answer_test.go`
- TestClarifyAnswerRefusesWhenALinkingDocumentIsDirty in `skills/do-work/tools/do-work-cli/internal/publication/answer_test.go`
- TestDeferGateRewritesLinksToTheRequeuedParent in `skills/do-work/tools/do-work-cli/internal/publication/defer_gate_test.go`

**Acceptance criteria (restated from REQ):**
- [ ] Any publication plan that holds a move plans the link rewrite from its moves, keyed on the condition, not on a list of commands.
- [ ] One planner: the scan, rewrite, lessons-index refresh and dirty check live in one shared function called from request-state planning and from publication planning; no copy of the scan in the publication package.
- [ ] Each rewritten document and the refreshed index join the publication plan as replace mutations with expected bytes, so the answer or defer-gate commit carries them with the move.
- [ ] A dirty or unreadable document that needs the rewrite refuses LINK-REWRITE-BLOCKED before any write, naming each such path in affected_paths.
- [ ] Record bodies under do-work/ are never edited.

## Pre-Flight

**Git:** ✓ Clean outside `do-work/` at `8bb3b002` (main HEAD, the REQ-788 claim commit); only the claimed working file, the run directory and the untracked `do-work/inbox/` suggestion are changed
**Tests baseline:** ✓ Focused probe green (`bash do-work/runs/work-2026-12-04-103429/REQ-788-preflight-probe.sh`: 11 existing tests, 5s); repository gate `bash _dev/tests/maintainer-verify.sh` exit 0 (181s) at `8bb3b002`, run by the coordinator from `.git/work-run-2026-12-04-103429/drain-head`, stage reuse off
**Dependencies:** ✓ None added

*Checked by work action (coordinator, before dispatch)*

## Decisions

*(from the builder hand-back, verbatim)*

- **D-07** (DECIDE & STATE) **The requeststate dirt policy is an inline closure inside `planLinkRewrites`, not a new named helper.** Value: one place for REQ-789 to widen, and no new name. Risk: low. If REQ-789 grows the policy past about 15 lines, it can lift the closure into a named function then.
- **D-08** (DECIDE & STATE) **The planner keeps the refusal reason byte-identical, including the words "the transition … run the transition again", for publication refusals too.** Value: the REQ-785 tests and any callers that match on the reason keep working, as the brief requires. Risk: a clarify-answer or defer-gate user reads "transition" for their command. The finding code `LINK-REWRITE-BLOCKED` and the named paths carry the actionable part. A wording pass can make the noun a parameter later.
- **D-09** (DECIDE & STATE) **`appendMoveLinkRewrites` passes moves through `containedPath`, and on an unsafe move path it plans no rewrite and returns the plan unchanged.** `finalizePlan`'s existing loop then refuses `PUBLICATION-PATH-UNSAFE`. Value: no new refusal code, and the planner never sees a non-canonical path. Risk: none known.
- **D-10** (DECIDE & STATE) **`PlanMoveRewrites` keeps the exact signature the brief proposed.** Value: the probe and REQ-789 can rely on it. Risk: none.

- **D-11** (DECIDE & STATE, integrator) **Review findings F1-F3 stay report only, and builder D-08's "transition" wording is accepted.** Value: no re-merge for wording or a negligible cost. Risk: a clarify user reads "transition"; the finding code and named paths still say what to do.
- **D-12** (DECIDE & STATE, integrator) **The lesson goes to the guard-on-one-entry-path family in the do-work-cli lessons satellite, beside the REQ-784 bullet, with a blob link like its siblings.** The integrate brief named the releases family; the coordinator's message and the builder named this one, and the lesson is about where a rule hooks, not about links. Value: the bullet sits with the lessons it extends. Risk: none.

<!-- D-XX counter: last used D-12. Next decision: D-13. -->

## Implementation Summary

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/markdownlinks/move_rewrites.go` (new)
- `skills/do-work/tools/do-work-cli/internal/requeststate/state_plan.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/requeststate/state_types.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/publication/publication_manifest.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/publication/answer_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/publication/defer_gate_test.go` (modified)

**What was done:** The request-state link-rewrite scan, the lessons-index Tokens refresh and the refusal moved unchanged into one shared planner in the markdownlinks package, which takes a caller-supplied dirt check. Request-state planning now calls it with its journal-proven dirt rule, and the publication plan finalizer calls it for every plan that holds a move, so clarify answers, UR closure and the defer gate commit the link rewrites beside the move or refuse LINK-REWRITE-BLOCKED before any write.

## Discovered Tasks

*(from the builder hand-back, verbatim)*

- Mover search (`MutationMove`, `os.Rename`, `git mv`, `rootedfs.Rename` outside tests): the record movers are `answer.go:400` and `answer.go:988`, `defer_gate.go:200` (all now covered through `finalizePlan`) and `state_apply.go:66,81` (covered by `planLinkRewrites`). `finalization_prepare.go:296` only images publication move mutations (release plans hold none). The remaining `os.Rename` and `rootedfs.Rename` calls are atomic temp-file replaces, quarantine renames or toolbox staging. The exception is `toolboxcommands/report_organize.go:657`, which moves reports inside `ai-reports/` and already rewrites links with its own report-link rules. It does not move `do-work/` records, so it is out of scope. It is a second link model, though, and a candidate for a later consolidation REQ if the maintainer wants one model. No new task is filed. The cleanup package's documentation-link enrichment stays out of scope, as the brief says.

## Qualification

**Gate records:** `advance --diff-range 01bb42a0..2d7254c1` reached the qualify phase with one warning, QUALIFY-NEW-FILE-UNWIRED on `skills/do-work/tools/do-work-cli/internal/markdownlinks/move_rewrites.go`. Judged a false positive: it is a Go file inside an existing package, and Go wires it by package, not by path. Its one exported planner is called from `skills/do-work/tools/do-work-cli/internal/requeststate/state_plan.go` (line 498) and `skills/do-work/tools/do-work-cli/internal/publication/publication_manifest.go` (line 232).

**Requirement trace (diff `01bb42a0..2d7254c1`, 6 files, 366 insertions, 127 deletions):**
- Keyed on the condition: the publication finalizer builds its move map from every move mutation of any plan and calls the planner, so the answer (clarify and stakeholder), UR closure and defer-gate plans are covered with no per-command code. Plans without moves return early with no I/O. Met.
- One planner: the scan, the rewrite, the index refresh and the refusal live only in the new markdownlinks file. The old request-state body is deleted, and a search for a second plan-rewrite function finds only the request-state wrapper that calls the shared planner. Met.
- Replace mutations with expected bytes: each rewrite joins the publication plan as a replace mutation carrying the read bytes and the new bytes. The clarify test checks that the one answer commit carries the archived REQ, the archived UR input, the rewritten document and the refreshed index. Met.
- Refusal before any write: the dirty-document test sees LINK-REWRITE-BLOCKED with the document in affected paths, HEAD unchanged, both records unmoved and the dirty bytes kept. Met.
- Record bodies never edited: the planner lists only tracked Markdown with an exclusion for do-work/. The lessons index is the one do-work/ file it may rewrite, which matches REQ-785. Met.

**Scope:** declared six files, touched the same six. `answer.go`, `defer_gate.go` and `state_apply.go` are untouched, as Scope said. No debug output, no `VERSION` or CHANGELOG hunk, nothing under `do-work/` in the builder range.

## Testing

**Tests run:**
- Repository gate `bash _dev/tests/maintainer-verify.sh` at merge `2d7254c1050bc19cc50f72ae0e682d48055d033e`, run in the shared detached checkout with stage reuse off: exit 0, 178 s, first run. 1-minute load was 2.96 at the start. The do-work-cli fast tests ran 1109 tests in 87 s, and no file went over the 30 s budget.
- GREEN probe `bash do-work/runs/work-2026-12-04-103429/REQ-788-probe.sh`, run by `advance` with the gate input: probe status 0. The green-gate record holds the merge revision.

**Result:** ✓ All passing.

**Red-green validation (tdd: true):** I re-ran the three tests from a clean export of the RED commit `72ea2cc3`. All three failed on missing behavior, and the package compiled:
- TestClarifyAnswerClosingURRewritesLinksToMovedRecords: before, `answer_test.go:1154` the plan held only moves and no replace for the linking document. After, it passes.
- TestClarifyAnswerRefusesWhenALinkingDocumentIsDirty: before, `answer_test.go:1201` the answer succeeded where a refusal belongs. After, it passes.
- TestDeferGateRewritesLinksToTheRequeuedParent: before, `defer_gate_test.go:920` the defer-gate plan held no replace for the linking document. After, it passes.

**New tests:** the three above, in `skills/do-work/tools/do-work-cli/internal/publication/answer_test.go` and `skills/do-work/tools/do-work-cli/internal/publication/defer_gate_test.go`. The REQ-785 request-state link tests pass unchanged (builder run, and inside the gate).

**Heavy verification plan** (`01bb42a08fc66cb58b1b17ca644f918603760648..2d7254c1050bc19cc50f72ae0e682d48055d033e`; no uncovered paths):
- do-work-cli-integrations: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations`. Reason: all six changed files sit under the do-work-cli subtree.
- staged-skills: same argv with `--heavy-lane staged-skills`. Reason: the changed files sit under `skills/`.
- updater: same argv with `--heavy-lane updater`. Reason: the do-work-cli subtree.
- installer: same argv with `--heavy-lane installer`. Reason: the do-work-cli subtree.

## Review

**Overall: 96%** | 2026-12-04T10:59:54Z | **Verdict:** Approve

Reviewer: Gemini 4 Neon (high thought level), a T3 delegate, standard Route B review. Full report: `do-work/runs/work-2026-12-04-103429/REQ-788-review.md`.

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 92% |
| Test Adequacy | 92% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Entry-path sweep:** every record mover reaches the shared planner. The answer archive move, the UR-closure moves and the defer-gate move pass the publication plan finalizer. Request-state transitions and finalization pass the request-state planner. Cleanup and retire call the rewriter directly, as before. One planner only, plus its request-state wrapper.

**Important findings:** None

**Minor findings:**
- F1: the refusal text says "the transition ... run the transition again" on clarify and defer-gate refusals (builder D-08). Awkward, not misleading: the finding code, the named paths and "commit or restore them" carry the action. Verified. -> report only
- F2: the publication dirt check compares the worktree with HEAD, so a linking document that is staged and then reverted passes the plan-time check. The Git transaction still refuses it before any write. Verified against `skills/do-work/tools/do-work-cli/internal/publication/defer_gate.go` (the classifier runs a diff against HEAD). -> report only
- F3 (nit): the publication hook drops the classifier's untracked list and asks Git again per rewrite whether the path is tracked. Negligible cost. -> report only

**Integrator checks:** (c) verified: the defer gate returns on the finalizer's refusal before its own dirty-input acceptance runs, and that acceptance covers only do-work/ preimages, so it cannot admit a dirty linking document. (e) accepted: plans without moves do no I/O, and a moving plan adds a few Git calls. Anti-bloat: one unlisted production helper (the finalizer's hook function) and four shared test helpers, no unrequested files, options or tests.

**Acceptance:** Pass
**Restatement sweep:** not run (not the wave's last integration)
**Follow-ups created:** None (3 findings report only)

## Heavy Verification Plan

Base `01bb42a08fc66cb58b1b17ca644f918603760648`, target `2d7254c1050bc19cc50f72ae0e682d48055d033e`. No uncovered paths.

- do-work-cli-integrations: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations`. Reason: the six changed files match the do-work-cli subtree.
- staged-skills: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills`. Reason: the changed files match the skills subtree.
- updater: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater`. Reason: the do-work-cli subtree.
- installer: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer`. Reason: the do-work-cli subtree.

## Heavy Verification Result

Target `2d7254c1050bc19cc50f72ae0e682d48055d033e`, execution revision `2d7254c1050bc19cc50f72ae0e682d48055d033e` (shared detached checkout, browser variable set). Run exit 0, no findings, no lane skipped.

- do-work-cli-integrations: executed, exit 0, 111 s
- staged-skills: executed, exit 0, 49 s
- updater: executed, exit 0, 77 s
- installer: executed, exit 0, 44 s

## Lessons Learned

**What worked:** keying the rewrite on the one function every publication plan passes, the plan finalizer, covered three movers with no per-command code. Lifting the request-state body unchanged behind a caller-supplied dirt check kept the REQ-785 tests and refusal strings byte-identical.

**What didn't:** nothing failed in integration. The defer-gate side has no dirty-document test of its own. The reviewer confirmed by reading that the defer gate returns on the finalizer's refusal before its own dirty-input step.

**Worth knowing:** a cross-cutting rule belongs on the chokepoint every plan passes, keyed on a condition ("the plan holds a move"), not on the commands known today. REQ-789 widens the request-state dirt rule at the closure inside the request-state link-rewrite step, about `skills/do-work/tools/do-work-cli/internal/requeststate/state_plan.go` lines 498-511.

## Orientation

Move-link planning now lives in the markdownlinks package and is shared by request-state transitions and every publication plan that moves a file. Each caller supplies only its own rule for which uncommitted changes block.

## Timing

Observed 2026-12-04T10:42:13Z to 2026-12-04T10:59:55Z: 17m 42s total, 24m 37s attributed across 5 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| review | 9m 15s | 1 |
| verification-gate | 8m 03s | 2 |
| builder-work | 7m 06s | 1 |
| handback-merge | 13s | 1 |

Slowest stage: review / independent review (Gemini delegate), 9m 15s, outcome success.
