# REQ-827 hand-back

Route B. Branch `t3/fix-setscalar-frontmatter-boundaries` at `e1cd2a48e7692c6a059f791703efb84f8ad95bf2`, based on `bbbb301a`. Builder worktree is clean.

## Commits

- RED `97dac0e3643c118b62483d0ef33d377941d7fc03` pins multiline block replacement in `requestmodel.SetScalar` and normal `frontmatter set` with external YAML readback.
- GREEN `e1cd2a48e7692c6a059f791703efb84f8ad95bf2` replaces `[span.lineStart, span.blockEnd)` in `SetScalar` whenever `span.blockEnd > span.lineEnd`.

## Files

- `skills/do-work/tools/do-work-cli/internal/requestmodel/request_model.go`
- `skills/do-work/tools/do-work-cli/internal/requestmodel/request_model_test.go`
- `skills/do-work/tools/do-work-cli/internal/corehelpers/request_writers_test.go`
- Proposed working REQ, preflight and focused probes, and command logs are in `/tmp/work-2026-12-06-123947/827/`.

## Scope changes

None. No board files were touched (`prime-kanban-board.md` did not apply). No `do-work/`, `CHANGELOG.md`, or `VERSION` files were edited on the implementation branch.

## Red-green evidence

- On RED (`97dac0e3`), `frontmatter set REQ-701 summary new` reported success while leaving the old indented lines beneath `summary: new`. Parsing the saved YAML returned `"new first old line second old line"` instead of `"new"` for LF literal block, CRLF literal block with BOM, and folded block (`>-`). `TestSetScalarReplacesMultilineBlockScalar` failed on all four multiline cases (`|-` LF, `|-` CRLF+BOM+`\xff`, `|+` trailing blank, `>-` before closing fence).
- On GREEN (`e1cd2a48`), `REQ-827-probe.sh` passed with all subtests green (`requestmodel` 0.25s, `corehelpers` 0.46s): the external YAML reader returned `summary == "new"`, `status == "claimed"`, `id == "REQ-701"`, and exact saved bytes preserved LF/CRLF line endings, BOM, standalone comments, unknown fields, and raw body bytes.
- Live CLI check (`skills/do-work/tools/do-work-cli.sh frontmatter set REQ-827 summary new`) confirmed `summary == "new"` and `status == "claimed"` via both Ruby `YAML.safe_load` and PyYAML `yaml.safe_load`.

## Verification

- Preflight baseline (`REQ-827-preflight-probe.sh`) passed at base `bbbb301a` and was recorded by `advance` in the private scratch clone `/tmp/work-2026-12-06-123947/827/preflight-tree` (scoped to that clone). Diff from canonical gate `43736577` to `bbbb301a` outside `do-work/` contained only release metadata and `docs/product-requirements/` (REQ-824 maintainer docs).
- `REQ-827-probe.sh`, `go test -count=1 ./internal/requestmodel/... ./internal/corehelpers/...` (`requestmodel` 0.16s, `corehelpers` 10.38s), `go vet ./internal/requestmodel/... ./internal/corehelpers/...`, `gofmt -l`, `bash _dev/tests/quiet-grep-pipeline-audit.sh`, and `git diff bbbb301a..HEAD --check` all passed.
- The integrator owns the next canonical gate run and release.

## Decisions

- D-01: Kept the production fix to one condition (`|| span.blockEnd > span.lineEnd`) in `RequestDocument.SetScalar` so existing parser block boundaries govern replacement without modifying `ParseDocument`, `SetList`, or `go.mod`. Single-line scalars (`span.blockEnd == span.lineEnd`) stay on the in-place `[span.valueStart, span.valueEnd)` path so inline comments remain untouched.
- D-02: Kept `do-work-cli` standard-library-only by reading saved YAML in `request_writers_test.go` through `ruby -ryaml -rjson` (fallback `python3` PyYAML) in addition to exact-byte assertions. No commit trailer was supplied.

## Discovered Tasks

None.

## Proposed CHANGELOG entry

**Replace the entire multiline scalar when setting a one-line frontmatter value.**

Installed copies of `do-work-cli frontmatter set` now remove all old block-scalar lines when replacing a multiline scalar (such as a literal or folded `summary`) with a single-line value, preserving line endings, neighboring fields, and unrelated bytes.

## Proposed lesson

- When an in-place scalar writer chooses between single-line value replacement and full block replacement, key on the parser's recorded block span (`span.blockEnd > span.lineEnd`) rather than assuming only empty-header lines own continuation lines.
