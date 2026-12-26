---
id: REQ-887
title: 'One answer no longer releases a request that still has open questions'
status: completed
created_at: 2026-12-25T18:13:17Z
user_request: UR-254
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
tdd: true
maintenance: false
impact: impact-user-visible
effort_estimate: effort-mechanical
suggested_spec: bug-fix
batch: slop-audit-2026-12-25
claimed_at: 2026-12-26T18:34:45Z
route: A
estimate:
  p50_active_minutes: 5
  confidence: high
  calculated_at: 2026-12-26T18:36:01Z
  basis:
    - trivial short-circuit
dispatch_at: 2026-12-26T18:36:58Z
builder_handback_at: 2026-12-26T18:38:45Z
integration_at: 2026-12-26T18:38:46Z
review_at: 2026-12-26T18:42:19Z
commit: 248570f4cc21ac4a445b0668747747437679d342
heavy_verified_at: 2026-12-26T19:52:47Z
heavy_verified_revision: 655c2d3b361eac1ac2fec87e877d1424621efc36
completed_at: 2026-12-26T19:53:21Z
release_at: 2026-12-26T19:53:21Z
---
# One answer no longer releases a request that still has open questions
## What
`answer` in `clarify` mode looks for the open questions with a plain text search for `## Open Questions`. When a sentence earlier in the request mentions that heading, the search stops there, finds no open question and sets the request to `pending`. Read the section with the parser the suite already has.

## Why
An agent can then build the request without the other answers of the user. No case in real use is known. The bug was found by reading the code and then reproduced.

## Detailed Requirements
- `questionSectionBytes` in `internal/publication/answer.go` uses `requestmodel.VisibleSections` instead of `bytes.Index`. The tested patch is in the full input.
- Add the test row from the request to `TestBuildAnswerPlanDerivesClarifyDispositionFromWholeRecord` in `answer_test.go`: two open questions, one answered, in a body whose first section names the heading. Expected status: `pending-answers`.

## Red-Green Proof
**RED prompt/case:** A request with two open questions and the sentence "see ## Open Questions." in its first section gets an answer to the first question.

**Why RED now:** Run on a build of v0.360.0 on 2026-12-25: exit 0, `status: pending`, and the second question is still open.

**GREEN when:** The new test row passes and fails without the patch. The request stays `pending-answers` after the first answer and becomes `pending` after the second.

**Validation:** Inferred during capture from the acceptance check in the request

## Constraints
- A request without an Open Questions section behaves as before, because the function still returns the whole body.
- The manifest and the answer format do not change. Other text searches in the package are out of scope.
- Batch: one release per REQ, so each cut can be refused or reverted alone. The changelog entry says what is gone and which version still has it.
- Batch: change the matching rule in `docs/product-requirements/` in the same commit when a cut removes what it promises.
- Batch: move a test that proves a race, a link refusal or byte-exact writing to the direct command. Do not drop it.
- Batch: pushing and publishing stay with the user.

## Dependencies
None.

## Builder Guidance
Firm. The patch still applies to v0.360.0. It passed `go test ./internal/publication/ ./internal/requestmodel/` on v0.359.0. File and line numbers come from v0.355.3 unless the text says otherwise, so search by name.

## Required Lessons — Dropped for Budget
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (10,000 tokens): its area matches, but the satellite is only partly slugged and alone exceeds the 2,000 token budget. Search it by keyword.

## Finding Provenance
- **Finding:** R2, source: `do-work/inbox/2026-12-25_do-work-upstream-suggestion-open-questions-by-section.md`, no severity given
- **Verbatim claim:** "When a sentence earlier in the request mentions that heading, the search stops there, finds no open question and releases the request."
- **Verdict:** Accept
- **Evidence:** Reproduced on v0.360.0 (`6e3c5c62b`). `git apply --check --directory=skills/do-work` accepts the patch.
- **Surface-cost:** N/A, a direct repair or deletion
- **Queue check:** REQ-880 to REQ-885 were queued at capture. None of them shares this root cause.

## Full Context
See `do-work/user-requests/UR-254/input.md` for the complete input.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [x] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [x] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: "turn the five suite requests into tickets", finding R2 in `2026-12-25_do-work-upstream-suggestion-open-questions-by-section.md`*

## Implementation Summary

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/publication/answer.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/publication/answer_test.go` (modified)

**What was done:** `questionSectionBytes` in `answer.go` finds the open questions with the shared section parser instead of a plain text search. Two test rows cover a request whose first section names the heading: it stays `pending-answers` after the first answer and becomes `pending` after the second.

## Decisions

- **D-01:** Added a second table row (`heading mentioned in earlier section second answer releases`) alongside the required first-answer row in `TestBuildAnswerPlanDerivesClarifyDispositionFromWholeRecord` so the test suite directly pins both halves of the REQ's GREEN condition ("stays `pending-answers` after the first answer and becomes `pending` after the second").

## Discovered Tasks

- `skills/do-work/tools/do-work-cli/internal/publication/answer.go`: `appendAnswerNotes` and `appendSectionEvidence` still locate `## Answer Notes` / section headings with `bytes.Index(body, heading)` and `bytes.Index(..., "\n## ")` (explicitly out of scope for REQ-887) — `impact-user-visible` → report only

## Qualification

Passed. The typed check is satisfied on `dcb28766d..248570f4c`. Two files changed: `answer.go` and its test. The search for the section now uses `requestmodel.VisibleSections`, and a record without the section still uses the whole body, as before.

## Testing

**Tests run:**
- Repository gate `bash _dev/tests/maintainer-verify.sh` on `cb33b7c16`, which contains the last merge of this request: exit 0, 372 s. An earlier run on `84d7fb3a7` stopped only on the time limit of one test file (30.70 s of 30 s, busy machine).
- Focused: `go test -p 2 ./internal/publication/` (exit 0)

**Result:** ✓ All passing

**Red-green validation:** `TestBuildAnswerPlanDerivesClarifyDispositionFromWholeRecord/heading_mentioned_in_earlier_section`: ✗ the request was released with one open question → ✓ it stays with the user.

**New tests added:** that case in `answer_test.go`.

**Heavy verification plan:** see `## Heavy Verification Plan`.

*Verified by work action*

## Review

NOT BLOCKING: `internal/publication/answer_test.go:257` looks for `status: pending` as a part of the text, so `status: pending-answers` would match too. A check of the whole status line protects the second-answer case better.
All requirements met. The reviewer put the original `answer.go` back in a temporary copy: the requested regression row failed there and passes with the fix. A separate temporary test with two answers in a row and exact status lines passed too. RISK: Low. ACCEPTANCE: Pass.

*Reviewed by review-work action*

## Heavy Verification Plan

- Base revision: `dcb28766d7e4512d2f93f984dd9062f821665d0e`
- Target revision: `248570f4cc21ac4a445b0668747747437679d342`
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — 2 changed paths, first: skills/do-work/tools/do-work-cli/internal/publication/answer.go matched subtree skills/do-work/tools/do-work-cli
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — 2 changed paths, first: skills/do-work/tools/do-work-cli/internal/publication/answer.go matched subtree skills
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — 2 changed paths, first: skills/do-work/tools/do-work-cli/internal/publication/answer.go matched subtree skills/do-work/tools/do-work-cli
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — 2 changed paths, first: skills/do-work/tools/do-work-cli/internal/publication/answer.go matched subtree skills/do-work/tools/do-work-cli

## Heavy Verification Result

- **Target revision:** `248570f4cc21ac4a445b0668747747437679d342`
- **Execution revision:** `655c2d3b361eac1ac2fec87e877d1424621efc36`
- `do-work-cli-integrations` — exit 0, not skipped, 315 s, disposition `executed`.
- `staged-skills` — exit 0, not skipped, 49 s, disposition `executed`.
- `updater` — exit 0, not skipped, 56 s, disposition `executed`.
- `installer` — exit 0, not skipped, 65 s, disposition `executed`.

One run covers all requests of this group, because all were merged before it. The lanes ran in two checkouts of the same revision at the same time.

## Timing

Observed 2026-12-26T18:36:58Z to 2026-12-26T18:38:47Z: 1m 49s total, 1m 49s attributed across 2 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 1m 47s | 1 |
| handback-merge | 2s | 1 |

Slowest stage: builder-work / builder worktree build, 1m 47s, outcome success.
