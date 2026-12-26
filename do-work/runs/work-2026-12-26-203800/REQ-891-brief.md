# Builder brief for REQ-891

Read the common rules first and follow them: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/common-brief.md`

- Act as a pragmatic senior developer. Use judgement, not pedantry.
- Build only what the REQ asks. No extra options, layers or refactors.
- If a question comes up, use the REQ's recommended answer or a sensible default, record it and continue. Report BLOCKED only when no sensible default exists. Never ask and wait.

- Branch name for `git branch -m`: `worktree-agent-REQ-891-remove-the-interview-tool`
- Hand-back file: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/REQ-891-handback.md`
- Subject prefix of every commit: `[REQ-891] `
- Extra crew files to read: `maintenance.md`, `backend.md`, `go-style.md`
- Guidance, not override: `skills/do-work/specs/refactor.md`
- Audit notes, read the matching section before each cut: `/Users/t2/2code/skill-do-work2/do-work/user-requests/UR-254/assets/REQ-891-audit-notes.md`
- The full input of the user, for context only: `/Users/t2/2code/skill-do-work2/do-work/user-requests/UR-254/input.md`

## Notes from the coordinator
REQ-892 (remove the memory engine) follows on top of your branch, so memory code stays complete and working. Other builders change `skills/do-work/actions/help.md`, `skills/do-work/SKILL.md` (narration rows) and other entries of `command_usage.go` at the same time: touch only your own lines. The records under `docs/kb/` and `_dev/experiments/` are history and stay.

---

# The request (copy of the working file)

---
id: REQ-891
title: 'Remove the interview tool'
status: claimed
created_at: 2026-12-25T18:13:17Z
user_request: UR-254
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-action-files.md]
tdd: false
maintenance: true
impact: impact-user-visible
effort_estimate: effort-substantive
suggested_spec: refactor
batch: slop-audit-2026-12-25
claimed_at: 2026-12-26T18:34:46Z
route: A
estimate:
  p50_active_minutes: 35
  confidence: medium
  calculated_at: 2026-12-26T18:36:01Z
  basis:
    - Route A
    - 18-file write set
    - 6 acceptance criteria
    - cross-route regression gates
---
# Remove the interview tool
## What
The knowledge package has a resumable questionnaire system: an action, a template language, a persona and six commands. Remove all of it.

## Why
No project ever started an interview: no folder on disk or in git history, no command call, no typed request.

## Detailed Requirements
- Delete `actions/interview.md`, `actions/interview-reference.md`, `docs/interview-guide.md`, `interviews/`, and every copy of `crew-members/interviewer.md`.
- Delete `internal/knowledgecommands/interview*.go` with its tests and its registrations in `commands.go`.
- Move the helpers that memory still uses into a kept file first: `publishTransactionFile`, `createTransactionDirectories`, `absentDirectories`, `pathInside`, `mapValue`, `stringValue`. Move the test helper `resultHasFindingCode` too.
- Remove the router row, the help lines, the six `interview-*` recipes in `justfile.template`, and the rule "Keep approved interviews resumable" in `docs/product-requirements/knowledge-base.md`.
- Mark the decision records ADR-011 and ADR-012 as superseded, with the date of the approval.
- `internal/commandruntime/command_usage.go` holds the usage text of every command since v0.360.0. Remove the entries of deleted commands and options there too. `cmd/do-work-cli/command_usage_test.go` compares both.

## Red-Green Proof
**RED prompt/case:** `git grep -il interview -- skills | grep -v CHANGELOG`

**Why RED now:** It lists the action, the template, the commands and the recipes.

**GREEN when:** It lists nothing, or only the word in its everyday sense. `go build ./...` passes, and the remaining package tests pass.

**Validation:** Inferred during capture from the acceptance check in the request

## Constraints
- An earlier plan wanted to move this feature to its own repository. The approval of 2026-12-25 replaces it. Git history keeps the code.
- Batch: one release per REQ, so each cut can be refused or reverted alone. The changelog entry says what is gone and which version still has it.
- Batch: change the matching rule in `docs/product-requirements/` in the same commit when a cut removes what it promises.
- Batch: move a test that proves a race, a link refusal or byte-exact writing to the direct command. Do not drop it.
- Batch: when this REQ is done, `go build ./...` passes in both modules, the full gate of this repository is green, and an update from the previous release works in a scratch project, where `just do-work-cleanup` still runs. What `capture`, `run`, `clarify`, `commit`, `cleanup`, `bkb`, `ai-report`, `narrate` and the board views do for the user does not change, unless a requirement above says so.
- Batch: pushing and publishing stay with the user.

## Dependencies
None.

## Builder Guidance
Firm. A trial deletion together with the memory engine built, and the kept tests passed. File and line numbers come from v0.355.3 unless the text says otherwise, so search by name.

## Required Lessons — Dropped for Budget
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (10,000 tokens): its area matches, but the satellite is only partly slugged and alone exceeds the 2,000 token budget. Search it by keyword.

## Finding Provenance
- **Finding:** C1, source: `do-work/inbox/2026-12-25_do-work-upstream-suggestion-remove-unused-features.md`, no severity given
- **Verbatim claim:** "Interview tool | 3,277 | No project ever started an interview"
- **Verdict:** Accept
- **Evidence:** v0.360.0: all files are still there, 1,825 lines of Go without tests.
- **Surface-cost:** N/A, a direct repair or deletion
- **Queue check:** REQ-880 to REQ-885 were queued at capture. None of them shares this root cause.

## Assets
- `do-work/user-requests/UR-254/assets/REQ-891-audit-notes.md`: where each part is, what breaks, and what the two reviewers corrected. Read the matching section before each cut.

## Full Context
See `do-work/user-requests/UR-254/input.md` for the complete input.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: "turn the five suite requests into tickets", finding C1 in `2026-12-25_do-work-upstream-suggestion-remove-unused-features.md`*
