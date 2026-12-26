# Builder brief for REQ-886

Read the common rules first and follow them: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/common-brief.md`

- Act as a pragmatic senior developer. Use judgement, not pedantry.
- Build only what the REQ asks. No extra options, layers or refactors.
- If a question comes up, use the REQ's recommended answer or a sensible default, record it and continue. Report BLOCKED only when no sensible default exists. Never ask and wait.

- Branch name for `git branch -m`: `worktree-agent-REQ-886-recover-commits-only-journaled-finalizations`
- Hand-back file: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/REQ-886-handback.md`
- Subject prefix of every commit: `[REQ-886] `
- Extra crew files to read: `backend.md`, `testing.md`, `go-style.md`
- Guidance, not override: `skills/do-work/specs/bug-fix.md`
- Audit notes, read the matching section before each cut: `/Users/t2/2code/skill-do-work2/do-work/user-requests/UR-254/assets/REQ-886-audit-notes.md`
- The full input of the user, for context only: `/Users/t2/2code/skill-do-work2/do-work/user-requests/UR-254/input.md`

## Notes from the coordinator
Other builders change `internal/publication/answer.go`, the interview code in `internal/knowledgecommands/` and the board at the same time. `internal/commandruntime/command_usage.go` is shared: change only the entries of your own options.

---

# The request (copy of the working file)

---
id: REQ-886
title: '`recover` stops committing edits that it only guesses about'
status: claimed
created_at: 2026-12-25T18:13:17Z
user_request: UR-254
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-releases.md]
tdd: true
maintenance: false
impact: impact-user-visible
effort_estimate: effort-substantive
suggested_spec: bug-fix
batch: slop-audit-2026-12-25
required_lessons: [_dev/primes/lessons-releases.md]
claimed_at: 2026-12-26T18:34:39Z
route: A
estimate:
  p50_active_minutes: 30
  confidence: medium
  calculated_at: 2026-12-26T18:36:01Z
  basis:
    - Route A
    - 14-file write set
    - 6 acceptance criteria
    - cross-route regression gates
---
# `recover` stops committing edits that it only guesses about
## What
`recover` finishes a finalization that stopped halfway. With a journal it knows what to commit, and that stays. Without a journal it guesses which open edits belong to an old finished request and commits them there. Delete the guess.

## Why
In the git history of all consumer projects on one computer the guess fired five times and was wrong all five times. Each time it committed a fresh, unrelated edit under a request that had finished one to seven months earlier. It also stops work: 61 of 195 recovery runs in 30 days were refused with a `FINALIZATION-DISCOVERY-*` code.

## Detailed Requirements
- Delete `discoverFinalizationJournals` in `internal/finalization/finalization_discovery.go` and everything only it uses.
- Remove `--discover` and `--assume-sole-releaser` in `finalization_commands.go`, and stop passing them in `internal/lifecycleadvance/recovery_commands.go:42`.
- Print `recover-finalization` without the option in `doctor_scan.go:253`, `advance_commands.go:285` and `:291`, `finalization_commands.go:121` and `finalization_apply.go:735`. These are strings, so the compiler does not find them.
- `doctor` reports an archived finished request that has no `commit:` key at all, not only one with an empty key (`internal/doctor/doctor_scan.go:110-113`).
- Keep what other files use: `headReleaseImage`, `preparedCommitIdentity`, `gitLines`, `enumerateTrackedReleasePaths`, `sharedFinalizationPath` and the small reader of files at HEAD.
- Keep the refusal of foreign staged files. It is not a guess: `actions/commit.md` runs `git add` and then a commit without paths.
- Align the prose: `actions/commit.md:51`, `next-steps.md` and `actions/run-with-recovery.md`. The request holds a ready sentence for `commit.md`.
- `internal/commandruntime/command_usage.go` holds the usage text of every command since v0.360.0. Remove the entries of deleted commands and options there too. `cmd/do-work-cli/command_usage_test.go` compares both.

## Red-Green Proof
**RED prompt/case:** In a scratch repository with one archived request (`status: completed`, no `commit:` key, an Implementation Summary that names `README.md`), add one private line to `README.md` and run `do-work-cli recover`.

**Why RED now:** Run on a build of v0.360.0 on 2026-12-25: it made the commits "finalize recovered legacy tail" and "record commit hash" with the private line in them.

**GREEN when:** A new test in `internal/lifecycleadvance` or `internal/finalization` runs this case and finds no new commit and an unchanged working tree. `doctor` names the archived request with a manual next step. `git grep -n -e "--discover" -e "legacy tail" -- skills` finds only the changelog. A `finalize` that is killed after it wrote its journal is still completed by the next `recover`.

**Validation:** Inferred during capture from the acceptance check in the request

## Constraints
- The journal format, `finalize`, claim recovery and `--assume-sole-authority` do not change.
- v0.360.0 added `deletedReservationMarker` to the same file. It serves only the guess, so check it and remove it when nothing else calls it.
- Batch: one release per REQ, so each cut can be refused or reverted alone. The changelog entry says what is gone and which version still has it.
- Batch: change the matching rule in `docs/product-requirements/` in the same commit when a cut removes what it promises.
- Batch: move a test that proves a race, a link refusal or byte-exact writing to the direct command. Do not drop it.
- Batch: pushing and publishing stay with the user.

## Dependencies
None.

## Builder Guidance
Firm. Trial deletions took the file from 1,696 lines to about 165, and the remaining tests of the package passed. About 40 tests exist only for the guess and go with it. File and line numbers come from v0.355.3 unless the text says otherwise, so search by name.

## Required Lessons — Dropped for Budget
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (10,000 tokens): its area matches, but the satellite is only partly slugged and alone exceeds the 2,000 token budget. Search it by keyword.

## Finding Provenance
- **Finding:** R1, source: `do-work/inbox/2026-12-25_do-work-upstream-suggestion-recover-stops-guessing.md`, no severity given
- **Verbatim claim:** "`recover` finishes a finalization that stopped halfway. [...] When no journal exists it guesses: it looks for a finished request without a commit hash, takes changed files which that request names, and commits them under it."
- **Verdict:** Accept
- **Evidence:** Reproduced on v0.360.0 (`6e3c5c62b`). `recovery_commands.go:42` still passes `--discover` on every run.
- **Surface-cost:** N/A, a direct repair or deletion
- **Queue check:** REQ-880 to REQ-885 were queued at capture. None of them shares this root cause.

## Assets
- `do-work/user-requests/UR-254/assets/REQ-886-audit-notes.md`: where each part is, what breaks, and what the two reviewers corrected. Read the matching section before each cut.

## Full Context
See `do-work/user-requests/UR-254/input.md` for the complete input.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: "turn the five suite requests into tickets", finding R1 in `2026-12-25_do-work-upstream-suggestion-recover-stops-guessing.md`*
