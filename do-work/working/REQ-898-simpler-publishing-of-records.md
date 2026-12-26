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
