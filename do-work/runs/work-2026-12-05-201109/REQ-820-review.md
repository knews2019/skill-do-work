# REQ-820 review (quick scan, Route A)

Range `b96827e2..30907d97`, 4 files, +17 / -39. Reviewer was read-only.

- **(a) Anti-bloat:** pass. `request_model.go` is 9 lines shorter. No new helper, option, file or finding code. One test was renamed and narrowed. One writer table case changed. The test comments now name the real failure.
- **(b) Entry paths:** pass. `ParseDocument` now returns only `ErrFrontmatterMissing` and `ErrFrontmatterUnclosed`. It has about 39 production callers in 8 packages. `isBlankedDocument`, `damagedRecordFinding` (fed by `repository_model.go:391,439`) and `periodic_check.go:688` are unchanged and correct again. An overlay probe parsed `summary: >-` + 2 indented lines + a blank line. `summary` read `>-` and `status` read `completed`, so the next key was not swallowed. `SetScalar("status")` kept the folded lines and the closing fence byte for byte. `continuationBlockEnd` stops at `nextKeyStart` or the closing fence. `isPlainScalar` has one caller, `encodeScalar`, which `SetScalar`/`SetList` use. `encodeScalar("0123456")` returns bare `0123456`, so `verifyProvenanceCommitPatch` (`state_apply.go:399`) matches `commit: 0123456`.
- **(c) isPlainScalar:** pass. Only the all-digit leading-zero check is gone. The `-`, leading `:` and trailing `:` checks stay.
- **(d) core-cli.md:** pass. Lines 217, 219 and 298 match the code. Line 812 got one sentence appended. No other line changed.
- **(e) Restatement sweep:** clean. The only rule hit is `core-cli.md:217`, which is the new rule. Other hits are unrelated.
- **(f) Tests:** `go test -count=1 ./internal/requestmodel/ ./internal/corehelpers/`: both packages `ok`, exit 0.
- **(g) Root cause:** yes. Each rule changed a contract that callers already relied on, and no one swept those callers. "Parse error" stopped meaning "broken file", and `encodeScalar` output stopped equalling the raw hash that the verify step compares.

## Review

**Overall: 95%** | 2026-12-05

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 100% |
| Test Adequacy | 85% |
| Scope | 100% |
| Risk | low |
| Acceptance | Pass |

**Important findings:** None

**Minor findings:**
- `core-cli.md:812` appended "a folded value reads as `>`", but `>-` reads as `>-`. Line 217 states it correctly. impact-negligible → report only
- `TestParseDocumentAcceptsFoldedBlockScalar` checks only "no error". It does not check that the next key survives. The reviewer's probe confirmed that it does. impact-negligible → report only
- No `0123456` verify test (D-03). The integrator's real-CLI run covers this. impact-negligible → report only

**Acceptance:** Pass. Both packages pass, and the overlay probe confirms the folded parse and the bare leading-zero encoding.
**Restatement sweep:** redefined `ParseDocument` refusal set, `isPlainScalar` leading-zero rule
**Suggested testing:** 0 items
**Follow-ups created:** None (3 findings report only)

*Reviewed by review-work action*
