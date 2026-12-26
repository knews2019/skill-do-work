# Builder brief for REQ-909

Read the common rules first and follow them: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/common-brief.md`

- Act as a pragmatic senior developer. Use judgement, not pedantry.
- Build only what the REQ asks. No extra options, layers or refactors.
- If a question comes up, use the REQ's recommended answer or a sensible default, record it and continue. Report BLOCKED only when no sensible default exists. Never ask and wait.

- Branch name for `git branch -m`: `worktree-agent-REQ-909-call-the-cli-directly-instead-of-ten-launchers`
- Hand-back file: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/REQ-909-handback.md`
- Subject prefix of every commit: `[REQ-909] `
- Extra crew files to read: `maintenance.md`, `backend.md`, `go-style.md`
- Guidance, not override: `skills/do-work/specs/refactor.md`
- Audit notes, read the matching section before each cut: `/Users/t2/2code/skill-do-work2/do-work/user-requests/UR-255/assets/REQ-909-audit-notes.md`
- The full input of the user, for context only: `/Users/t2/2code/skill-do-work2/do-work/user-requests/UR-255/input.md`

## Notes from the coordinator
Your base already has REQ-890 to REQ-908 and REQ-910 merged, except REQ-899. REQ-908 deleted the launchers that nobody starts, REQ-892 deleted `setup-memory.md` and the memory hooks, REQ-903 and REQ-904 shortened the action files that you change now. So the caller list in the notes is old. `git grep` for each of the ten script names over the whole repository is the truth, also in `.github/`, `_dev/`, hooks, templates, `justfile` and Go strings.
REQ-899 runs at the same time. It merges duplicate helpers in the CLI and changes how several commands read their options, also in `corehelpers`. Keep your change to the option parsing of `protected-inventory` and `qualify` small; the coordinator joins both branches.
Order, one commit per step:
1. A normal output option for `protected-inventory` and `qualify` that prints the rows that `commit.md` and `inspect.md` read today. Save the output of the old launchers first, for a scratch repository with `.env`, a private key, a file name with a space, a changed, a new, a deleted and a renamed file. Compare byte for byte afterwards.
2. The callers. `worktree-isolation-reference.md` gets `qualify --request-path ... --diff-range <before>..<merge>`.
3. Delete the ten scripts, `DO_WORK_COMPATIBILITY_SHIM`, the paragraph that explains the difference, and what only they needed in tests and requirement texts. An argument form that only a launcher translated (for example a positional path) must be written with the right option at the caller. Run each new command line once in a scratch repository exactly as the action file prints it. The working folder of the agent is the project, and the skill can sit in `.claude/skills/do-work`, `.agents/skills/do-work` or in this repository.
The dangers are silent changes: a secret file that is no longer marked, a check on the wrong change, an exit code that an action reads (for example 2 = skipped).
Installed projects: the update removes files that the new version no longer has. Check in the update test that the deleted scripts go away and that a file of the user in the same folder stays.
Checks at the end, at the same time: `go vet ./...` and `go build ./...` in both modules, `go test -p 2` for each changed package plus `./cmd/do-work-cli`, `bash _dev/tests/shipped-package-reference-contract.sh`, `bash _dev/tests/audit-lockins.sh`, `bash _dev/tests/prescribed-shell-canonicalization.sh`, `bash _dev/tests/action-shell-blocks.sh`, `bash _dev/tests/defensive-surface-audit.sh`, `bash _dev/tests/staged-skills-contract.sh`. When one of these names does not exist, look for the matching file in `_dev/tests/`. The full gate and the scratch update are the coordinator's. End every background command with `< /dev/null`, or a test that reads the terminal gets paused for ever.

---

# The request (copy of the working file)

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
route: A
estimate:
  p50_active_minutes: 45
  confidence: medium
  calculated_at: 2026-12-26T20:04:31Z
  basis:
    - Route A
    - 30-file write set
    - 7 acceptance criteria
    - cross-route regression gates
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
