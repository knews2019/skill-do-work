# Builder brief for REQ-908

Read the common rules first and follow them: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/common-brief.md`

- Act as a pragmatic senior developer. Use judgement, not pedantry.
- Build only what the REQ asks. No extra options, layers or refactors.
- If a question comes up, use the REQ's recommended answer or a sensible default, record it and continue. Report BLOCKED only when no sensible default exists. Never ask and wait.

- Branch name for `git branch -m`: `worktree-agent-REQ-908-remove-launchers-nobody-starts`
- Hand-back file: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/REQ-908-handback.md`
- Subject prefix of every commit: `[REQ-908] `
- Extra crew files to read: `maintenance.md`, `backend.md`, `go-style.md`
- Guidance, not override: `skills/do-work/specs/refactor.md`
- Audit notes, read the matching section before each cut: `/Users/t2/2code/skill-do-work2/do-work/user-requests/UR-255/assets/REQ-908-audit-notes.md`
- The full input of the user, for context only: `/Users/t2/2code/skill-do-work2/do-work/user-requests/UR-255/input.md`

## Notes from the coordinator
In your base already: REQ-900 (the manifest check compares rows directly; `suite-manifest-contract.sh` and one line of `update-script-behavior.sh` changed), REQ-907 (no `--metadata-repairs`), REQ-886 (`recover` without guessing; `forensics`/`doctor` texts changed) and REQ-888 (test files no longer ship).
Working at the same time: REQ-892 (memory engine) and REQ-906 (portfolio) both edit `prescribed-shell-cases/`, `prescribed-shell-canonicalization.sh`, `staged-skills-contract.sh`, `prescribed-shell-primitives.md`, `command_usage.go` and `justfile.template`. Do not touch the cases `install-memory-hooks.sh`, `lexical-memory-recall.sh` or the portfolio case: those requests delete them with their launchers. REQ-898 changes `publication_commands.go`, `answer.go` and `reservations.go`, so leave those three alone unless a deleted launcher forces one line.
Do the three steps of the request in separate commits: tests to the direct command, then the texts, then the files with the installer lines. The installer change (`do-work-cli-preamble.sh`) stays in the same commit as the deletion of that file.
You may run the scripts that prove install and update in your own scratch project. A few suites are marked heavy: when a script you changed is heavy, you may run that one script yourself with `DO_WORK_MAINTAINER_TIER=heavy`, once at the end.

---

# The request (copy of the working file)

---
id: REQ-908
title: 'Remove the shell launchers that nobody starts and the `fetch-archive` command'
status: claimed
created_at: 2026-12-25T18:17:31Z
user_request: UR-255
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, skills/do-work/tools/prime-do-work-update.md, _dev/primes/prime-shell-commands.md]
tdd: false
maintenance: true
impact: impact-user-visible
effort_estimate: effort-substantive
suggested_spec: refactor
batch: slop-audit-2026-12-25
required_lessons: [skills/do-work/tools/lessons-do-work-update.md]
claimed_at: 2026-12-26T18:51:38Z
route: A
estimate:
  p50_active_minutes: 60
  confidence: medium
  calculated_at: 2026-12-26T18:51:39Z
  basis:
    - Route A
    - 40-file write set
    - 9 acceptance criteria
    - cross-route regression gates
---
# Remove the shell launchers that nobody starts and the `fetch-archive` command
## What
About 16 shell scripts only start `do-work-cli` under an older name, and agents almost never start them. Remove them, the plain-text output that exists only for them, and the unused `fetch-archive` command.

## Why
In 30 days of agent sessions they ran only a few times, and the direct command does the same. A recorded decision keeps them as stable entry points. The user replaced that decision on 2026-12-25.

## Detailed Requirements
- First point every shell test at the direct command. Tests of secret files, races, process trees, refused links and byte-exact edits protect real behaviour, for example in `contracts/core-checks.sh`, `contracts/replace-text-section.sh`, `update-script-behavior.sh` and `prescribed-shell-cases/`.
- Then change the texts that name a launcher: `cleanup.md` and `forensics.md` (`record-commit-hash.sh`, `blanked-req-scan.sh`), `capture.md` (`capture-screenshot.sh`, `cleanup-req-reservations.sh`), `worktree-isolation-reference.md` (`scope-drift.sh`), `run-simple-reqs.md` and `work-reference.md` (`select-simple-reqs.sh`), `prescribed-shell-primitives.md` and `prime-do-work-update.md`.
- Then delete in `skills/do-work/scripts/`: `capture-screenshot.sh`, `cleanup-req-reservations.sh`, `run-blocked-check.sh`. In `tools/checks/`: all files except `qualify.sh`. In `tools/`: `do-work-update.sh`, `fetch-upstream-archive.sh`, `replace-text-section.sh`, `select-simple-reqs.sh`, `validate-suite-manifest.sh`, `do-work-cli-preamble.sh`.
- **Put the two needed lines of `do-work-cli-preamble.sh` into `install-do-work-suite.sh` in the same commit.** The installer loads that file, and without them every new install fails.
- Remove the `DO_WORK_COMPATIBILITY_SHIM` branches for the deleted launchers. Keep the branches for `protected-inventory` and `qualify`.
- Remove the `fetch-archive` command and its race protection. Keep `DownloadAtomic`, the git fallback, the retry after HTTP 429 and the check that no token leaks, with their Go tests.
- Update the product rules: `docs/product-requirements/core-cli.md` ("The shell scripts are thin launchers" and the rules that name a script) and `suite-update.md`, which lists `tools/do-work-update.sh` as an entry point.
- The changelog entry lists every deleted script with the direct command that replaces it.
- `internal/commandruntime/command_usage.go` holds the usage text of every command since v0.360.0. Remove the entries of deleted commands and options there too. `cmd/do-work-cli/command_usage_test.go` compares both.

## Red-Green Proof
**RED prompt/case:** `ls skills/do-work/tools/checks skills/do-work/scripts` and `do-work-cli fetch-archive`

**Why RED now:** The first shows 8 and 11 scripts. The second is a known command.

**GREEN when:** Only `qualify.sh` is left in `tools/checks/`, the deleted names stand only in the changelog, and `fetch-archive` is refused as unknown. A fresh install and an update from the previous release work in a scratch project. `do-work update`, `just do-work-update` and `just run-do-work-update` still work.

**Validation:** Inferred during capture from the acceptance check in the request

## Constraints
- The ten launchers that actions still call stay in this REQ: `add-local-git-exclude`, `atomic-download`, `audit-archive-timestamps`, `handoff-state-survey`, `protected-inventory`, `repair-req-timestamps`, `show-commit-diff`, `stage-exact-deletion`, `estimate-p50` and `qualify`.
- Not launchers of this kind, so they stay: `do-work-cli.sh`, `install-do-work-suite.sh`, `do-work-retire-count.sh`, `hooks/session-start.sh` and the board scripts.
- The skip answer of `scope-drift.sh` (exit 2 when a request has no Scope section) is part of the text mode. Check that no kept text relies on it.
- Batch: one release per REQ, so each cut can be refused or reverted alone. The changelog entry says what is gone and which version still has it.
- Batch: change the matching rule in `docs/product-requirements/` in the same commit when a cut removes what it promises.
- Batch: move a test that proves a race, a link refusal or byte-exact writing to the direct command. Do not drop it.
- Batch: when this REQ is done, `go build ./...` passes in both modules, the full gate of this repository is green, and an update from the previous release works in a scratch project, where `just do-work-cleanup` still runs. What `capture`, `run`, `clarify`, `commit`, `cleanup`, `bkb`, `ai-report`, `narrate` and the board views do for the user does not change, unless a requirement above says so.
- Batch: pushing and publishing stay with the user.

## Dependencies
None.

## Builder Guidance
Firm on the removal and on the order: tests, texts, files. Read the notes about the installer before the first deletion. File and line numbers come from v0.355.3 unless the text says otherwise, so search by name.

## Required Lessons — Dropped for Budget
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (10,000 tokens): its area matches, but the satellite is only partly slugged and alone exceeds the 2,000 token budget. Search it by keyword.
- `_dev/primes/lessons-shell-commands.md` (10,000 tokens): its area matches, but the satellite is only partly slugged and alone exceeds the 2,000 token budget. Search it by keyword.

## Finding Provenance
- **Finding:** T2, source: `do-work/inbox/2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`, no severity given
- **Verbatim claim:** "16 launchers that no action starts (`tools/checks/*.sh`, `scripts/`, `tools/`) [...] **Yes needed:** `suite-update.md` lists `do-work-update.sh` as an entry point"
- **Verdict:** Accept
- **Evidence:** v0.360.0: all files are there. No shipped text names `run-blocked-check.sh`, `archive-collision.sh`, `associate-files.sh`, `preflight.sh`, `uncommitted-inventory.sh`, `fetch-upstream-archive.sh`, `replace-text-section.sh` or `validate-suite-manifest.sh` any more.
- **Surface-cost:** N/A, a direct repair or deletion
- **Queue check:** REQ-903 shortens `cleanup.md` and `forensics.md`, and REQ-896 removes the `archive-collision` and `capture-screenshot` commands behind two of the launchers. When it is done first, check that both launchers are gone too. No queued request removes launchers.

## Assets
- `do-work/user-requests/UR-255/assets/REQ-908-audit-notes.md`: where each part is, what breaks, and what the two reviewers corrected. Read the matching section before each cut.

## Full Context
See `do-work/user-requests/UR-255/input.md` for the complete input.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: the answers of the user on 2026-12-25 to the findings that UR-254 held back, finding T2 in `2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`*
