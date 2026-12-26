---
id: REQ-909
title: 'Call `do-work-cli` directly instead of the last ten launchers'
status: claimed
created_at: 2026-12-25T18:17:31Z
user_request: UR-255
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-action-files.md, _dev/primes/prime-shell-commands.md]
tdd: false
maintenance: true
impact: impact-user-visible
effort_estimate: effort-substantive
suggested_spec: refactor
batch: slop-audit-2026-12-25
depends_on: [REQ-908]
claimed_at: 2026-12-26T20:04:30Z
---
# Call `do-work-cli` directly instead of the last ten launchers
## What
Ten launchers are still named in action files. They only translate arguments for `do-work-cli`. Let the actions call the command directly, then delete the ten scripts and the hidden text mode.

## Why
Each launcher is a second way to say the same thing, and a hidden variable changes what two of them print.

## Detailed Requirements
- **First give `protected-inventory` and `qualify` a normal output option** that prints the rows `commit.md` and `inspect.md` read today. These rows keep secret files out of commits. The direct command prints other text without the hidden variable.
- Then change every caller, for example `commit.md`, `inspect.md`, `install.md`, `board.md`, `background-agents.md`, `work-reference.md`, `review-work.md`, `completed-work-presentation-reference.md`, `session-handoff.md`, `estimate-reference.md`, `verify-requests.md`, `capture.md` and the remedy text in the `verify.go` of the board.
- Rewrite `worktree-isolation-reference.md` to `qualify --request-path ... --diff-range <before>..<merge>`. No Go code reads `DO_WORK_DIFF_RANGE`, so a direct call with only that variable would check the wrong change without an error.
- Then delete the ten scripts, `DO_WORK_COMPATIBILITY_SHIM` and the paragraph that explains the difference between script and command.
- `internal/commandruntime/command_usage.go` holds the usage text of every command since v0.360.0. Remove the entries of deleted commands and options there too. `cmd/do-work-cli/command_usage_test.go` compares both.

## Red-Green Proof
**RED prompt/case:** `git grep -l DO_WORK_COMPATIBILITY_SHIM -- skills`

**Why RED now:** It lists launchers and Go files.

**GREEN when:** It lists nothing outside the changelog. A test with a file `.env` shows that `commit` still marks it as secret. A worktree run checks the merge range. `git grep` finds no text that names a deleted script.

**Validation:** Inferred during capture from the acceptance check in the request

## Constraints
- When one caller cannot change safely, keep its launcher and record why in `## Decisions`.
- Batch: one release per REQ, so each cut can be refused or reverted alone. The changelog entry says what is gone and which version still has it.
- Batch: change the matching rule in `docs/product-requirements/` in the same commit when a cut removes what it promises.
- Batch: move a test that proves a race, a link refusal or byte-exact writing to the direct command. Do not drop it.
- Batch: when this REQ is done, `go build ./...` passes in both modules, the full gate of this repository is green, and an update from the previous release works in a scratch project, where `just do-work-cleanup` still runs. What `capture`, `run`, `clarify`, `commit`, `cleanup`, `bkb`, `ai-report`, `narrate` and the board views do for the user does not change, unless a requirement above says so.
- Batch: pushing and publishing stay with the user.

## Dependencies
- REQ-908 (Remove the shell launchers that nobody starts and the `fetch-archive` command) first: the request asks for this order, because this one removes the rest of the same launchers and text mode.

## Builder Guidance
Firm on the order. The danger is a silent change, not an error message. File and line numbers come from v0.355.3 unless the text says otherwise, so search by name.

## Required Lessons — Dropped for Budget
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (10,000 tokens): its area matches, but the satellite is only partly slugged and alone exceeds the 2,000 token budget. Search it by keyword.
- `_dev/primes/lessons-action-files.md` (10,000 tokens): its area matches, but the satellite is only partly slugged and alone exceeds the 2,000 token budget. Search it by keyword.
- `_dev/primes/lessons-shell-commands.md` (10,000 tokens): its area matches, but the satellite is only partly slugged and alone exceeds the 2,000 token budget. Search it by keyword.

## Finding Provenance
- **Finding:** T2, source: `do-work/inbox/2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`, no severity given
- **Verbatim claim:** "Ten launchers still in use that only translate arguments | 59 | Last. Give `protected-inventory` a normal output option first"
- **Verdict:** Accept
- **Evidence:** v0.360.0: `git grep` finds each of the ten names in at least one action file.
- **Surface-cost:** N/A, a direct repair or deletion
- **Queue check:** No other queued request removes launchers.

## Assets
- `do-work/user-requests/UR-255/assets/REQ-909-audit-notes.md`: where each part is, what breaks, and what the two reviewers corrected. Read the matching section before each cut.

## Full Context
See `do-work/user-requests/UR-255/input.md` for the complete input.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: the answers of the user on 2026-12-25 to the findings that UR-254 held back, finding T2 in `2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`*
