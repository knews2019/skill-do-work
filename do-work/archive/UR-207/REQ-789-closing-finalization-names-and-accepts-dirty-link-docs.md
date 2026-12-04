---
id: REQ-789
title: 'A closing finalization names every dirty linking document and accepts the ones it commits'
status: completed
created_at: 2026-12-04T10:30:02Z
user_request: UR-207
related: [REQ-788]
batch: req-785-link-rewrite-gaps
depends_on: [REQ-788]
domain: backend
suggested_spec: bug-fix
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
required_lessons: [_dev/primes/lessons-releases.md#canonical-link-outlives-its-target]
impact: impact-user-visible
effort_estimate: effort-substantive
tdd: true
maintenance: false
write_set: [skills/do-work/tools/do-work-cli/internal/finalization/finalization_prepare.go, skills/do-work/tools/do-work-cli/internal/finalization/finalization_commands.go, skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest.go, skills/do-work/tools/do-work-cli/internal/finalization/finalization_apply.go, skills/do-work/tools/do-work-cli/internal/finalization/finalization_closure_links_test.go]
claimed_at: 2026-12-04T11:01:59Z
route: B
estimate:
  p50_active_minutes: 20
  confidence: medium
  calculated_at: 2026-12-04T11:05:40Z
  basis:
    - Route B
    - 5-file write set
    - 4 acceptance criteria
dispatch_at: 2026-12-04T11:09:35Z
builder_handback_at: 2026-12-04T11:14:20Z
integration_at: 2026-12-04T11:14:40Z
review_at: 2026-12-04T11:22:27Z
heavy_verified_at: 2026-12-04T11:25:38Z
heavy_verified_revision: e86f3dde96e6c0d17ad1f7918c4430c5c8920d50
kb_status: pending
commit: e86f3dde96e6c0d17ad1f7918c4430c5c8920d50
completed_at: 2026-12-04T11:26:21Z
release_at: 2026-12-04T11:26:21Z
---
# A Closing Finalization Names Every Dirty Linking Document and Accepts the Ones It Commits

## What
When a closing finalization must rewrite a linking document (or `do-work/lessons-index.md`) that has uncommitted changes, prepare refuses and its error drops the paths. Two fixes: the refusal names each dirty path as a typed finding with `affected_paths`, and a dirty document that the manifest already lists in `commit_paths` is accepted instead of refused.

## Context
Verified at capture against `main` at `e34cd856`:

- `skills/do-work/tools/do-work-cli/internal/requeststate/state_plan.go:545-563`: the link-rewrite planner refuses `LINK-REWRITE-BLOCKED` and passes the blocked paths into the refusal. Dirt is accepted only when `StateOptions.AcceptedPreimageDigests` proves the bytes; today only apply (resume) sets it (`finalization_apply.go:271`).
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_prepare.go:117-119`: prepare turns the refusal into `fmt.Errorf("lifecycle plan refused: %s: %s", Code, Reason)`, so `Refusal.Paths` is lost.
- Callers surface that string with no paths: `finalization_commands.go:43,58` (`FINALIZATION-PREPARE`) and `finalization_auto_manifest.go:195,209` (`FINALIZATION-PREPARE-REFUSED`; `autoManifestRefusal` already accepts paths but gets none).
- The shipped Step 9 contract (`skills/do-work/actions/work-finalization-reference.md:15`, `skills/do-work/actions/work-reference.md:730`) routes lesson paths through `--extra-path` into finalization and says there is no free-form Git fallback. REQ-785's integrator hit this refusal on its own lesson edit and worked around it with a plain commit after finalization (decision D-14), which that contract does not allow.

## Detailed Requirements
- A refused lifecycle plan in prepare becomes a typed finding whose `affected_paths` lists every path in the refusal, and whose code or evidence keeps the inner code (`LINK-REWRITE-BLOCKED`). This applies to every request-state refusal prepare forwards, not only the link-rewrite one: key it on "the refusal carries paths".
- The finding's next action names the resolving step: commit or restore each named path, then run finalize again.
- A dirty document that needs the rewrite and is listed in the manifest's `commit_paths` (for example through `--extra-path`) is accepted. Prepare proves its current bytes by digest, reusing `AcceptedPreimageDigests`; do not add a new option or flag. The finalization commit then carries the caller's edit plus the rewrite.
- A dirty document that is not in `commit_paths` still refuses, with its path named.

## Constraints
- Depends on REQ-788 (clarify answers and the defer gate rewrite links to the records they move), which moves the shared link-rewrite planner this REQ feeds.
- Standalone `complete` and `cancel` calls have no `commit_paths`; their refusal is unchanged.

## Red-Green Proof
**RED prompt/case:** In a temporary repository, close a UR through `finalize --auto-manifest` while `do-work/lessons-index.md` (whose satellite links a record the closure moves) has an uncommitted edit, once with the index passed as `--extra-path` and once without.
**Why RED now:** both runs refuse with a message that names no path.
**GREEN when:** a new test in `internal/finalization/finalization_closure_links_test.go` shows the `--extra-path` run finalizing with one commit that holds the lesson edit and the token refresh, and the run without it refusing with `affected_paths` naming `do-work/lessons-index.md`.
**Validation:** Inferred during capture

## Builder Guidance
- Capture decision (refusal narrowed, not only made explicit): the coordinator's guidance leaned to keeping the refusal and only naming paths. Capture narrows it for paths in `commit_paths`, for four reasons. (1) The quoted finding names the in-`commit_paths` refusal as the defect. (2) Finalization commits every `commit_paths` entry from the working tree anyway, so the caller already vouches for those bytes; the rewrite adds no new trust. (3) The bytes are not unproven: prepare digests them, the journal records them as preimages, and apply rechecks expected bytes before writing. (4) Keeping the refusal forces the plain after-finalization commit that the Step 9 contract forbids. Risk: a caller that lists a path it does not own gets that path rewritten and committed, which is the same risk `commit_paths` already carries. To keep the old behavior instead, drop the acceptance requirement; the path-naming requirement stands alone.
- Capture decision (ordering): chained after REQ-788 at the coordinator's explicit request for REQs that touch the same files.

## Required Lessons — Dropped for Budget
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 29101 tokens (re-measured at claim, after REQ-788 added a bullet), `slugged: partial` so it cannot be narrowed — matched families `opaque-evidence-projection` (a projection that drops structured evidence, here the refusal paths) and `guard-on-one-entry-path`.

## Full Context
See `do-work/user-requests/UR-207/input.md` for complete verbatim input. Source evidence: `do-work/runs/work-2026-12-04-091316/REQ-785-review.md` (F2) and `do-work/archive/UR-205/REQ-785-ur-closure-rewrites-links-to-moved-records.md` (`## Review` F2, `## Lessons Learned`).

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** Follow D-01–D-04 exactly: digest commit_paths bytes into `AcceptedPreimageDigests` in prepare, return a typed refusal with unchanged text, project its paths through one helper at the four prepare call sites, and pass refusal paths on apply's lifecycle-plan failure. Tests first with the D-07 names.
- [x] **[APPLY]:** RED commit with tests only, then the four production edits in one GREEN commit, `gofmt -w` on the touched files. No other file written.
- [x] **[UNIFY]:** `git diff --stat main...HEAD` lists exactly the five Scope files (190 insertions, 6 deletions). `git status --short` is empty. `git diff --name-only main...HEAD` shows `state_plan.go`, `move_rewrites.go` and `finalization_journal.go` untouched. `grep 'PlanMoveRewrites('` in non-test finalization code finds nothing (probe check). No debug output in the diff.
*Source: F2: a dirty document in `commit_paths` refuses a closing finalization, and prepare's error drops the paths.*

## Triage

**Route: B** - Medium

**Reasoning:** The outcome is fully specified (prepare names every path a lifecycle refusal carries, and accepts a dirty linking document listed in commit_paths through the existing accepted-preimage digests), and REQ-788 left the exact seam. What needed discovery is where prepare drops the paths, which callers surface the error, and how apply already accepts journal-proven dirt; exploration below settles that, so no plan agent is needed.

**Planning:** Not required

## Open Questions

No `## Open Questions` section was captured. Choices made during pre-dispatch are recorded as decisions:

- [~] How prepare accepts a dirty linking document listed in commit_paths → **D-01**: Pre-dispatch chose: `prepareManifestJournal` (`internal/finalization/finalization_prepare.go`) fills `StateOptions.AcceptedPreimageDigests` before `requeststate.BuildPlan` with the SHA-256 of the current bytes of every manifest commit_paths entry that exists as a regular file (one small helper in the same file). A path that is not repository-relative is skipped there; the existing `normalizeRepositoryPaths` call later refuses it with its unchanged message. The request-state dirt closure (`state_plan.go:498-511`) already drops digest-proven paths, so requeststate, markdownlinks and the planner are not edited and no option or flag is added. Apply needs nothing: `lifecyclePlan` (`finalization_apply.go:265-271`) already accepts the journal's recorded lifecycle preimages, and those include every rewrite target. Reasoning: the digest is the proof the REQ asks for, the journal records the same bytes as preimages, and apply rechecks expected bytes before it writes. Value: one acceptance rule, one planner, no new option. Risk: a caller that lists a path it does not own gets it rewritten and committed, the same trust commit_paths already carries (capture decision). Reversible by deleting the helper call.
- [~] How the refusal keeps its paths → **D-02**: Pre-dispatch chose: prepare returns a typed error (a struct holding the request-state refusal's Code, Reason and Paths) whose `Error()` text stays byte-identical, `lifecycle plan refused: <CODE>: <reason>`. Callers read it with `errors.As`. The outer finding codes stay as they are (`FINALIZATION-PREPARE` for `finalize --manifest` and `FinalizeBound`, which `advance --finalization-manifest` uses; `FINALIZATION-PREPARE-REFUSED` for `finalize --auto-manifest`), and the inner code (`LINK-REWRITE-BLOCKED` or any other) stays in the first evidence line. Reasoning: the REQ allows "code or evidence"; changing outer codes would move every consumer that matches on them. Value: no consumer breaks. Risk: none known.
- [~] Where the next action goes → **D-03**: Pre-dispatch chose: one helper in `finalization_commands.go`, used at all four prepare call sites (`handleFinalize`, `FinalizeBound`, and both auto-manifest dry runs). When the error is the typed refusal and it carries paths, the helper sets the finding's `affected_paths` to those paths and appends a second evidence line: `commit or restore each named path, or list it in commit_paths (finalize --auto-manifest --extra-path), then run finalize again: <paths>`. A refusal without paths is unchanged. Reasoning: keyed on the condition "the refusal carries paths", not on LINK-REWRITE-BLOCKED. The third option is named because D-01 makes it a real resolution. Value: an integrator reads which file to commit, restore or list. Risk: none known.
- [~] The apply-time lifecycle refusal → **D-04**: Pre-dispatch chose: fold it in. `finalization_apply.go:59-61` passes nil paths to `finalizationFailure` for `FINALIZATION-LIFECYCLE-PLAN`; it passes the plan's refusal paths instead (one line, nil-safe). Reasoning: the same projection drops the same paths on the resume entry path (a linking document edited between prepare and apply); the `guard-on-one-entry-path` family says a rule on one entry path is not a rule. Value: every finalization refusal that carries paths names them. Risk: low; no dedicated test, because reaching it needs a document edited between prepare and apply. Reviewer may ask for one.
- [~] REQ-788 review F1 ("the transition … run the transition again" for clarify and defer-gate refusals) → **D-05**: Pre-dispatch chose: leave it out, report only. Reasoning: the wording lives in the shared planner (`internal/markdownlinks/move_rewrites.go`) and concerns publication commands; for a finalization the word "transition" is accurate (complete or fail), and D-03's evidence line names `finalize` as the next step. REQ-788 D-08 and D-11 accepted the wording. Value: this REQ stays inside `internal/finalization/`. Risk: a clarify or defer-gate user still reads "transition".
- [~] REQ-788 review F2 (the publication dirt check compares the worktree with HEAD) → **D-06**: Pre-dispatch chose: leave it out, report only. Reasoning: F2 lives in publication's `classifyGatePreimages`; it cannot reach finalization, because prepare refuses a non-empty index before planning (`finalization_prepare.go:66-68`) and the request-state dirt rule uses `git status`, which sees index changes. Value: no change outside this REQ's subject. Risk: the publication gap stays until a later REQ.
- [~] Test names → **D-07**: Pre-dispatch chose the exact names in `## Scope` and in the builder brief; the GREEN probe names them. Value: probe and code agree. Risk: none.


## Plan

**Planning not required** - Route B: Exploration-guided implementation

*Skipped by work action*

## Exploration

All pointers are at main HEAD `7a282611` (REQ-788 released as 0.335.20), paths relative to `skills/do-work/tools/do-work-cli/`. Done by the pre-dispatch agent directly (the run forbids nested subagents).

**Required-lessons consult.** Read `_dev/primes/lessons-releases.md#canonical-link-outlives-its-target` (4 bullets, lines 5-11). The 0.335.18 REQ-785 bullet (line 11) ends "so a closing REQ's own lesson edits go in after finalization": this REQ makes that sentence stale, so the integrator's lesson should say so (brief, Proposed lesson). `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` stays dropped for budget (29101 tokens, `slugged: partial`); read anyway by grep: `guard-on-one-entry-path` lines 9-11, 79-80 (REQ-658: auto-manifest earns trust by running the real planner core dry; REQ-788: key a cross-cutting rule on the chokepoint every plan passes) and `opaque-evidence-projection` lines 99, 106 (REQ-430: propagate concrete blockers, never a pathless projection). REQ-785 Lessons Learned ("Worth knowing") names this exact refusal. No new index row fits the budget.

**Where the paths are dropped.**
- `internal/finalization/finalization_prepare.go:62` `prepareManifestJournal`, the one planner core behind `finalize --manifest`, `FinalizeBound` and both auto-manifest dry runs. Line 66-68 refuses a non-empty index first. Lines 104-115 build `requeststate.StateOptions` without `AcceptedPreimageDigests`. Line 116 calls `requeststate.BuildPlan`; lines 117-121 turn `statePlan.Refusal` into `fmt.Errorf("lifecycle plan refused: %s: %s", Code, Reason)`, dropping `Refusal.Paths` (`requeststate/state_types.go:77-81` `StateRefusal{Code, Reason, Paths}`).
- Lines 181-199: `effectiveCommitPaths` (normalized commit_paths) and the `commit_paths omits planned lifecycle or release targets` check run AFTER the state plan, and `statePlan.TargetPaths` already includes every rewrite target and the lessons index (`requeststate/state_plan.go:462-470`), so auto mode adds a clean linking document to commit_paths by itself (REQ-785).

**The dirt rule REQ-789 feeds (no edit needed).**
- `internal/requeststate/state_plan.go:498-511`: the inline closure passed to `markdownlinks.PlanMoveRewrites` blocks `existingDirtyTrackedPaths` minus `preimageProvenDirtyPaths(..., plan.Options.AcceptedPreimageDigests)`. Line 513 maps the refusal to `refuse(LINK-REWRITE-BLOCKED, reason, paths...)`.
- `state_plan.go:476-479`: a non-empty `AcceptedPreimageDigests` also sets `ExistingDirtyTargetPaths` to the proven dirty targets. Prepare never applies its plan, so this is harmless there.
- `state_plan.go:567-584` `preimageProvenDirtyPaths`: accepts a dirty path only when its current bytes hash to the recorded digest. Digest map keys are repository-relative slash paths (the planner gets them from `git ls-files`).
- `internal/markdownlinks/move_rewrites.go:96-97`: the refusal reason text ("the transition … run the transition again"; F1, D-05).

**Apply already accepts the proven bytes.** `internal/finalization/finalization_apply.go:265-283` `lifecyclePlan` passes `recordedPreimageDigests(journal.LifecyclePreimages)`; prepare snapshots those preimages from `statePlan.TargetPaths` (`finalization_prepare.go:127`), which include the dirty linking document. `finalization_apply.go:57-62` calls it and, on error, returns `FINALIZATION-LIFECYCLE-PLAN` with nil paths (D-04). `finalization_apply.go:474` `commitSafety` allows any path in `EffectiveCommitPaths`.

**Prototype (scratch copy, not the repository).** Adding only the D-01 digest map at `finalization_prepare.go:104-108` made a closing auto-manifest + `finalize --manifest` run with a dirty `do-work/lessons-index.md` passed as an extra path succeed: the record-moving commit held the archive moves, `docs/lessons.md` (link rewrite) and `do-work/lessons-index.md` (caller edit plus the refreshed Tokens cell), and the tree was clean after. Finalization makes two commits (the finalize commit, then `record commit hash`), so the test pins the record-moving commit, not "HEAD~1". Without the extra path the refusal is `FINALIZATION-PREPARE-REFUSED` with `AffectedPaths: nil` and the inner code in evidence (RED shape for the refusal test).

**Callers that surface prepare's error.**
- `internal/finalization/finalization_commands.go:41-44` `handleFinalize` → `commandFailure(..., "FINALIZATION-PREPARE", err.Error())`; `finalization_commands.go:53-60` `FinalizeBound` (used by `internal/lifecycleadvance/finalization_gate.go:35`, i.e. `advance --finalization-manifest`) → same; `finalization_commands.go:340-346` `commandFailure` has no paths parameter.
- `internal/finalization/finalization_auto_manifest.go:193-196` first dry run (draft manifest, commit_paths = extra paths only) and `:208-210` second dry run → `autoManifestRefusal(..., "FINALIZATION-PREPARE-REFUSED", err.Error())`; `autoManifestRefusal` (`:240-249`) already takes paths. REQ-790 edits this same block after this REQ (provenance check before the dry run).
- No test pins the outer codes `FINALIZATION-PREPARE`, `FINALIZATION-PREPARE-REFUSED` or `FINALIZATION-LIFECYCLE-PLAN`, and no shipped prose quotes "lifecycle plan refused".

**Test fixtures to reuse.** `internal/finalization/finalization_closure_links_test.go:20-34` `seedClosureLinkFinalization` (open UR-030, last member REQ-031, a tracked linking document; it runs `git add .` and commits, so write the lessons index before calling it), `:32-54` `emitClosureManifest` (fails the test on refusal, so the refusal case calls `runAutoManifest` directly), `:56-67` `writeClosureManifest`; `finalization_auto_manifest_test.go:37` `runAutoManifest`, `:56` `findingText`; `finalization_commands_test.go:251-281` `newFinalizationRepository`, `runFinalizationGit`, `writeFinalizationFile`, `readFinalizationFile`. The lessons-index refresh only rewrites a row whose first cell is the backticked satellite path under a header that has a `Tokens` cell, and only when the count changes: seed the row with the pre-rewrite count, `(len(bytes)+3)/4`.

*Generated by pre-dispatch agent (no Explore agent: nested subagents are not allowed in this run)*

## Scope

**Files I will touch:**
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_prepare.go` (modify) — the planner core passes digests of the current commit_paths bytes as accepted preimages (D-01) and returns a typed lifecycle refusal that keeps the refusal paths, with the error text unchanged (D-02)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_commands.go` (modify) — one helper copies a typed refusal's paths into the finding's affected paths and adds the resolving-step evidence line; the finalize handler and the bound finalize call it (D-03)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest.go` (modify) — both auto-manifest dry-run refusals call the same helper (D-03)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_apply.go` (modify) — the apply-time lifecycle plan refusal names the refusal paths (D-04)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_closure_links_test.go` (modify) — the accepted case and the named-refusal case (D-07)

**Files I will NOT touch:** `skills/do-work/tools/do-work-cli/internal/requeststate/state_plan.go` (its dirt closure already accepts digest-proven paths), `skills/do-work/tools/do-work-cli/internal/markdownlinks/move_rewrites.go` (one planner, wording unchanged, D-05), `skills/do-work/tools/do-work-cli/internal/publication/publication_manifest.go` (F2 stays report only, D-06), `skills/do-work/tools/do-work-cli/internal/finalization/finalization_journal.go` (REQ-790's file), `skills/do-work/actions/work-finalization-reference.md` and `skills/do-work/actions/work-reference.md` (the Step 9 contract already routes lesson paths through the extra-path flag; this REQ makes it true), `VERSION`, `skills/do-work/CHANGELOG.md`.

**New tests (exact names, D-07):**
- TestClosingFinalizationAcceptsADirtyLessonsIndexListedInCommitPaths in `skills/do-work/tools/do-work-cli/internal/finalization/finalization_closure_links_test.go`
- TestClosingFinalizationNamesADirtyLessonsIndexNotInCommitPaths in `skills/do-work/tools/do-work-cli/internal/finalization/finalization_closure_links_test.go`

**Acceptance criteria (restated from REQ):**
- [ ] A refused lifecycle plan in prepare becomes a typed finding whose affected_paths lists every path in the refusal, and whose evidence keeps the inner code (LINK-REWRITE-BLOCKED); keyed on "the refusal carries paths", for every request-state refusal prepare forwards.
- [ ] The finding's next action names the resolving step: commit or restore each named path, then run finalize again.
- [ ] A dirty document that needs the rewrite and is listed in the manifest's commit_paths (for example through the extra-path flag) is accepted: prepare proves its current bytes by digest through AcceptedPreimageDigests, with no new option or flag, and the finalization commit carries the caller's edit plus the rewrite.
- [ ] A dirty document that is not in commit_paths still refuses, with its path named; standalone complete and cancel calls are unchanged.

## Pre-Flight

**Git:** ✓ Clean outside `do-work/` at `7a282611` (main HEAD, the REQ-789 claim commit, after REQ-788 released as 0.335.20); only the claimed working file, the run directory and the untracked `do-work/inbox/` suggestion are changed
**Tests baseline:** ✓ Focused probe green (`bash do-work/runs/work-2026-12-04-103429/REQ-789-preflight-probe.sh`: 10 existing tests, 6s); repository gate `bash _dev/tests/maintainer-verify.sh` exit 0 (178s) at `2d7254c1` (REQ-788's merge, run by its integrator from `.git/work-run-2026-12-04-103429/drain-head`, stage reuse off). Since that merge only release files, `lessons-do-work-cli.md` and `do-work/` records changed; no code
**Dependencies:** ✓ None added

*Checked by work action (coordinator, before dispatch)*

## Decisions

*(from the builder hand-back, verbatim)*

- **D-08 (DECIDE & STATE):** `withLifecycleRefusalPaths` also returns the result unchanged when it has no findings, besides the brief's "no typed refusal or no paths" rule. Value: no index panic if a future caller passes an empty result. Risk: none; all four current callers always build one finding.
- **D-09 (DECIDE & STATE):** `commitPathPreimageDigests` skips a path that cleans to `.`, `..`, or starts with `../` or `/`, in addition to absolute paths. Value: never reads outside the repository. Risk: none; `normalizeRepositoryPaths` still refuses those paths later with its unchanged message.
- **D-10 (DECIDE & STATE):** The refusal test asserts exactly one evidence line holding `LINK-REWRITE-BLOCKED` and exactly one holding both `commit or restore` and `finalize again`. The inner reason also says "commit or restore them, then run the transition again", so the second check needs both phrases to stay unambiguous. Value: the test pins the new line, not the old wording. Risk: if REQ-788 F1 later rewords the inner reason to say "finalize again", the count becomes 2 and this test must be updated.


## Implementation Summary

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_prepare.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_commands.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_apply.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_closure_links_test.go` (modified)

**What was done:** Prepare now digests the current bytes of every commit_paths entry that is a regular file inside the repository and passes them as accepted preimages, so a dirty linking document or lessons index listed in commit_paths is rewritten and committed instead of refused. A refused lifecycle plan becomes a typed error with the old text that keeps the refusal paths. One helper copies those paths into the finding's affected paths and adds the resolving step at the four prepare call sites (finalize, the bound finalize used by advance, and both auto-manifest dry runs). The apply-time lifecycle-plan failure also names the refusal paths.

## Discovered Tasks

*(from the builder hand-back)* none
## Qualification

**Gate records:** `advance --diff-range 1e6d3e05..e86f3dde` reached the qualify phase with no findings: no debug artifacts, and no scope drift (the five touched files are exactly the five Scope files).

**RED re-check (integrator):** I exported RED `ad5de92a` and ran both named tests. Both failed on missing behavior with the package compiled: the accepted case refused `FINALIZATION-PREPARE-REFUSED` with LINK-REWRITE-BLOCKED, and the refusal case had empty affected paths.

**Requirement trace (diff `1e6d3e05..e86f3dde`, 5 files, 190 insertions, 6 deletions):**
- Typed finding with paths, inner code kept: prepare returns a typed refusal holding Code, Reason and Paths, and its text is the old `lifecycle plan refused: <CODE>: <reason>` format. The helper in `finalization_commands.go` sets affected paths from it at all four prepare call sites. It is keyed on "the refusal carries paths", not on one code. Met.
- Next action named: the helper appends one evidence line, "commit or restore each named path, or list it in commit_paths (finalize --auto-manifest --extra-path), then run finalize again: <paths>". Met.
- Dirty document listed in commit_paths accepted: prepare fills the existing accepted-preimage digests from the current bytes of every commit_paths regular file. No option or flag was added. The accepted test checks that the record-moving commit carries the caller's row and the refreshed Tokens cell, and that the tree is clean after. Met.
- Dirty document not in commit_paths still refuses: the refusal test covers the auto-manifest dry run and a manual manifest, checks the named path, and checks that HEAD and the index bytes did not change. Standalone complete and cancel do not reach prepare, so they are unchanged. Met.

**Scope:** declared five files, touched the same five. `state_plan.go`, `move_rewrites.go` and `finalization_journal.go` are untouched.

## Testing

**Tests run:**
- Repository gate `bash _dev/tests/maintainer-verify.sh` at merge `e86f3dde96e6c0d17ad1f7918c4430c5c8920d50`, run in the shared detached checkout with stage reuse off: exit 0, 161 s, first run. The 1-minute load was 4.65 at the start.
- GREEN probe `bash do-work/runs/work-2026-12-04-103429/REQ-789-probe.sh` (the two named tests plus the one-planner check), run by `advance` with the gate input: probe status 0. The green-gate record holds the merge revision.

**Result:** ✓ All passing.

**Red-green validation (tdd: true):** I re-ran both tests from a clean export of the RED commit `ad5de92a`. Both failed on missing behavior, and the package compiled:
- TestClosingFinalizationAcceptsADirtyLessonsIndexListedInCommitPaths: before, `finalization_closure_links_test.go:186` the auto-manifest refused `FINALIZATION-PREPARE-REFUSED` with LINK-REWRITE-BLOCKED. After, it passes.
- TestClosingFinalizationNamesADirtyLessonsIndexNotInCommitPaths: before, `finalization_closure_links_test.go:228` the refusal had empty affected paths. After, it passes.

**New tests:** the two above, in `skills/do-work/tools/do-work-cli/internal/finalization/finalization_closure_links_test.go`. The REQ-785 and REQ-788 regressions pass unchanged (builder run, and inside the gate).

**Heavy verification plan** (`1e6d3e05849668f9fed082b0eef046c6badba7d2..e86f3dde96e6c0d17ad1f7918c4430c5c8920d50`; no uncovered paths):
- do-work-cli-integrations: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations`. Reason: all five changed files sit under the do-work-cli subtree.
- staged-skills: same argv with `--heavy-lane staged-skills`. Reason: the changed files sit under `skills/`.
- updater: same argv with `--heavy-lane updater`. Reason: the do-work-cli subtree.
- installer: same argv with `--heavy-lane installer`. Reason: the do-work-cli subtree.

## Review

**Overall: 96%** | 2026-12-04T11:22:27Z
**Verdict:** Approve

Reviewer: Gemini 4 Neon (high thought level), through the T3 delegate, read-only. Full report: `do-work/runs/work-2026-12-04-103429/REQ-789-review.md`.

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 95% |
| Test Adequacy | 90% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Named checks:** (a) safety: pass. Only commit_paths entries get a digest, and apply rechecks the journal preimages and each rewrite's expected bytes before it writes. (b) An unlisted dirty document refuses before any write and names every path: pass. (c) Entry-path sweep: pass for `finalize --manifest`, both auto-manifest dry runs, `advance --finalization-manifest` through the bound finalize, and journal resume and recovery, including the apply-time lifecycle-plan line. (d) The prepare error text is byte-identical: pass. Anti-bloat: no unplanned file, flag, option, helper or decorative test. `finalization_auto_manifest.go` changes only the two wraps at lines 195 and 209.

**Important findings:**
- None

**Minor findings:**
- F1: the apply-time lifecycle-plan refusal (`finalization_apply.go:61-65`) has no dedicated test. D-04's trigger note is imprecise: an edit to an already-planned linking document hits the image-set check at line 53 first (FINALIZATION-LIFECYCLE-CONFLICT), so line 61 fires only when a different tracked Markdown file starts linking a moved record after prepare. I checked this against the code and it is correct. -> report only
- F2: two narrow windows that existed before this REQ, for every lifecycle target: prepare re-reads files for the journal snapshot after planning, and apply does not re-check the lifecycle postimages before the prepared-diff hash. Not introduced here. -> report only
- F3: the stale last sentence of the REQ-785 bullet in `_dev/primes/lessons-releases.md` (line 11). -> fixed in the lesson step of this finalization

**Decision:**
- **D-11** (DECIDE & STATE, integrator) **F1 and F2 stay report only; no re-merge.** Value: the apply line is a nil-safe pass-through into a failure builder that already carries paths elsewhere, and F2 predates this REQ. Risk: a later edit could drop the apply-line paths with no test to notice.

<!-- D-XX counter: last used D-11. Next decision: D-12. -->

## Heavy Verification Plan

Base `1e6d3e05849668f9fed082b0eef046c6badba7d2`, target `e86f3dde96e6c0d17ad1f7918c4430c5c8920d50`, no uncovered paths. Each lane runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane <lane-id>`.
- do-work-cli-integrations: all five changed files sit under the do-work-cli subtree.
- staged-skills: the changed files sit under `skills/`.
- updater: the do-work-cli subtree.
- installer: the do-work-cli subtree.

## Heavy Verification Result

Target `e86f3dde96e6c0d17ad1f7918c4430c5c8920d50`, execution revision `e86f3dde96e6c0d17ad1f7918c4430c5c8920d50` (shared detached checkout, browser variable set, no lane skipped):
- do-work-cli-integrations: executed, exit 0, 83 s.
- staged-skills: executed, exit 0, 38 s.
- updater: executed, exit 0, 70 s.
- installer: executed, exit 0, 30 s.

## Lessons Learned

**What worked:** The pre-dispatch prototype on a scratch copy proved that one digest map fixes the acceptance case before any build, so the builder only had to write the tests and the projection. The RED tests used the existing closing-UR fixture, so both failed on exactly the missing behavior.

**What didn't:** D-04 guessed the trigger of the apply-time refusal wrong (review F1). An edit to a planned linking document hits the image-set check first, so the untested line fires only when a different document starts linking a moved record after prepare.

**Worth knowing:** This REQ's own closing finalization of UR-207 carried its lesson edits and the lessons-index refresh as listed dirty paths, in one commit, which REQ-785 could not do. Builder D-10 couples the refusal test to wording: it counts one evidence line holding both "commit or restore" and "finalize again". If REQ-788 review F1 (the "transition" wording in the shared planner's refusal) is ever fixed to say "finalize again", that count becomes 2 and the test must change with it.

## Orientation

Finalization prepare (`skills/do-work/tools/do-work-cli/internal/finalization/`) now feeds request-state planning the digests of its commit_paths, and keeps request-state refusals typed until a caller builds the finding; the link-rewrite dirt rule itself still lives in request-state planning.

## Timing

Observed 2026-12-04T11:02:16Z to 2026-12-04T11:25:38Z: 23m 22s total, 25m 51s attributed across 8 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| review | 7m 19s | 1 |
| verification-gate | 6m 51s | 2 |
| builder-work | 4m 50s | 1 |
| planning | 4m 44s | 2 |
| exploration-preflight | 1m 55s | 1 |
| handback-merge | 12s | 1 |

Slowest stage: review / Gemini review, 7m 19s, outcome success.
