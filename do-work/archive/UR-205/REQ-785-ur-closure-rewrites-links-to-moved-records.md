---
id: REQ-785
title: 'Closing a UR rewrites links to the moved records in the same commit'
status: completed
created_at: 2026-12-04T09:01:00Z
user_request: UR-205
related: [REQ-784, REQ-786]
batch: ur-202-run-followups
domain: backend
suggested_spec: bug-fix
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-releases.md]
required_lessons: [_dev/primes/lessons-releases.md]
impact: impact-user-visible
effort_estimate: effort-substantive
tdd: true
maintenance: false
claimed_at: 2026-12-04T09:13:10Z
route: B
write_set: [skills/do-work/tools/do-work-cli/internal/markdownlinks/markdown_links.go, skills/do-work/tools/do-work-cli/internal/markdownlinks/markdown_links_test.go, skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git.go, skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply.go, skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go, skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git_test.go, skills/do-work/tools/do-work-cli/internal/requeststate/state_types.go, skills/do-work/tools/do-work-cli/internal/requeststate/state_plan.go, skills/do-work/tools/do-work-cli/internal/requeststate/state_apply.go, skills/do-work/tools/do-work-cli/internal/requeststate/state_link_rewrite_test.go, skills/do-work/tools/do-work-cli/internal/finalization/finalization_closure_links_test.go, skills/do-work/actions/cleanup.md]
estimate:
  p50_active_minutes: 35
  confidence: medium
  calculated_at: 2026-12-04T09:16:57Z
  basis:
    - Route B
    - 10-file write set
    - 4 subsystems involved
    - 6 acceptance criteria
dispatch_at: 2026-12-04T09:21:30Z
builder_handback_at: 2026-12-04T09:50:22Z
integration_at: 2026-12-04T09:50:40Z
review_at: 2026-12-04T10:01:34Z
heavy_verified_at: 2026-12-04T10:01:57Z
heavy_verified_revision: 41b75a3bc3a55f1c8e795f81c5627fa1e5750216
kb_status: pending
commit: 41b75a3bc3a55f1c8e795f81c5627fa1e5750216
completed_at: 2026-12-04T10:02:38Z
release_at: 2026-12-04T10:02:38Z
---
# Closing a UR Rewrites Links to the Moved Records in the Same Commit

## What

When a lifecycle transition moves a tracked record (closing a UR moves its archived REQs and `input.md` into `do-work/archive/UR-NNN/`), every link to the old path in tracked Markdown outside `do-work/` must be rewritten in the same commit, or the transition must refuse. Today the move leaves those links dead, so lesson links broke at two UR closures in one run and were fixed by hand after the release had shipped.

## Context

- Verified in code: the closure move is `closureMoves` in `skills/do-work/tools/do-work-cli/internal/requeststate/state_plan.go`, planned by the `complete` and `cancel` transitions when `projectedURClosed` is true. Finalization applies it through `requeststate.ApplyPlan` (`internal/finalization/finalization_apply.go`). No step in that path reads or rewrites links.
- Evidence 1: closing UR-201 moved REQ-773's archive and broke its link in `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md`. Fixed by hand in `a9c03529` (`[REQ-774] fix lesson link`), with `do-work/lessons-index.md` tokens refreshed. Source: `do-work/runs/work-2026-12-03-222020/REQ-774-integration-report.md`.
- Evidence 2: closing UR-202 (finalization commit `1cee5ef5`, release 0.335.15) broke 5 links, for REQ-775, 776, 777, 778 and 781, in `_dev/primes/lessons-action-files.md`, `_dev/primes/lessons-kanban-board.md` and `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md`. Fixed by hand in `7b8c388b`, which changed the shipped `lessons-do-work-cli.md` after its release. Source: `REQ-780-integration-report.md` in the same run folder.
- Two link forms broke. Shipped satellites under `skills/` use canonical blob URLs such as `https://github.com/knews2019/skill-do-work/blob/main/do-work/archive/REQ-773-….md#lessons-learned` (the shipped-package reference contract requires that form). Maintainer satellites under `_dev/primes/` use relative links such as `../../do-work/archive/REQ-775-….md#lessons-learned`.
- Existing rewriter: `rewriteMarkdownTargets` in `internal/cleanup/cleanup_git.go`, used by `cleanup` (`EnrichDocumentationLinks`) and by `retire` (REQ-776, the retire command). It resolves relative targets only, so it would miss the blob-URL form. It lives in package `cleanup`, which imports `requeststate`, so `requeststate` cannot call it without moving it to a lower shared package.
- This is the recurring lesson family `canonical-link-outlives-its-target` in `_dev/primes/lessons-releases.md`. Its 0.303.1 entry already says closing a UR is a link-breaking event. Earlier repairs REQ-567 (repairing shipped lesson links to archived UR paths) and REQ-602 (repointing lesson satellite links) fixed links and added checks, but did not stop the break at closure.
- Impact: the maintainer noticed it twice in one run, and a released lessons file shipped with a broken link.

## Detailed Requirements

- When a lifecycle transition moves a tracked file, every link to that file's old path in a tracked Markdown file outside `do-work/` is rewritten to the new path in the same commit as the move. Closing a UR is today's instance; key the rule on "the transition moves a file", not on UR closure alone.
- Both link forms are rewritten: relative links, and first-party canonical blob URLs of this repository (`https://github.com/<repository slug>/blob/main/<path>`). A `#fragment` on the link is kept.
- When the rewrite cannot be done safely (for example a document is dirty or unreadable), the transition refuses with a typed finding and changes nothing. It never ships the move with a broken link.
- When a rewritten file is a lesson satellite with a row in `do-work/lessons-index.md`, that row's `tokens` value stays `ceil(bytes / 4)` in the same commit.
- A link rewrite made by the transition is bookkeeping. It never counts as the REQ's shipped change for the release guard (`RELEASE-WITHOUT-SHIPPED-CHANGE`).
- One rewriter: reuse cleanup's `rewriteMarkdownTargets` (moved to a package both callers can import) and extend it for the blob-URL form, rather than writing a second copy. Cleanup and retire then gain the blob-URL form too.

## Red-Green Proof

**RED prompt/case:** In a test repository, an archived `do-work/archive/REQ-0NN-x.md` belongs to an open UR whose last REQ is being completed. A tracked `_dev/primes/lessons-x.md` links it relatively, and a tracked `skills/x/lessons-x.md` links it by blob URL. Complete the last REQ so the UR closes.
**Why RED now:** the record moves to `do-work/archive/UR-0NN/REQ-0NN-x.md` and both links still name the flat path.
**GREEN when:** the same commit that moves the record rewrites both links to the new path with their fragments kept, and the index tokens of a rewritten satellite match its bytes. A control where a linking document is dirty refuses the transition and leaves every file unchanged.
**Validation:** Inferred during capture

## Constraints

- Do not edit archived record bodies. Only tracked Markdown outside `do-work/` is rewritten, which is the scope cleanup's rewriter already uses.
- Fix by sharing the one rewriter, not by adding a copy that happens to agree.

## Dependencies

None. REQ-784 (release guard judges every merge of a REQ) also touches finalization, but neither needs the other.

## Builder Guidance

- Decision recorded at capture (D-2): rewrite rather than refuse as the normal outcome, because the rewrite is mechanical and the refusal alone would leave the integrator with the same hand fix. Refusal is the safe outcome only when the rewrite cannot be done.
- The builder decides where the shared rewriter lives and how the finalization commit picks up the rewritten paths.
- The existing check that reads maintainer satellite links (`_dev/tests/audit-lockins.sh`, REQ-602 block) and the blob-URL check (`_dev/tests/shipped-package-reference-contract.sh`) should stay green without hand edits after a UR closes.

## Full Context

See `do-work/user-requests/UR-205/input.md` for complete verbatim input.

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 28513 tokens, `slugged: partial`. Matches the requeststate and cleanup packages this REQ changes.
- `_dev/primes/lessons-shell-commands.md` — 9341 tokens, `slugged: partial`. Matches `moved-prose-loses-its-anchor`.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** Follow the brief's Design: one leaf package for the link model, cleanup and retire on it, lifecycle plan data DocumentRewrites declared as transaction targets, apply guarded by expected bytes, postimages and post-commit verification extended.
- [x] **[APPLY]:** Two commits, RED (b2b2fe6c) then GREEN (3467f6f1), exactly as planned, plus D-08 (non-Git folder) found by the package run; integrator added the D-10 retire.md sentence (0c66427a).
- [x] **[UNIFY]:** git diff --stat main...HEAD listed the 12 Scope files only (765 insertions, 86 deletions); git status clean; every changed file reviewed; no debug output or leftover TODO; go vet and gofmt clean on the four packages.

*Source: F2 (closing a UR broke lesson links twice, fixed by hand each time), quoted in UR-205*

---

## Triage

**Route: B** - Medium

**Reasoning:** The outcome is fully specified (rewrite relative and blob-URL links to files a lifecycle transition moves, in the same commit, or refuse), and capture already named the rewriter and the closure planner; what needed discovery is where the shared rewriter lives and how the lifecycle plan, its journal postimages and the finalization commit carry the extra rewritten documents. Exploration below settles that, so no separate plan agent is needed.

**Planning:** Not required

## Open Questions

No `## Open Questions` section was captured. Choices made during pre-dispatch are recorded as decisions:

- [~] Where the shared rewriter lives → **D-01**: Builder chose: a new leaf package `internal/markdownlinks` (imports only the standard library), exporting the tokenizer, the resolver and the rewriter; `cleanup` and `requeststate` both import it. Reasoning: `requeststate` cannot import `cleanup` (cleanup imports requeststate), and `sharedprimitives` is a bag of tiny string helpers, not a Markdown link model. Value: one rewriter for cleanup, retire and lifecycle transitions. Risk: low; a package move is reversible and pinned by the existing cleanup and retire tests.
- [~] Which blob URLs count as first-party → **D-02**: Builder chose: `https://github.com/<owner>/<repo>/blob/main/<path>`, where owner/repo comes from the repository's `origin` remote (https or ssh GitHub form, `.git` suffix dropped). No origin, or a non-GitHub origin, means only relative links are rewritten. Reasoning: a consumer project's blob URLs naming the upstream skill-do-work repository point at upstream files, not at the consumer's own archive, so a hard-coded slug would rewrite the wrong links there. This repository's origin is `https://github.com/knews2019/skill-do-work.git`, which yields the slug the shipped-package contract checks. Value: correct in both the maintainer repo and installs. Risk: a repository whose origin is a fork rewrites only fork-slug URLs; links using the upstream slug stay as they are (the same as today).
- [~] Dirty or unreadable linking document → **D-03**: Builder chose: refuse at plan time with typed code `LINK-REWRITE-BLOCKED` naming the document, before any file changes. A document whose bytes match an accepted finalization preimage digest (resume) is not dirty for this check. Reasoning: the transaction's generic dirty-target refusal would also stop it, but only after the plan is built and without saying why the document is involved; the REQ asks for a typed finding. Value: the integrator sees which document to commit or clean. Risk: low.
- [~] Lessons-index token refresh scope → **D-04**: Builder chose: refresh the `Tokens` cell of a `do-work/lessons-index.md` row only when the lifecycle transition rewrote that row's satellite, in the same transaction; no index file or no row means no change. Cleanup and retire gain the blob-URL form (REQ requirement) but not the token refresh. Reasoning: the REQ ties the token rule to the lifecycle transition; extending it to retire is a separate behaviour change. Value: keeps the write set small. Risk: a retire run that rewrites a satellite still leaves its tokens stale (pre-existing; recorded as a discovered task candidate).
- [~] Which moves feed the rewrite → **D-05**: Builder chose: every move the plan makes, the target's own SourcePath→DestinationPath and every AdditionalMoves entry, keyed on "the plan moves a file", not on UR closure. Reasoning: the REQ keys the rule on "the transition moves a file". Value: future moves are covered for free. Risk: none known; links to `do-work/working/` paths outside `do-work/` are rare and rewriting them is correct.
- [~] What form a rewritten link takes → **D-06**: Builder chose: a link keeps its form. A relative link is rewritten to the relative path from the linking document to the new location; a first-party blob URL is rewritten to the same blob prefix plus the new repository path. A destination with its own `#fragment` (retire's lookup anchors) still replaces the link's fragment; otherwise the link's fragment is kept. Reasoning: shipped satellites must keep the canonical blob form (shipped-package reference contract), and maintainer satellites stay relative. Value: both existing checks (`_dev/tests/audit-lockins.sh` REQ-602 block, `_dev/tests/shipped-package-reference-contract.sh`) stay green with no hand edit. Risk: low.
- [~] Test names and file placement → **D-07**: Builder chose: the exact test names in `## Scope` below and in the builder brief; the finalization pin goes in a new file so it cannot conflict with REQ-784 (release guard reads every merge of a REQ), which edits `finalization_release_guard.go` and its test file. Reasoning: the run's GREEN probe names these tests. Value: the probe and the code agree. Risk: none.

<!-- D-XX counter: last used D-14. Next decision: D-15. -->

## Decisions

(from the builder hand-back; D-01 to D-07 are in Open Questions above)

- **D-08** (DECIDE & STATE) **A folder that is not a Git work tree has nothing to rewrite.** When `git ls-files` fails, the planner checks `git rev-parse --is-inside-work-tree`. Outside a work tree it plans no rewrites. Inside one it refuses `LINK-REWRITE-BLOCKED`, as D-03 says. Value: plan-only callers on plain folders keep working, and 12 existing tests stay green. Risk: low, because the transaction itself needs Git.
- **D-09** (DECIDE & STATE) **Cleanup's apply step reads the blob prefix from `origin` at apply time.** It does not carry the prefix in the cleanup operation type, because that type lives in `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_plan.go`, which is outside the write set. Value: the diff stays in scope. Risk: an `origin` changed between plan and apply gives a different prefix. This is negligible because cleanup plans and applies in one command.
- **D-10** (ESCALATE, accepted by the coordinator) **`skills/do-work/actions/retire.md` line 38 was stale.** It said absolute URL links are not rewritten. Retire now also rewrites this repository's own blob URLs. Resolution: the integrator committed the builder's replacement sentence on the builder branch (`0c66427a`) before the merge.
- **D-11** (ESCALATE) **Under `primary_commit` provenance, a dirty linking document refuses the closure.** If the implementation edits a satellite (uncommitted, as `primary_commit` allows) that also links a record the closure moves, finalize refuses `LINK-REWRITE-BLOCKED` naming the satellite, as D-03 requires. Workaround: commit the implementation and finalize with `supplied_commit`, the integrator's normal path. Value: the rewrite never runs over bytes the plan did not prove. Risk: an occasional refusal on the `primary_commit` path. Integrator judgment: keep; a later change could accept a dirty document that is in `commit_paths` (report only).
- **D-12** (DECIDE & STATE) **Every transition that moves a file scans for links, claim and recover included (D-05).** In this repository that reads about 844 tracked Markdown files per claim or close. Value: links to queue and working paths follow the record too. Risk: a dirty document linking a queued REQ now refuses its claim; rare, and the refusal names the document.
- **D-13** (DECIDE & STATE, integrator) **Go identifiers and the finding code stay out of backticks in Scope and Implementation Summary,** (backticks removed only, nothing else changed; retire.md added to Scope for D-10) because the qualify classifier reads backticked words there as paths (trap found by the REQ-784 and REQ-786 integrators).
- **D-14** (DECIDE & STATE, integrator) **The lesson bullet and the lessons-index refresh are committed in a plain commit right after finalization, not in its commit_paths.** Reason: review F2. The UR-205 closure rewrites `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` and `do-work/lessons-index.md`; a dirty index at prepare refuses LINK-REWRITE-BLOCKED. Value: the first real closure under the new rewriter runs on clean documents, and the new bullet's UR-205 link resolves in every commit. Risk: one extra commit; none to queue state.

## Plan

**Planning not required** - Route B: Exploration-guided implementation

*Skipped by work action*

## Exploration

All pointers are at main HEAD `f692b31f`, paths relative to `skills/do-work/tools/do-work-cli/`.

**Required-lessons consult.** Read `_dev/primes/lessons-releases.md` (856 tokens): every `canonical-link-outlives-its-target` bullet applies; the 0.303.1 bullet names closing a UR as a link-breaking event, and the 2026-11-09 bullet says a moved file's own relative links break too (not in scope here: moved records are under `do-work/`, whose bodies this REQ must not edit). The budget (2000 tokens) admits no other matching satellite: `lessons-do-work-cli.md` (28513), `lessons-shell-commands.md` (9341, partial so not targetable) and `lessons-action-files.md` (9024) stay dropped, as the existing dropped-for-budget section says. Read anyway by grep: `lessons-do-work-cli.md` line 99 (REQ-431, "retain conditional ownership as typed plan data, then compose shared-document rewrites from current bytes"), line 9 (`guard-on-one-entry-path`: call the shared helper, never re-derive), line 7 (`paired-predicate-drift`). REQ-776's Lessons Learned D-17: lesson satellites link archived REQs by absolute GitHub URLs, which a relative-only rewriter misses.

**The rewriter today.**
- `internal/cleanup/cleanup_git.go:55-102` `rewriteMarkdownTargets(contents, documentPath, moveMap)`: scans `](`…`)`, cuts the target at whitespace and `#`, resolves only targets containing `/` relative to the document's folder, and rewrites a hit to a relative path from the document; a destination carrying its own `#fragment` (retire's lookup anchors) replaces the link's fragment. A blob URL `https://github.com/<slug>/blob/main/<path>` contains `/`, so today it is resolved as a relative path, misses the map, and is left alone.
- Callers: `cleanup_git.go:19-53` `EnrichDocumentationLinks` (tracked `*.md` outside `do-work/` via `git ls-files -z -- '*.md' ':(exclude)do-work/**'`, plan-time detection); `internal/cleanup/cleanup_apply.go:280-289` `OperationRewriteLinks` (apply-time rewrite from current bytes); `internal/cleanup/retire_plan.go:652` (`planChanges`).
- `internal/cleanup/retire_plan.go:548-587` `retireMarkdownReferences` copies the rewriter's tokenizer by hand ("tokenized exactly as rewriteMarkdownTargets reads them", line 558) so `holdLinkedCandidate` (590-604) can hold a UR whose link the rewriter cannot repoint. Once the rewriter understands blob URLs, this scan must resolve them the same way, through the same shared function, or the two drift (lesson `paired-predicate-drift`).
- Import graph: `cleanup` imports `requeststate` (so `requeststate` cannot import `cleanup`). `internal/sharedprimitives` is a dependency-free leaf of tiny string helpers. D-01 puts the rewriter in a new leaf package `internal/markdownlinks`.

**The lifecycle move.**
- `internal/requeststate/state_plan.go:22-96` `BuildPlan`: `complete`/`cancel` with `projectedURClosed` (263-280) set `DestinationPath` under `do-work/archive/UR-NNN/` and `AdditionalMoves = closureMoves(...)` (282-317: every other member REQ and every file under `do-work/user-requests/UR-NNN/`). The target's own move is `SourcePath`→`DestinationPath`. Nothing reads links.
- `state_plan.go:436-468` `planTargets`: builds `TargetPaths` (the declared transaction footprint), `Changes`, and dirt lists. `ExistingDirtyTargetPaths` is populated only for recover, or for paths whose bytes match `Options.AcceptedPreimageDigests` (finalization resume). Any other dirty declared target is refused by `internal/gittransaction` (`FailureDirtyTarget`, `git_transaction.go:32`, check at 201-206).
- `internal/requeststate/state_types.go:88-110` `StatePlan`: coupled files today are `CheckpointPath/Bytes/Existed` and `CalibrationPath/Bytes/Existed`. Link rewrites and the index refresh fit the same shape: a list of `{Path, ExpectedBytes, Bytes}` (call it `DocumentRewrites`).
- `internal/requeststate/state_apply.go:22-133` `ApplyPlan`: moves inside `gittransaction.ExecuteTransaction`; coupled files are written by `writeCoupledFile` (698). A rewrite must check `ExpectedBytes` before writing (same guard the closure moves use at 73-77) and `RecordTouched` the path.
- `state_apply.go:152-224` `PlannedPostimages` projects every declared target; a declared target with no image is an error (`TestPlannedPostimagesNamesExactlyTheDeclaredTargets`, `state_apply_test.go:966`). Rewritten documents and the index must get images here.
- `state_apply.go:715-768` `verifyAppliedState` checks moves and coupled files post-commit; add the rewrites.

**Finalization.**
- `internal/finalization/finalization_prepare.go:116-133`: prepare builds the same plan, snapshots `statePlan.TargetPaths` as journal preimages and takes `PlannedPostimages`; 188-198 requires `commit_paths ⊇ statePlan.TargetPaths`. So once the rewritten documents are declared targets, `finalize --auto-manifest` adds them to `commit_paths` with no further code (`finalization_auto_manifest.go:186-192`), and a hand-written manifest that omits them is refused with a list of the missing paths.
- `internal/finalization/finalization_apply.go:265-288` `lifecyclePlan` rebuilds the plan at apply time with `AcceptedPreimageDigests`; the rewrite set must come out identical (deterministic from disk bytes), and a resumed run must accept a document whose bytes match its recorded preimage.
- Release guard: `internal/finalization/finalization_release_guard.go:28-71`, called once at prepare (`finalization_prepare.go:154`), before any lifecycle write. `implementationPathsForRelease` (78-120) reads the supplied implementation commit, or under primary-commit provenance the working-tree diff intersected with `commit_paths`. At prepare time the link rewrite has not happened and the linking document is clean (dirty refuses per D-03), so the rewrite never enters the guard's input. That is the bookkeeping rule; it needs a pin, not new guard code. REQ-784 rewrites how this guard collects paths (union of the REQ's own merges); the lifecycle/finalization commit is not an implementation merge, so the rule holds either way.

**Lessons index.** `do-work/lessons-index.md` is a Markdown table; column 1 is the backticked satellite path, column 4 (`Tokens`) is `ceil(bytes / 4)`. No Go code reads or writes it today (grep for `lessons-index` in `internal/` finds nothing), so the refresh is new, small code: find the row whose first cell is the rewritten satellite, replace the Tokens cell with `(len(newBytes)+3)/4`, keep every other byte.

**Blob slug.** No Go code knows the repository's GitHub slug (`archivefetch.DefaultUpstreamURL` is the upstream tarball, not the local repo). D-02 derives it from `git remote get-url origin` (`https://github.com/O/R(.git)` or `git@github.com:O/R(.git)`). Here: `https://github.com/knews2019/skill-do-work.git`. The shipped-package contract (`_dev/tests/shipped-package-reference-contract.sh:18, 2100-2120`) checks `/knews2019/skill-do-work/blob/main/<tracked path>`.

**Test fixtures to reuse.** `internal/requeststate/state_apply_test.go:56-80` ("complete closes UR and calibrates") with helpers `newStateRepository`, `writeStateRequest`, `writeStateUserRequest` (731), `handleStateCommand`. `internal/cleanup/cleanup_git_test.go:15-60` for rewriter cases. `internal/finalization/finalization_release_guard_test.go:12-34` (`seedMaintainerSuite`, `commitTouching`) and `TestReleaseGuardUsesCommitPathsUnderPrimaryCommitProvenance` (152) for the guard pin.

*Generated by Explore agent*

## Scope

**Files I will touch:**
- `skills/do-work/tools/do-work-cli/internal/markdownlinks/markdown_links.go` (new) — the shared link tokenizer, resolver (relative and first-party blob URL) and rewriter, plus the blob-prefix reader from the origin remote (D-01, D-02, D-06)
- `skills/do-work/tools/do-work-cli/internal/markdownlinks/markdown_links_test.go` (new) — rewriter and blob-prefix tests
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git.go` (modify) — delete rewriteMarkdownTargets; EnrichDocumentationLinks calls the shared rewriter with the blob prefix
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply.go` (modify) — the OperationRewriteLinks apply step calls the shared rewriter
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go` (modify) — retireMarkdownReferences resolves link targets through the shared resolver (blob URLs included) and planChanges calls the shared rewriter
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git_test.go` (modify) — cleanup repoints a blob-URL link
- `skills/do-work/tools/do-work-cli/internal/requeststate/state_types.go` (modify) — StatePlan gains the planned document rewrites (link rewrites and the lessons-index row refresh)
- `skills/do-work/tools/do-work-cli/internal/requeststate/state_plan.go` (modify) — plan the rewrites from every planned move; typed refusal LINK-REWRITE-BLOCKED for a dirty or unreadable linking document (D-03); declare the rewritten paths as targets
- `skills/do-work/tools/do-work-cli/internal/requeststate/state_apply.go` (modify) — write the rewrites inside the transaction with a preimage check, project them in PlannedPostimages, verify them in verifyAppliedState
- `skills/do-work/tools/do-work-cli/internal/requeststate/state_link_rewrite_test.go` (new) — the RED-GREEN case and its dirty-document control
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_closure_links_test.go` (new) — finalization commits the rewrite and the release guard does not count it
- `skills/do-work/actions/cleanup.md` (modify) — Repoint Documentation Links step 3: a first-party blob URL is rewritten in blob form
- `skills/do-work/actions/retire.md` (modify, added by the integrator for builder D-10) — the commit step says this repository's own blob URLs are rewritten too

**Files I will NOT touch:** `internal/finalization/finalization_release_guard.go` and `finalization_release_guard_test.go` (REQ-784 owns them; the bookkeeping rule holds because the guard runs before the rewrite), `internal/cleanup/retire_test.go` (REQ-786), any archived record body under `do-work/`, `VERSION`, `skills/do-work/CHANGELOG.md`, lesson satellites (no link is broken at HEAD).

**New tests (exact names, D-07):**
- `TestRewriteTargetsRepointsRelativeAndBlobLinks` and `TestBlobPrefixFromOriginRemote` in `internal/markdownlinks/`
- `TestDocumentationLinkRewriteRepointsBlobURL` in `internal/cleanup/`
- `TestURClosureRewritesLinksToMovedRecordsInTheSameCommit` and `TestURClosureRefusesWhenALinkingDocumentIsDirty` in `internal/requeststate/`
- `TestFinalizationCommitCarriesClosureLinkRewrites` and `TestReleaseGuardIgnoresClosureLinkRewrites` in `internal/finalization/`

**Acceptance criteria (restated from REQ):**
- [ ] When a lifecycle transition moves a tracked file, every link to its old path in a tracked Markdown file outside `do-work/` is rewritten to the new path in the same commit as the move (keyed on "the transition moves a file").
- [ ] Both relative links and first-party canonical blob URLs (`https://github.com/<slug>/blob/main/<path>`) are rewritten, and a `#fragment` is kept.
- [ ] When the rewrite cannot be done safely (dirty or unreadable document), the transition refuses with a typed finding and changes nothing.
- [ ] A rewritten lesson satellite's `do-work/lessons-index.md` row keeps `tokens = ceil(bytes / 4)` in the same commit.
- [ ] A transition-made link rewrite never counts as the REQ's shipped change for `RELEASE-WITHOUT-SHIPPED-CHANGE`.
- [ ] One rewriter: cleanup's rewriter is moved to a package both callers import and extended for blob URLs; cleanup and retire gain the blob form; archived record bodies are never edited.

## Pre-Flight

**Git:** ✓ Clean outside `do-work/` at `f692b31f` (main HEAD, the UR-205 claim commit); only the three claimed working files, `baseline.json`, the run directory and the untracked `do-work/inbox/` suggestion are changed
**Tests baseline:** ✓ Focused probe green (`bash do-work/runs/work-2026-12-04-091316/REQ-785-preflight-probe.sh`: 9 existing rewriter, requeststate and finalization tests, about 5s); repository gate `bash _dev/tests/maintainer-verify.sh` exit 0 (183s) at `f692b31f`, run by the coordinator from `.git/work-run-2026-12-04-091316/drain-head`, stage reuse off
**Dependencies:** ✓ None added

*Checked by work action (coordinator, before dispatch)*

## Implementation Summary

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/markdownlinks/markdown_links.go` (added) — new leaf package, standard library only: resolves a raw link target to a repository path (relative or first-party blob URL), scans every resolvable link with byte offsets, rewrites targets through a move map while keeping each link's form and fragment, and reads the blob prefix from the origin remote (GitHub https or ssh only, otherwise none)
- `skills/do-work/tools/do-work-cli/internal/markdownlinks/markdown_links_test.go` (added) — rewriter test for relative and blob links, origin-prefix test
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git.go` (modified) — the private rewriter is deleted; documentation-link enrichment reads the blob prefix once and calls the shared rewriter
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply.go` (modified) — the rewrite-links apply step calls the shared rewriter with the origin's blob prefix (D-09)
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go` (modified) — retire's reference scan takes link targets from the shared scanner (one predicate with the rewriter, blob URLs included) and its change planner calls the shared rewriter
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git_test.go` (modified) — cleanup repoints a blob-URL link
- `skills/do-work/tools/do-work-cli/internal/requeststate/state_types.go` (modified) — the state plan gains a list of document rewrites (path, expected bytes, new bytes)
- `skills/do-work/tools/do-work-cli/internal/requeststate/state_plan.go` (modified) — every plan that moves files builds a move map, rewrites tracked Markdown outside do-work/ from current bytes, plans the lessons-index Tokens refresh for a rewritten satellite, refuses LINK-REWRITE-BLOCKED for a dirty or unreadable linking document, plans nothing outside a Git work tree (D-08), and declares the rewritten paths as transaction targets
- `skills/do-work/tools/do-work-cli/internal/requeststate/state_apply.go` (modified) — inside the transaction, after the moves, each rewrite checks its expected bytes, records the touch and replaces the file; planned postimages and post-commit verification cover the rewrites
- `skills/do-work/tools/do-work-cli/internal/requeststate/state_link_rewrite_test.go` (added) — the UR-closure RED-GREEN case and its dirty-document control
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_closure_links_test.go` (added) — finalization commits the rewrite (auto-manifest names it in commit_paths) and the release guard does not count it
- `skills/do-work/actions/cleanup.md` (modified) — Repoint Documentation Links step 3: this repository's own blob URL stays a blob URL with the new path
- `skills/do-work/actions/retire.md` (modified, integrator, D-10) — the commit step says retire also repoints this repository's own blob URLs; other absolute URLs are not rewritten

**What was done:** Any lifecycle transition that moves a tracked record (closing a UR is the main case) now rewrites relative and first-party blob-URL links to the moved records in tracked Markdown outside do-work/, keeps fragments, and refreshes the satellite's lessons-index Tokens cell, all in the same commit as the move; a dirty or unreadable linking document refuses the transition with LINK-REWRITE-BLOCKED and changes nothing. Cleanup, retire and lifecycle moves share one link model.

Merged at `41b75a3b` (range `b41f5b01..41b75a3b`) from branch `worktree-agent-REQ-785-ur-closure-rewrites-links-to-moved-records`, builder tip `3467f6f1` (RED `b2b2fe6c`) plus the integrator's retire.md commit `0c66427a`.

## Discovered Tasks

(from the builder hand-back)

- **Lifecycle rewrite against release payloads.** The lifecycle phase runs before the release phase. If a release-managed changelog linked a record the closure moves, the lifecycle would rewrite the changelog and the release phase's expected-payload check could fail mid-finalization. Today `skills/do-work/CHANGELOG.md` names record paths only in prose, so this does not fire. → report only
- **Retire leaves lessons-index tokens stale (pre-existing, D-04).** When retire rewrites a satellite's links, its `do-work/lessons-index.md` Tokens cell is not refreshed. → report only
- **Other movers.** No other code moves a tracked `do-work/` record. `ai-report-organize` moves `ai-reports/` files with its own link rewriter; it is not a record mover. → report only

## Qualification

**Gate records:** `advance REQ-785 --diff-range b41f5b01..41b75a3b` reported `qualify` satisfied and `scope-drift` satisfied after D-13 (backticks removed from Go names in Scope; retire.md declared for D-10). The first pass listed nine Go names as declared-not-touched paths and retire.md as an undeclared touch; both were classifier reads, not drift.

**Diff:** `git diff b41f5b01..41b75a3b --stat`: 13 files, 766 insertions, 87 deletions. The 12 write-set files plus `skills/do-work/actions/retire.md` (one sentence, D-10). No CHANGELOG.md or VERSION hunk, no debug output, no file under `do-work/`.

**Requirement trace (read against the merged files):**
- Every move is rewritten in the same commit: the request-state plan builds its move map from the target's own move and every additional move, and plans the rewrites before the targets are declared (`skills/do-work/tools/do-work-cli/internal/requeststate/state_plan.go`, link-rewrite planner). The apply step writes them inside the same transaction after the moves (`state_apply.go`). Keyed on "the plan moves a file", not on UR closure (D-05).
- Both link forms, fragment kept: the shared resolver accepts relative targets and targets starting with the origin blob prefix; the rewriter keeps each form and the link's fragment (`internal/markdownlinks/markdown_links.go`). Pinned by the markdownlinks rewriter test and the cleanup blob-URL test.
- Refuse and change nothing: a dirty or unreadable linking document refuses LINK-REWRITE-BLOCKED at plan time, before any write; the apply step also rechecks expected bytes. Pinned by the dirty-document control test.
- Lessons-index tokens: the planner rewrites the Tokens cell of each rewritten satellite's row to (bytes+3)/4 in the same plan. Pinned by the UR-closure test, which checks the index in the commit.
- Release guard: the guard runs at prepare, before any lifecycle write, and reads only the listed merges, so a rewrite never enters it. Pinned by the finalization guard test; REQ-784's per-merge reading is on main at the merge.
- One rewriter: the private cleanup rewriter is deleted; cleanup, cleanup apply, retire's scan and retire's planner and the lifecycle planner all call the shared package. Archived bodies are never edited (the document list excludes `do-work/`).

**Scope comparison:** declared 12 files, touched the same 12 plus retire.md (integrator, D-10, declared in Scope). Matches.

## Testing

**Tests run:**
- Repository gate `bash _dev/tests/maintainer-verify.sh` at merge `41b75a3bc3a55f1c8e795f81c5627fa1e5750216`, stage reuse off, in the run's detached checkout: exit 0, 191 s, first run (1-minute load 4.55 at start).
- GREEN probe `do-work/runs/work-2026-12-04-091316/REQ-785-probe.sh` (7 named tests plus the one-rewriter check), run by `advance` with the gate record: PASS; green gate recorded.

**Result:** ✓ All passing.

**Red-green validation (tdd: true):** the integrator checked out RED `b2b2fe6c` in the builder worktree and ran each new test:
- markdownlinks rewriter and origin-prefix tests: build failed (rewriter and prefix reader undefined).
- cleanup blob-URL test: failed, "blob-URL link operation missing" (only the move was planned).
- UR-closure test: failed, the closure commit carried the moves but neither satellite nor the index, and both links still named the flat path.
- dirty-document control: failed, the complete returned success (`STATE-APPLIED`) instead of `LINK-REWRITE-BLOCKED`.
- finalization tests: failed, auto-manifest and hand-made `commit_paths` did not name the rewritten satellite.
All seven pass at GREEN `3467f6f1` and at the merge. The worktree was returned to `0c66427a`, clean.

**New/updated tests:** 7 new tests in four packages (`skills/do-work/tools/do-work-cli/internal/markdownlinks/markdown_links_test.go`, `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git_test.go`, `skills/do-work/tools/do-work-cli/internal/requeststate/state_link_rewrite_test.go`, `skills/do-work/tools/do-work-cli/internal/finalization/finalization_closure_links_test.go`).

**Heavy verification plan:** range `b41f5b01..41b75a3b`; selected lanes `do-work-cli-integrations`, `staged-skills`, `updater`, `installer` (argv and reasons in `## Heavy Verification Plan`).

## Review

**Overall: 93%** | 2026-12-04T10:01:34Z

**Reviewer:** Gemini 4 Neon (high thought level), T3 delegate, standard review (Route B). Full report: `do-work/runs/work-2026-12-04-091316/REQ-785-review.md`.

| Dimension | Score |
|-----------|-------|
| Requirements | 95% |
| Code Quality | 88% |
| Test Adequacy | 88% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Verdict:** Approve. All six requirements delivered. Entry-path sweep: claim, recover, complete, fail and cancel reach the link-rewrite planner; cleanup and retire reach the shared rewriter; one rewriter only. D-12 cost measured on a live UR-205 dry run over 844 files: 0.5 to 1.5 s, acceptable. RED reproduced by the reviewer and by the integrator. Anti-bloat: one leaf package, two unexported helpers, no new flag, no decorative test.

**Findings, verified by the integrator against the code:**
- **F1** (accepted, report only): `skills/do-work/tools/do-work-cli/internal/publication/answer.go` (clarify closes a UR and moves its records, lines 400 and 988) and `internal/publication/defer_gate.go` line 200 move do-work/ files through their own mutation planner and never call the shared rewriter. A document linking a record that clarify moves keeps a dead link. Same failure class as before this REQ, caught by the link checks. impact-user-visible → report only (follow-up candidate).
- **F2** (accepted, worked around): a hand-built supplied_commit finalization that edits `do-work/lessons-index.md` or a linking satellite before finalizing refuses LINK-REWRITE-BLOCKED, and prepare's error keeps only code and reason, so the refusal does not name the dirty file. This would have refused this very finalization; D-14 commits the lesson edits after finalization. impact-user-visible → report only (follow-up candidate: accept a dirty document that is in commit_paths, and name the paths).
- **F3** (accepted, report only): prepare has no check for a lifecycle-rewritten document that is also a release target; the reviewer reproduced a mid-transaction failure in a scratch repo. Cannot fire today (the changelog links only `docs/changelog/`). → report only.
- **F4** (partly accepted): `_dev/primes/prime-releases.md` line 13 still prescribes a hand sweep on every UR closure: fixed in the finalization commit. `_dev/primes/lessons-releases.md` line 9 is a dated history bullet and stays as written; the new REQ-785 bullet beside it records the change.
- **M1** (report only): no dedicated tests for the unreadable-document refusal, the malformed index row, or retire's blob-URL hold; the reviewer covered them by mutation overlay.
- **M2** (rejected): `skills/do-work/actions/cleanup.md` guard 2 is about path occurrences versus bare mentions; step 3 already states the blob-URL rule one line above.
- **M3** (report only): the CLI lessons file's package routing list does not name the new markdownlinks package.

**Restatement sweep (UR-205 wave end: REQ-784, REQ-786, REQ-785):** one stale maintainer line (`_dev/primes/prime-releases.md` line 13), fixed at finalization. No stale shipped prose for REQ-784 (release guard) or REQ-786 (retire append). `_dev/tests/instruction-reading-volume.py` anchor updated for REQ-784's reworded finalization step 5 (`8585b74f`).

## Heavy Verification Plan

Base `b41f5b01d31a3359908fbfdf3c8a228504c51205`, target `41b75a3bc3a55f1c8e795f81c5627fa1e5750216` (`plan-heavy-verification`, manifest `_dev/tests/heavy-lanes.json`, no uncovered paths).

- `do-work-cli-integrations` — argv `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — reason: CLI Go files matched subtree `skills/do-work/tools/do-work-cli` (11 paths)
- `staged-skills` — argv `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — reason: changed paths matched subtree `skills` (13 paths)
- `updater` — argv `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — reason: CLI Go files matched subtree `skills/do-work/tools/do-work-cli` (11 paths)
- `installer` — argv `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — reason: CLI Go files matched subtree `skills/do-work/tools/do-work-cli` (11 paths)

## Heavy Verification Result

Target `41b75a3bc3a55f1c8e795f81c5627fa1e5750216`, execution revision `41b75a3bc3a55f1c8e795f81c5627fa1e5750216` (detached drain checkout, `QUEUE_KANBAN_BROWSER` set), run 2026-12-04T10:01:57Z:

- `do-work-cli-integrations` — executed, exit 0, 93 s
- `staged-skills` — executed, exit 0, 35 s
- `updater` — executed, exit 0, 76 s
- `installer` — executed, exit 0, 33 s

## Lessons Learned

**What worked:** one leaf package for the link model removed the hand-copied tokenizer in retire, so "held as unrewritable" and "rewritten" now come from one scan. Declaring the rewritten documents as transaction targets made finalization's existing commit_paths check carry them with no finalization code.

**What didn't:** the builder's first package run found 12 plan-only tests on plain folders refused (D-08); the whole-module run is what caught it, not the RED tests.

**Worth knowing:** a dirty-document refusal also fires on the integrator's own bookkeeping. A finalization that edits `do-work/lessons-index.md` before a UR-closing finalize is refused LINK-REWRITE-BLOCKED (review F2), so lesson edits for a closing REQ go in after finalization until prepare accepts dirt it will commit. Clarify's UR closure in the publication package still moves records without the rewriter (review F1).

## Orientation

Request-state planning now owns link rewrites for every lifecycle move, through the shared markdownlinks package that cleanup and retire also use; a closing finalization's commit_paths include every rewritten document and the lessons index.

## Timing

Observed 2026-12-04T09:21:30Z to 2026-12-04T10:01:34Z: 40m 04s total, 47m 01s attributed across 5 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 28m 52s | 1 |
| review | 10m 29s | 1 |
| verification-gate | 7m 21s | 2 |
| handback-merge | 19s | 1 |

Slowest stage: builder-work / builder worktree build, 28m 52s, outcome success.
