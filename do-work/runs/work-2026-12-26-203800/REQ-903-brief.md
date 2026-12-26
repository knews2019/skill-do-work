# Builder brief for REQ-903

Read the common rules first and follow them: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/common-brief.md`

- Act as a pragmatic senior developer. Use judgement, not pedantry.
- Build only what the REQ asks. No extra options, layers or refactors.
- If a question comes up, use the REQ's recommended answer or a sensible default, record it and continue. Report BLOCKED only when no sensible default exists. Never ask and wait.

- Branch name for `git branch -m`: `worktree-agent-REQ-903-shorten-the-core-instructions`
- Hand-back file: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/REQ-903-handback.md`
- Subject prefix of every commit: `[REQ-903] `
- Extra crew files to read: `maintenance.md`
- Guidance, not override: `skills/do-work/specs/refactor.md`
- Audit notes, read the matching section before each cut: `/Users/t2/2code/skill-do-work2/do-work/user-requests/UR-254/assets/REQ-903-audit-notes.md`
- The full input of the user, for context only: `/Users/t2/2code/skill-do-work2/do-work/user-requests/UR-254/input.md`

## Notes from the coordinator
Your base has REQ-893 merged: crew files exist only in the core package, and the `approach-directives` crew file and its check in `review-work.md` are already gone. The row about them needs one line in the hand-back. REQ-880 is merged too: keep the plain wording of the answers in `roadmap.md`, `verify-requests.md` and `abandon.md` and shorten around it.
REQ-904 runs at the same time and shortens the toolbox package. You own everything under `skills/do-work/` plus `_dev/primes/lessons-action-files.md` and `_dev/primes/prime-action-files.md`. Do not touch `skills/do-work-toolbox/` or `skills/do-work-knowledge/`, except for a link that your change breaks.
Work in this order, one commit per row, so one row can be reverted alone. Before you delete a closing row, search for its rule in the same file and in the file that the step loads. When the rule stands nowhere else, move it into the step that it protects. Put a list in the hand-back: each moved row, from where to where. The number of deleted rows is not a goal.
Never lose: a rule about consent, deletion, secrets, pushing, foreign claims, or "do not run this".
Four small repairs from the review of REQ-880 belong to `roadmap.md` and `verify-requests.md`, so do them on the way:
- `roadmap.md` lost the remedy for a dependency cycle: edit `depends_on` in one of the requests, then set its status back to `pending`.
- `roadmap.md` Step 0 and Output Format do not agree on whether the notes or the whole picture come first (the whole picture comes first), and two removed section names are still in the text.
- `verify-requests.md` no longer asks the agent to say when a conflict is only possible and not certain.
Program code prints `roadmap` and `forensics` as the next step, and Go tests read `forensics.md` as text (`internal/doctor/doctor_commands_test.go`). Search the tests for the words you cut (`git grep -n "forensics.md\|roadmap.md\|cleanup.md" -- "*_test.go" _dev/tests`).
Checks at the end, run them at the same time: `bash _dev/tests/audit-lockins.sh`, `bash _dev/tests/shipped-package-reference-contract.sh`, `bash _dev/tests/prescribed-shell-canonicalization.sh`, `bash _dev/tests/defensive-surface-audit.sh`, `bash _dev/tests/contract-regressions.sh`, and `go test -p 2 ./internal/doctor/` in the CLI module. End every command that runs in the background with `< /dev/null`, or a test that reads the terminal gets paused for ever.

## Take-over: another builder began this and stopped early
The branch `worktree-agent-REQ-903-shorten-the-core-instructions` exists and holds two commits (`867a1041b`, `209ca0eee`). Do not use `git branch -m`. In your own worktree run `git switch worktree-agent-REQ-903-shorten-the-core-instructions`, then `git merge main`, and go on from there. The report of the first builder is `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/REQ-903-handback-partial.md`; its D-02 lists the rules it moved.
First check its work: compare the closing rows it deleted (`git diff 54723f0e3..209ca0eee`) with the steps. Is each rule that stood only there still in the action? Repair what is lost.
Then finish the rows. State now:
- `roadmap.md`, `forensics.md` and guides: partly done. The guides are gone. Look at what the audit note still names.
- Closing tables: done in capture, forensics, run-simple-reqs, run-with-recovery, session-handoff, stakeholder-answers and verify-requests. The other named actions are open.
- Open, nothing done: passes of `cleanup.md`, `sample-archived-req.md`, `kb-lessons-handoff.md`, the two command guides, the request field list, crew files that say when they are loaded, `docs/standing-preferences.md`, review percentages, manual steps in the worktree reference, pointers to steps that are gone.
- Already gone before you: the check for `approach-directives` (REQ-893).
"Done" means that each of the 13 rows is cut or has a noted reason. Do not end the turn with open rows. Overwrite the old hand-back file with a complete one.

---

# The request (copy of the working file)

---
id: REQ-903
title: '[impact-rule-change] Shorten core instructions that repeat themselves'
status: claimed
created_at: 2026-12-25T18:13:17Z
user_request: UR-254
domain: general
prime_files: [_dev/primes/prime-action-files.md]
tdd: false
maintenance: true
impact: impact-rule-change
effort_estimate: effort-substantive
suggested_spec: refactor
batch: slop-audit-2026-12-25
depends_on: [REQ-893]
claimed_at: 2026-12-26T19:31:45Z
route: A
estimate:
  p50_active_minutes: 55
  confidence: medium
  calculated_at: 2026-12-26T19:31:46Z
  basis:
    - Route A
    - 35-file write set
    - 13 acceptance criteria
    - cross-route regression gates
---
# Shorten core instructions that repeat themselves
## What
An audit found 13 small leftovers of one kind: core action texts. Cut each one as listed below.

## Why
Together about 1,137 lines without tests, partly estimated. The program works without them, but every project carries them, and a rule or helper that exists twice must be changed twice.

## Detailed Requirements
- `roadmap.md`, `forensics.md` and their guides (about 300 lines). Shorten in place, keep both commands and the notes block. Notes: `cross-overlap-13`.
- Closing tables in 13 action files (about 229 lines). Move rows that stand nowhere else first. Change the rule that asks for these tables. Notes: `core-actions-1`.
- Passes of `cleanup.md` told by hand (about 140 lines). Keep the headings and the three consent rules. Notes: `core-actions-2`.
- `sample-archived-req.md` (about 115 lines). Keep "Timestamps tell the story" in `work.md`. Notes: `core-actions-5`.
- `kb-lessons-handoff.md` (about 100 lines). Load it only when lessons are added. Notes: `core-actions-3`.
- Inner workings in two command guides (about 70 lines). Keep the secret-pattern list and the three warnings. Notes: `core-support-8`.
- Comments in the request field list (about 50 lines). Keep the time and quoting rules. Notes: `core-actions-8`.
- Crew files that say when they are loaded (about 41 lines). Move the condition to the loader table first. Notes: `core-support-10`.
- `docs/standing-preferences.md` (about 41 lines). Drop the README link. Notes: `core-support-11`.
- Review percentages (about 30 lines). Keep Risk, Acceptance and the blocking findings. Notes: `core-actions-9`.
- Check for `approach-directives` (about 10 lines). Together with that crew file. Notes: `core-actions-12`.
- Manual steps in the worktree reference (about 9 lines). Keep the headings and "never --force". Notes: `core-actions-11`.
- Pointers to steps that are gone (about 2 lines). Refer to headings by name. Notes: `core-actions-14`.

## Red-Green Proof
**RED prompt/case:** `wc -l skills/do-work/actions/roadmap.md skills/do-work/actions/forensics.md skills/do-work/actions/sample-archived-req.md`

**Why RED now:** It prints 291, 169 and 113.

**GREEN when:** The files named above are shorter or gone, both commands still work, `_dev/tests/shipped-package-reference-contract.sh` finds no dead link, and `_dev/tests/contract-regressions.sh` and `defensive-surface-audit.sh` pass.

**Validation:** Inferred during capture from the acceptance check in the request

## Constraints
- The audit of 2026-08-11 marked many closing rows as KEEP because of a real incident. Move such a row into the step that it protects. Delete only rows that repeat a rule above them.
- Change the rule in `_dev/primes/lessons-action-files.md` that asks for these tables, or they come back.
- v0.357.0 already shortened `kb-lessons-handoff.md`. Start from the current text.
- REQ-880 rewrites the answers of `roadmap`, `verify-requests` and `abandon`. When it is done, start from its text and keep its plain wording. When it is not done, leave the output templates of these three files to it.
- A row that needs more than its text says is left out and recorded in `## Decisions`. It does not make this REQ bigger.
- Batch: one release per REQ, so each cut can be refused or reverted alone. The changelog entry says what is gone and which version still has it.
- Batch: change the matching rule in `docs/product-requirements/` in the same commit when a cut removes what it promises.
- Batch: move a test that proves a race, a link refusal or byte-exact writing to the direct command. Do not drop it.
- Batch: when this REQ is done, `go build ./...` passes in both modules, the full gate of this repository is green, and an update from the previous release works in a scratch project, where `just do-work-cleanup` still runs. What `capture`, `run`, `clarify`, `commit`, `cleanup`, `bkb`, `ai-report`, `narrate` and the board views do for the user does not change, unless a requirement above says so.
- Batch: pushing and publishing stay with the user.

## Dependencies
- REQ-893 (Keep one copy of each crew rule file) first: the request asks for this order, because both change the same files.

## Builder Guidance
Firm on the list. The line counts are only for orientation. File and line numbers come from v0.355.3 unless the text says otherwise, so search by name.

## Required Lessons — Dropped for Budget
- `_dev/primes/lessons-action-files.md` (10,000 tokens): its area matches, but the satellite is only partly slugged and alone exceeds the 2,000 token budget. Search it by keyword.

## Finding Provenance
- **Finding:** T9, source: `do-work/inbox/2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`, no severity given
- **Verbatim claim:** "T9, Core action texts"
- **Verdict:** Accept
- **Evidence:** Checked by name on v0.360.0 (`6e3c5c62b`): the main parts are still there.
- **Surface-cost:** N/A, a direct repair or deletion
- **Queue check:** REQ-880 to REQ-885 were queued at capture. REQ-880 changes how `roadmap`, `verify-requests` and `abandon` answer, which are files that this REQ shortens too. The goals differ, so it stays separate.

## Assets
- `do-work/user-requests/UR-254/assets/REQ-903-audit-notes.md`: where each part is, what breaks, and what the two reviewers corrected. Read the matching section before each cut.

## Full Context
See `do-work/user-requests/UR-254/input.md` for the complete input.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: "turn the five suite requests into tickets", finding T9 in `2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`*
