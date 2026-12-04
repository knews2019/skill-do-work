---
id: REQ-793
title: '[impact-negligible] Link refusal names each caller''s retry, and stakeholder-answers says planned targets'
status: claimed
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

- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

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
