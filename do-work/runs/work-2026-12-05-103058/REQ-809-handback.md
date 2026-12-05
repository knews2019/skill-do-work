# REQ-809 hand-back (frontmatter reader refuses a folded block value)

Route A. Branch `worktree-agent-REQ-809-frontmatter-reader-refuses-folded-scalar`, tip `e44a4863`, base `010bab90`. No pre-flight (Route A records none).

## Commits
- `f749eece` [REQ-809] RED: pin that the reader refuses a folded block value
- `e44a4863` [REQ-809] GREEN: the frontmatter reader refuses a folded block value

## Files
- `skills/do-work/tools/do-work-cli/internal/requestmodel/request_model.go` (modified): in ParseDocument's field loop, a value whose trimmed text starts with `>` returns an error naming the field and its file line; the literal-block test no longer includes `>`.
- `skills/do-work/tools/do-work-cli/internal/requestmodel/request_model_test.go` (modified): new TestParseDocumentRefusesFoldedBlockScalar.
- `docs/product-requirements/core-cli.md` (modified): the REQ-809 Known gap line is removed; the Proof line of `### Lists, nested maps and literal blocks are read` names the new test.

## Scope changes
- `docs/product-requirements/core-cli.md` added to `write_set` (D-05). The REQ's requirement names it.
- `docs/product-requirements/areas.md` not touched: 6 other Known gap lines remain in core-cli.md, so the `core-cli` row stays `not covered`.
- No sentinel error added (D-02 as revised): no caller branches on this error.

## Red-green evidence
- RED at `f749eece`: `go test -count=1 -run TestParseDocumentRefusesFoldedBlockScalar ./internal/requestmodel/` fails with `header ">" parsed; title = ">"` (the stated reason).
- GREEN at `e44a4863`: the same test passes; `bash do-work/runs/work-2026-12-05-103058/REQ-809-probe.sh` prints `probe ok` (both named tests PASS).

## Verification
- `gofmt -l internal/requestmodel` empty; `go vet ./internal/requestmodel/` clean.
- `go test -count=1 ./internal/requestmodel/... ./internal/repositorymodel/... ./internal/corehelpers/...` all ok (corehelpers 11.8 s).
- Hand check with a binary built from the branch, on a scratch repository holding a REQ with `title: >` and two folded lines:
  - `frontmatter get do-work/queue/REQ-001-folded.md title` exits 2: `finding HELPER-USAGE [error]: frontmatter field "title" on line 3 starts a folded block (">"); use a '|' literal block or a single-quoted value`.
  - `advance` lists the file in `excluded` with that parse error as its reason (the damaged-record path, finding code INVALID-REQUEST).
- No record under `do-work/` or `skills/` and no Go test fixture has an unquoted value starting with `>` (grep), so nothing in this repository becomes unreadable.
- Repository gate not run (integrator's job).

## Decisions
- D-01 Route A, no pre-flight.
- D-02 Refuse every unquoted value that starts with `>`, not only header shapes. YAML never reads a plain value starting with `>`, and the writer always quotes `>`. A hand-written `key: >=2` is now refused too; YAML refuses it as well.
- D-03 Discovery and `frontmatter get` need no code; checked by hand above.
- D-04 Test name TestParseDocumentRefusesFoldedBlockScalar; probe also runs TestLiteralBlockScalarAndUnrelatedCommentsSurviveFieldEdits.
- D-05 core-cli.md joins the write set; areas.md unchanged.

## Discovered Tasks
- None.

## Integration seams
- `docs/product-requirements/core-cli.md`: REQ-810, REQ-811, REQ-812 and REQ-813 each delete their own Known gap line in other hunks of this file. Merges should be clean; the last one to merge checks whether any Known gap line remains before touching `areas.md`.
- REQ-808 (already merged) changed the writer in the same file `request_model.go`; this diff touches only the parser loop, no overlap.
- `corehelpers/commands.go`: not changed.

## Proposed CHANGELOG entry
**The frontmatter reader refuses a folded block value instead of misreading it.** A REQ or UR field written as `key: >` (or `>-`, `>+`) used to read back as the single character `>`. Now the parse fails with an error that names the field and its line.
- What changes for an installed copy: a record with a folded block value shows up as a damaged record in discovery, and `frontmatter get` on it exits non-zero with the error. Rewrite the value as a `|` literal block or a single-quoted value.

## Proposed lesson
- none
