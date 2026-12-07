---
id: REQ-820
title: 'Delete the folded-value refusal and the leading-zero quoting rule'
status: completed
created_at: 2026-12-05T20:10:24Z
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
integration_at: 2026-12-05T20:17:26Z
review_at: 2026-12-05T20:23:47Z
kb_status: pending
commit: 30907d97532c067bb450714a8a9bc86f84bf6caf
heavy_verified_at: 2026-12-05T20:26:00Z
heavy_verified_revision: 30907d97532c067bb450714a8a9bc86f84bf6caf
completed_at: 2026-12-05T20:26:15Z
release_at: 2026-12-05T20:26:15Z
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
- [x] **[PLAN]:** Delete the folded-value refusal in `ParseDocument` and restore the earlier `isLiteralBlock` line; delete only the all-digit leading-zero check in `isPlainScalar`; turn the two pinning tests into tests of the two failures; correct `core-cli.md` lines 217, 219 and 298. (from the builder hand-back)
- [x] **[APPLY]:** `request_model.go` lost the refusal and the leading-zero check (production Go nine lines shorter); `request_model_test.go` renamed to `TestParseDocumentAcceptsFoldedBlockScalar` for `>`, `>-`, `>+`; `request_writers_test.go` expects bare `0123`; `core-cli.md` lines 217, 219, 298. (from the builder hand-back)
- [x] **[UNIFY]:** `git diff --stat` covered all four files; `gofmt -l` empty; `go vet` and `go test` of requestmodel, corehelpers, cleanup, doctor, requeststate, toolboxcommands passed (exit 0, 53.0 s); `git diff --check` clean; no debug artifacts. (from the builder hand-back)

## Decisions

- **D-01** Route A covers the two specified deletions and their targeted proofs.
- **D-02** The GREEN probe requires `TestParseDocumentAcceptsFoldedBlockScalar` and `TestFrontmatterSetQuotesScalarsYAMLWouldReadAsSyntax/0123` to pass. It is expected to fail at the base.
- **D-03** The existing provenance verification test uses a Git-resolved variable hash. A real `0123456` commit prefix requires extra fixture setup. The writer test pins the bare leading-zero value, and the requeststate suite exercises provenance verification.

## Full Context

See `do-work/user-requests/UR-222/input.md` for complete verbatim input.

*Source: do-work capture from the code review of `2c32a47f..351dd84b` (H1, H2).*

## Implementation Summary

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/requestmodel/request_model.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/requestmodel/request_model_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/corehelpers/request_writers_test.go` (modified)
- `docs/product-requirements/core-cli.md` (modified)

**What was done:** Deleted the folded-value refusal in `ParseDocument` (restoring the earlier `isLiteralBlock` line, so a folded header reads as `>` again) and the all-digit leading-zero check in `isPlainScalar`; the two tests that pinned the rules now pin the two failures. `core-cli.md` lines 217, 219 and 298 match the code, and the integrator added one pointer at the end of line 812 (brief point 9) in the merge commit.

Decisions D-01 to D-03 were written into this file by the builder (see `## Decisions` above) and match the hand-back, so they are not copied a second time.

## Discovered Tasks

(from the builder hand-back) None beyond H3 to H11 already recorded as report-only in UR-222.

## Qualification

Qualifier: `advance REQ-820 --diff-range b96827e2..30907d97` → phase `qualify`, gate record `qualify satisfied success`, no findings.

Diff `b96827e2..30907d97`: 4 files, 17 insertions, 39 deletions (the builder's 16/38 plus the integrator's line-812 pointer). Requirement trace against the real files:

- Folded value: `request_model.go` has no refusal; `isLiteralBlock := strings.HasPrefix(trimmedRawValue, "|") || strings.HasPrefix(trimmedRawValue, ">")` is the pre-REQ-809 line, word for word. ✓
- Leading zero: only the all-digit check left `isPlainScalar`; the leading `-`, leading `:` and trailing `:` check stays, and the comment lost only the octal clause. ✓
- Tests: `TestParseDocumentAcceptsFoldedBlockScalar` asserts no error for `>`, `>-`, `>+` and names the `BLANKED-RECORD` failure; the writer table expects bare `0123`. RED `fa0be622` re-run by the integrator: both fail for the stated reason (folded-block parse error ×3; `note: '0123'`). ✓
- Verify check: not added (D-03). The integrator covered the verify path with the real CLI instead (below). ✓
- `core-cli.md`: lines 217, 219, 298 match the code; line 812 gained one pointer at its end (brief point 9). No other line changed. ✓
- Constraints: no new rule, helper, finding code or file; production Go is shorter; `cleanup`, `doctor`, periodic check untouched. ✓

Acceptance with the real CLI in fresh scratch repositories:
- (a) Archived REQ v1, then v2 with `summary: >-` + two indented lines + `## Implementation Summary`: `doctor` and `cleanup --dry-run` print no `BLANKED-RECORD*` code. The same repository with the pre-REQ code (RED commit) prints `BLANKED-RECORD` and `BLANKED-RECORD-REQUIRES-CONSENT`. ✓
- (b) `record-commit-hash --implementation-hash 0123456` wrote `commit: 0123456` (no quotes); after the commit, `--verify` returned `PROVENANCE-VERIFIED`, exit 0. ✓

Scope (Route A): declared `write_set` = the four touched files; nothing outside it.

## Testing

**Tests run:** `bash _dev/tests/maintainer-verify.sh` (via `_dev/coordinated-runs/helpers/gate.sh` in the run's detached checkout at `30907d97532c067bb450714a8a9bc86f84bf6caf`), then the GREEN probe `do-work/runs/work-2026-12-05-201109/REQ-820-probe.sh` through `advance --probe-file`.
**Result:** ✓ Gate exit 0 in 151 s (one run, 1-minute load 2.95 at start); probe passed; `advance` recorded `green-gate satisfied success` and `run-blocked-check satisfied success`.

**Red-green validation:** (re-run by the integrator at the RED commit `fa0be622`)
- `requestmodel` `TestParseDocumentAcceptsFoldedBlockScalar`: ✗ before (folded-block parse error for `>`, `>-`, `>+`) → ✓ after
- `corehelpers` `TestFrontmatterSetQuotesScalarsYAMLWouldReadAsSyntax/0123`: ✗ before (`note: '0123'`) → ✓ after

**New tests added:** none. **Updated tests:** the two above (the folded test renamed from `TestParseDocumentRefusesFoldedBlockScalar`; the `0123` table case now expects bare `0123`).

**Acceptance with the real CLI:** see `## Qualification` (folded record: no `BLANKED-RECORD*` from `doctor` or `cleanup --dry-run`; hash `0123456`: written bare, `--verify` passes).

**Heavy verification plan:** range `b96827e2e857f0382c2747c0ed3b5672db4551d7..30907d97532c067bb450714a8a9bc86f84bf6caf`; selected lanes, each `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane <id>`, reason: the changed Go files match the `skills/do-work/tools/do-work-cli` (or `skills`) subtree: `do-work-cli-integrations`, `staged-skills`, `updater`, `installer`.

## Review

**Overall: 95%** | 2026-12-05T20:23:47Z

Reviewer: Claude (native Agent tool, general-purpose, foreground, no model override), a different model family from the Codex builder. Quick scan (Route A) of `b96827e2..30907d97`; full report in `do-work/runs/work-2026-12-05-201109/REQ-820-review.md`.

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 100% |
| Test Adequacy | 85% |
| Scope | 100% |
| Risk | low |
| Acceptance | Pass |

**Checks asked by name:**
- Anti-bloat: production Go 9 lines shorter; no helper, option, file, finding code or decorative test added.
- Entry-path sweep: `ParseDocument` fails only for missing or unclosed frontmatter; `isBlankedDocument`, `damagedRecordFinding` and the periodic check are unchanged and correct again. A folded header reads as its header, and the next key and closing fence survive. `isPlainScalar` has one caller (`encodeScalar`); `0123456` is written bare, so `verifyProvenanceCommitPatch` matches.
- `isPlainScalar`: only the all-digit leading-zero check left; leading `-`, leading `:`, trailing `:` stay.
- `core-cli.md`: lines 217, 219, 298 match the code; line 812 has one appended pointer; no other line changed.
- Restatement Sweep (UR-222 has one member, REQ-820): no stale restatement of either deleted rule; the integrator re-ran the `git grep` and confirmed every hit is about another rule.

**Important findings:** None

**Minor findings (verified by the integrator against the files):**
- `core-cli.md:812` says "a folded value reads as `>`", while `>-` reads as `>-`. The line answers the `key: >` question it quotes, and line 217 states the full rule. → report only
- `TestParseDocumentAcceptsFoldedBlockScalar` checks only that no error is returned. The reviewer's probe showed the next key survives. → report only
- No test runs `record-commit-hash --verify` with `0123456` (D-03). The integrator's real-CLI run covers it (see Qualification). → report only

**Acceptance:** Pass. `go test -count=1 ./internal/requestmodel/ ./internal/corehelpers/` ok; real-CLI checks (a) and (b) pass.
**Restatement sweep:** redefined `ParseDocument` refusal set, `isPlainScalar` leading-zero rule — clean.
**Suggested testing:** 0 items
**Follow-ups created:** None (3 findings report only)

## Heavy Verification Plan

- Base: `b96827e2e857f0382c2747c0ed3b5672db4551d7`
- Target: `30907d97532c067bb450714a8a9bc86f84bf6caf`
- Manifest: `_dev/tests/heavy-lanes.json`; every lane runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane <lane id>`.
- `do-work-cli-integrations`: the changed Go files match subtree `skills/do-work/tools/do-work-cli`.
- `staged-skills`: the changed Go files match subtree `skills`.
- `updater`: the changed Go files match subtree `skills/do-work/tools/do-work-cli`.
- `installer`: the changed Go files match subtree `skills/do-work/tools/do-work-cli`.

## Heavy Verification Result

- Target: `30907d97532c067bb450714a8a9bc86f84bf6caf`; execution revision: `30907d97532c067bb450714a8a9bc86f84bf6caf` (run's detached checkout, `QUEUE_KANBAN_BROWSER` set). `run-heavy-verification` exit 0, no findings, no skipped lane.
- `do-work-cli-integrations`: executed, exit 0, 78 s
- `staged-skills`: executed, exit 0, 38 s
- `updater`: executed, exit 0, 75 s
- `installer`: executed, exit 0, 39 s

## Lessons Learned

- **What worked:** a pure deletion with two flipped tests; the real-CLI acceptance runs against the pre-REQ code (RED commit) proved both checks would have caught the defects.
- **What didn't:** REQ-808 and REQ-809 each added a rule to a shared function without checking what its callers assume. `ParseDocument` callers read any error as "the file is broken", and `verifyProvenanceCommitPatch` compares the raw hash with the written line.
- **Worth knowing:** before a shared parser gains a new error or a shared writer gains a new quoting case, list its callers and what each does with the result. Recorded in `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md`.

## Orientation

`requestmodel` frontmatter reading and scalar writing; `ParseDocument` fails only for missing or unclosed frontmatter again, and `isPlainScalar` quotes only YAML syntax characters.

## Timing

Observed 2026-12-05T20:11:21Z to 2026-12-05T20:26:00Z: 14m 39s total, 15m 28s attributed across 6 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| verification-gate | 6m 41s | 2 |
| builder-work | 5m 44s | 1 |
| review | 1m 49s | 1 |
| planning | 57s | 1 |
| handback-merge | 17s | 1 |

Slowest stage: builder-work / builder worktree build, 5m 44s, outcome success.
