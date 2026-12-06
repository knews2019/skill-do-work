---
id: REQ-827
title: 'Replace the entire multiline summary'
status: completed
route: B
write_set: [skills/do-work/tools/do-work-cli/internal/requestmodel/request_model.go, skills/do-work/tools/do-work-cli/internal/requestmodel/request_model_test.go, skills/do-work/tools/do-work-cli/internal/corehelpers/request_writers_test.go]
created_at: 2026-12-06T12:19:15Z
user_request: UR-224
addendum_to: REQ-659
related: [REQ-826, REQ-828]
batch: core-cli-review-follow-ups
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
suggested_spec: bug-fix
impact: impact-user-visible
effort_estimate: effort-mechanical
tdd: true
maintenance: false
estimate:
  p50_active_minutes: 20
  confidence: medium
  calculated_at: 2026-12-06T13:39:35Z
  basis:
    - Route B
    - 3-file write set
    - 2 subsystems involved
    - 4 acceptance criteria
claimed_at: 2026-12-06T13:31:57Z
dispatch_at: 2026-12-06T13:32:28Z
builder_handback_at: 2026-12-06T13:52:48Z
integration_at: 2026-12-06T13:52:59Z
review_at: 2026-12-06T13:56:23Z
kb_status: pending
commit: f48ee3011ec5cb9277e951b7797c600f0de7e59a
heavy_verified_at: 2026-12-06T13:59:45Z
heavy_verified_revision: f48ee3011ec5cb9277e951b7797c600f0de7e59a
completed_at: 2026-12-06T13:59:46Z
release_at: 2026-12-06T13:59:46Z
---

# Replace the entire multiline summary

## What

When `frontmatter set` replaces a multiline scalar with one line, replace the full old value using the block boundaries the parser already records.

## Prior Implementation

REQ-659 (`8a33190c`) added `frontmatter set` in `internal/corehelpers/request_writers.go`. It delegates the edit to `SetScalar` in `internal/requestmodel/request_model.go`, where the parser already records the end of the old block.

## Red-Green Proof

**RED prompt/case:** Write a literal-block summary followed by another field. Run `frontmatter set` to change the summary to `new`, then read the saved file with a YAML reader.

**Why RED now:** The command reports success, but leaves the old indented text beneath the new value. The YAML reader includes it in the summary.

**GREEN when:** The YAML reader returns exactly `new`. The neighboring field remains intact.

**Validation:** The maintainer specified this regression check in the capture request.

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` covers stored-format writers and their readers. Its 10,000-token entry exceeds the budget and is only partially indexed by family.

## AI Execution State (P-A-U Loop)

- [x] **[PLAN]:** Locate the relevant code and regression test.
- [x] **[APPLY]:** Reproduce the failure, then make the correction.
- [x] **[UNIFY]:** Run the regression and review the diff.

*Source: `do-work/user-requests/UR-224/input.md`.*

## Triage

Route B. Focused TDD bug fix in `requestmodel.SetScalar` with regression proof through `corehelpers` `frontmatter set` and an external YAML reader.

## Plan

**Planning not required** - Route B: Exploration-guided implementation

## Exploration

- `skills/do-work/tools/do-work-cli/internal/corehelpers/request_writers.go:79` delegates `frontmatter set` edits directly to `document.SetScalar(field, value)`.
- `skills/do-work/tools/do-work-cli/internal/requestmodel/request_model.go:193-198` (`ParseDocument`) already computes `blockEnd = continuationBlockEnd(fileBytes, line.end, nextKeyStart, isLiteralBlock)` for both empty-value blocks (`rawValue == ""`) and literal/folded block scalars (`|` and `>`), stopping before standalone `#` comments, the next top-level key, or the closing `---` fence.
- `skills/do-work/tools/do-work-cli/internal/requestmodel/request_model.go:388-395` (`SetScalar`) replaces `[span.lineStart, span.blockEnd)` only when `strings.Contains(fieldValue, "\n") || span.evidence.RawValue == ""`. When a literal/folded block scalar (`RawValue` like `|-`, `|`, `|+`, `>-`) is replaced by a one-line scalar, `SetScalar` falls into the single-line branch and replaces only `[span.valueStart, span.valueEnd)`, leaving the old indented lines beneath the new value.
- Adding `|| span.blockEnd > span.lineEnd` routes any existing multiline block span through the existing `[span.lineStart, span.blockEnd)` replacement with `document.lineEnding`, preserving LF/CRLF, BOM, standalone comments, neighboring fields, and body bytes, while leaving single-line scalars (including inline comments) on the in-place `[span.valueStart, span.valueEnd)` path.

## Scope

- `skills/do-work/tools/do-work-cli/internal/requestmodel/request_model.go`
- `skills/do-work/tools/do-work-cli/internal/requestmodel/request_model_test.go`
- `skills/do-work/tools/do-work-cli/internal/corehelpers/request_writers_test.go`

## Pre-Flight

- Git: builder base `bbbb301a`. Only release metadata, maintainer product docs (`docs/product-requirements/areas.md`, `docs/product-requirements/kanban-board.md`), and queue records changed from `43736577`.
- Tests baseline: focused `requestmodel` and `corehelpers` baseline passed (`REQ-827-preflight-probe.sh`). Coordinator reports canonical gate exit 0 at `43736577` (REQ-824 only changed maintainer docs).
- Dependencies: Go standard library (`do-work-cli`); external YAML reader (`ruby` stdlib `yaml`/`json`, fallback `python3` PyYAML) used only in test verification.
- Checked by work action (plan-and-build agent) in private scratch.

## Implementation Summary

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/requestmodel/request_model.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/requestmodel/request_model_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/corehelpers/request_writers_test.go` (modified)

**What was done:** SetScalar replaces the full parser-recorded old multiline span. Model and registered writer tests assert exact saved bytes.

## Decisions

(from the builder hand-back)

- D-01: Kept the production fix to one condition (`|| span.blockEnd > span.lineEnd`) in `RequestDocument.SetScalar` so existing parser block boundaries govern replacement without modifying `ParseDocument`, `SetList`, or `go.mod`. Single-line scalars (`span.blockEnd == span.lineEnd`) stay on the in-place `[span.valueStart, span.valueEnd)` path so inline comments remain untouched.
- D-02: Kept `do-work-cli` standard-library-only by reading saved YAML in `request_writers_test.go` through `ruby -ryaml -rjson` (fallback `python3` PyYAML) in addition to exact-byte assertions. No commit trailer was supplied.

- D-03 (supersedes D-02): The integration removed the external interpreter from ordinary Go tests. The registered writer still asserts exact bytes on every fixture. The separate real-launcher proof reads the saved YAML independently.

## Discovered Tasks

None (from the builder hand-back).

## Qualification

The three changed files match Scope. The model uses the parser's recorded block endpoint to remove old indented lines. Exact-byte tests cover literal and folded values, LF and CRLF, BOM, neighboring keys and comments, and the body. The registered command's byte assertions run with the Go toolchain alone. Independent YAML readback uses the real launcher during integration.

## Testing

The canonical maintainer gate passed at `f48ee301` in 149 seconds. The focused probe passed both `TestSetScalarReplacesMultilineBlockScalar` and `TestFrontmatterSetReplacesEntireMultilineSummary`. Both tests passed on Go 1.24.0 and 1.27.4, and the compiled command test passed with no executables on PATH.

At RED `97dac0e3`, the tests caught continuation lines surviving the write and the independent YAML reader returned the old text folded into the new value. The real launcher on the integration merge returned `new`. Ruby YAML readback confirmed the exact value and the adjacent fields for LF literal, CRLF literal with BOM, and LF folded fixtures. The full saved bytes matched, including adjacent comments and the non-UTF-8 body byte.

The heavy verification plan below records the selected commands and their reasons.

## Review

**Overall: 98%** | 2026-12-06T13:56:23Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 92% |
| Test Adequacy | 100% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Important findings:** None.

**Minor findings:** The whole-block rewrite also replaces the edited field's own header, so an inline comment on that header is dropped. Standalone comments and comments on adjacent fields remain outside the rewrite — impact-user-visible → report only.

**Acceptance:** Pass — focused Go tests and integrator's local launcher and YAML readback evidence.

**Restatement sweep:** Nothing redefined.

**Suggested testing:** 0 items.

**Follow-ups created:** None (1 finding report only).

*Reviewed by review-work action*

The integrator reproduced the report-only header comment behavior through the real launcher. The same check showed that an inline comment on the adjacent status field survives.

## Heavy Verification Plan

Range: 66f10554e5253cdfcf7551b6af5a3d265f61326b..f48ee3011ec5cb9277e951b7797c600f0de7e59a

- `do-work-cli-integrations` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations`. skills/do-work/tools/do-work-cli/internal/corehelpers/request_writers_test.go matched subtree skills/do-work/tools/do-work-cli. skills/do-work/tools/do-work-cli/internal/requestmodel/request_model.go matched subtree skills/do-work/tools/do-work-cli. skills/do-work/tools/do-work-cli/internal/requestmodel/request_model_test.go matched subtree skills/do-work/tools/do-work-cli.
- `staged-skills` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills`. skills/do-work/tools/do-work-cli/internal/corehelpers/request_writers_test.go matched subtree skills. skills/do-work/tools/do-work-cli/internal/requestmodel/request_model.go matched subtree skills. skills/do-work/tools/do-work-cli/internal/requestmodel/request_model_test.go matched subtree skills.
- `updater` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater`. skills/do-work/tools/do-work-cli/internal/corehelpers/request_writers_test.go matched subtree skills/do-work/tools/do-work-cli. skills/do-work/tools/do-work-cli/internal/requestmodel/request_model.go matched subtree skills/do-work/tools/do-work-cli. skills/do-work/tools/do-work-cli/internal/requestmodel/request_model_test.go matched subtree skills/do-work/tools/do-work-cli.
- `installer` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer`. skills/do-work/tools/do-work-cli/internal/corehelpers/request_writers_test.go matched subtree skills/do-work/tools/do-work-cli. skills/do-work/tools/do-work-cli/internal/requestmodel/request_model.go matched subtree skills/do-work/tools/do-work-cli. skills/do-work/tools/do-work-cli/internal/requestmodel/request_model_test.go matched subtree skills/do-work/tools/do-work-cli.

## Heavy Verification Result

Target and execution revision: f48ee3011ec5cb9277e951b7797c600f0de7e59a

- do-work-cli-integrations passed (executed, 87s).
- staged-skills passed (executed, 37s).
- updater passed (executed, 71s).
- installer passed (executed, 30s).

## Lessons Learned

Use the parser's recorded old block end to decide whether a scalar replacement owns continuation lines. Exact-byte tests can cover this with the Go toolchain alone. Use an independent YAML reader with the real launcher to confirm the persisted value.

## Orientation

The CLI's `frontmatter set` handler delegates field edits to the lossless request document model. The CLI prime describes this boundary.

## Timing

Observed 2026-12-06T13:32:28Z to 2026-12-06T13:59:46Z: 27m 18s total, 27m 29s attributed across 5 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 20m 21s | 1 |
| verification-gate | 6m 32s | 2 |
| review | 34s | 1 |
| handback-merge | 2s | 1 |

Slowest stage: builder-work / builder worktree build, 20m 21s, outcome success.
