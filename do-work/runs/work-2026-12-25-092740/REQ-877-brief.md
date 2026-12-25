# Builder brief for REQ-877 (agents ask only what only the user can answer)

You are the builder for one request of the do-work skill suite. The orchestrator claimed the request, explored the text and declared the scope. You implement it on your own branch and hand that branch back. You do not merge.

## Where you work

- Worktree (your only place to edit): `/Users/t2/2code/skill-do-work2-worktrees/worktree-agent-REQ-877-ask-only-what-only-the-user-can-answer`
- Branch (already checked out there): `worktree-agent-REQ-877-ask-only-what-only-the-user-can-answer`
- Hand-back file (the only main-tree path you may write): `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-25-092740/REQ-877-handback.md`
- Never write anywhere else under `/Users/t2/2code/skill-do-work2`. Never read or write any `do-work/` path inside the worktree: it is a stale copy. The request text you need is in this brief.
- Never read or edit anything under `~/.claude/`.

## Read before you edit (paths inside the worktree)

1. Crew rules in `skills/do-work/crew-members/`: `coding-guardrails.md`, `shared-principles.md`, `communication-style.md`, `maintenance.md`, `clear-questions.md`, `testing.md`.
2. Primes: `_dev/primes/prime-action-files.md`, `_dev/primes/prime-shell-commands.md`.
3. In `_dev/primes/lessons-action-files.md`, only the bullets tagged `alternate-writer-contract-drift` (search for the tag). The shared lesson: a changed rule is always restated in more lines than the request names. Search for each restatement, in the same file first.
4. `CLAUDE.md` at the worktree root: delete before you add, keep it simple.

## The rule that replaces `communication-style.md:25`

Use this text, or shorter text with the same meaning. All always-ask cases must stay:

> **Ask only what only the user can answer.** If you would mark one option "Recommended" and the user can undo it later, do not ask. Take it, say so in one line with how to undo it, and go on.
> - Always ask before you delete data or unmerged work, push, deploy, change a live system, spend money, write to other people, or widen the task.
> - Also ask when the choice is about taste, or when reasonable people would disagree.
> - Never stop work for one question. First finish everything the question does not block. Then ask all open questions together with the ask-user tool.
> - When the work is done, do not ask what to do next. List the follow-ups, each with the command to type.

The old bullet also carried four small facts. Keep each one that has no other home, in as few words as possible, and record what you decided:

- "unless the action in use says how to ask": `skills/do-work-toolbox/actions/tutorial.md` uses plain-text menus and must keep them.
- "load `crew-members/clear-questions.md` first": check whether `skills/do-work/SKILL.md` already says it for every session that loads the rule.
- "never a prose list of questions".
- the pointer to the DECIDE & STATE tier in `crew-members/coding-guardrails.md`. That file stays the one home of the three tiers. Do not copy the tiers.

## The 15 places to align (P1 to P15)

The test for each place: is there a recommended answer, and can the user undo it later? Both yes means the question goes. Delete text where you can. Where the step had a useful outcome, take the recommended option, say so in one line with how to undo it, and list the other option as a follow-up with the command to type. Update every restatement in the same file (intro, output format, rules, rationalization rows, red flags, checklist) and in the guides.

- **P1** Both copies of `coding-guardrails.md`: delete the success indicator "Clarifying questions appear *before* code starts, not after".
- **P2** Toolbox `coding-guardrails.md` § 1: replace the "Before implementing" list ("If uncertain, ask", "stop. Name what's confusing. Ask.") with the sentence the core copy already has there. Leave other differences between the two copies.
- **P3** `verify-requests.md` Step 7, the philosophy line near the top, and `docs/verify-requests-guide.md`: apply Important and Minor repairs without asking, then list each one with how to undo it. Ambiguous gaps are still asked, all together. The skip and read-only cases stay (`validate-feedback` skips Step 7, stakeholder revalidation is read-only). Then change the rule "Apply proposed repairs with consent" in `docs/product-requirements/work-pipeline.md`.
- **P4** `run-simple-reqs.md`: delete Step 3 (the confirmation), renumber, and fix every step reference, the intro, the output format and the checklist. The empty-set stop stays.
- **P5** `kb-lessons-handoff.md`: stop asking. Record `kb_status: pending` and print one line on how to add the lessons later (re-run the handoff and say "drop now"). Write to the knowledge base only on the user's explicit instruction, and `declined` only when the user says so. The consent rule in `docs/product-requirements/work-pipeline.md` stays true. A REQ already at `pending` must not print a wall of text on each re-run: keep it to one line. Fix the restatements in `work-review-reference.md` and `review-work.md`. `_dev/tests/staged-skills-contract.sh` needs the file and its reference to `do-work-knowledge` to stay.
- **P6** `trace.md` Step 5 and 6, `trace-reference.md`, `help.md`: ask the open questions together, and do not ask whether to capture the gaps. Print the follow-up instead. Capture still happens only when the user says so.
- **P7** `stakeholder-answers.md` near line 59: print the revalidation command instead of offering it.
- **P8** `slop-check.md` and its guide: remove the long-file confirmation and the `[y/N]` question. The action stays read-only. The rewrite is a follow-up the user can ask for, still written to a sibling file.
- **P9** `present-work.md` Step 5 and restatements, and its guide: take the existing no-answer default without asking (refreshed file plus snapshot), and say so.
- **P10** `ui-review.md` Step 10: print the ready `do-work capture-request:` line instead of asking.
- **P11** `maintainability-audit.md`, its reference and its guide: on a repeat run, reuse the last calibration, say so, and name the word that recalibrates. The first-run calibration gate stays (it installs tools). Replace the closing walkthrough offer with a follow-up line. Then change the rule in `docs/product-requirements/maintainability-audit.md` ("ask whether to reuse the agreed calibration or recalibrate").
- **P12** `prime.md` Step 3 and Step 6, and its guide: take the scan results and state them. Keep only the question about hidden traps that only the user knows.
- **P13** `folder-structure.md` Step 5: print the prompts plus the follow-up command. The gap-by-gap discussion stays (taste). Check `docs/product-requirements/folder-structure.md` for a rule that says otherwise, and report it if it needs an edit.
- **P14** `code-review.md` Step 1: resume an unfinished run and say so, instead of offering it.
- **P15** `bkb.md` garden step 4: delete the offer to add back-links. Step 7 of the same list already adds them.

**Leave alone** every place in the keep list of the request's `## Exploration`. If you find another place that asks about a reversible choice with a recommended answer, fix it only when its file is already in the scope. Otherwise report it under Discovered Tasks.

**Do not change** the rule that findings below `impact-critical` are report only. The agent prints the ready `do-work capture-request:` line and does not capture by itself.

## The check (write it first)

Add one block to `_dev/tests/audit-lockins.sh`, before the final `failure_count` test, in the style of the blocks there (a comment that names the real failure and REQ-877, the condition, one FAIL line per problem). It must:

- fail on today's text of `communication-style.md`, because every decision was sent to the ask-user tool and agents stopped for choices they had already recommended,
- fail when the new rule or one of its always-ask cases is missing,
- fail when its own input cannot be read. An empty search must not count as a pass.

Keep it small. Do not pin the exact sentences of the 15 other places. Do not add a second test file.

Run it on the unchanged text first and keep the failure output. After the edit, prove it once more: put the old bullet back in a scratch copy, see it fail, restore.

## House rules for the text

- Shipped files under `skills/` never cite `CLAUDE.md`, `AGENTS.md`, `_dev/` or a vendor, model or tool product name.
- `communication-style.md` loads in every session, so it stays short.
- Plain English, short sentences, one idea per sentence, no em-dash chains in new text.
- Do not reflow or reword text you do not need to change.
- **Do not touch** `CHANGELOG.md`, `VERSION` or any version mirror (the orchestrator writes the release), the `## Aliases` section of `communication-style.md` (another request), or any Go file.
- Any file outside the scope list: stop and report it in the hand-back instead of writing it.
- **Three-attempt stop.** After three failed attempts on one problem, stop and report the blocker.
- If nothing moves for 20 minutes, stop and report what blocked it.

## Commits

- Commit on your branch only. Every commit subject starts with `[REQ-877] `.
- Stage by exact path. Never `git add -A`, never `git commit -a`. Never push.
- End each commit message with: `Co-Authored-By: Claude Opus 5.6 <noreply@anthropic.com>`
- The branch must end green and fully committed.

## Checks before you hand back (from the worktree root)

1. `bash _dev/tests/audit-lockins.sh`
2. `bash _dev/tests/staged-skills-contract.sh`
3. `bash _dev/tests/shipped-package-reference-contract.sh`
4. `bash _dev/tests/select-simple-reqs-behavior.sh`
5. `git status --short` is clean and `git diff --stat bbdc2f62d..HEAD` lists only scope files.

The orchestrator runs the full repository gate on the merged tree. Do not run it.

## Hand-back file

Write the full hand-back to the absolute path above and return only a short status. Use these headings:

- `# REQ-877 hand-back`, then the branch name and each commit hash with its subject.
- `## File Manifest`: every file changed, with the verb.
- `## P-A-U`: `PLAN:` your approach, `APPLY:` whether the scope held, `UNIFY:` the output of `git diff --stat bbdc2f62d..HEAD` and each check you ran with its result.
- `## Red-Green Evidence`: the check's failure on the old text (real output lines) and its pass after.
- `## Place By Place`: P1 to P15, one line each: what it asked, what it does now, and which restatements you found.
- `## Decisions`: start at D-06. A choice the user would feel also gets a `Value:` and a `Risk:` line.
- `## Discovered Tasks`: out-of-scope finds, or "None".
- `## Lesson Evidence`: each prime and lesson you read.
- `## Integration Seams`: exact lines the orchestrator must add to shared files, or "None".

---

# The request (copy of the working file; the orchestrator's sections included)

---
id: REQ-877
title: 'Addendum: agents ask only what only the user can answer'
status: claimed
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
write_set: [skills/do-work/crew-members/communication-style.md, skills/do-work/crew-members/coding-guardrails.md, skills/do-work-toolbox/crew-members/coding-guardrails.md, skills/do-work/actions/verify-requests.md, skills/do-work/docs/verify-requests-guide.md, skills/do-work/actions/run-simple-reqs.md, skills/do-work/actions/kb-lessons-handoff.md, skills/do-work/actions/work-review-reference.md, skills/do-work/actions/review-work.md, skills/do-work/actions/trace.md, skills/do-work/actions/trace-reference.md, skills/do-work/actions/help.md, skills/do-work/actions/stakeholder-answers.md, skills/do-work-toolbox/actions/slop-check.md, skills/do-work-toolbox/docs/slop-check-guide.md, skills/do-work-toolbox/actions/present-work.md, skills/do-work-toolbox/docs/present-work-guide.md, skills/do-work-toolbox/actions/ui-review.md, skills/do-work-toolbox/actions/maintainability-audit.md, skills/do-work-toolbox/actions/maintainability-audit-reference.md, skills/do-work-toolbox/docs/maintainability-audit-guide.md, skills/do-work-toolbox/actions/prime.md, skills/do-work-toolbox/docs/prime-guide.md, skills/do-work-toolbox/actions/folder-structure.md, skills/do-work-toolbox/actions/code-review.md, skills/do-work-knowledge/actions/bkb.md, docs/product-requirements/work-pipeline.md, docs/product-requirements/maintainability-audit.md, _dev/tests/audit-lockins.sh]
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
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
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
- `skills/do-work/actions/trace-reference.md` (modify) — P6 restated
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

<!-- D-XX counter: last used D-05. Next decision: D-06. -->

## Pre-Flight

**Git:** ✓ Clean apart from the run's own records
**Tests baseline:** ✓ `bash _dev/tests/audit-lockins.sh` passes. The saved green record of the repository gate is for an older commit, so the gate runs again on the merged tree.
**Dependencies:** ✓ None needed

*Checked by work action*
