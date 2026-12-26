# Builder brief for REQ-897

Read the common rules first and follow them: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/common-brief.md`

- Act as a pragmatic senior developer. Use judgement, not pedantry.
- Build only what the REQ asks. No extra options, layers or refactors.
- If a question comes up, use the REQ's recommended answer or a sensible default, record it and continue. Report BLOCKED only when no sensible default exists. Never ask and wait.

- Branch name for `git branch -m`: `worktree-agent-REQ-897-one-place-for-result-defaults`
- Hand-back file: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/REQ-897-handback.md`
- Subject prefix of every commit: `[REQ-897] `
- Extra crew files to read: `backend.md`, `go-style.md`
- Guidance, not override: `skills/do-work/specs/refactor.md`
- Audit notes, read the matching section before each cut: `/Users/t2/2code/skill-do-work2/do-work/user-requests/UR-254/assets/REQ-897-audit-notes.md`
- The full input of the user, for context only: `/Users/t2/2code/skill-do-work2/do-work/user-requests/UR-254/input.md`

## Notes from the coordinator
Your base has REQ-896 merged, which removed fields and helpers in the same packages, and REQ-901, REQ-893, REQ-898 and REQ-905. Search by name; line numbers in the notes are old.
The JSON output is a contract that agents and scripts read. Before you change anything, save the JSON and the text output of about ten commands on a scratch repository with the old program (for example `next`, `doctor`, `status`, `advance` on an empty queue, `cleanup --dry-run`, `audit-metrics`, `bkb-lint`, a usage error, a refused command). Compare them afterwards. The only allowed differences are the ones that the rows name: `next_just_recipe` gone from the JSON, the made-up next commands gone, the JSON copy of the audit tables gone. The `just:` hint in the text output stays the same, except where the next command itself is gone.
The new test must walk a full result by reflection, so that a list added later is covered without a change in the test. An empty list prints as `[]`, never as `null`. Look also at lists inside lists and inside pointers.
`rollback` stays in every result.
Before you remove `next_just_recipe` from the JSON, search `skills/`, `_dev/` and `docs/` for readers of that key, also in shell, `jq` and action texts, and change them in the same commit.
`findingSpecificCommands`: go through each entry. When its call site has no hint of its own and the made-up one is right and useful, move it to the call site; when it is generic or wrong, delete it. List both groups in the hand-back.
REQ-899 (one copy of each helper) comes directly after you and touches the same packages. Do not start on its rows.
Checks at the end, at the same time: `go build ./... && go vet ./...` in both modules, `go test -p 2` for the packages you changed plus `./cmd/do-work-cli`, `bash _dev/tests/audit-lockins.sh`, `bash _dev/tests/shipped-package-reference-contract.sh`, `bash _dev/tests/contract-regressions.sh`. The full gate and the scratch update are the coordinator's. End every background command with `< /dev/null`, or a test that reads the terminal gets paused for ever.

---

# The request (copy of the working file)

---
id: REQ-897
title: '[impact-negligible] Fill empty result fields and next-command hints in one place'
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
claimed_at: 2026-12-26T19:40:12Z
route: A
estimate:
  p50_active_minutes: 45
  confidence: medium
  calculated_at: 2026-12-26T19:40:32Z
  basis:
    - Route A
    - 30-file write set
    - 7 acceptance criteria
    - cross-route regression gates
---
# Fill empty result fields and next-command hints in one place
## What
An audit found 7 small leftovers of one kind: result format. Cut each one as listed below.

## Why
Together about 295 lines without tests, partly estimated. The program works without them, but every project carries them, and a rule or helper that exists twice must be changed twice.

## Detailed Requirements
- 57 copies of "if the list is nil, make it empty" in `NormalizeResult` (about 146 lines). One helper with `reflect`, called last. Add a test that no list prints as null. Notes: `cli-pipeline-7`.
- The remaining nil-list blocks of the result struct (about 59 lines). Keep printing `rollback` in every result. Notes: `cross-architecture-7`.
- `findingSpecificCommands`, a made-up next command per finding (about 63 lines). Keep the real hints at their call sites. Notes: `cli-publication-state-14`.
- `next_just_recipe`, the next command stored twice (about 15 lines). Keep the `just:` hint and change `core-cli.md:65,80,85` too. Notes: `cli-pipeline-8`.
- JSON copy of the `audit-metrics` tables (about 10 lines). Rewrite the renamed-file test to check the printed table. Notes: `cli-toolbox-rest-9`.
- Findings that name the command that just ran (knowledge) (about 1 line). Keep the fixability field. Notes: `cli-knowledge-6`.
- Usage errors that name a command with the same error (toolbox) (about 1 line). The branch `agent-failure-evals` is merged, so this can go ahead. Notes: `cli-toolbox-rest-10`.
- Keep the `just:` hint in the text output. People read it. Only the stored second copy goes: build the hint from the next command in the renderer, in one place.

## Red-Green Proof
**RED prompt/case:** `grep -c "== nil" skills/do-work/tools/do-work-cli/internal/resultmodel/result_model.go`

**Why RED now:** It counts one hand-written check per list.

**GREEN when:** One helper fills the empty lists. A new test walks a full result and finds no list that prints as null. The text output is otherwise the same.

**Validation:** Inferred during capture from the acceptance check in the request

## Constraints
- The usage texts moved to one map in v0.360.0. The default next command in `toolboxFinding` is still there.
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
- **Finding:** T3, source: `do-work/inbox/2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`, no severity given
- **Verbatim claim:** "T3, Result format"
- **Verdict:** Accept
- **Evidence:** Checked by name on v0.360.0 (`6e3c5c62b`): the main parts are still there.
- **Surface-cost:** N/A, a direct repair or deletion
- **Queue check:** REQ-880 to REQ-885 were queued at capture. None of them shares this root cause.

## Assets
- `do-work/user-requests/UR-254/assets/REQ-897-audit-notes.md`: where each part is, what breaks, and what the two reviewers corrected. Read the matching section before each cut.

## Full Context
See `do-work/user-requests/UR-254/input.md` for the complete input.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: "turn the five suite requests into tickets", finding T3 in `2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`*
