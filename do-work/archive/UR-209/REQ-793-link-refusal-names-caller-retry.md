---
id: REQ-793
title: '[impact-negligible] Link refusal names each caller''s retry, and stakeholder-answers says planned targets'
status: completed
created_at: 2026-12-04T11:52:23Z
user_request: UR-209
related: [REQ-791, REQ-792]
batch: review-follow-ups-2026-12-04
depends_on: [REQ-792]
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-action-files.md]
write_set: [skills/do-work/tools/do-work-cli/internal/markdownlinks/move_rewrites.go, skills/do-work/tools/do-work-cli/internal/requeststate/state_types.go, skills/do-work/tools/do-work-cli/internal/requeststate/state_plan.go, skills/do-work/tools/do-work-cli/internal/publication/publication_manifest.go, skills/do-work/tools/do-work-cli/internal/finalization/finalization_prepare.go, skills/do-work/tools/do-work-cli/internal/finalization/finalization_apply.go, skills/do-work/tools/do-work-cli/internal/publication/answer_test.go, skills/do-work/tools/do-work-cli/internal/requeststate/state_link_rewrite_test.go, skills/do-work/tools/do-work-cli/internal/finalization/finalization_closure_links_test.go, skills/do-work/actions/stakeholder-answers.md]
impact: impact-negligible
effort_estimate: effort-mechanical
route: B
tdd: true
maintenance: false
claimed_at: 2026-12-04T12:17:53Z
dispatch_at: 2026-12-04T12:23:37Z
estimate:
  p50_active_minutes: 30
  confidence: medium
  calculated_at: 2026-12-04T12:20:13Z
  basis:
    - Route B
    - 10-file write set
    - 3 subsystems involved
    - 4 acceptance criteria
builder_handback_at: 2026-12-04T12:31:30Z
integration_at: 2026-12-04T12:31:40Z
review_at: 2026-12-04T12:43:47Z
kb_status: pending
heavy_verified_at: 2026-12-04T12:43:55Z
heavy_verified_revision: b7b7dab604fe6f6402f264d1155746aa6ad30d1e
commit: b7b7dab604fe6f6402f264d1155746aa6ad30d1e
completed_at: 2026-12-04T12:44:39Z
release_at: 2026-12-04T12:44:39Z
---
# Link Refusal Names Each Caller's Retry, and Stakeholder-Answers Says Planned Targets

## What

The `LINK-REWRITE-BLOCKED` refusal from the shared move-link planner says "the transition moves a file … run the transition again" even when clarify or the defer gate refused. Each caller must name its own retry instead. Also, `skills/do-work/actions/stakeholder-answers.md` Step 7 says "stages only its declared paths"; it should say "planned targets", because the JSON target list includes link rewrites since 0.335.20.

## Why

Verified in code on 2026-12-04:

- `skills/do-work/tools/do-work-cli/internal/markdownlinks/move_rewrites.go` line 97 builds the one reason string: "the transition moves a file these documents link to, and they have uncommitted changes; commit or restore them, then run the transition again". Two callers pass it through unchanged: `internal/requeststate/state_plan.go` line 513 (lifecycle moves) and `internal/publication/publication_manifest.go` line 240 (clarify's answer and the defer gate).
- `skills/do-work/actions/stakeholder-answers.md` Step 7 (around line 88) says "`answer --commit` invocation stages only its declared paths".

Sources: REQ-788 (clarify and defer gate rewrite links to moved records) review finding F1, `do-work/archive/UR-207/REQ-788-clarify-and-defer-gate-rewrite-links-to-moved-records.md`; REQ-790 (auto-manifest refuses a bad earlier merge) review finding F2, `do-work/runs/work-2026-12-04-103429/REQ-790-integration-report.md`.

## Detailed Requirements

- The shared planner keeps the finding code `LINK-REWRITE-BLOCKED`, the blocked paths and the "commit or restore them" action. The retry clause comes from the caller: a lifecycle move names the lifecycle retry, clarify names clarify's retry, the defer gate names its own. The builder picks the mechanism (for example a retry phrase parameter, or the caller appending its own clause) and records it.
- No refusal text from clarify or the defer gate says "transition".
- `stakeholder-answers.md` Step 7 says "planned targets" (or equivalent) instead of "declared paths", so the sentence covers link rewrites. Change only that wording.
- Keep or deliberately update REQ-789's test pin. `internal/finalization/finalization_closure_links_test.go` (around line 261) asserts exactly one evidence line holding both "commit or restore" and "finalize again" (REQ-789 decision D-10). If the inner reason starts to say "finalize again" for the finalization path, that count becomes 2: update the assertion in the same commit and say why in a decision.

## Constraints

- Wording change only. No change to when the refusal fires, which paths block, or the finding code.
- Starts after REQ-792 (retire refreshes lessons-index tokens) completes, because both edit `move_rewrites.go`.

## Builder Guidance

`effort-mechanical`: the files are named above. Read `_dev/primes/prime-action-files.md` before editing `stakeholder-answers.md`.

## Red-Green Proof

**RED prompt/case:** In the existing clarify link-refusal test in `internal/publication/answer_test.go`, assert the refusal evidence does not contain "transition" and does name clarify's retry.
**Why RED now:** The evidence says "run the transition again".
**GREEN when:** The clarify and defer-gate refusals name their own retry and never say "transition"; the lifecycle refusal in `internal/requeststate/state_link_rewrite_test.go` still names the lifecycle retry; `finalization_closure_links_test.go` passes, kept or deliberately updated; `stakeholder-answers.md` Step 7 no longer says "declared paths".
**Validation:** Inferred during capture

## Decisions

- **D-01 (DECIDE & STATE, capture)** — `impact-negligible`: REQ-788's integrator judged the wording "awkward, not misleading", because the finding code, the paths and "commit or restore them" carry the action. Value: honest board filtering. Risk: a clarify user still meets the odd wording until this ships.
- **D-02 (DECIDE & STATE, capture)** — `depends_on: [REQ-792]`. Both REQs edit `internal/markdownlinks/move_rewrites.go`, and the capturing coordinator asked for an edge exactly there. This goes past capture-reference's default (shared files alone add no edge), and the coordinator's explicit ordering wins. Value: no merge conflict. Risk: this REQ waits for REQ-792.
- **D-03 (DECIDE & STATE, capture)** — Both parts stay in one REQ, as the maintainer's option grouped them. The doc part alone is prose-only, but it rides with a code change, so it costs no extra dispatch.
- **D-04 (DECIDE & STATE, pre-dispatch)** — Mechanism: `PlanMoveRewrites` takes the caller's command name as a new second parameter, and the planner builds the one sentence: "the <command> command moves a file these documents link to, and they have uncommitted changes; commit or restore them, then run the <command> command again". The two other `RewriteRefusal` reasons (cannot list, cannot read) stay as they are. Value: the wording keeps one home, which the planner's doc comment already claims, and each caller passes one word. Risk: none beyond a signature change with three call sites. Rejected: each caller appends its own retry clause, which makes three copies of the sentence tail.
- **D-05 (DECIDE & STATE, pre-dispatch)** — Publication passes `string(plan.Operation)`, so clarify says "the answer command" and the defer gate says "the defer-gate command". This keys on the condition (the plan that moves), not a list, so capture-files or release get their own name if they ever move a file (REQ-788 lesson, family `guard-on-one-entry-path`). Value: no "transition" in any publication refusal. Risk: none.
- **D-06 (DECIDE & STATE, pre-dispatch)** — Lifecycle: `requeststate.StateOptions` gains `RetryCommand string`; empty means `string(options.Transition)`. Finalization sets it to "finalize" in both `finalization_prepare.go` and `finalization_apply.go`, so a refused finalization never tells the integrator to run the bare `complete` command, which would go around finalization. The `lifecycleadvance` callers (advance claim/unblock/hold, recover) keep the transition name. Value: every caller sweep result names a real retry. Risk: an `advance` claim refusal says "the claim command"; acceptable for an impact-negligible REQ, and one option line fixes it later.
- **D-07 (DECIDE & STATE, pre-dispatch)** — REQ-789's pin in `finalization_closure_links_test.go` (`assertNamedLessonsIndexRefusal`, about line 255) is kept unchanged. The inner line becomes "lifecycle plan refused: LINK-REWRITE-BLOCKED: the finalize command moves …, then run the finalize command again", which does not contain the substring "finalize again", so exactly one line still holds both "commit or restore" and "finalize again". The helper gains two checks: no evidence line contains "transition", and the LINK-REWRITE-BLOCKED line names "the finalize command". Value: the D-10 pin keeps its meaning. Risk: a later reword to "run finalize again" in the inner line would raise the count to 2; the new check then fails loudly, not silently.
- **D-08 (DECIDE & STATE, pre-dispatch)** — Test names fixed for the probe: `TestClarifyAnswerRefusesWhenALinkingDocumentIsDirty` (extended), `TestDeferGateLinkRefusalNamesTheDeferGateRetry` (new, `answer_test.go`, reuses `seedClarifyClosureLinkFixture` and calls `appendMoveLinkRewrites` with `Operation: OperationDeferGate`), `TestURClosureRefusesWhenALinkingDocumentIsDirty` (extended), `TestClosingFinalizationNamesADirtyLessonsIndexNotInCommitPaths` (extended through its helper). Value: the defer gate gets its first dirty-document test, which REQ-788's lessons named as missing. Risk: none.
- **D-09 (DECIDE & STATE, pre-dispatch)** — Not taken on: REQ-792's report-only finding that the `RefreshLessonsIndexTokens` doc comment (`move_rewrites.go` about lines 102-107) claims every satellite writer calls it. Those lines are not the lines this REQ edits. `skills/do-work/actions/capture.md` line 216 also says "declared paths"; the REQ says change only Step 7, and capture-files plans no moves today.

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 29748 tokens, `slugged: partial` — matches family `guard-on-one-entry-path` (REQ-788's lesson on the shared move-link planner this REQ edits).
- `_dev/primes/lessons-action-files.md` — 9155 tokens, `slugged: partial` — matches "changing action routing … downstream readers" for the `stakeholder-answers.md` edit.

## AI Execution State (P-A-U Loop)

- [x] **[PLAN]:** Follow D-04 to D-08 exactly: the planner takes a command name, request-state passes RetryCommand or the transition, publication passes its operation, finalization sets finalize. Tests first, with the four names fixed by D-08.
- [x] **[APPLY]:** RED commit 21f37ad5 holds only the three test files. GREEN commit 1ad0baa6 holds the six code files and the action file. No change to when the refusal fires, which paths block, or the finding code: the only changed expression is the Reason string, and the two other refusal reasons (cannot list, cannot read) are unchanged.
- [x] **[UNIFY]:** git diff --stat main...HEAD lists exactly the ten Scope files (58 insertions, 11 deletions). git status --short in the worktree is clean. Every hunk read: no debug output; the only comment changes are the planner doc comment and the new field comment. Integrator confirmed the same ten files at merge b7b7dab6.

## Full Context

See `do-work/user-requests/UR-209/input.md` for complete verbatim input.

*Source: "Refusal and doc wording: LINK-REWRITE-BLOCKED says 'the transition' even from clarify or the defer gate. stakeholder-answers.md Step 7 says 'declared paths'. Value: clearer messages. Risk: one test pins the current wording (REQ-789 D-10)."*

---

## Triage

**Route: B** - Medium

**Reasoning:** A wording change across one shared planner, its three Go callers (request-state lifecycle, publication answer/defer gate, finalization through request-state) and one action sentence. The files are named, but the caller sweep and the finalization evidence pin need exploration pointers before building.

**Planning:** Not required

## Plan

**Planning not required** - Route B: Exploration-guided implementation

*Skipped by work action*

## Exploration

Done inline by the pre-dispatch agent at main HEAD `a3c27a21` (REQ-792 released as 0.335.23); the run guide forbids subagents, so no Explore agent ran. Paths are under `skills/do-work/tools/do-work-cli/` unless stated.

**The refusal and its one home.**
- `internal/markdownlinks/move_rewrites.go:48` — `PlanMoveRewrites(repositoryRoot, moveMap, blockingDirtyPaths)`. Line 97 builds the reason "the transition moves a file these documents link to, and they have uncommitted changes; commit or restore them, then run the transition again". The doc comment at lines 38-47 says the planner owns "the refusal wording"; keep that true (D-04). Lines 57 and 70 are the two other refusal reasons; leave them.
- Lines 100-107 are the `RefreshLessonsIndexTokens` doc comment REQ-792 grew; not this REQ's lines (D-09).

**Caller sweep (every call site of `PlanMoveRewrites`, grep at HEAD).**
- `internal/requeststate/state_plan.go:487` `planLinkRewrites`, call at line 498, refusal passed through at line 513 with `refuse(markdownlinks.LinkRewriteBlockedCode, refusal.Reason, refusal.Paths...)`. `plan.Options` is a `StateOptions` (`internal/requeststate/state_types.go:38`, `Transition` field at line 39). The refusal reaches the user through `refusalResult` at `internal/requeststate/state_apply.go:861`, which already sets `NextArgv` to `do-work-cli <transition> REQ-NNN`.
- `internal/publication/publication_manifest.go:216` `appendMoveLinkRewrites`, call at line 232, refusal at line 240. Every publication plan passes it through `finalizePlan` (line 144). `plan.Operation` is an `OperationName` (`internal/publication/publication_types.go:13-16`: capture-files, answer, release, defer-gate). `refusalResult` at `internal/publication/publication_commands.go:453` puts `refusal.Reason` in `Evidence[0]`.
- Finalization reaches the planner through request-state: `internal/finalization/finalization_prepare.go:145` builds `StateOptions` and wraps a refusal at line 161 as `lifecycleRefusalError` ("lifecycle plan refused: CODE: reason", line 44). `internal/finalization/finalization_commands.go:344` `withLifecycleRefusalPaths` appends its own line "commit or restore each named path, …, then run finalize again: <paths>". The resume path `internal/finalization/finalization_apply.go:275` builds a second `StateOptions` and returns "CODE: reason" at line 287.
- Other `requeststate.BuildPlan` callers keep the default (D-06): `internal/lifecycleadvance/queue_commands.go:160,216,234,694`, `internal/lifecycleadvance/recovery_commands.go:125`, `internal/repairvalidation/already_green.go:255`.

**Tests that hold the current behaviour.**
- `internal/publication/answer_test.go:1188` `TestClarifyAnswerRefusesWhenALinkingDocumentIsDirty`; fixture `seedClarifyClosureLinkFixture` at line 1109 (dirty `docs/notes.md` links `do-work/queue/REQ-2-follow-up.md`), plan builder `clarifyClosureAnswerPlan` at line 1130. No defer-gate dirty-document test exists (REQ-788 Lessons Learned).
- `internal/requeststate/state_link_rewrite_test.go:92` `TestURClosureRefusesWhenALinkingDocumentIsDirty` (transition `complete`).
- `internal/finalization/finalization_closure_links_test.go:212` `TestClosingFinalizationNamesADirtyLessonsIndexNotInCommitPaths` and helper `assertNamedLessonsIndexRefusal` at line 251: counts exactly one line with `LINK-REWRITE-BLOCKED` and exactly one with both "commit or restore" and "finalize again" (REQ-789 D-10). D-07 keeps it.
- No test or doc anywhere else holds "run the transition again" (grep over `skills/` and `_dev/`: only `move_rewrites.go` and old CHANGELOG entries).

**The doc sentence.** `skills/do-work/actions/stakeholder-answers.md:88` (Step 7): "Step 5's `answer --commit` invocation stages only its declared paths …". Change "its declared paths" to "its planned targets"; the next sentence already says "Verify the JSON target list". Read `_dev/primes/prime-action-files.md` first.

**Lessons read.** REQ-788 Lessons Learned (key the rule on the chokepoint; defer gate lacks a dirty test); REQ-789 D-10 and its Worth-knowing note on the count pin; `lessons-do-work-cli.md` bullets of families `guard-on-one-entry-path` and `rule-direction-checked-against-callers` (sweep every caller before choosing a rule's direction).

*Generated by pre-dispatch agent (inline exploration)*

## Scope

**Files I will touch:**
- `skills/do-work/tools/do-work-cli/internal/markdownlinks/move_rewrites.go` (modify) — new command-name parameter on PlanMoveRewrites; the blocked reason names that command twice; doc comment updated
- `skills/do-work/tools/do-work-cli/internal/requeststate/state_types.go` (modify) — StateOptions gains RetryCommand
- `skills/do-work/tools/do-work-cli/internal/requeststate/state_plan.go` (modify) — planLinkRewrites passes RetryCommand, or the transition name when empty
- `skills/do-work/tools/do-work-cli/internal/publication/publication_manifest.go` (modify) — appendMoveLinkRewrites passes the plan's operation name
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_prepare.go` (modify) — StateOptions sets RetryCommand to finalize
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_apply.go` (modify) — StateOptions sets RetryCommand to finalize
- `skills/do-work/tools/do-work-cli/internal/publication/answer_test.go` (modify) — extended clarify test; new defer-gate refusal test
- `skills/do-work/tools/do-work-cli/internal/requeststate/state_link_rewrite_test.go` (modify) — extended lifecycle refusal test
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_closure_links_test.go` (modify) — helper gains two checks; the REQ-789 count pin stays
- `skills/do-work/actions/stakeholder-answers.md` (modify) — Step 7 says planned targets

**Files I will NOT touch:** `skills/do-work/actions/capture.md` (same phrase, out of scope per the REQ), the `RefreshLessonsIndexTokens` doc comment, the `lifecycleadvance` and `repairvalidation` callers, `internal/publication/publication_manifest_test.go`, `VERSION`, `skills/do-work/CHANGELOG.md`, anything under `do-work/` except the hand-back and progress log.

**Acceptance criteria (restated from REQ):**
- [ ] The shared planner keeps the code `LINK-REWRITE-BLOCKED`, the blocked paths and "commit or restore them"; the retry comes from the caller (lifecycle, clarify, defer gate, finalize each name their own).
- [ ] No refusal text from clarify or the defer gate says "transition".
- [ ] `stakeholder-answers.md` Step 7 says "planned targets" instead of "declared paths", and nothing else in that file changes.
- [ ] REQ-789's test pin in `finalization_closure_links_test.go` passes, kept or deliberately updated with a recorded decision (D-07: kept).
- [ ] Wording only: when the refusal fires, which paths block, and the finding code do not change.

## Pre-Flight

**Git:** ✓ Clean outside `do-work/` at `aa02eccc` (main HEAD, REQ-791's finalization and 0.335.24 release); only the claimed working file, the run directory and the untracked `do-work/inbox/` suggestion are changed
**Tests baseline:** ✓ Focused probe green (`bash do-work/runs/work-2026-12-04-115416/REQ-793-preflight-probe.sh`: 8 existing tests); repository gate `bash _dev/tests/maintainer-verify.sh` exit 0 (161s) at `9247ac30` (REQ-791's merge and this REQ's builder base, run by REQ-791's integrator). Since that merge only release files, one lesson, the lessons index and `do-work/` records changed; no code
**Dependencies:** ✓ None added

*Checked by work action (coordinator; the builder was dispatched at 2026-12-04T12:23:37Z from `9247ac30`, and this record waited for REQ-791's integrator to leave the shared baseline file)*

## Implementation Summary

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/markdownlinks/move_rewrites.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/requeststate/state_types.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/requeststate/state_plan.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/publication/publication_manifest.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_prepare.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_apply.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/publication/answer_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/requeststate/state_link_rewrite_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_closure_links_test.go` (modified)
- `skills/do-work/actions/stakeholder-answers.md` (modified)

**What was done:** The shared move-link planner PlanMoveRewrites takes the caller's command name as a new second parameter and builds the one dirty-document reason from it: "the <command> command moves a file these documents link to, and they have uncommitted changes; commit or restore them, then run the <command> command again". Request-state passes its new RetryCommand option, or the transition name when it is empty; publication passes its operation name (answer, defer-gate); both finalization paths set RetryCommand to finalize. The finding code, the blocked paths and the two other refusal reasons are unchanged. Two tests were extended, one helper gained two checks (REQ-789's count pin is unchanged, D-07), and one new defer-gate test was added. stakeholder-answers Step 7 now says "planned targets" instead of "declared paths".

## Decisions (from the builder hand-back)

- **D-10 (DECIDE & STATE)** — RetryCommand sits after RecordCommitHashOnly, in the struct's commented-field section, not second after Transition. A commented field right after Transition makes gofmt break the alignment block and rewrite the Transition line too. Value: a two-line diff that matches how the struct already documents fields. Risk: none; field order has no effect on keyed literals.
- **D-11 (DECIDE & STATE)** — Call-site sweep after the change (grep PlanMoveRewrites( and StateOptions{ over the module, go vet ./... clean). PlanMoveRewrites has exactly two callers: requeststate/state_plan.go and publication/publication_manifest.go. StateOptions literals outside tests: finalization_prepare.go:145 and finalization_apply.go:275 set "finalize". These keep the default (the transition name): requeststate/state_commands.go:41 (the lifecycle commands themselves: claim, recover-claim, unblock, complete, fail, cancel), lifecycleadvance/queue_commands.go:160,216,234 (hold, unblock, claim through applyQueueState at line 690), lifecycleadvance/recovery_commands.go:125, repairvalidation/already_green.go:255. Test literals in requeststate/*_test.go keep the default. No caller outside the Exploration sweep. Value: every caller is accounted for. Risk: none found.

## Discovered Tasks

*(from the builder hand-back)*

- Inherited from D-06: when advance (claim, unblock, hold) or recover reaches a dirty linking document, the refusal says "the claim command" or, for a hold, "the hold-archive-collision command", which is an internal transition name and not a CLI command. Whether a hold moves a file at all was not checked. One RetryCommand: "advance" line per lifecycleadvance literal would fix it if it matters. -> report only

*(from the review, integrator-judged)*

- Review F1 (narrows the builder item above): holds and unblock plan no move, so only advance claim, recover and recover-finalization can show this refusal, and they name the real inner commands claim, recover-claim and finalize rather than the outer command -> report only
- Review F5: retire.md Step 4 does not say that retire refreshes the lessons-index Tokens cell of each satellite it rewrites (REQ-792) -> report only

## Qualification

**Gate records:** `advance --diff-range aec36e3a..b7b7dab6` returned success: qualify satisfied (P-A-U ticked, no debug artifacts) and scope-drift satisfied (declared and touched sets match).

**Requirement trace (diff aec36e3a..b7b7dab6, 10 files, 58 insertions, 11 deletions):**
- The planner keeps the code, the paths and "commit or restore them"; the retry comes from the caller: move_rewrites.go now takes a command name and formats it into the one blocked reason; the code constant and the Paths field are unchanged. Request-state passes RetryCommand or the transition name (state_plan.go), publication passes its operation name (publication_manifest.go), both finalization literals set finalize (finalization_prepare.go, finalization_apply.go). Met.
- No clarify or defer-gate refusal says "transition": publication operations are capture-files, answer, release and defer-gate, none of which contains "transition"; the extended clarify test and the new defer-gate test assert it. Met.
- stakeholder-answers Step 7 says "planned targets": the action-file hunk is that one word pair only. Met.
- REQ-789's count pin: the inner line now says "run the finalize command again", which does not hold the substring "finalize again", so the count of one stays; the helper gained two checks and its two counts are unchanged (D-07). Met.
- Wording only: the blocked branch condition, the blockingDirtyPaths callbacks and the two other refusal reasons are byte-identical. Met.

**Scope comparison:** declared 10 files = touched 10 files. No file outside Scope. CHANGELOG and VERSION untouched by the branch.

**RED re-check:** the RED commit 21f37ad5 touches only the three test files; the four named tests, run from a git archive export of that commit, all fail with "the transition moves a file … run the transition again" (integrator re-run 2026-12-04).

## Testing

**Tests run:** repository gate `bash _dev/tests/maintainer-verify.sh` at merge b7b7dab6 in the detached run checkout (stage reuse off), exit 0, 168 s, first run, 1-minute load 4.97 at start (slowest do-work-cli test file 20.50 s, under the 30 s budget). The REQ probe `do-work/runs/work-2026-12-04-115416/REQ-793-probe.sh` passed through `advance`, which recorded the green gate.
**Result:** pass.
**Red-green validation (tdd):** RED 21f37ad5 touches only the three test files. Integrator re-run from a git archive export of that commit: TestClarifyAnswerRefusesWhenALinkingDocumentIsDirty, TestDeferGateLinkRefusalNamesTheDeferGateRetry, TestURClosureRefusesWhenALinkingDocumentIsDirty and TestClosingFinalizationNamesADirtyLessonsIndexNotInCommitPaths all fail with "the transition moves a file … run the transition again". All four pass at the merge (gate and probe).
**New/updated tests:** one new test (the defer-gate refusal names the defer-gate retry, the defer gate's first dirty-document test), two extended tests, one helper with two added checks; REQ-789's count pin unchanged.
**Heavy verification plan:** range aec36e3ad39481849f66b98627f69e3c9164842d..b7b7dab604fe6f6402f264d1155746aa6ad30d1e; lanes do-work-cli-integrations, staged-skills, updater, installer (each `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane <lane>`; reason: changed files under skills/do-work/tools/do-work-cli, and stakeholder-answers.md under skills for staged-skills).

## Review

Reviewer: Gemini 4 Neon (high), T3 delegate, read-only; full report `do-work/runs/work-2026-12-04-115416/REQ-793-review.md`.

**Overall: 98%** | 2026-12-04T12:43:47Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 96% |
| Test Adequacy | 96% |
| Scope | 100% |
| Risk | None |
| Acceptance | Pass |

Checks (a) to (h) passed: two production callers only, only the reason string changed, both finalization literals say finalize and REQ-789's pin holds (the composed evidence was traced), RED touched tests only, Step 7 is true, zero unrequested helpers, options, files or decorative tests. The entry-path sweep covered every caller: every shown command is a real CLI command; hold and unblock plan no move, so "the hold-archive-collision command" can never be shown.

**Findings (each verified against the code by the integrator):**
- F1: advance claim and recover show the inner commands claim and recover-claim, and recover-finalization shows finalize; all real commands, the outer wrapper is not named — impact-negligible → report only (supersedes the builder's hold concern, which the reviewer disproved).
- F2: `skills/do-work/actions/cleanup.md` still said mixed stale runs are refused and that a changed run always stays whole (stale since REQ-791) — fixed by the integrator in the Restatement Sweep (D-12).
- F3: `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` said only entirely untracked run scratch is non-rollback (stale since REQ-791) — fixed (D-12).
- F4: `skills/do-work/docs/cleanup-guide.md` said "Mixed or durable dirty targets remain refused" without scoping it to consumed runs — fixed (D-12).
- F5: `skills/do-work/actions/retire.md` Step 4 does not mention the lessons-index token refresh REQ-792 added; an omission, not a contradiction — report only.

Nothing rejected. **Verdict:** Approve.

## Decisions (integrator)

- **D-12 (DECIDE & STATE, integration)** — The UR-209 Restatement Sweep fixes F2, F3 and F4 inside this finalization's commit: each restates the stale-run sweep as it was before REQ-791 and is now wrong, verified in cleanup_apply.go and cleanup_stale_runs.go. F5 is an omission and F1 names real commands, so both stay report only. Value: shipped cleanup prose matches the code in the same release. Risk: prose only; no behavior change.

## Heavy Verification Plan

Base aec36e3ad39481849f66b98627f69e3c9164842d, target b7b7dab604fe6f6402f264d1155746aa6ad30d1e.
- do-work-cli-integrations: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — changed files match subtree skills/do-work/tools/do-work-cli (9 reasons)
- staged-skills: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — changed files match subtree skills (10 reasons)
- updater: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — changed files match subtree skills/do-work/tools/do-work-cli (9 reasons)
- installer: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — changed files match subtree skills/do-work/tools/do-work-cli (9 reasons)

## Heavy Verification Result

Target b7b7dab604fe6f6402f264d1155746aa6ad30d1e, execution revision b7b7dab604fe6f6402f264d1155746aa6ad30d1e, no lane skipped.
- do-work-cli-integrations: executed, exit 0, 92 s
- staged-skills: executed, exit 0, 38 s
- updater: executed, exit 0, 75 s
- installer: executed, exit 0, 33 s

## Lessons Learned

- **What worked:** the pre-dispatch decisions fixed the mechanism, the caller list and the count-pin reasoning, so the build was mechanical and the review found no defect in the change.
- **What didn't:** the builder could not tell whether a hold moves a file and reported a possible bad command name; the reviewer settled it from the transition switch in state_plan.go (holds and unblock never move).
- **Worth knowing:** a shared planner that owns a refusal sentence must take the caller's name; the wave-end Restatement Sweep found three REQ-791 prose copies that its own review did not.

## Orientation

The move-link planner in markdownlinks owns every dirty-document refusal sentence; callers (request-state lifecycle, publication answer and defer gate, finalization) pass the command name the user should run again.

## Timing

Observed 2026-12-04T12:18:13Z to 2026-12-04T12:43:48Z: 25m 35s total, 30m 34s attributed across 7 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| review | 10m 43s | 1 |
| builder-work | 7m 53s | 1 |
| verification-gate | 6m 58s | 2 |
| exploration-preflight | 2m 33s | 1 |
| planning | 2m 15s | 1 |
| handback-merge | 12s | 1 |

Slowest stage: review / code review, 10m 43s, outcome success.
