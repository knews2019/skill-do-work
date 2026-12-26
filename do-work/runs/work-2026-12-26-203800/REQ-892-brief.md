# Builder brief for REQ-892

Read the common rules first and follow them: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/common-brief.md`

- Act as a pragmatic senior developer. Use judgement, not pedantry.
- Build only what the REQ asks. No extra options, layers or refactors.
- If a question comes up, use the REQ's recommended answer or a sensible default, record it and continue. Report BLOCKED only when no sensible default exists. Never ask and wait.

- Branch name for `git branch -m`: `worktree-agent-REQ-892-remove-the-memory-engine`
- Hand-back file: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/REQ-892-handback.md`
- Subject prefix of every commit: `[REQ-892] `
- Extra crew files to read: `maintenance.md`, `backend.md`, `go-style.md`
- Guidance, not override: `skills/do-work/specs/refactor.md`
- Audit notes, read the matching section before each cut: `/Users/t2/2code/skill-do-work2/do-work/user-requests/UR-254/assets/REQ-892-audit-notes.md`
- The full input of the user, for context only: `/Users/t2/2code/skill-do-work2/do-work/user-requests/UR-254/input.md`

## Notes from the coordinator
REQ-891 (interview tool) is merged and is in your base. The shared writers live in `internal/knowledgecommands/transaction_files.go`. `writeRepositoryFixture` and `resultHasFindingCode` are in `commands_test.go`; the bkb tests use `resultHasFindingCode`, so keep it.
Another builder removes the portfolio and video tool (REQ-906) at the same time. In `command_usage.go`, `staged-skills-contract.sh`, `prescribed-shell-canonicalization.sh`, `retired-core-moved-command-triggers.tsv`, `prescribed-shell-primitives.md`, `command-line-guide.md`, `justfile.template`, `justfile`, README and the help menus touch only the lines about memory.
Hooks already installed in somebody's project: the suite is public. After the hook scripts are gone, an old entry in a settings file would point to a missing script. `internal/settingshooks` already removes a retired hook on update (`removeRetiredPipelineGuard`). If the same small pattern covers the two memory hooks, use it, with a test. If it needs more than that, leave it out and name the by-hand step in the changelog draft.
The records under `docs/kb/` and `_dev/experiments/` are history and stay. ADR-017 gets its closing note.

---

# The request (copy of the working file)

---
id: REQ-892
title: 'Remove the memory engine and close its trial'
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
depends_on: [REQ-891]
claimed_at: 2026-12-26T18:43:13Z
route: A
estimate:
  p50_active_minutes: 45
  confidence: medium
  calculated_at: 2026-12-26T18:43:25Z
  basis:
    - Route A
    - 30-file write set
    - 8 acceptance criteria
    - cross-route regression gates
---
# Remove the memory engine and close its trial
## What
The knowledge package has an experimental memory store with eight commands and two hooks. Remove it and close the decision record ADR-017 (the parallel memory-engine trial) as not adopted.

## Why
The trial never started. No project has a memory store, a ledger or an installed hook.

## Detailed Requirements
- Delete `actions/memory.md`, `memory-reference.md`, `memory-value.md`, `setup-memory.md`, the package folders `hooks/` and `scripts/`, `internal/knowledgecommands/memory_*.go`, `internal/hookcommands/memory_*.go` and their tests.
- **Keep the knowledge-base half of the audit.** `memory-audit --engine bkb` measures whether a `docs/kb/` wiki is used, and ADR-017 records it as a wish of the user. Move it under a `bkb` name with the ledger lines in `bkb.md` that it reads. The upstream request did not mention this part.
- Give `dream.md` a new default, because it starts at `./memory/`.
- Remove the router row, help lines, `memory-*` recipes, the "Lightweight memory" rules in `docs/product-requirements/knowledge-base.md`, and the memory cases in `_dev/tests`.
- Keep `internal/settingshooks`, because the installer uses it, and keep the `session-start` command.
- Before you delete a file that loads `prompt-injection.md`, check that no kept action relied on that load.
- `internal/commandruntime/command_usage.go` holds the usage text of every command since v0.360.0. Remove the entries of deleted commands and options there too. `cmd/do-work-cli/command_usage_test.go` compares both.

## Red-Green Proof
**RED prompt/case:** `git grep -l -e memory-remember -e memory-session-start -- skills | grep -v CHANGELOG`

**Why RED now:** It lists the actions, the commands, the hooks and the recipes.

**GREEN when:** It lists nothing. The audit of the knowledge base still works under its new name on this repository's own wiki, and `go build ./...` and the kept tests pass.

**Validation:** Inferred during capture from the acceptance check in the request

## Constraints
- ADR-017 says that ending the trial is a human decision. The user took it on 2026-12-25.
- The request said that the trial "ended in August". That is not exact: no ledger data ever existed, so its four weeks never began.
- Batch: one release per REQ, so each cut can be refused or reverted alone. The changelog entry says what is gone and which version still has it.
- Batch: change the matching rule in `docs/product-requirements/` in the same commit when a cut removes what it promises.
- Batch: move a test that proves a race, a link refusal or byte-exact writing to the direct command. Do not drop it.
- Batch: when this REQ is done, `go build ./...` passes in both modules, the full gate of this repository is green, and an update from the previous release works in a scratch project, where `just do-work-cleanup` still runs. What `capture`, `run`, `clarify`, `commit`, `cleanup`, `bkb`, `ai-report`, `narrate` and the board views do for the user does not change, unless a requirement above says so.
- Batch: pushing and publishing stay with the user.

## Dependencies
- REQ-891 (Remove the interview tool) first: the request asks for this order, because both change the same files.

## Builder Guidance
Firm on the removal. How the kept audit is named is open. File and line numbers come from v0.355.3 unless the text says otherwise, so search by name.

## Required Lessons — Dropped for Budget
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (10,000 tokens): its area matches, but the satellite is only partly slugged and alone exceeds the 2,000 token budget. Search it by keyword.

## Finding Provenance
- **Finding:** C2, source: `do-work/inbox/2026-12-25_do-work-upstream-suggestion-remove-unused-features.md`, no severity given
- **Verbatim claim:** "Memory engine | 2,860 | The trial ended in August. No project has memory data"
- **Verdict:** Accept
- **Evidence:** v0.360.0: all files are still there. `memory-value.md:13` still says "a verdict is due".
- **Surface-cost:** N/A, a direct repair or deletion
- **Queue check:** REQ-880 to REQ-885 were queued at capture. None of them shares this root cause.

## Assets
- `do-work/user-requests/UR-254/assets/REQ-892-audit-notes.md`: where each part is, what breaks, and what the two reviewers corrected. Read the matching section before each cut.

## Full Context
See `do-work/user-requests/UR-254/input.md` for the complete input.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: "turn the five suite requests into tickets", finding C2 in `2026-12-25_do-work-upstream-suggestion-remove-unused-features.md`*
