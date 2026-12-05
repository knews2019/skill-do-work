# REQ-820 hand-back

Route A. Both rules removed. Branch `worktree-agent-REQ-820-delete-folded-refusal-and-leading-zero-quoting` is clean at `3561e3a8`, based on `3edcf9d0`. Pre-flight recorded: no (Route A).

## Commits

- `fa0be62297d8460cb0a5fa2b084d7027123041f2` RED, tests only.
- `3561e3a8f1588227fd6fb72d6bff3f982709cd65` GREEN, code and requirements.

## Files

- `skills/do-work/tools/do-work-cli/internal/requestmodel/request_model.go` (modified). Restored the prior folded-block span detection and removed the all-digit leading-zero check. The parser returns errors for missing or unclosed frontmatter. Leading `-`, leading `:` and trailing `:` still trigger quoting. Production Go code shrank by nine lines.
- `skills/do-work/tools/do-work-cli/internal/requestmodel/request_model_test.go` (modified). The renamed test accepts `>`, `>-` and `>+` and names the false `BLANKED-RECORD` diagnosis and stale restore it led to.
- `skills/do-work/tools/do-work-cli/internal/corehelpers/request_writers_test.go` (modified). The `0123` case checks bare output and an unchanged read-back.
- `docs/product-requirements/core-cli.md` (modified). Lines 217, 219 and 298 reflect the folded-header read behavior, renamed test and quoting change. The earlier answer at line 812 remains as history.
- Run files in ROOT: `REQ-820-probe.sh` and this hand-back. The working REQ records Route A, the estimate, decisions and P-A-U checks.

## Scope changes

None. The branch diff covers the four declared files. `CanonicalValues` looks up field vocabulary independently of parsing and encoding. The board-prime versioning, parser and build-output rules had no board change to govern.

## Red-green evidence

- RED at `fa0be622`: `TestParseDocumentAcceptsFoldedBlockScalar` failed for all three headers with the folded-block parse error. `TestFrontmatterSetQuotesScalarsYAMLWouldReadAsSyntax/0123` failed because the file contained `note: '0123'`. The focused test command exited 1.
- GREEN at `3561e3a8`: `bash "$ROOT/do-work/runs/work-2026-12-05-201109/REQ-820-probe.sh"` from the implementation tree passed both named checks in 0.71 s, with `ROOT` pointing to the main checkout.

## Verification

- `go test -count=1 ./internal/requestmodel/ ./internal/corehelpers/ ./internal/cleanup/ ./internal/doctor/ ./internal/requeststate/ ./internal/toolboxcommands/` passed, exit 0 in 53.0 s on Go 1.27.4. Package times in order were 0.237 s, 10.616 s, 31.714 s, 2.977 s, 9.744 s and 51.802 s.
- `gofmt -l` on the three touched Go files produced no output. `go vet` passed for all six packages. `git diff --stat` and review covered all four changed files. `git diff --check` passed and the diff had no debug artifacts.
- `bash -n` on the probe and `bash _dev/tests/quiet-grep-pipeline-audit.sh` passed. The probe uses here-strings and checks explicit PASS lines.
- `git grep -n -i "folded block\|leading zero" -- skills/do-work docs/product-requirements _dev ':!*CHANGELOG*'` found no explicit statement of either deleted rule. The matches cover the restored reader contract, the regression comment, and unrelated version and ID handling. Line 298 still has its general YAML caveat, which also applies to the wider number-shape issue recorded as H4.
- Consulted the lesson index and relevant CLI prime lessons. The CLI satellite still exceeds the required-lesson budget and is marked `slugged: partial`.

## Decisions

- D-01. Route A. Both deletions were specified mechanically. The advance estimate was 10 active minutes with medium confidence. Planning timing was recorded for REQ-820 in this run.
- D-02. The probe uses the renamed parser test and the writer's `0123` subtest.
- D-03. The existing requeststate test verifies a variable hash resolved by Git. A dedicated `0123456` commit prefix requires extra fixture setup. The writer test covers the leading-zero bytes, and the requeststate suite covers provenance verification.

## Discovered Tasks

- None beyond H3 to H11 already recorded as report-only in UR-222.

## Proposed CHANGELOG entry

**Folded frontmatter reads and leading-zero commit hashes.**

What changes for an installed copy: records with a folded header parse again, so that header alone no longer triggers a blanked-record diagnosis. All-digit commit hashes such as `0123456` are written bare so `record-commit-hash --verify` can match the patch.

## Proposed lesson

- Before adding a shared parser error, check the actions each caller takes on that error. A folded value turned into a blanked-record diagnosis and a restore to an older Git revision.
