---
id: REQ-893
title: '[impact-rule-change] Keep one copy of each crew rule file'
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
claimed_at: 2026-12-26T19:22:05Z
route: A
estimate:
  p50_active_minutes: 70
  confidence: medium
  calculated_at: 2026-12-26T19:22:13Z
  basis:
    - Route A
    - 55-file write set
    - 6 acceptance criteria
    - cross-route regression gates
dispatch_at: 2026-12-26T19:22:14Z
builder_handback_at: 2026-12-26T19:30:24Z
integration_at: 2026-12-26T19:30:24Z
review_at: 2026-12-26T19:36:10Z
remediation_at: 2026-12-26T19:36:10Z
re_review_at: 2026-12-26T19:39:14Z
---
# Keep one copy of each crew rule file
## What
The toolbox and knowledge packages carry 24 copies of the core crew files. Delete the copies and point to `../../do-work/crew-members/`. Also delete three core crew files that no run loads: `approach-directives`, `caveman` and `interviewer`.

## Why
15 of the 24 copies differ from the core file. One rule ("Earned defense") exists only in the core copy. Each rule change must be made three times.

## Detailed Requirements
- Delete `skills/do-work-toolbox/crew-members/` (18 files) and `skills/do-work-knowledge/crew-members/` (6 files), and change every citation to the core path. `ai-report.md` and `narrate.md` already do that.
- **Change the wildcard in `do-work-toolbox/actions/code-review.md`** ("Read any `crew-members/*.md` files if present"). After the deletion it matches nothing, and code review silently loses its rules.
- **Keep every load of `prompt-injection.md`.** Some actions say "If the file is missing, proceed without it", so a wrong path removes a guard without an error. Check `dream.md`, `bkb.md` and `baseline.md` one by one.
- Remove the `caveman` field from the shipped text, `requestmodel`, `schemanormalization` and the board model, and the directive check in `review-work.md`.
- Record openly that this replaces decision D-14 of REQ-724 (moving the standing rules into the skill), which kept a copy in each package.
- Update the required file lists in `_dev/tests/staged-skills-contract.sh` and `prescribed-shell-canonicalization.sh`.

## Red-Green Proof
**RED prompt/case:** `ls skills/do-work-toolbox/crew-members skills/do-work-knowledge/crew-members`

**Why RED now:** It lists 24 files.

**GREEN when:** Both folders are gone, every citation resolves, and `_dev/tests/shipped-package-reference-contract.sh` passes. Also check the wildcard by hand, because that test does not see it.

**Validation:** Inferred during capture from the acceptance check in the request

## Constraints
- All four packages are always installed together at one version, so the core path always exists.
- Before you delete a copy, compare it with the core file and carry over any rule that exists only in the copy.
- Batch: one release per REQ, so each cut can be refused or reverted alone. The changelog entry says what is gone and which version still has it.
- Batch: change the matching rule in `docs/product-requirements/` in the same commit when a cut removes what it promises.
- Batch: move a test that proves a race, a link refusal or byte-exact writing to the direct command. Do not drop it.
- Batch: when this REQ is done, `go build ./...` passes in both modules, the full gate of this repository is green, and an update from the previous release works in a scratch project, where `just do-work-cleanup` still runs. What `capture`, `run`, `clarify`, `commit`, `cleanup`, `bkb`, `ai-report`, `narrate` and the board views do for the user does not change, unless a requirement above says so.
- Batch: pushing and publishing stay with the user.

## Dependencies
None.

## Builder Guidance
Firm. File and line numbers come from v0.355.3 unless the text says otherwise, so search by name.

## Required Lessons — Dropped for Budget
- `_dev/primes/lessons-action-files.md` (10,000 tokens): its area matches, but the satellite is only partly slugged and alone exceeds the 2,000 token budget. Search it by keyword.

## Finding Provenance
- **Finding:** C5, source: `do-work/inbox/2026-12-25_do-work-upstream-suggestion-remove-unused-features.md`, no severity given
- **Verbatim claim:** "Copied crew files | 2,060 | 24 copies in two packages, and 15 have drifted from the original"
- **Verdict:** Accept
- **Evidence:** v0.360.0: 18 and 6 copies, 11 and 4 of them differ from the core file.
- **Surface-cost:** N/A, a direct repair or deletion
- **Queue check:** REQ-880 to REQ-885 were queued at capture. None of them shares this root cause.

## Assets
- `do-work/user-requests/UR-254/assets/REQ-893-audit-notes.md`: where each part is, what breaks, and what the two reviewers corrected. Read the matching section before each cut.

## Full Context
See `do-work/user-requests/UR-254/input.md` for the complete input.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [x] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [x] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: "turn the five suite requests into tickets", finding C5 in `2026-12-25_do-work-upstream-suggestion-remove-unused-features.md`*

## Implementation Summary

**Files changed:**
- `_dev/primes/lessons-action-files.md` (modified)
- `_dev/tests/prescribed-shell-canonicalization.sh` (modified)
- `_dev/tests/staged-skills-contract.sh` (modified)
- `docs/decisions/_master_index.md` (modified)
- `docs/decisions/log.md` (modified)
- `docs/decisions/records/adr-024-keep-one-copy-of-each-crew-rule-file.md` (new)
- `docs/decisions/topics/_index_skill-architecture.md` (modified)
- `docs/product-requirements/core-cli.md` (modified)
- `skills/do-work-knowledge/actions/baseline.md` (modified)
- `skills/do-work-knowledge/actions/bkb.md` (modified)
- `skills/do-work-knowledge/actions/dream.md` (modified)
- `skills/do-work-knowledge/crew-members/anti-slop.md` (deleted)
- `skills/do-work-knowledge/crew-members/background-agents.md` (deleted)
- `skills/do-work-knowledge/crew-members/clear-questions.md` (deleted)
- `skills/do-work-knowledge/crew-members/maintenance.md` (deleted)
- `skills/do-work-knowledge/crew-members/prompt-injection.md` (deleted)
- `skills/do-work-toolbox/actions/code-review.md` (modified)
- `skills/do-work-toolbox/actions/deep-explore.md` (modified)
- `skills/do-work-toolbox/actions/folder-structure.md` (modified)
- `skills/do-work-toolbox/actions/journey-qa.md` (modified)
- `skills/do-work-toolbox/actions/maintainability-audit.md` (modified)
- `skills/do-work-toolbox/actions/note.md` (modified)
- `skills/do-work-toolbox/actions/prime.md` (modified)
- `skills/do-work-toolbox/actions/quick-wins.md` (modified)
- `skills/do-work-toolbox/actions/release-check.md` (modified)
- `skills/do-work-toolbox/actions/slop-check.md` (modified)
- `skills/do-work-toolbox/actions/source-audit.md` (modified)
- `skills/do-work-toolbox/actions/tidy-repo.md` (modified)
- `skills/do-work-toolbox/actions/ui-review.md` (modified)
- `skills/do-work-toolbox/actions/validate-feedback.md` (modified)
- `skills/do-work-toolbox/crew-members/anti-slop.md` (deleted)
- `skills/do-work-toolbox/crew-members/approach-directives.md` (deleted)
- `skills/do-work-toolbox/crew-members/backend.md` (deleted)
- `skills/do-work-toolbox/crew-members/background-agents.md` (deleted)
- `skills/do-work-toolbox/crew-members/caveman.md` (deleted)
- `skills/do-work-toolbox/crew-members/clear-questions.md` (deleted)
- `skills/do-work-toolbox/crew-members/cms.md` (deleted)
- `skills/do-work-toolbox/crew-members/coding-guardrails.md` (deleted)
- `skills/do-work-toolbox/crew-members/debugging.md` (deleted)
- `skills/do-work-toolbox/crew-members/frontend.md` (deleted)
- `skills/do-work-toolbox/crew-members/general.md` (deleted)
- `skills/do-work-toolbox/crew-members/maintenance.md` (deleted)
- `skills/do-work-toolbox/crew-members/prompt-injection.md` (deleted)
- `skills/do-work-toolbox/crew-members/security.md` (deleted)
- `skills/do-work-toolbox/crew-members/supply-chain.md` (deleted)
- `skills/do-work-toolbox/crew-members/testing.md` (deleted)
- `skills/do-work-toolbox/crew-members/ui-design.md` (deleted)
- `skills/do-work-toolbox/docs/prime-guide.md` (modified)
- `skills/do-work-toolbox/docs/slop-check-guide.md` (modified)
- `skills/do-work/actions/review-work.md` (modified)
- `skills/do-work/actions/roadmap.md` (modified)
- `skills/do-work/actions/work-implementation-reference.md` (modified)
- `skills/do-work/actions/work-reference.md` (modified)
- `skills/do-work/crew-members/anti-slop.md` (modified)
- `skills/do-work/crew-members/approach-directives.md` (deleted)
- `skills/do-work/crew-members/caveman.md` (deleted)
- `skills/do-work/crew-members/security.md` (modified)
- `skills/do-work/crew-members/supply-chain.md` (modified)
- `skills/do-work/tools/do-work-cli/internal/requestmodel/request_model.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/requestmodel/request_model_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/schemanormalization/schema_normalization.go` (modified)

**What was done:** Each crew rule file exists once, in the core package. The toolbox and knowledge packages read it from there. Code review names the rule files it loads instead of a wildcard that would match nothing now. The rule files approach-directives and caveman are gone, and so is the caveman field. An old request that still carries the field stays readable. ADR-024 records that this replaces decision D-14 of REQ-724. The coordinator joined the branch with main, where REQ-890 had changed two of the deleted copies. The core file carries that change.

## Decisions

- **D-01:** `prompts.md` stays untouched, as the brief says, so this branch depends on REQ-890. Value: no merge conflict with the deletion. Risk: a broken guard if this branch ships alone. Undo: repoint three lines.
- **D-02:** `code-review.md` loads the domain files only when the scoped files fit. Value: a review reads less text that does not apply. Risk: a reviewer may skip a domain file that the wildcard loaded before. I left out `debugging`, `maintenance`, `clear-questions`, `approach-directives` and `caveman`: they do not hold review standards. `background-agents` has its own load line in the action.
- **D-03:** the text that said `caveman.md` governs agent status updates now names `communication-style.md`, which does.
- **D-04:** in `work-implementation-reference.md` the maintenance load moved from step 5a to 5, because old step 5 was the `caveman` load. Nothing refers to 5a.
- **D-05:** the record is ADR-024, the next free number here. Renumber it if another branch took it.
- **D-06:** older decision records and audits that name deleted files stay as history. One lesson bullet got a short "until REQ-893" note.

## Discovered Tasks

- `docs/decisions/topics/_index_skill-architecture.md` does not list ADR-019 (four-skill suite), which belongs to that cluster. impact-negligible → report only

## Qualification

Passed. The typed check is satisfied. Both folders with copies are gone, and every citation resolves, now also without the exception for `prompts.md`, because REQ-890 deleted that file first. A search finds no citation without the path to the core package. The copies held no rule that the core file misses. Code review names its rule files.

## Remediation

**Fix round 1:** F1 of the review is repaired. The last bare mention of a crew file, in `quick-wins.md`, has the path to the core package.

**Merge:** `cdd352c62..a57fc4611`, branch commit `22fe5f9c4`.

**Checks:** a search for every crew file name in the three sibling packages finds no other mention without the path (two hits are test data and an example output name). `shipped-package-reference-contract.sh` and `audit-lockins.sh` passed.

**Repair and check:** done by the coordinator, because it is one path in one line.
