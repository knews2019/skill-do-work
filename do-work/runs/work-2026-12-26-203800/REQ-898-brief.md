# Builder brief for REQ-898

Read the common rules first and follow them: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/common-brief.md`

- Act as a pragmatic senior developer. Use judgement, not pedantry.
- Build only what the REQ asks. No extra options, layers or refactors.
- If a question comes up, use the REQ's recommended answer or a sensible default, record it and continue. Report BLOCKED only when no sensible default exists. Never ask and wait.

- Branch name for `git branch -m`: `worktree-agent-REQ-898-simpler-publishing-of-records`
- Hand-back file: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/REQ-898-handback.md`
- Subject prefix of every commit: `[REQ-898] `
- Extra crew files to read: `backend.md`, `go-style.md`
- Guidance, not override: `skills/do-work/specs/refactor.md`
- Audit notes, read the matching section before each cut: `/Users/t2/2code/skill-do-work2/do-work/user-requests/UR-254/assets/REQ-898-audit-notes.md`
- The full input of the user, for context only: `/Users/t2/2code/skill-do-work2/do-work/user-requests/UR-254/input.md`

## Notes from the coordinator
REQ-887 is already merged: `questionSectionBytes` in `answer.go` now uses `requestmodel.VisibleSections`. Keep that and its test rows.
Another builder deletes the guess-based recovery in `internal/finalization/` at the same time. Do not edit that package beyond a call that must follow your signature change, and say so in the hand-back.
This code writes the request records of every project, and this repository uses it live while you work. Do each row in its own commit, tests first where the request names tests.

---

# The request (copy of the working file)

---
id: REQ-898
title: '[impact-negligible] Make the code that writes request records smaller'
status: claimed
created_at: 2026-12-25T18:13:17Z
user_request: UR-254
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
tdd: false
maintenance: false
impact: impact-negligible
effort_estimate: effort-substantive
suggested_spec: refactor
batch: slop-audit-2026-12-25
claimed_at: 2026-12-26T18:39:11Z
route: A
estimate:
  p50_active_minutes: 35
  confidence: medium
  calculated_at: 2026-12-26T18:39:13Z
  basis:
    - Route A
    - 16-file write set
    - 6 acceptance criteria
    - persistence changes
    - cross-route regression gates
---
# Make the code that writes request records smaller
## What
An audit found 5 small leftovers of one kind: writing and publishing records. Cut each one as listed below.

## Why
Together about 942 lines without tests, partly estimated. The program works without them, but every project carries them, and a rule or helper that exists twice must be changed twice.

## Detailed Requirements
- Parser that checks two sentences the agent had to copy (`answer.go`) (about 367 lines). The command writes the sentences itself, with an optional note. Keep the stakeholder mode and the text `No changes needed`. Notes: `cli-publication-state-1`.
- File-swap defence for Markdown files (`publication_commands.go`, `reservations.go`) (about 230 lines). Use `rootedfs.ReadFile`. Remove the new copy when the source cannot be removed. Notes: `cli-publication-state-3`.
- Copied branches per kind of target (`git_transaction.go`) (about 170 lines). Three tests first: private targets, untracked targets, missing file. Notes: `cli-transactions-install-2`.
- Manifest fields the command computes itself (about 146 lines). Accept and ignore the old fields for one release. Notes: `cli-publication-state-6`.
- Checker that compares `calibration-log.tsv` with the request files (`state_apply.go`) (about 29 lines). Only the checker. Ending the log itself is an owner decision. Notes: `cli-publication-state-5`.
- Do each row in its own commit. This code writes the request records of every project.

## Red-Green Proof
**RED prompt/case:** `git grep -n -e StakeholderReportEvidence -e validateReleaseOwnership -e beforeReservationMarkerOpen -- "skills/**/*.go"`

**Why RED now:** It finds all three.

**GREEN when:** It finds none. New tests cover the three cases named below and a source file that cannot be removed. The package tests pass.

**Validation:** Inferred during capture from the acceptance check in the request

## Constraints
- A row that needs more than its text says is left out and recorded in `## Decisions`. It does not make this REQ bigger.
- Batch: one release per REQ, so each cut can be refused or reverted alone. The changelog entry says what is gone and which version still has it.
- Batch: change the matching rule in `docs/product-requirements/` in the same commit when a cut removes what it promises.
- Batch: move a test that proves a race, a link refusal or byte-exact writing to the direct command. Do not drop it.
- Batch: when this REQ is done, `go build ./...` passes in both modules, the full gate of this repository is green, and an update from the previous release works in a scratch project, where `just do-work-cleanup` still runs. What `capture`, `run`, `clarify`, `commit`, `cleanup`, `bkb`, `ai-report`, `narrate` and the board views do for the user does not change, unless a requirement above says so.
- Batch: pushing and publishing stay with the user.

## Dependencies
None.

## Builder Guidance
Firm on the list. The line counts are only for orientation. File and line numbers come from v0.355.3 unless the text says otherwise, so search by name.

## Required Lessons — Dropped for Budget
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (10,000 tokens): its area matches, but the satellite is only partly slugged and alone exceeds the 2,000 token budget. Search it by keyword.

## Finding Provenance
- **Finding:** T4, source: `do-work/inbox/2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`, no severity given
- **Verbatim claim:** "T4, Writing and publishing records"
- **Verdict:** Accept
- **Evidence:** Checked by name on v0.360.0 (`6e3c5c62b`): the main parts are still there.
- **Surface-cost:** N/A, a direct repair or deletion
- **Queue check:** REQ-880 to REQ-885 were queued at capture. None of them shares this root cause.

## Assets
- `do-work/user-requests/UR-254/assets/REQ-898-audit-notes.md`: where each part is, what breaks, and what the two reviewers corrected. Read the matching section before each cut.

## Full Context
See `do-work/user-requests/UR-254/input.md` for the complete input.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: "turn the five suite requests into tickets", finding T4 in `2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`*
