---
id: REQ-827
title: 'Replace the entire multiline summary'
status: claimed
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

## Decisions

- D-01: Keep the fix in `RequestDocument.SetScalar` (`request_model.go`) by checking `span.blockEnd > span.lineEnd` alongside `strings.Contains(fieldValue, "\n") || span.evidence.RawValue == ""`. Do not modify `ParseDocument` or `SetList`, and do not add external Go dependencies to `go.mod`.
- D-02: Focused probe tests are `TestSetScalarReplacesMultilineBlockScalar` (`internal/requestmodel`) and `TestFrontmatterSetReplacesEntireMultilineSummary` (`internal/corehelpers`). The `corehelpers` test runs normal `frontmatter set` to replace a multiline `summary` with `new` and parses the saved frontmatter through an external YAML reader (`ruby -ryaml -rjson`, falling back to `python3` PyYAML) to assert `summary == "new"` and neighboring fields intact, in addition to exact-byte LF/CRLF and unrelated-byte assertions.

## Pre-Flight

- Git: builder base `bbbb301a`. Only release metadata, maintainer product docs (`docs/product-requirements/areas.md`, `docs/product-requirements/kanban-board.md`), and queue records changed from `43736577`.
- Tests baseline: focused `requestmodel` and `corehelpers` baseline passed (`REQ-827-preflight-probe.sh`). Coordinator reports canonical gate exit 0 at `43736577` (REQ-824 only changed maintainer docs).
- Dependencies: Go standard library (`do-work-cli`); external YAML reader (`ruby` stdlib `yaml`/`json`, fallback `python3` PyYAML) used only in test verification.
- Checked by work action (plan-and-build agent) in private scratch.
