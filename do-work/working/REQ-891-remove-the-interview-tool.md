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
dispatch_at: 2026-12-26T18:36:58Z
builder_handback_at: 2026-12-26T18:42:33Z
integration_at: 2026-12-26T18:42:35Z
review_at: 2026-12-26T18:46:59Z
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
- [x] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [x] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [x] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: "turn the five suite requests into tickets", finding C1 in `2026-12-25_do-work-upstream-suggestion-remove-unused-features.md`*

## Implementation Summary

**Files changed:**
- `README.md` (modified)
- `_dev/tests/fixtures/retired-core-moved-command-triggers.tsv` (modified)
- `_dev/tests/staged-skills-contract.sh` (modified)
- `docs/decisions/records/adr-011-interview-framework-with-prescriptive-templates.md` (modified)
- `docs/decisions/records/adr-012-interview-v2-gap-closure.md` (modified)
- `docs/decisions/topics/_index_skill-architecture.md` (modified)
- `docs/product-requirements/core-cli.md` (modified)
- `docs/product-requirements/knowledge-base.md` (modified)
- `justfile` (modified)
- `skills/do-work-board/justfile.template` (modified)
- `skills/do-work-knowledge/SKILL.md` (modified)
- `skills/do-work-knowledge/actions/help.md` (modified)
- `skills/do-work-knowledge/actions/interview-reference.md` (deleted)
- `skills/do-work-knowledge/actions/interview.md` (deleted)
- `skills/do-work-knowledge/actions/prompts.md` (modified)
- `skills/do-work-knowledge/crew-members/clear-questions.md` (modified)
- `skills/do-work-knowledge/crew-members/interviewer.md` (deleted)
- `skills/do-work-knowledge/docs/interview-guide.md` (deleted)
- `skills/do-work-knowledge/interviews/work-operating-model.md` (deleted)
- `skills/do-work-toolbox/SKILL.md` (modified)
- `skills/do-work-toolbox/crew-members/clear-questions.md` (modified)
- `skills/do-work-toolbox/crew-members/interviewer.md` (deleted)
- `skills/do-work/SKILL.md` (modified)
- `skills/do-work/actions/help.md` (modified)
- `skills/do-work/crew-members/clear-questions.md` (modified)
- `skills/do-work/crew-members/interviewer.md` (deleted)
- `skills/do-work/docs/command-line-guide.md` (modified)
- `skills/do-work/tools/do-work-cli/internal/commandruntime/command_usage.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/commands.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/commands_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/interview_commands.go` (deleted)
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/interview_commands_test.go` (deleted)
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/interview_derivations.go` (deleted)
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/interview_export_regression_test.go` (deleted)
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/interview_version_migration_test.go` (deleted)
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/memory_commands_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/transaction_files.go` (new)
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (modified)

**What was done:** Removed the interview tool: the action with its reference and guide, the template folder, the interviewer persona, six CLI commands with their tests and six Just recipes. The helpers that memory still uses moved to transaction_files.go, and every text that pointed at the tool is corrected.

## Decisions

- D-01: `mapValue` was not moved. Only interview code used it, so moving it would create dead code.
- D-02: The test helper `writeInterviewFixture` is renamed to `writeRepositoryFixture`, because memory tests use it.
- D-03: Also removed the six recipes from the suite's own `justfile`, the three `clear-questions.md` mentions, and the README line. They pointed at deleted things.
- D-04: Removed two interview lessons and one note about interview templates from `lessons-do-work-cli.md`. The `smoke-vs-characterization` family keeps its other lessons.
- D-05: Left `interviews` in the contract's `legacy_runtime_paths` list. It only asserts that no old root-level folder exists.

## Discovered Tasks

- `prime-do-work-cli.md`, trap `smoke-vs-characterization`: the sentence about template fixtures came from the interview exports. It may still read as a general test rule. `impact-negligible` → report only

## Qualification

Passed. The typed check is satisfied on `f02207849..f49b5ba72`. The check warns that the new file `transaction_files.go` is not named elsewhere. That is right for Go: files of one package need no link, and the memory commands call its functions. No file outside the request changed, except texts that pointed at deleted files.
