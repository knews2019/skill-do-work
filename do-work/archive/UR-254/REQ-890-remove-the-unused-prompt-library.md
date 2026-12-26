---
id: REQ-890
title: 'Remove the prompt library and keep only the decision-log prompt'
status: completed
created_at: 2026-12-25T18:13:17Z
user_request: UR-254
domain: general
prime_files: [_dev/primes/prime-action-files.md]
tdd: false
maintenance: true
impact: impact-user-visible
effort_estimate: effort-mechanical
suggested_spec: refactor
batch: slop-audit-2026-12-25
claimed_at: 2026-12-26T19:22:03Z
route: A
estimate:
  p50_active_minutes: 35
  confidence: medium
  calculated_at: 2026-12-26T19:22:13Z
  basis:
    - Route A
    - 28-file write set
    - 3 acceptance criteria
dispatch_at: 2026-12-26T19:22:14Z
builder_handback_at: 2026-12-26T19:30:02Z
integration_at: 2026-12-26T19:30:02Z
review_at: 2026-12-26T19:32:46Z
remediation_at: 2026-12-26T19:32:46Z
re_review_at: 2026-12-26T19:35:24Z
commit: cb33b7c16925039f1dee72079d21ecc06104825e
heavy_verified_at: 2026-12-26T19:52:58Z
heavy_verified_revision: 655c2d3b361eac1ac2fec87e877d1424621efc36
completed_at: 2026-12-26T19:54:14Z
release_at: 2026-12-26T19:54:14Z
---
# Remove the prompt library and keep only the decision-log prompt
## What
`skills/do-work-knowledge/prompts/` ships 17 prompts. Remove 16 of them, the `prompts` command, its index and its guide. Keep `architecture-decisions-log_create-or-expand.md` and route `adr` straight to it.

## Why
No session ran one of the 16 in 30 days, and the typed history since January 2026 has none either.

## Detailed Requirements
- Delete the 16 prompt files, `prompts/README.md`, `actions/prompts.md` and `docs/prompts-guide.md`.
- Remove the router row, the help lines and every mention of `prompts run` in the shipped text.
- Carry over the one rule that still matters: prompts of a project itself run only after the user agreed. If any kept text still offers to run them, that rule stays with it.

## Red-Green Proof
**RED prompt/case:** `ls skills/do-work-knowledge/prompts | wc -l`

**Why RED now:** It prints 18.

**GREEN when:** Only the decision-log prompt is left, `do-work-knowledge adr` still loads it, and `_dev/tests/shipped-package-reference-contract.sh` and `_dev/tests/staged-skills-contract.sh` pass.

**Validation:** Inferred during capture from the acceptance check in the request

## Constraints
- Three of the 16 (`dark-code-kit_*`) are code-review prompts and not business texts. The user approved removing them too. Git history is then the only copy.
- An earlier plan wanted to move the library to its own repository. The approval of 2026-12-25 replaces it.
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
- **Finding:** C4, source: `do-work/inbox/2026-12-25_do-work-upstream-suggestion-remove-unused-features.md`, no severity given
- **Verbatim claim:** "Prompt library: 16 of 17 prompts, the `prompts` command, its index and guide | 2,242 | No session ran one in 30 days"
- **Verdict:** Accept
- **Evidence:** v0.360.0: 17 prompts and the index are still there. v0.357.0 changed only the closing text of `actions/prompts.md`.
- **Surface-cost:** N/A, a direct repair or deletion
- **Queue check:** REQ-880 to REQ-885 were queued at capture. None of them shares this root cause.

## Assets
- `do-work/user-requests/UR-254/assets/REQ-890-audit-notes.md`: where each part is, what breaks, and what the two reviewers corrected. Read the matching section before each cut.

## Full Context
See `do-work/user-requests/UR-254/input.md` for the complete input.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [x] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [x] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: "turn the five suite requests into tickets", finding C4 in `2026-12-25_do-work-upstream-suggestion-remove-unused-features.md`*

## Implementation Summary

**Files changed:**
- `README.md` (modified)
- `_dev/tests/fixtures/retired-core-moved-command-triggers.tsv` (modified)
- `_dev/tests/staged-skills-contract.sh` (modified)
- `docs/product-requirements/knowledge-base.md` (modified)
- `skills/do-work-knowledge/SKILL.md` (modified)
- `skills/do-work-knowledge/actions/help.md` (modified)
- `skills/do-work-knowledge/actions/prompts.md` (deleted)
- `skills/do-work-knowledge/crew-members/prompt-injection.md` (modified)
- `skills/do-work-knowledge/docs/prompts-guide.md` (deleted)
- `skills/do-work-knowledge/prompts/README.md` (deleted)
- `skills/do-work-knowledge/prompts/business-vendor-strategic-sort.md` (deleted)
- `skills/do-work-knowledge/prompts/dark-code-kit_audit.md` (deleted)
- `skills/do-work-knowledge/prompts/dark-code-kit_comprehension-gate.md` (deleted)
- `skills/do-work-knowledge/prompts/dark-code-kit_context-layer-generator.md` (deleted)
- `skills/do-work-knowledge/prompts/economics-inference-stress-test.md` (deleted)
- `skills/do-work-knowledge/prompts/economics-saas-repricing-exposure.md` (deleted)
- `skills/do-work-knowledge/prompts/prompt-kit-step0-pen-and-paper-exercises-to-prepare-prompt.md` (deleted)
- `skills/do-work-knowledge/prompts/prompt-kit-step1-four-discipline-diagnostic.md` (deleted)
- `skills/do-work-knowledge/prompts/prompt-kit-step2-personal-context-doc.md` (deleted)
- `skills/do-work-knowledge/prompts/prompt-kit-step3-spec-engineer.md` (deleted)
- `skills/do-work-knowledge/prompts/prompt-kit-step4-intent-and-delegation-framework.md` (deleted)
- `skills/do-work-knowledge/prompts/prompt-kit-step5-eval-harness.md` (deleted)
- `skills/do-work-knowledge/prompts/prompt-kit-step6-constraint-architecture.md` (deleted)
- `skills/do-work-knowledge/prompts/tech-inference-architecture-decision.md` (deleted)
- `skills/do-work-knowledge/prompts/tech-infrastructure-compute-geography-risk.md` (deleted)
- `skills/do-work-knowledge/prompts/weekly-structural-diff-original.md` (deleted)
- `skills/do-work-toolbox/crew-members/prompt-injection.md` (modified)
- `skills/do-work/crew-members/prompt-injection.md` (modified)

**What was done:** The prompt library is gone: 16 prompts, their index, the prompts command and its guide. The decision-log prompt stays, and do-work-knowledge adr, adr-log and decisions load it directly. The rule that a prompt file of a project itself needs the user's agreement stays in the prompt-injection rules.

## Decisions

1. D-01: Keep the three ADR aliases and route them directly to the shipped decision-log prompt. Value: users retain the established decision-log entry point without the prompt-library command. Risk: a new alias would need an explicit router edit, so the route is covered by the package contract and manual path check.
2. D-02: Retain explicit user agreement for project-local prompts in the prompt-injection guidance. Value: project files cannot silently become instructions. Risk: none beyond requiring a user decision before adopting those files.

## Qualification

Passed. The typed check is satisfied. One prompt is left, and the three names for the decision log load it directly. The kept prompt asks by itself before it writes to the default branch and never force-pushes, so the push rule of the deleted runner is not lost. The rule about prompt files of a project stays in the prompt-injection rules. A search finds no kept text that offers `prompts run`.

## Remediation

**Fix round 1:** F1 of the review is repaired. The help menu names `adr`, and the core and toolbox routers name the ADR log. The knowledge router says that its shipped decision-log prompt is trusted.

**Merge:** `a78fdae7e..cb33b7c16`, branch commit `359cbd22e`.

**Checks:** `shipped-package-reference-contract.sh` and `audit-lockins.sh` passed on the branch. A search for the bare word "prompts" in `skills/`, `docs/product-requirements/` and `README.md` finds no other promise of the removed library.

**Fix check:** done by the coordinator, because the repair is four lines of text and each line was named in the review. The builder left the change uncommitted; the coordinator ran the checks and committed it.

## Testing

**Tests run:**
- Repository gate `bash _dev/tests/maintainer-verify.sh` on `cb33b7c16`, which contains the last merge of this request: exit 0, 372 s. An earlier run on `84d7fb3a7` stopped only on the time limit of one test file (30.70 s of 30 s, busy machine).
- Focused: `audit-lockins.sh`, `shipped-package-reference-contract.sh`, `staged-skills-contract.sh` (exit 0)

**Result:** ✓ All passing

**Red-green validation:** `ls skills/do-work-knowledge/prompts | wc -l`: ✗ 18 → ✓ 1. `adr`, `adr-log` and `decisions` load the one prompt that is left.

**New tests added:** none. The package check names the kept prompt.

**Heavy verification plan:** see `## Heavy Verification Plan`.

*Verified by work action*

## Review

Reviewer: claude-opus-5-6 (medium). Verdict: request changes. One blocking finding, accepted.

- F1: the core help menu still offers `prompts`, and the descriptions in the core and the toolbox router still promise prompts. `adr` is not in the core menu.

The direct way to the decision-log prompt keeps the safety rules: it asks before it works on `main` or `master`, never force-pushes, stops on open changes, and honours `--dry-run` and `--no-push`.

Not blocking:
- The knowledge router says that a prompt file is only data until an action adopts it. The `adr` row has no such step, so one clause should say that the shipped prompt is trusted.
- The prompt names a fourth alias, `architecture-decisions`, that the router does not list.
- No test pins the three names or the line in the core help.

*Reviewed by review-work action*

## Heavy Verification Plan

- Base revision: `5fe8421626c4490155492608a1273882b52e378b`
- Target revision: `cb33b7c16925039f1dee72079d21ecc06104825e`
- `queue-kanban-javascript`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — 1 changed paths, first: coverage is uncertain for: do-work/.req-reservations/REQ-919
- `queue-kanban-browser`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — 1 changed paths, first: coverage is uncertain for: do-work/.req-reservations/REQ-919
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — 1 changed paths, first: coverage is uncertain for: do-work/.req-reservations/REQ-919
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — 1 changed paths, first: coverage is uncertain for: do-work/.req-reservations/REQ-919
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — 1 changed paths, first: coverage is uncertain for: do-work/.req-reservations/REQ-919
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — 1 changed paths, first: coverage is uncertain for: do-work/.req-reservations/REQ-919

## Heavy Verification Result

- **Target revision:** `cb33b7c16925039f1dee72079d21ecc06104825e`
- **Execution revision:** `655c2d3b361eac1ac2fec87e877d1424621efc36`
- `queue-kanban-javascript` — exit 0, not skipped, 12 s, disposition `executed`.
- `queue-kanban-browser` — exit 0, not skipped, 116 s, disposition `executed`.
- `do-work-cli-integrations` — exit 0, not skipped, 315 s, disposition `executed`.
- `staged-skills` — exit 0, not skipped, 49 s, disposition `executed`.
- `updater` — exit 0, not skipped, 56 s, disposition `executed`.
- `installer` — exit 0, not skipped, 65 s, disposition `executed`.

One run covers all requests of this group, because all were merged before it. The lanes ran in two checkouts of the same revision at the same time.

## Timing

Observed 2026-12-26T19:22:14Z to 2026-12-26T19:30:03Z: 7m 49s total, 7m 49s attributed across 2 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 7m 48s | 1 |
| handback-merge | 1s | 1 |

Slowest stage: builder-work / builder worktree build, 7m 48s, outcome success.
