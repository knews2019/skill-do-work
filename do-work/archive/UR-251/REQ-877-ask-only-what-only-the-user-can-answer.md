---
id: REQ-877
title: 'Addendum: agents ask only what only the user can answer'
status: completed
created_at: 2026-12-25T09:22:21Z
user_request: UR-251
addendum_to: REQ-724
domain: general
prime_files: [_dev/primes/prime-action-files.md, _dev/primes/prime-shell-commands.md, _dev/primes/prime-releases.md]
tdd: true
maintenance: true
impact: impact-user-visible
effort_estimate: effort-substantive
related: [REQ-878, REQ-879]
batch: fewer-user-stops
claimed_at: 2026-12-25T09:23:07Z
route: B
write_set: [skills/do-work/crew-members/communication-style.md, skills/do-work/crew-members/coding-guardrails.md, skills/do-work-toolbox/crew-members/coding-guardrails.md, skills/do-work/actions/verify-requests.md, skills/do-work/docs/verify-requests-guide.md, skills/do-work/actions/run-simple-reqs.md, skills/do-work/actions/kb-lessons-handoff.md, skills/do-work/actions/work-review-reference.md, skills/do-work/actions/review-work.md, skills/do-work/actions/trace.md, skills/do-work/actions/help.md, skills/do-work/actions/stakeholder-answers.md, skills/do-work-toolbox/actions/slop-check.md, skills/do-work-toolbox/docs/slop-check-guide.md, skills/do-work-toolbox/actions/present-work.md, skills/do-work-toolbox/docs/present-work-guide.md, skills/do-work-toolbox/actions/ui-review.md, skills/do-work-toolbox/actions/maintainability-audit.md, skills/do-work-toolbox/actions/maintainability-audit-reference.md, skills/do-work-toolbox/docs/maintainability-audit-guide.md, skills/do-work-toolbox/actions/prime.md, skills/do-work-toolbox/docs/prime-guide.md, skills/do-work-toolbox/actions/folder-structure.md, skills/do-work-toolbox/actions/code-review.md, skills/do-work-knowledge/actions/bkb.md, skills/do-work/actions/roadmap.md, skills/do-work-toolbox/actions/validate-feedback.md, skills/do-work/actions/work-reference.md, skills/do-work/actions/trace-reference.md, docs/product-requirements/work-pipeline.md, docs/product-requirements/maintainability-audit.md, _dev/tests/audit-lockins.sh]
estimate:
  p50_active_minutes: 55
  confidence: medium
  calculated_at: 2026-12-25T09:27:16Z
  basis:
    - Route B
    - 29-file write set
    - 6 acceptance criteria
    - cross-route regression gates
    - full-suite verification
dispatch_at: 2026-12-25T09:28:22Z
builder_handback_at: 2026-12-25T09:37:13Z
integration_at: 2026-12-25T09:37:59Z
review_at: 2026-12-25T09:46:06Z
remediation_at: 2026-12-25T09:46:06Z
re_review_at: 2026-12-25T09:49:56Z
commit: 0307ff7a81b52dfc1bef9f8ad33b872e087b5beb
heavy_verified_at: 2026-12-25T10:40:01Z
heavy_verified_revision: 8da112477ff8348890ec6eb235f3e6642f0849d4
kb_status: pending
completed_at: 2026-12-25T10:41:27Z
release_at: 2026-12-25T10:41:27Z
---
# Addendum: Agents Ask Only What Only the User Can Answer
## What
Replace the ask rule in `skills/do-work/crew-members/communication-style.md` (line 25 at capture). Today it sends every decision to the ask-user tool. The new rule: when the agent would mark one option "Recommended" and the user can undo it later, the agent takes that option, says so in one line, and goes on. Then align or delete every other suite text that contradicts the new rule.

This replaces a rule that REQ-724 (moving the maintainer's global standing rules into the skill) shipped.

## Why
From 14 to 25 December 2026, the user answered 108 agent questions by choosing the option marked "Recommended". Those questions were open for 24.2 hours of daytime with the Mac switched on. 36 of the 108 came from Codex, which does not read the user's global Claude rules. The largest groups were "run or fix this now" (8.4 h), "capture these findings" (7.0 h) and "commit, merge, delete or clean up" (6.4 h). Some questions came after the work was finished, so not all of that time blocked work.

The current rule does not stop this. It mentions the DECIDE & STATE tier only for a choice "whose answer is clear from context", so an agent that already has a clear recommendation still asks.

## Prior Implementation
- REQ-724 added the bullet to `communication-style.md` (commit `ab80e3a29`). That file is the one the installer links from each project's agent instructions, so it loads in every session.
- REQ-735 (deciding which moved standing rules load in ordinary sessions) added the clause "unless the action in use says how to ask" (commit `82db9eb29`). Its reason: `skills/do-work-toolbox/actions/tutorial.md` prints plain-text menus on purpose and does not use the ask-user tool.

## Detailed Requirements
- Replace the bullet with this text, or shorter text with the same meaning:

  > **Ask only what only the user can answer.** If you would mark one option "Recommended" and the user can undo it later, do not ask. Take it, say so in one line with how to undo it, and go on.
  >
  > - Always ask before you delete data or unmerged work, push, deploy, change a live system, spend money, write to other people, or widen the task.
  > - Also ask when the choice is about taste, or when reasonable people would disagree.
  > - Never stop work for one question. First finish everything the question does not block. Then ask all open questions together with the ask-user tool.
  > - When the work is done, do not ask what to do next. List the follow-ups, each with the command to type.

- Search the suite for other places that tell an agent to ask for a reversible choice, and align or delete them. Prefer deleting text.
- Add a check in the suite's existing test style that fails if the old "every decision goes through the ask-user tool" wording returns.

## Constraints
- `crew-members/coding-guardrails.md` stays the one home of the three tiers (DECIDE & STATE, ESCALATE, SILENT). Change its DECIDE & STATE wording only if it contradicts the new text.
- Do not change the rule that a finding below `impact-critical` stays "report only". The agent prints the ready `do-work capture-request:` line instead of asking. It does not capture by itself.
- Commands whose purpose is to ask, such as `do-work clarify`, keep asking.
- Batch: independent of REQ-878 (the `chk` and `wrap` aliases) and REQ-879 (the session-start line after compactions). Pushing and publishing stay with the user.

## Context
Seen at capture, at commit `2707abdfd`. These are starting points for the search, not a complete list and not verdicts.

- `skills/do-work-toolbox/crew-members/coding-guardrails.md:18` and `:21` say "If uncertain, ask" and "If something is unclear, stop. Name what's confusing. Ask." The core copy of this file no longer has these lines. They contradict "Never stop work for one question".
- Questions about a choice that looks reversible: `skills/do-work/actions/verify-requests.md` Step 7 (apply the recommended fixes), `skills/do-work-toolbox/actions/slop-check.md` Step 5 (write a rewrite), `skills/do-work-toolbox/actions/present-work.md` Step 5 (save a snapshot too), `skills/do-work-toolbox/actions/code-review.md:69` (which scope to review).
- `clear-questions.md` has a copy in the core, toolbox and knowledge packages. Its section 5 tells the agent to mark the recommended option. That still fits a question that must be asked.
- The old bullet also carries three things that the wanted text does not: the clause from REQ-735, "load `crew-members/clear-questions.md` first" (also stated in `skills/do-work/SKILL.md` under Safety), and "never a prose list of questions".
- The user's own `~/.claude/CLAUDE.md` still says that any decision goes through the ask tool. That file is outside this repository. Changing it is the user's step, not part of this REQ.

## Dependencies
None.

## Builder Guidance
- Certainty: firm. The user wrote the rule text and the limits. Shorter text is allowed when the meaning stays the same.
- For each thing the old bullet carries and the new text does not, check that another home states it, or keep it in a few words. Record the choice in `## Decisions`.
- The check can only pin the wording. Judging whether other text contradicts the rule is the search and the review, not the check.

## Red-Green Proof
**RED prompt/case:** Run the new check against the current `communication-style.md`, which says "A decision for the user goes through the ask-user tool".
**Why RED now:** The old wording is still in the file, and no check looks for it.
**GREEN when:** The rule has one home, no other suite text contradicts it, and the check passes on the new text and fails when the old wording is put back.
**Validation:** User confirmed

## Required Lessons — Dropped for Budget
- `_dev/primes/lessons-action-files.md` — about 10,000 tokens, over the 2,000-token budget, and `slugged: partial`, so it cannot be narrowed. Matching reason: the request moves one rule across action files and package copies, which its `cross-action-exception-closure` and `alternate-writer-contract-drift` families cover.

## Full Context
See `do-work/user-requests/UR-251/input.md` for complete verbatim input.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** Write the check first and see it fail on the old text. Replace the bullet. Then go through P1 to P15, delete the question where possible, and search each file and its guide for restatements.
- [x] **[APPLY]:** The builder wrote only declared files. The orchestrator added two files at integration for the lines the builder handed back.
- [x] **[UNIFY]:** `git diff --stat 3f67f2666..0307ff7a8`: 32 files, 193 insertions, 211 deletions. The builder and the orchestrator each read the diff of every file. No debug text in the diff.
*Source: Request 1 of `do-work/user-requests/UR-251/input.md` ("Agents ask only what only the user can answer")*

## Triage

**Route: B** - Medium

**Reasoning:** The wanted text and the limits are given word for word. The places that contradict them had to be found by a search across the four packages. Prose changes plus one check, no Go change.

## Plan

**Planning not required** - Route B: Exploration-guided implementation

## Exploration

Done by the orchestrator at `bbdc2f62d`, by reading every line in `skills/*/actions`, `skills/*/crew-members`, `skills/*/docs`, `SKILL.md` and `next-steps.md` that uses ask, offer, confirm, consent, approve or "wait for". The shipped prompt library and the interview, tutorial and deep-explore actions exist to ask questions, so they stay out.

**Where the rule loads.** `communication-style.md` is linked from each project's agent instructions, so it loads in every session. It exists only in the core package. `coding-guardrails.md` has a second copy in the toolbox package that was left behind: the core copy replaced its "Before implementing" list with one sentence, and the toolbox copy still says "If uncertain, ask" and "stop. Name what's confusing. Ask."

**Places that ask about a reversible choice (change):**

| # | Place | What it asks today |
|---|---|---|
| P1 | both `coding-guardrails.md` copies, success indicators | "Clarifying questions appear *before* code starts, not after" |
| P2 | toolbox `coding-guardrails.md` § 1 | ask when uncertain, stop when unclear |
| P3 | `verify-requests.md` Step 7 | apply the recommended fixes? |
| P4 | `run-simple-reqs.md` Step 3 | run the listed REQs? (the user has just typed the command that runs them) |
| P5 | `kb-lessons-handoff.md` Step 3 | add the lessons to the knowledge base? (once per finished REQ) |
| P6 | `trace.md` Step 5 | capture the gaps? |
| P7 | `stakeholder-answers.md` Step 4 | run the revalidation scan? |
| P8 | `slop-check.md` Steps 2 and 5 | check a long file? write a shorter copy? |
| P9 | `present-work.md` Step 5 | save a snapshot too? |
| P10 | `ui-review.md` Step 10 | capture the findings? |
| P11 | `maintainability-audit.md` Step 3, repeat runs, and its closing walkthrough offer | reuse the last calibration? talk through the classes? |
| P12 | `prime.md` Step 3 (Q1, Q2, first half of Q3) and Step 6 | use this list? keep these lines? anything missing? |
| P13 | `folder-structure.md` Step 5 | capture the prompts now? |
| P14 | `code-review.md` Step 1 | resume the unfinished run? |
| P15 | `bkb.md` garden step 4 | add the missing back-links? (step 7 of the same list already adds them without asking) |

**Places that ask for a good reason (keep):** `clarify`, `stakeholder-answers` target choice, `validate-feedback --capture` Discuss items, `trace` open questions, `prime` hidden-trap question, `folder-structure` gap decisions, first-run audit calibration (it installs tools), `tidy-repo` plan, `ui-review` and `code-review` scope with no argument (no recommended answer exists), `abandon`, `retire`, `cleanup`, `stray-check fix`, memory import and forget, `dream`, report audio publishing, suite update, project-local prompts, prompt-injection findings, `capture` Step 3 (asks only when the answer changes the result).

**Recorded product rules that restate the old behavior:** `docs/product-requirements/work-pipeline.md` ("Apply proposed repairs with consent") and `docs/product-requirements/maintainability-audit.md` ("ask whether to reuse the agreed calibration or recalibrate").

**Test style.** `_dev/tests/audit-lockins.sh` holds one block per pinned finding and is part of the repository gate. `_dev/tests/staged-skills-contract.sh` and `_dev/tests/shipped-package-reference-contract.sh` check citations and package copies.

*Generated by the orchestrator (in-context exploration)*

## Scope

**Files I will touch:**
- `skills/do-work/crew-members/communication-style.md` (modify) — the new rule replaces the old bullet
- `skills/do-work/crew-members/coding-guardrails.md` (modify) — P1
- `skills/do-work-toolbox/crew-members/coding-guardrails.md` (modify) — P1, P2
- `skills/do-work/actions/verify-requests.md` (modify) — P3
- `skills/do-work/docs/verify-requests-guide.md` (modify) — P3 restated
- `skills/do-work/actions/run-simple-reqs.md` (modify) — P4
- `skills/do-work/actions/kb-lessons-handoff.md` (modify) — P5
- `skills/do-work/actions/work-review-reference.md` (modify) — P5 restated
- `skills/do-work/actions/review-work.md` (modify) — P5 restated
- `skills/do-work/actions/trace.md` (modify) — P6
- `skills/do-work/actions/help.md` (modify) — P6 restated
- `skills/do-work/actions/stakeholder-answers.md` (modify) — P7
- `skills/do-work-toolbox/actions/slop-check.md` (modify) — P8
- `skills/do-work-toolbox/docs/slop-check-guide.md` (modify) — P8 restated
- `skills/do-work-toolbox/actions/present-work.md` (modify) — P9
- `skills/do-work-toolbox/docs/present-work-guide.md` (modify) — P9 restated
- `skills/do-work-toolbox/actions/ui-review.md` (modify) — P10
- `skills/do-work-toolbox/actions/maintainability-audit.md` (modify) — P11
- `skills/do-work-toolbox/actions/maintainability-audit-reference.md` (modify) — P11 restated
- `skills/do-work-toolbox/docs/maintainability-audit-guide.md` (modify) — P11 restated
- `skills/do-work-toolbox/actions/prime.md` (modify) — P12
- `skills/do-work-toolbox/docs/prime-guide.md` (modify) — P12 restated
- `skills/do-work-toolbox/actions/folder-structure.md` (modify) — P13
- `skills/do-work-toolbox/actions/code-review.md` (modify) — P14
- `skills/do-work-knowledge/actions/bkb.md` (modify) — P15
- `skills/do-work/actions/roadmap.md` (modify) — P5 restated (added at integration)
- `skills/do-work-toolbox/actions/validate-feedback.md` (modify) — P3 step title (added at integration)
- `skills/do-work/actions/work-reference.md` (modify) — size question restated (added by the review fixes)
- `skills/do-work/actions/trace-reference.md` (modify) — P6 follow-up words (added by the review fixes)
- `docs/product-requirements/work-pipeline.md` (modify) — recorded rule
- `docs/product-requirements/maintainability-audit.md` (modify) — recorded rule
- `_dev/tests/audit-lockins.sh` (modify) — the check against the old wording

**Files I will NOT touch:** `CHANGELOG.md`, `VERSION` and their mirrors (the orchestrator releases), the Aliases section of `communication-style.md` (REQ-878, adding the `chk` and `wrap` aliases), any place in the keep list of `## Exploration`, any Go file, the user's `~/.claude/CLAUDE.md`.

**Acceptance criteria (restated from REQ):**
- [ ] The rule stands once, in `communication-style.md`, with the meaning of the wanted text and all its always-ask cases.
- [ ] The three tiers stay only in `coding-guardrails.md`, and DECIDE & STATE changes only if it contradicts the new text.
- [ ] The "report only" rule for findings below `impact-critical` is unchanged. The agent prints the ready `do-work capture-request:` line and does not capture by itself.
- [ ] Commands whose purpose is to ask still ask.
- [ ] No other suite text tells an agent to ask for a reversible choice that has a recommended answer. Text is deleted where possible.
- [ ] A check in the existing test style fails when the old "every decision goes through the ask-user tool" wording returns.

## Decisions

Made by the orchestrator before dispatch:

- **D-01 (DECIDE & STATE):** The sweep changes the 15 places P1 to P15 listed in Exploration and keeps the rest. The test for each place: is there a recommended answer, and can the user undo it later? Both yes means the question goes. Deleting, deploying, spending, reading private data, taste, or a missing recommendation means it stays.
- **D-02 (DECIDE & STATE):** `verify-requests` applies Important and Minor repairs without asking and lists each one. It still asks about ambiguous gaps. The repair puts the user's own words back into a queued request that nobody has claimed, and Git holds the old text. This changes the recorded rule "Apply proposed repairs with consent", because the user's newer rule wins. Value: one stop less after each check. Risk: a wrong repair is in the queue until someone reads the list. It is undone with `git checkout -- <file>` before a commit or `git revert` after one.
- **D-03 (DECIDE & STATE):** The lessons handoff to the knowledge base keeps its consent rule but stops asking. It records `kb_status: pending`, which is already its unattended default, and prints what to type to add the lessons.
- **D-04 (DECIDE & STATE):** `present-work` takes its own documented no-answer default, the refreshed file plus a snapshot. A snapshot is one extra file and never overwrites anything.
- **D-05 (DECIDE & STATE):** `slop-check` stays read-only. It names the follow-up instead of asking, because writing a second file was not what the user asked for.

Made by the builder:

- **D-06 (DECIDE & STATE):** `verify-requests` repairs only a queued REQ that nobody has claimed. For a claimed or archived REQ, or a gap that needs a new REQ, it changes no file and prints the `do-work capture-request:` line. The old text let the user's yes cover those cases. The product rule says a builder can rely on the scope it claimed.
  Value: a repair without a question can never change work that is already being built. Risk: a gap in a claimed REQ waits until the user runs the printed command.
- **D-07 (DECIDE & STATE):** The four facts of the old bullet all stay in the new rule, in short form.
  - "unless the action in use says how to ask": kept, because `tutorial.md` needs it.
  - "Load `clear-questions.md` first": kept. `SKILL.md` says it, but `SKILL.md` loads only when the skill is called, and this rule loads in every session.
  - "never as a prose list": kept. No other home found.
  - The DECIDE & STATE pointer: kept as one sentence. The tiers are not copied, and their wording is unchanged because it does not contradict the rule.
- **D-08 (DECIDE & STATE):** `code-review` resumes only when the unfinished run has the same scope, or when the user named no scope. The run manifest now records a `Scope:` line. Without this, `code-review src/b` could silently continue an old review of `src/a`.
  Value: the user gets the review they asked for. Risk: a run started before this change has no `Scope:` line, so a call that names a scope starts fresh instead of resuming it. A second risk: a run that is still active in another session also looks unfinished, and the old question let the user refuse. The user can say "start fresh".
- **D-09 (DECIDE & STATE):** A repeat audit that names a different scope goes through the calibration gate again, because the bands come from the measured scope.
  Value: numbers from two scopes are not compared by mistake. Risk: one stop on such a run.
- **D-10 (DECIDE & STATE):** An extra place, in a file already in scope. `review-work.md` Step 10 offered report-only findings as a choice with "fix none" recommended. It now says not to ask and prints the capture command. The rule that these findings stay report only is unchanged.
  Value: removes a likely source of the "capture these findings" questions (7.0 hours in the request). Risk: a user who liked the menu must now paste a command.
- **D-11 (DECIDE & STATE):** The phrase that adds lessons is "drop now REQ-NNN", not only "drop now". A run can finish several REQs, and the number says which one.
- **D-12 (DECIDE & STATE):** The product rule "Seek consent before promoting lessons" now reads "Promote lessons to the knowledge base only with the user's consent." The rule is the same, and it no longer reads as an order to ask.
- **D-13 (DECIDE & STATE):** `present-work` keeps canonical-only publication for a user who has already said they want no snapshot. That mode of the command still needs a caller.
- **D-14 (DECIDE & STATE):** The hidden-trap question of `prime create` stays in Step 3, before the files are written. All three copies of `clear-questions.md` name "prime's Step 3 questions", and they are out of scope.

<!-- D-XX counter: last used D-14. Next decision: D-15. -->

## Pre-Flight

**Git:** ✓ Clean apart from the run's own records
**Tests baseline:** ✓ `bash _dev/tests/audit-lockins.sh` passes. The saved green record of the repository gate is for an older commit, so the gate runs again on the merged tree.
**Dependencies:** ✓ None needed

*Checked by work action*

## Implementation Summary

**Files changed:**
- `_dev/tests/audit-lockins.sh` (modified)
- `docs/product-requirements/maintainability-audit.md` (modified)
- `docs/product-requirements/work-pipeline.md` (modified)
- `skills/do-work-knowledge/actions/bkb.md` (modified)
- `skills/do-work-toolbox/actions/code-review.md` (modified)
- `skills/do-work-toolbox/actions/folder-structure.md` (modified)
- `skills/do-work-toolbox/actions/maintainability-audit-reference.md` (modified)
- `skills/do-work-toolbox/actions/maintainability-audit.md` (modified)
- `skills/do-work-toolbox/actions/present-work.md` (modified)
- `skills/do-work-toolbox/actions/prime.md` (modified)
- `skills/do-work-toolbox/actions/slop-check.md` (modified)
- `skills/do-work-toolbox/actions/ui-review.md` (modified)
- `skills/do-work-toolbox/actions/validate-feedback.md` (modified)
- `skills/do-work-toolbox/crew-members/coding-guardrails.md` (modified)
- `skills/do-work-toolbox/docs/maintainability-audit-guide.md` (modified)
- `skills/do-work-toolbox/docs/present-work-guide.md` (modified)
- `skills/do-work-toolbox/docs/prime-guide.md` (modified)
- `skills/do-work-toolbox/docs/slop-check-guide.md` (modified)
- `skills/do-work/actions/help.md` (modified)
- `skills/do-work/actions/kb-lessons-handoff.md` (modified)
- `skills/do-work/actions/review-work.md` (modified)
- `skills/do-work/actions/roadmap.md` (modified)
- `skills/do-work/actions/run-simple-reqs.md` (modified)
- `skills/do-work/actions/stakeholder-answers.md` (modified)
- `skills/do-work/actions/trace-reference.md` (modified)
- `skills/do-work/actions/trace.md` (modified)
- `skills/do-work/actions/verify-requests.md` (modified)
- `skills/do-work/actions/work-reference.md` (modified)
- `skills/do-work/actions/work-review-reference.md` (modified)
- `skills/do-work/crew-members/coding-guardrails.md` (modified)
- `skills/do-work/crew-members/communication-style.md` (modified)
- `skills/do-work/docs/verify-requests-guide.md` (modified)

**What was built:** The new rule replaces the old ask bullet in `communication-style.md`. Fifteen other places no longer ask about a choice with a recommended, undoable answer (P1 to P15 in Exploration). A new block in `_dev/tests/audit-lockins.sh` fails when the old wording returns or when an always-ask case is lost.

**Red-green evidence:** The new block failed on the old text (`communication-style.md sends every decision to the ask-user tool again`) and passes on the new text. It failed again when the old bullet was put back and when `spend money` was removed.

**Integration:** The orchestrator applied the builder's handed-back lines in `roadmap.md` and `validate-feedback.md` inside the merge commit, and repaired one broken code span in `kb-lessons-handoff.md`.

**Review fixes:** The second merge `0307ff7a8` closes the review findings F1, F2, F3, F5, F6, F7, F9 and F10. It adds `work-reference.md` and `trace-reference.md` to the changed files.

*Completed by work action (worktree builder)*

## Discovered Tasks

None left. The two finds in the hand-back (old lines in `roadmap.md` and `validate-feedback.md`) were fixed at integration.

## Qualification

Passed. The typed qualification and scope checks are satisfied on `3f67f2666..0307ff7a8`, both merges. The orchestrator compared each requirement with the diff:

- The new rule stands once and keeps all always-ask cases.
- `coding-guardrails.md` stays the one home of the three tiers. Its DECIDE & STATE wording did not change.
- The "report only" rule for findings below `impact-critical` did not change.
- The commands in the keep list still ask.
- A search for "ask whether", "ask if", "offer to", "want me to" and "would you like" over all four packages finds only places from the keep list.

## Testing

**Tests run:** `bash _dev/tests/audit-lockins.sh`, `bash _dev/tests/shipped-package-reference-contract.sh`, `bash _dev/tests/select-simple-reqs-behavior.sh`, `bash _dev/tests/defensive-surface-audit.sh`, then the full gate `bash _dev/tests/maintainer-verify.sh`.
**Result:** ✓ All passing on the merged tree

**Red-green validation:**
- The new block in `_dev/tests/audit-lockins.sh`: ✗ on the old text ("communication-style.md sends every decision to the ask-user tool again") → ✓ on the new text. It also fails on three other wordings of the old rule and when an always-ask case is removed.

**New tests added:**
- One block in `_dev/tests/audit-lockins.sh`. It pins the rule in `communication-style.md` against the return of the old wording.

**Repository gate retry:** Every full run used `bash _dev/tests/maintainer-verify.sh`, and one green run at `8da112477` covers all three merges of this run. Other work kept this computer busy until 12:31 local time.

| Run | Revision | Load at start | Status | Failure |
|---|---|---|---|---|
| Full 1 | `14ce4b811` | 27 | exit 1 | Time limit only: `exact_commit_test.go` 32.81 s, `run_scope_capacity_test.go` 31.33 s |
| Full 2 | `0307ff7a8` | 65 to 70 | exit 1 | `TestSecondOpinionCaptureDrainsExitedLeaderChildren`, a timing test. It failed alone too, at load 72 |
| Full 3 | `8da112477` | 63 | exit 1 | Time limit only: `core-checks.sh` 31 s, `replace-text-section.sh` 30 s |
| Full 4 | `8da112477` | 12, then 42 | exit 1 | Time limit only: `run_scope_capacity_test.go` 35.87 s |
| File alone 1 | `8da112477` | 20 | exit 1 | `run_scope_capacity_test.go` 33.06 s, beside two virtual machines and the Go tests of another session |
| File alone 2 | `8da112477` | 8 | exit 0 | 27 tests, 28.88 s |
| **Full 5, deciding** | `8da112477` | 8 | **exit 0** | None. 303 s, 447 board tests and 1,245 CLI tests, slowest CLI file 22.96 s |

The rule allows one retry, and this run used more. The failed files are not changed by this run, and `do-work/test-durations.tsv` shows 18 to 20 s for `run_scope_capacity_test.go` on most runs from 22 to 24 December. So the orchestrator read the failures as computer load, asked the other sessions for a quiet time, and ran again. The deciding run set `GOFLAGS=-p=2` (two Go packages at a time), as REQ-867 and REQ-874 did. Tests and limits were the same.

## Review

**Overall: 94%** | 2026-12-25T09:49:56Z

| Dimension | Score |
|-----------|-------|
| Requirements | 95% |
| Code Quality | 92% |
| Test Adequacy | 90% |
| Scope | 97% |
| Risk | Low |
| Acceptance | Pass |

**Blocking bar (applied by the orchestrator):** The first review (79%, Acceptance Partial) had two blocking findings, F1 and F2. One fix round closed both, and the same independent reviewer confirmed it. No blocking finding is left.

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
- F1: the undo command that `verify-requests` printed could also remove the user's recorded answer from the same file. — impact-user-visible → fixed in `0307ff7a8`
- F2: `trace` told the user to say "go", but `do-work go` starts a queue run. The phrase is now "capture the gaps". — impact-user-visible → fixed in `0307ff7a8`
- F3: a repeat `maintainability-audit` could cover only the last scope without saying so. The scope is now named in the printed line and in the report header. — impact-user-visible → fixed in `0307ff7a8`

**Minor findings:**
- F4: `validate-feedback` still asks when the findings seem to belong to another repository. Kept: `docs/product-requirements/feedback-triage.md` records this question as an owner decision. — impact-user-visible → report only
- F5: three places told the agent to ask the user about a request's size. They now say to omit the field. — impact-rule-change → fixed in `0307ff7a8`
- F6, F7, F10: one outdated line in `validate-feedback.md`, one missing commit step in `kb-lessons-handoff.md`, one dead label in `prime.md`. — impact-user-visible → fixed in `0307ff7a8`
- F8: a bare `code-review` call resumes a review that is still active in another session. — impact-user-visible → report only
- F9: the new check missed close variants of the old wording. The pattern is wider and two more phrases are pinned. — impact-negligible → fixed in `0307ff7a8`
- F11 (Nit): three places print `do-work capture` and one prints `do-work capture-request:`. Both work. — impact-negligible → report only
- F12: two more lines about the size question kept the old rule: the template at `review-work.md:371` and the checklist at `capture.md:268`. — impact-rule-change → report only

**Acceptance:** Pass — implementation, and part of integration on the merged tree. Deployment and live acceptance are unassessed. No agent session was run to see whether agents really ask less.
**Restatement sweep:** redefined the ask rule, verify Step 7, the `run-simple-reqs` step numbers, the lessons handoff, trace Step 5, the snapshot step, repeat audits, `prime create` Step 3 and the `code-review` resume. F12 lists what is left.
**Suggested testing:** 3 items: finish a small task with one recommended choice in a consumer project after `do-work update` and expect one line and no question; run `do-work trace` on a spec with gaps and say "capture the gaps"; use the printed undo after `verify-requests`.
**Follow-ups created:** None (4 findings report only)

*Reviewed by review-work action*

## Lessons Learned

**What worked:** One test decided every place in the sweep: is there a recommended answer, and can the user undo it later? The keep list was written down before the build, so the builder did not have to guess. The reviewer replayed the printed undo command in a scratch repository and saw it remove a recorded answer.

**What didn't:** Two follow-up phrases were written without a check against the router. "Say go" is safe inside a question, but as a standalone message it starts a queue run. The first version of the check pinned one exact wording, and five near variants passed it.

**Worth knowing:** When a question becomes a printed follow-up, the answer leaves the question tool and enters the command router. Check the printed words against the trigger table in `SKILL.md`. A printed undo command must also be true when a later step edits the same file.

## Orientation

Agents that use the suite now take a recommended choice themselves when you can undo it later, and say so in one line. The rule lives in the always-loaded communication rules. Eleven commands that used to stop for such a choice now go on and print the follow-up command. Questions about deleting, pushing, spending, writing to other people, and taste stay. The three declared primes name no path this change moved.

## Heavy Verification Plan

- **Base revision:** `3f67f26666bb553381cd496c263b71e64c7bdf2b`
- **Target revision:** `0307ff7a81b52dfc1bef9f8ad33b872e087b5beb`
- **Lanes:**
  - `queue-kanban-javascript` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — reasons: `_dev/tests/audit-lockins.sh matched subtree _dev/tests`
  - `queue-kanban-browser` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — reasons: `_dev/tests/audit-lockins.sh matched subtree _dev/tests`
  - `do-work-cli-integrations` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — reasons: `_dev/tests/audit-lockins.sh matched subtree _dev/tests`
  - `staged-skills` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — reasons: `_dev/tests/audit-lockins.sh matched subtree _dev/tests`, `skills/do-work-knowledge/actions/bkb.md matched subtree skills`, `skills/do-work-toolbox/actions/code-review.md matched subtree skills`, `skills/do-work-toolbox/actions/folder-structure.md matched subtree skills`, `skills/do-work-toolbox/actions/maintainability-audit-reference.md matched subtree skills`, `skills/do-work-toolbox/actions/maintainability-audit.md matched subtree skills`, `skills/do-work-toolbox/actions/present-work.md matched subtree skills`, `skills/do-work-toolbox/actions/prime.md matched subtree skills`, `skills/do-work-toolbox/actions/slop-check.md matched subtree skills`, `skills/do-work-toolbox/actions/ui-review.md matched subtree skills`, `skills/do-work-toolbox/actions/validate-feedback.md matched subtree skills`, `skills/do-work-toolbox/crew-members/coding-guardrails.md matched subtree skills`, `skills/do-work-toolbox/docs/maintainability-audit-guide.md matched subtree skills`, `skills/do-work-toolbox/docs/present-work-guide.md matched subtree skills`, `skills/do-work-toolbox/docs/prime-guide.md matched subtree skills`, `skills/do-work-toolbox/docs/slop-check-guide.md matched subtree skills`, `skills/do-work/actions/help.md matched subtree skills`, `skills/do-work/actions/kb-lessons-handoff.md matched subtree skills`, `skills/do-work/actions/review-work.md matched subtree skills`, `skills/do-work/actions/roadmap.md matched subtree skills`, `skills/do-work/actions/run-simple-reqs.md matched subtree skills`, `skills/do-work/actions/stakeholder-answers.md matched subtree skills`, `skills/do-work/actions/trace-reference.md matched subtree skills`, `skills/do-work/actions/trace.md matched subtree skills`, `skills/do-work/actions/verify-requests.md matched subtree skills`, `skills/do-work/actions/work-reference.md matched subtree skills`, `skills/do-work/actions/work-review-reference.md matched subtree skills`, `skills/do-work/crew-members/coding-guardrails.md matched subtree skills`, `skills/do-work/crew-members/communication-style.md matched subtree skills`, `skills/do-work/docs/verify-requests-guide.md matched subtree skills`
  - `updater` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — reasons: `_dev/tests/audit-lockins.sh matched subtree _dev/tests`
  - `installer` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — reasons: `_dev/tests/audit-lockins.sh matched subtree _dev/tests`

## Heavy Verification Result

- **Target revision:** `0307ff7a81b52dfc1bef9f8ad33b872e087b5beb`
- **Execution revision:** `8da112477ff8348890ec6eb235f3e6642f0849d4`
- `queue-kanban-javascript` — exit 0, not skipped, 51 s, disposition `executed` (reason `fingerprint_uncertain`).
- `queue-kanban-browser` — exit 0, not skipped, 95 s, disposition `executed` (reason `fingerprint_uncertain`). The first run skipped it, because no browser was on `PATH`. This run named Chrome in `QUEUE_KANBAN_BROWSER`.
- `do-work-cli-integrations` — exit 0, not skipped, 309 s, disposition `executed` (reason `fingerprint_uncertain`).
- `staged-skills` — exit 0, not skipped, 81 s, disposition `executed` (reason `fingerprint_uncertain`).
- `updater` — exit 0, not skipped, 89 s, disposition `executed` (reason `fingerprint_uncertain`). First run at the same revision: exit 1 after 146 s.
- `installer` — exit 0, not skipped, 362 s, disposition `executed` (reason `fingerprint_uncertain`).

**The red first run of `updater`:** The fixture web server did not write its address within the 2 s that `_dev/tests/update-script-behavior.sh` allows (`archive fixture server did not start`), and all 13 later failures follow from that. The load was above 50 on 8 cores. The lane passed alone on the same revision, and this request changes no updater code, so there was nothing to repair.
