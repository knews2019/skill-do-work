---
id: REQ-904
title: '[impact-rule-change] Shorten toolbox instructions that repeat themselves'
status: claimed
created_at: 2026-12-25T18:13:17Z
user_request: UR-254
domain: general
prime_files: [_dev/primes/prime-action-files.md]
tdd: false
maintenance: true
impact: impact-rule-change
effort_estimate: effort-substantive
suggested_spec: refactor
batch: slop-audit-2026-12-25
claimed_at: 2026-12-26T19:31:45Z
---
# Shorten toolbox instructions that repeat themselves
## What
An audit found 9 small leftovers of one kind: toolbox. Cut each one as listed below.

## Why
Together about 467 lines without tests, partly estimated. The program works without them, but every project carries them, and a rule or helper that exists twice must be changed twice.

## Detailed Requirements
- `inspect.md` and its guide (about 200 lines). Shorten in place. It must stay read-only, so do not fold it into `commit`. Notes: `cross-overlap-14`.
- Design rules copied into `ui-review.md` (about 100 lines). Load `ui-design.md`. Keep Step 2 item 4. Notes: `toolbox-actions-10`.
- Dry run and own commit in `architecture.go` (about 86 lines). Keep the exclusive folder claim. Notes: `cli-toolbox-rest-4`.
- Closing tables in six actions (about 68 lines). Move about 7 unique rows first. Notes: `toolbox-actions-9`.
- `ideation-adhd` in `install` (about 4 lines). Also in both help menus. Notes: `toolbox-actions-13`.
- Lab diary in `narration-voices.md` (about 3 lines). Keep three sentences on the choice. Notes: `toolbox-docs-10`.
- Image command text in `ai-report-reference.md` (about 3 lines). Keep the opt-in variable and its warning. Notes: `toolbox-actions-12`.
- Internal rules in `ai-report-guide.md` (about 2 lines). Keep the headings others link to. Notes: `toolbox-docs-8`.
- Unused field `unavailable` in `audit_churn.go` (about 1 line). Leave the copy detection as it is. Notes: `cli-toolbox-rest-8`.

## Red-Green Proof
**RED prompt/case:** `wc -l skills/do-work-toolbox/actions/inspect.md skills/do-work-toolbox/actions/ui-review.md`

**Why RED now:** It prints 424 and 306.

**GREEN when:** Both are clearly shorter. `inspect` still changes nothing, `ui-review` still loads the design rules, and `_dev/tests/shipped-package-reference-contract.sh` finds no dead link.

**Validation:** Inferred during capture from the acceptance check in the request

## Constraints
- The audit of 2026-08-11 marked many closing rows as KEEP because of a real incident. Move such a row into the step that it protects.
- The oversized gallery pictures are left out on purpose: new pictures would add more to the git history than they save.
- `stray-check` stays until the user decides about it.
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
- `_dev/primes/lessons-action-files.md` (10,000 tokens): its area matches, but the satellite is only partly slugged and alone exceeds the 2,000 token budget. Search it by keyword.

## Finding Provenance
- **Finding:** T10, source: `do-work/inbox/2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`, no severity given
- **Verbatim claim:** "T10, Toolbox"
- **Verdict:** Accept
- **Evidence:** Checked by name on v0.360.0 (`6e3c5c62b`): the main parts are still there.
- **Surface-cost:** N/A, a direct repair or deletion
- **Queue check:** REQ-880 to REQ-885 were queued at capture. None of them shares this root cause.

## Assets
- `do-work/user-requests/UR-254/assets/REQ-904-audit-notes.md`: where each part is, what breaks, and what the two reviewers corrected. Read the matching section before each cut.

## Full Context
See `do-work/user-requests/UR-254/input.md` for the complete input.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: "turn the five suite requests into tickets", finding T10 in `2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`*
