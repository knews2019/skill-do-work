---
id: REQ-820
title: 'Delete the folded-value refusal and the leading-zero quoting rule'
status: claimed
created_at: 2026-12-05T20:12:00Z
user_request: UR-222
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
impact: impact-user-visible
effort_estimate: effort-mechanical
route: A
tdd: true
maintenance: false
write_set: [skills/do-work/tools/do-work-cli/internal/requestmodel/request_model.go, skills/do-work/tools/do-work-cli/internal/requestmodel/request_model_test.go, skills/do-work/tools/do-work-cli/internal/corehelpers/request_writers_test.go, docs/product-requirements/core-cli.md]
estimate:
  p50_active_minutes: 10
  confidence: medium
  calculated_at: 2026-12-05T20:13:11Z
  basis:
    - Route A
    - 4-file write set
    - 2 acceptance criteria
claimed_at: 2026-12-05T20:10:50Z
dispatch_at: 2026-12-05T20:11:21Z
builder_handback_at: 2026-12-05T20:17:05Z
---
# Delete the Folded-Value Refusal and the Leading-Zero Quoting Rule

## What

The maintainer's words, verbatim: "Delete both rules (Recommended)", in answer to: "Two rules added today cause the two new defects: the reader refuses a folded header value (`summary: >-`), and the writer quotes a digits-only value with a leading zero. You approved both this morning. How should I remove the defects?"

The maintainer's reason, verbatim: "I don't want with every little change to keep changing files just for the sake of changing. I need a simple and robust architecture." And: "is the solution proposed over-engineered? yagni".

## Why

Both rules were added on 2026-12-05 for a case that never appeared in about 800 records, and each one broke a neighbour:

- **Folded-value refusal (REQ-809, 0.335.43).** Before it, `ParseDocument` failed only when the frontmatter was missing or unclosed, so "cannot parse" always meant "the file is broken". Three callers rely on that: `isBlankedDocument` (`internal/cleanup/cleanup_git.go:124`), `damagedRecordFinding` (`internal/doctor/doctor_scan.go:446`) and the periodic check (`internal/toolboxcommands/periodic_check.go:688`). With the refusal, a complete record that holds `summary: >-` is reported as `BLANKED-RECORD`, and `doctor` names `cleanup --restore-blanked <path>`, which replaces the record with an older Git revision. Reproduced: a 259-byte record was replaced by its 134-byte first version.
- **Leading-zero quoting (REQ-808, 0.335.41).** `isPlainScalar` now refuses an all-digit value with a leading zero, so `record-commit-hash --implementation-hash 0123456` writes `commit: '0123456'`. `verifyProvenanceCommitPatch` (`internal/requeststate/state_apply.go:399`) compares the added line with `"commit: " + hash` and fails with `PROVENANCE-VERIFY-PATCH`. Finalization runs the same verify. About 1 seven-character hash in 270 has this shape. The rule never covered the other number shapes (`4296e11`), so it protected little.

## Prior Implementation

- `internal/requestmodel/request_model.go:195-200`: the refusal and the `isLiteralBlock` line. Before REQ-809 the line was `isLiteralBlock := strings.HasPrefix(trimmedRawValue, "|") || strings.HasPrefix(trimmedRawValue, ">")` and there was no refusal.
- `internal/requestmodel/request_model.go:709-717`: the comment and the two checks REQ-808 added to `isPlainScalar`. Only the last check (`len(fieldValue) > 1 && fieldValue[0] == '0' && ...`) is the leading-zero rule.
- `internal/requestmodel/request_model_test.go`: `TestParseDocumentRefusesFoldedBlockScalar` pins the refusal.
- `internal/corehelpers/request_writers_test.go:191`: the table case `{"0123", "'0123'"}` pins the quoting.
- `docs/product-requirements/core-cli.md:217` (last sentence: "A folded block ... is not read ..."), `:219` (Proof names the refusal test) and `:298` ("and an all-digit value with a leading zero (such as `0123`)") state the two rules.

## Review Evidence

- H1 · code review of `2c32a47f..351dd84b` on 2026-12-05 · reproduced by the coordinator with the real CLI: `doctor` printed `BLANKED-RECORD` for a record with `summary: >-`, and `cleanup --restore-blanked` replaced it with the older revision.
- H2 · same review · reproduced by the coordinator: `record-commit-hash --verify --implementation-hash 0123456` printed `PROVENANCE-VERIFY-PATCH: metadata commit net-added 1 line(s), not the exact expected commit field`.

## Detailed Requirements

- "Delete both rules (Recommended)" (the maintainer's words; the two rules are named in What).

Capturer's notes, not the user's words:

- Folded value: delete the refusal and restore the earlier `isLiteralBlock` line, so a folded header value parses again with no error (the field reads as `>`, as before 0.335.43).
- Leading zero: delete only the all-digit leading-zero check and its clause in the comment. The checks for a leading `-`, a leading `:` and a trailing `:` stay.
- Tests: turn the two tests that pin the rules into tests that pin the two failures. The folded test asserts that those headers parse with no error and names the `BLANKED-RECORD` failure. The writer table expects bare `0123`. Add one check that `record-commit-hash --verify` passes for hash `0123456`, in the existing verify test file, only if no existing test covers the verify path with a variable hash.
- `core-cli.md`: change lines 217, 219 and 298 so the rules match the code again. Do not rewrite other lines.
- Check `CanonicalValues` (`internal/schemanormalization/schema_normalization.go`) only to confirm it does not depend on either rule. Leave it alone.

## Constraints

- No new rule, no new helper, no new finding code, no new file. The Go code gets shorter.
- Do not change the three callers (`cleanup`, `doctor`, the periodic check). They are correct once a parse error again means a broken file.
- H3 to H11 of the review stay report-only. Do not fix them here.
- Old changelog entries are history. Leave them. The integrator writes a new version and changelog entry that says the two rules were removed and why.

## Dependencies

None.

## Red-Green Proof

**RED prompt/case:** (1) An archived REQ with complete frontmatter that holds `summary: >-` and two indented lines: `requestmodel.ParseDocument` returns an error. (2) `EncodeScalar`/`frontmatter set` of the value `0123` writes `'0123'`.
**Why RED now:** REQ-809 added the refusal and REQ-808 added the leading-zero check.
**GREEN when:** the folded test in `internal/requestmodel/request_model_test.go` asserts no error for the headers `>`, `>-`, `>+`, and it fails before the change. The table case in `internal/corehelpers/request_writers_test.go` expects bare `0123`, and it fails before the change. `go test ./internal/requestmodel/ ./internal/corehelpers/ ./internal/cleanup/ ./internal/doctor/ ./internal/requeststate/` passes.
**Validation:** Inferred during capture

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — about 10,000 tokens and `slugged: partial`, over the 2000-token budget, so no targeted entry is legal. Its families `destructive-next-argv`, `rule-direction-checked-against-callers` and `closed-enumeration-for-a-condition` match this REQ.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [x] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [x] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

## Decisions

- **D-01** Route A covers the two specified deletions and their targeted proofs.
- **D-02** The GREEN probe requires `TestParseDocumentAcceptsFoldedBlockScalar` and `TestFrontmatterSetQuotesScalarsYAMLWouldReadAsSyntax/0123` to pass. It is expected to fail at the base.
- **D-03** The existing provenance verification test uses a Git-resolved variable hash. A real `0123456` commit prefix requires extra fixture setup. The writer test pins the bare leading-zero value, and the requeststate suite exercises provenance verification.

## Full Context

See `do-work/user-requests/UR-222/input.md` for complete verbatim input.

*Source: do-work capture from the code review of `2c32a47f..351dd84b` (H1, H2).*
