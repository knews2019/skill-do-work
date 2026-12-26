---
id: REQ-899
title: '[impact-negligible] Keep one copy of each small helper in the CLI'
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
claimed_at: 2026-12-26T20:04:29Z
---
# Keep one copy of each small helper in the CLI
## What
An audit found 7 small leftovers of one kind: helpers written more than once. Cut each one as listed below.

## Why
Together about 311 lines without tests, partly estimated. The program works without them, but every project carries them, and a rule or helper that exists twice must be changed twice.

## Detailed Requirements
- Six small helpers with a second version (about 75 lines). Keep the stricter parent-folder version, and test Windows line ends. Notes: `cli-publication-state-10`.
- Option parsing by hand in eight handlers (about 70 lines). Refuse empty values, with a test for an empty `--diff-range`. Notes: `cli-publication-state-12`.
- The same in four gate functions (about 49 lines). Use the parser of `suiteinstall`. Notes: `cli-pipeline-10`.
- Several versions of "write a file whole" (about 46 lines). Leave `publishCandidate` as it is. Notes: `cli-transactions-install-7`.
- Safe publish, twice in `mutation.go` (about 35 lines). Run the whole package once. Notes: `cli-toolbox-rest-5`.
- Three id parsers, two snapshots, one call repeated 8 times (about 30 lines). Do not loosen what `retire` accepts. Notes: `cli-finalize-cleanup-7`.
- Report path rules in three files (about 6 lines). Keep the extra conditions of each caller. Notes: `cli-toolbox-reports-9`.

## Red-Green Proof
**RED prompt/case:** Two copies of the same helper, for example the safe publish in `mutation.go`

**Why RED now:** A fix must be made in each copy, and some copies already give different results.

**GREEN when:** Each helper has one definition, found by `git grep "^func <name>"`, and the tests of all calling packages pass.

**Validation:** Inferred during capture from the acceptance check in the request

## Constraints
- The blocked-check runner in `blocked_probe_unix.go` is left out on purpose. Its separate version is a written decision, and v0.360.0 has just repaired it.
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
- **Finding:** T5, source: `do-work/inbox/2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`, no severity given
- **Verbatim claim:** "T5, Helpers written more than once"
- **Verdict:** Accept
- **Evidence:** Checked by name on v0.360.0 (`6e3c5c62b`): the main parts are still there.
- **Surface-cost:** N/A, a direct repair or deletion
- **Queue check:** REQ-880 to REQ-885 were queued at capture. None of them shares this root cause.

## Assets
- `do-work/user-requests/UR-254/assets/REQ-899-audit-notes.md`: where each part is, what breaks, and what the two reviewers corrected. Read the matching section before each cut.

## Full Context
See `do-work/user-requests/UR-254/input.md` for the complete input.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: "turn the five suite requests into tickets", finding T5 in `2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`*
