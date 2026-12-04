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
write_set: [skills/do-work/tools/do-work-cli/internal/markdownlinks/move_rewrites.go, skills/do-work/tools/do-work-cli/internal/requeststate/state_plan.go, skills/do-work/tools/do-work-cli/internal/publication/publication_manifest.go, skills/do-work/tools/do-work-cli/internal/publication/answer_test.go, skills/do-work/tools/do-work-cli/internal/requeststate/state_link_rewrite_test.go, skills/do-work/tools/do-work-cli/internal/finalization/finalization_closure_links_test.go, skills/do-work/actions/stakeholder-answers.md]
impact: impact-negligible
effort_estimate: effort-mechanical
tdd: true
maintenance: false
claimed_at: 2026-12-04T12:17:53Z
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

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 29486 tokens, `slugged: partial` — matches family `guard-on-one-entry-path` (REQ-788's lesson on the shared move-link planner this REQ edits).
- `_dev/primes/lessons-action-files.md` — 9155 tokens, `slugged: partial` — matches "changing action routing … downstream readers" for the `stakeholder-answers.md` edit.

## AI Execution State (P-A-U Loop)

- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

## Full Context

See `do-work/user-requests/UR-209/input.md` for complete verbatim input.

*Source: "Refusal and doc wording: LINK-REWRITE-BLOCKED says 'the transition' even from clarify or the defer gate. stakeholder-answers.md Step 7 says 'declared paths'. Value: clearer messages. Risk: one test pins the current wording (REQ-789 D-10)."*
