---
id: REQ-903
title: '[impact-rule-change] Shorten core instructions that repeat themselves'
status: completed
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
depends_on: [REQ-893]
claimed_at: 2026-12-26T19:31:45Z
route: A
estimate:
  p50_active_minutes: 55
  confidence: medium
  calculated_at: 2026-12-26T19:31:46Z
  basis:
    - Route A
    - 35-file write set
    - 13 acceptance criteria
    - cross-route regression gates
dispatch_at: 2026-12-26T19:31:46Z
builder_handback_at: 2026-12-26T19:59:43Z
integration_at: 2026-12-26T19:59:44Z
review_at: 2026-12-26T20:03:55Z
commit: 3fc92ecefc36dbdb3833fe8648475b8a78d30671
heavy_verified_at: 2026-12-26T20:59:05Z
heavy_verified_revision: eda52821bc394c0e1979649fecb869757d1cb60f
completed_at: 2026-12-26T20:59:31Z
release_at: 2026-12-26T20:59:31Z
---
# Shorten core instructions that repeat themselves
## What
An audit found 13 small leftovers of one kind: core action texts. Cut each one as listed below.

## Why
Together about 1,137 lines without tests, partly estimated. The program works without them, but every project carries them, and a rule or helper that exists twice must be changed twice.

## Detailed Requirements
- `roadmap.md`, `forensics.md` and their guides (about 300 lines). Shorten in place, keep both commands and the notes block. Notes: `cross-overlap-13`.
- Closing tables in 13 action files (about 229 lines). Move rows that stand nowhere else first. Change the rule that asks for these tables. Notes: `core-actions-1`.
- Passes of `cleanup.md` told by hand (about 140 lines). Keep the headings and the three consent rules. Notes: `core-actions-2`.
- `sample-archived-req.md` (about 115 lines). Keep "Timestamps tell the story" in `work.md`. Notes: `core-actions-5`.
- `kb-lessons-handoff.md` (about 100 lines). Load it only when lessons are added. Notes: `core-actions-3`.
- Inner workings in two command guides (about 70 lines). Keep the secret-pattern list and the three warnings. Notes: `core-support-8`.
- Comments in the request field list (about 50 lines). Keep the time and quoting rules. Notes: `core-actions-8`.
- Crew files that say when they are loaded (about 41 lines). Move the condition to the loader table first. Notes: `core-support-10`.
- `docs/standing-preferences.md` (about 41 lines). Drop the README link. Notes: `core-support-11`.
- Review percentages (about 30 lines). Keep Risk, Acceptance and the blocking findings. Notes: `core-actions-9`.
- Check for `approach-directives` (about 10 lines). Together with that crew file. Notes: `core-actions-12`.
- Manual steps in the worktree reference (about 9 lines). Keep the headings and "never --force". Notes: `core-actions-11`.
- Pointers to steps that are gone (about 2 lines). Refer to headings by name. Notes: `core-actions-14`.

## Red-Green Proof
**RED prompt/case:** `wc -l skills/do-work/actions/roadmap.md skills/do-work/actions/forensics.md skills/do-work/actions/sample-archived-req.md`

**Why RED now:** It prints 291, 169 and 113.

**GREEN when:** The files named above are shorter or gone, both commands still work, `_dev/tests/shipped-package-reference-contract.sh` finds no dead link, and `_dev/tests/contract-regressions.sh` and `defensive-surface-audit.sh` pass.

**Validation:** Inferred during capture from the acceptance check in the request

## Constraints
- The audit of 2026-08-11 marked many closing rows as KEEP because of a real incident. Move such a row into the step that it protects. Delete only rows that repeat a rule above them.
- Change the rule in `_dev/primes/lessons-action-files.md` that asks for these tables, or they come back.
- v0.357.0 already shortened `kb-lessons-handoff.md`. Start from the current text.
- REQ-880 rewrites the answers of `roadmap`, `verify-requests` and `abandon`. When it is done, start from its text and keep its plain wording. When it is not done, leave the output templates of these three files to it.
- A row that needs more than its text says is left out and recorded in `## Decisions`. It does not make this REQ bigger.
- Batch: one release per REQ, so each cut can be refused or reverted alone. The changelog entry says what is gone and which version still has it.
- Batch: change the matching rule in `docs/product-requirements/` in the same commit when a cut removes what it promises.
- Batch: move a test that proves a race, a link refusal or byte-exact writing to the direct command. Do not drop it.
- Batch: when this REQ is done, `go build ./...` passes in both modules, the full gate of this repository is green, and an update from the previous release works in a scratch project, where `just do-work-cleanup` still runs. What `capture`, `run`, `clarify`, `commit`, `cleanup`, `bkb`, `ai-report`, `narrate` and the board views do for the user does not change, unless a requirement above says so.
- Batch: pushing and publishing stay with the user.

## Dependencies
- REQ-893 (Keep one copy of each crew rule file) first: the request asks for this order, because both change the same files.

## Builder Guidance
Firm on the list. The line counts are only for orientation. File and line numbers come from v0.355.3 unless the text says otherwise, so search by name.

## Required Lessons — Dropped for Budget
- `_dev/primes/lessons-action-files.md` (10,000 tokens): its area matches, but the satellite is only partly slugged and alone exceeds the 2,000 token budget. Search it by keyword.

## Finding Provenance
- **Finding:** T9, source: `do-work/inbox/2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`, no severity given
- **Verbatim claim:** "T9, Core action texts"
- **Verdict:** Accept
- **Evidence:** Checked by name on v0.360.0 (`6e3c5c62b`): the main parts are still there.
- **Surface-cost:** N/A, a direct repair or deletion
- **Queue check:** REQ-880 to REQ-885 were queued at capture. REQ-880 changes how `roadmap`, `verify-requests` and `abandon` answer, which are files that this REQ shortens too. The goals differ, so it stays separate.

## Assets
- `do-work/user-requests/UR-254/assets/REQ-903-audit-notes.md`: where each part is, what breaks, and what the two reviewers corrected. Read the matching section before each cut.

## Full Context
See `do-work/user-requests/UR-254/input.md` for the complete input.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [x] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [x] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: "turn the five suite requests into tickets", finding T9 in `2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`*

## Implementation Summary

**Files changed:**
- `README.md` (modified)
- `_dev/primes/lessons-action-files.md` (modified)
- `_dev/tests/audit-lockins.sh` (modified)
- `_dev/tests/prescribed-shell-canonicalization.sh` (modified)
- `docs/product-requirements/work-pipeline.md` (modified)
- `skills/do-work-toolbox/actions/inspect.md` (modified)
- `skills/do-work/actions/abandon.md` (modified)
- `skills/do-work/actions/ai-evaluation-loop-reference.md` (modified)
- `skills/do-work/actions/capture-reference.md` (modified)
- `skills/do-work/actions/capture.md` (modified)
- `skills/do-work/actions/clarify.md` (modified)
- `skills/do-work/actions/cleanup.md` (modified)
- `skills/do-work/actions/commit.md` (modified)
- `skills/do-work/actions/forensics.md` (modified)
- `skills/do-work/actions/kb-lessons-handoff.md` (modified)
- `skills/do-work/actions/review-work.md` (modified)
- `skills/do-work/actions/roadmap.md` (modified)
- `skills/do-work/actions/run-simple-reqs.md` (modified)
- `skills/do-work/actions/run-with-recovery.md` (modified)
- `skills/do-work/actions/sample-archived-req.md` (deleted)
- `skills/do-work/actions/session-handoff.md` (modified)
- `skills/do-work/actions/stakeholder-answers.md` (modified)
- `skills/do-work/actions/verify-requests.md` (modified)
- `skills/do-work/actions/version.md` (modified)
- `skills/do-work/actions/work-implementation-reference.md` (modified)
- `skills/do-work/actions/work-reference.md` (modified)
- `skills/do-work/actions/work-review-reference.md` (modified)
- `skills/do-work/actions/work.md` (modified)
- `skills/do-work/actions/worktree-isolation-reference.md` (modified)
- `skills/do-work/crew-members/anti-slop.md` (modified)
- `skills/do-work/crew-members/backend.md` (modified)
- `skills/do-work/crew-members/background-agents.md` (modified)
- `skills/do-work/crew-members/clear-questions.md` (modified)
- `skills/do-work/crew-members/cms.md` (modified)
- `skills/do-work/crew-members/coding-guardrails.md` (modified)
- `skills/do-work/crew-members/communication-style.md` (modified)
- `skills/do-work/crew-members/debugging.md` (modified)
- `skills/do-work/crew-members/frontend.md` (modified)
- `skills/do-work/crew-members/general.md` (modified)
- `skills/do-work/crew-members/go-style.md` (modified)
- `skills/do-work/crew-members/maintenance.md` (modified)
- `skills/do-work/crew-members/prompt-injection.md` (modified)
- `skills/do-work/crew-members/security.md` (modified)
- `skills/do-work/crew-members/shared-principles.md` (modified)
- `skills/do-work/crew-members/supply-chain.md` (modified)
- `skills/do-work/crew-members/testing.md` (modified)
- `skills/do-work/crew-members/ui-design.md` (modified)
- `skills/do-work/docs/cleanup-guide.md` (modified)
- `skills/do-work/docs/command-line-guide.md` (modified)
- `skills/do-work/docs/forensics-guide.md` (deleted)
- `skills/do-work/docs/prescribed-shell-primitives.md` (modified)
- `skills/do-work/docs/review-work-guide.md` (modified)
- `skills/do-work/docs/roadmap-guide.md` (deleted)
- `skills/do-work/docs/standing-preferences.md` (deleted)
- `skills/do-work/docs/status-guide.md` (modified)
- `skills/do-work/docs/work-guide.md` (modified)

**What was done:** The core instructions say each rule once: shorter roadmap, forensics and cleanup, no closing tables, no archived example, no percentages in a review, and the lesson hand-off is loaded only on request.

## Decisions

D-01. Kept both diagnostic commands separate. Roadmap can still read files without Go. Forensics uses doctor evidence and keeps the board’s numbered checks, including Check 14. Removed duplicate guides and repaired callers.

Value: Readers have one place to find each procedure and can still see skipped checks.

Risk: Old external bookmarks to the removed guides will need the action paths.

D-02. Preserved incident safeguards at the following destinations. Rules already present at the destination needed no second copy.

- Roadmap closing checks → Step 2 for untriaged work, grouping and overlaps, Step 3 for missing completion proof, and Output Format for empty sections and no ready work.
- Forensics Red Flags → Canonical Mechanical Coverage for recent mtimes and hollow results, Recurring Corrections for theme grouping, and Output Format for identification, coverage and the narrow all-clear.
- Capture checklist → Prepare files for explaining absent proof. Kept the actual capture commit format in Step 7.
- Run-simple-reqs rationalizations → Step 1 for explicit dependency bypass, maintenance exclusion and TDD eligibility.
- Run-with-recovery rationalizations → Step 1 for stray-file refusal, including .DS_Store, and accounting for checkpoint entries including foreign claims before proceeding.
- Session-handoff closing rows → already covered by Step 3 for zero commits ahead and naming uncommitted files. Foreign work, no removal, rewrite and ordering rules remain in the steps.
- Stakeholder-answers closing reminder → Step 4 for leaving implementation to the queue.
- Verify-requests checklist → Step 4 for word-by-word comparison.
- Abandon closing warning → Step 1 for classifying failure before cancellation.
- Clarify closing rules → Check for pending questions for absent questions, prior answers and stale discard confirmation, Present questions for the one-time summary, Step 5.5 for blocked context, and Report for per-ID results.
- Commit closing rules → Step 3 for terminal aliases, separating unrelated requests and citing the associated request.
- Review-work closing rules → Read REQ for unchecked P-A-U items as Minor, Calibrating Review Depth for escalation on any route, and the requirements comparison for checking the diff.
- Version closing warnings → version response for rereading disk and update handling for unsafe, refused, global and non-Git cases.
- Work closing rules → selection for recovery refusal and collision holds, mechanical evidence for the baseline, summary for hollow results and scope, Step 9 for operative branch name and no forced deletion, and Loop or Exit for holds and pause checkpoints. Removed the contradictory hour warning.
- Cleanup closing rules → Steps for running every pass, Pass 0 for terminal leftovers, Pass 1 for duplicates, failures and membership, Pass 2 for empty URs, Pass 4 for stale eligibility, retired IDs, deliverables and explicit sweeping, Passes 5 and 6 for consent, Pass 6 for avoiding hand-picked hashes, and Repoint Documentation Links for old paths.

Value: Safeguards are visible when the decision is made.

Risk: Readers who previously skipped straight to closing checklists must use the relevant step.

D-03. A failed acceptance check or a blocking finding requests changes. Passing acceptance with no blocker approves. Partial or untested acceptance without a blocker gets “Approve with follow-ups”. Kept the separate AI evaluation loop decision.

Value: The verdict states what was verified and what remains uncertain.

Risk: An untested result with no blocker can receive qualified approval. Its acceptance state stays visible in the report.

D-04. Kept short crew reminders where other callers depend on them, the normalization outcome table that the board references and the manual worktree safeguards that commands do not cover. Adjusted the toolbox inspect links only where removing the inventory section broke them. Updated tests for the retired executable table and heading while retaining the orchestration and secret checks. No race, link refusal or byte-exact test was removed.

Value: Readers retain safety rules on paths outside the main loader.

Risk: The remaining short cross-references need to track their source headings.

## Discovered Tasks

- impact-negligible — Board comments in `skills/do-work-board/tools/queue-kanban/verify.go` and `verify_test.go` still refer to the estimate as Step 3.6. The timestamp comparison is unaffected → report only

## Qualification

Passed. The typed check is satisfied. All 13 rows are addressed, the row about `approach-directives` was already done by REQ-893. The GREEN command prints 91 and 103 lines, and the archived example is gone.

The Terra builder stopped after 2 of the 13 rows, and an Astra builder continued on the same branch. It checked the inherited cuts against the original text too.

The coordinator read the whole change in the work loop, cleanup, worktree rules, crew files and product rules. The rules about consent, secrets, forced deletion, foreign claims and stale runs are still there, now in the step that they protect. The branch merged without a conflict.

## Testing

**Tests run:**
- Repository gate `bash _dev/tests/maintainer-verify.sh` on `6d40e97ae`, which contains the last merge of this request: exit 0, 486 s. An earlier run on `8fdf301cf` stopped only on the time limit of two test files (43 s and 40 s of 30 s, busy machine).
- Focused: `audit-lockins.sh`, `shipped-package-reference-contract.sh`, `prescribed-shell-canonicalization.sh`, `defensive-surface-audit.sh`, `contract-regressions.sh`, `action-shell-blocks.sh`, `go test -p 2 ./internal/doctor/` (exit 0)
- Update rehearsal by the builder in a scratch project: 0.364.0 installed, updated to this branch, `just do-work-cleanup` and `just do-work-doctor` ran

**Result:** ✓ All passing

**Red-green validation:** `wc -l roadmap.md forensics.md sample-archived-req.md`: ✗ 166, 168 and 113 → ✓ 91, 103 and no such file.

**Existing tests updated:** the places that looked for a removed table or heading. The checks for secrets and fallbacks stay.

**Heavy verification plan:** see `## Heavy Verification Plan`.

*Verified by work action*

## Review

Reviewer: claude-opus-5-6 (high). Verdict: approve. No blocking finding.

The reviewer compared every deleted closing row in 13 action files with the text that stays and found no lost rule that would make an agent act wrongly. The unique rules stand in the step that they protect. All 56 fields of the request schema are still there. It followed four flows with the new text only: cleanup with a blanked request and a stale run (also run in a scratch project), a conflict at the hand-back merge, a review without a usable acceptance test, and a roadmap with a dependency cycle.

NOT BLOCKING: the defaults of six fields stand only in the Go source now; `AGENTS.md` and `prime-action-files.md` still say "earned sections"; `forensics.md` has a Step 1 and then checks 10 and 14; `roadmap.md` explains a dependency cycle only when the status already says so, as before; one clumsy sentence in `prompt-injection.md`; double blank lines in three files.

RISK: Low. ACCEPTANCE: Pass.

*Reviewed by review-work action*

## Heavy Verification Plan

- Base revision: `8fdf301cfc3ff8a09117d733ea933ef2bbf2afb5`
- Target revision: `3fc92ecefc36dbdb3833fe8648475b8a78d30671`
- `queue-kanban-javascript`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — 2 changed paths, first: _dev/tests/audit-lockins.sh matched subtree _dev/tests
- `queue-kanban-browser`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — 2 changed paths, first: _dev/tests/audit-lockins.sh matched subtree _dev/tests
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — 2 changed paths, first: _dev/tests/audit-lockins.sh matched subtree _dev/tests
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — 53 changed paths, first: _dev/tests/audit-lockins.sh matched subtree _dev/tests
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — 3 changed paths, first: _dev/tests/audit-lockins.sh matched subtree _dev/tests
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — 3 changed paths, first: README.md matched exact path README.md

## Heavy Verification Result

- **Target revision:** `3fc92ecefc36dbdb3833fe8648475b8a78d30671`
- **Execution revision:** `eda52821bc394c0e1979649fecb869757d1cb60f`
- `queue-kanban-javascript` — exit 0, not skipped, 9 s, disposition `executed`.
- `queue-kanban-browser` — exit 0, not skipped, 74 s, disposition `executed`.
- `do-work-cli-integrations` — exit 0, not skipped, 330 s, disposition `executed`.
- `staged-skills` — exit 0, not skipped, 33 s, disposition `executed`.
- `updater` — exit 0, not skipped, 34 s, disposition `executed`.
- `installer` — exit 0, not skipped, 43 s, disposition `executed`.

One run covers all requests of this group, because all were merged before it. The lanes ran in two checkouts of the same revision at the same time.

## Timing

Observed 2026-12-26T19:31:46Z to 2026-12-26T19:59:44Z: 27m 58s total, 27m 58s attributed across 2 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 27m 58s | 1 |
| handback-merge | 0s | 1 |

Slowest stage: builder-work / builder worktree build, 27m 58s, outcome success.
