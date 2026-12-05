---
id: REQ-809
title: 'Frontmatter reader refuses a folded block value instead of misreading it'
status: completed
created_at: 2026-12-05T10:19:49Z
user_request: UR-219
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
tdd: true
maintenance: false
impact: impact-user-visible
effort_estimate: effort-mechanical
write_set: [skills/do-work/tools/do-work-cli/internal/requestmodel/request_model.go, skills/do-work/tools/do-work-cli/internal/requestmodel/request_model_test.go, docs/product-requirements/core-cli.md]
estimate:
  p50_active_minutes: 10
  confidence: medium
  calculated_at: 2026-12-05T10:34:07Z
  basis:
    - Route A
    - 3-file write set
    - 3 acceptance criteria
claimed_at: 2026-12-05T10:30:59Z
dispatch_at: 2026-12-05T10:32:46Z
route: A
builder_handback_at: 2026-12-05T10:54:56Z
integration_at: 2026-12-05T10:55:13Z
heavy_verified_at: 2026-12-05T11:03:39Z
heavy_verified_revision: 17dd008b8996f4871cee9b34c2c5b3ef3848c1e3
commit: 17dd008b8996f4871cee9b34c2c5b3ef3848c1e3
review_at: 2026-12-05T11:04:20Z
kb_status: pending
completed_at: 2026-12-05T11:04:34Z
release_at: 2026-12-05T11:04:34Z
---
# Frontmatter Reader Refuses a Folded Block Value Instead of Misreading it
## What
The request reader decodes `|` literal blocks but reads a folded `key: >` block as the one-character value `>` (`internal/requestmodel/request_model.go`, near lines 195-205). Make the reader refuse a folded block with a parse error that names the field and line.
## Requirements
- A frontmatter field whose value starts a folded block (`>`, `>-`, `>+`, with or without an indent digit) makes the parse fail with an error naming the field name and line number. No caller receives `>` as the value.
- Repository discovery then lists that file as a damaged record with the parse error, as it does for any other unparseable frontmatter (rule `### A bad record is skipped and reported, never fatal`). `frontmatter get` on the file exits non-zero with the error.
- A lock-in test parses a REQ with `title: >` followed by indented lines and asserts the error, and asserts a `|` literal block still decodes.
- When this REQ completes, update the Known gap line of the rule `### Lists, nested maps and literal blocks are read` in `docs/product-requirements/core-cli.md`. If no Known gap line remains in that file, set the `core-cli` row of `docs/product-requirements/areas.md` to `covered`.
## Why
A wrong value read without a warning is worse than a refusal. No record in this repository uses a folded value (checked on 2026-12-05), and Frontmatter Quoting allows only single-quoted scalars and literal blocks. The owner ruled on 2026-12-05 to refuse it.
## Red-Green Proof
**RED prompt/case:** In `request_model_test.go`, parse frontmatter with `title: >` and two indented lines.
**Why RED now:** The parse succeeds and the title reads as `>`.
**GREEN when:** The parse fails with an error naming `title` and its line, and literal blocks still decode.
**Validation:** Checked during the core-cli baseline on 2026-12-05.
## Required Lessons — Dropped for Budget
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — cost 10,000 tokens (over the 2,000 budget; `slugged: partial`, so no targeted form). Matching reason: its index row covers do-work-cli internals, alternate writers and exact-basename authority.

## Capture Decisions
- `effort-mechanical`: a focused change in the named files.
- No `depends_on`, no `priority`.
## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** Refuse any value that starts with `>` in the parser loop, one test with each header form plus a literal control, and the core-cli doc line (D-02, D-04, D-05).
- [x] **[APPLY]:** Exactly that: RED `f749eece`, GREEN `e44a4863` on branch worktree-agent-REQ-809-frontmatter-reader-refuses-folded-scalar.
- [x] **[UNIFY]:** `git diff --stat 010bab90 e44a4863` shows the three planned files; gofmt and go vet clean; requestmodel, repositorymodel and corehelpers suites pass; no debug output.
*Source: see `do-work/user-requests/UR-219/input.md` (owner answers from the core-cli baseline).*

## Decisions
The REQ has no open questions.

- **D-01 (DECIDE & STATE, triage)** — Route A: the REQ names the parser lines, the test file and the RED case. No pre-flight (Route A records none). Value: no exploration for one located branch. Risk: none.
- **D-02 (DECIDE & STATE, plan)** — The parser refuses every unquoted value whose first character is `>`, not only the header shapes `>`, `>-`, `>+` and their indent-digit forms. YAML never reads a plain value that starts with `>`, and the writer already quotes `>` (it is not a plain-scalar character), so no value the suite writes can trip it. The error names the field and its file line (no new sentinel error: no caller branches on this one): `frontmatter field "title" on line 3 starts a folded block (">"); use a '|' literal block or a single-quoted value`. Value: one condition instead of a header grammar. Risk: low; a hand-written `key: >=2` is now refused, where YAML refuses it too.
- **D-03 (DECIDE & STATE, plan)** — Discovery and `frontmatter get` need no code: both already turn any parse error into a damaged record (`internal/repositorymodel/repository_model.go:570`) or a non-zero usage result (`internal/corehelpers/commands.go:113`). The builder checks `frontmatter get` on a scratch REQ by hand and records the output; the lock-in test stays in the parser package.
- **D-04 (DECIDE & STATE, plan)** — Test name, fixed for the probe: TestParseDocumentRefusesFoldedBlockScalar in `request_model_test.go`. It parses `title: >` with two indented lines and each header form, asserts the parse fails with the field name and line 3 in the message, and asserts a `|` literal block in the same shape still decodes. The probe also runs TestLiteralBlockScalarAndUnrelatedCommentsSurviveFieldEdits. At base the probe fails (the new test is missing).
- **D-05 (DECIDE & STATE, scope)** — `docs/product-requirements/core-cli.md` joins the write set: the Known gap line under `### Lists, nested maps and literal blocks are read` goes, and its Proof line names the new test. Other Known gap lines remain (REQ-810, REQ-812 and others in this run), so the `core-cli` row of `docs/product-requirements/areas.md` stays `not covered`. Seam: sibling REQs of this run delete their own Known gap lines in the same file, in other hunks.

<!-- D-XX counter: last used D-05. Next decision: D-06. -->

## Implementation Summary

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/requestmodel/request_model.go` (modified): `ParseDocument` returns an error naming the field and its file line when a value's trimmed text starts with `>`; the literal-block test no longer matches `>`.
- `skills/do-work/tools/do-work-cli/internal/requestmodel/request_model_test.go` (modified): new `TestParseDocumentRefusesFoldedBlockScalar`.
- `docs/product-requirements/core-cli.md` (modified): the REQ-809 Known gap line is removed and the Proof line names the new test.

**What was done:** The frontmatter reader now refuses a folded block value (`>`, `>-`, `>+`, with or without an indent digit) with a parse error naming the field and line, instead of returning `>`. Discovery and `frontmatter get` reuse their existing parse-error paths, so no other code changed.

## Discovered Tasks
None (from the builder hand-back).

## Qualification

**Range:** `da9bd290..17dd008b` (`git diff --stat`: 3 files, +32 -3). `advance --diff-range da9bd290..17dd008b` reported the qualify gate satisfied with no findings.

**Requirement trace (checked against the real files at the merge):**
- Folded block refused with field and line: `request_model.go` `ParseDocument` returns `frontmatter field %q on line %d starts a folded block` when the trimmed value starts with `>`; `key.lineIndex+2` is the 1-based file line (the test asserts `line 3` for `title` on line 3). Every header form (`>`, `>-`, `>+`, `>2`, `>-2`, `>2+`, `> # comment`) is covered by `TestParseDocumentRefusesFoldedBlockScalar`. No caller can receive `>` because the error returns before any field is recorded.
- Discovery and `frontmatter get`: no code needed. `repositorymodel/repository_model.go` turns any `ParseDocument` error into a `DamagedRecords` entry, and `corehelpers/commands.go` returns `frontmatterUsageResult(err.Error())` (non-zero). The builder's hand check recorded exit 2 for `frontmatter get` and the `excluded` entry in `advance`.
- Lock-in test: asserts the error for `title: >` plus two indented lines, and that a `|` literal block in the same shape still decodes to `first literal line\nsecond literal line\n`.
- Known gap line: removed from `docs/product-requirements/core-cli.md`, Proof line names the new test. Other Known gap lines remain, so `docs/product-requirements/areas.md` stays untouched (correct per the requirement).

**Writer round-trip (D-02 safety):** `encodeScalar` quotes any value holding a character outside letters, digits and `-_.:/`, so a written `>` is always single-quoted and reads back. `git grep -nE "^[a-z_]+: *>" -- do-work/ skills/` and the same over `*.go` print nothing, so no existing record or fixture becomes unreadable.

**Scope:** declared `write_set` (3 files, `core-cli.md` added under D-05) equals the touched files. No debug output, no `CHANGELOG.md` or `VERSION` hunks.

## Testing

**Tests run:** `bash _dev/tests/maintainer-verify.sh` at `17dd008b` (run's detached checkout, via `_dev/coordinated-runs/helpers/gate.sh`), then `advance --gate-exit-status 0 -- --probe-file do-work/runs/work-2026-12-05-103058/REQ-809-probe.sh`.
**Result:** ✓ Repository gate exit 0 (171 s, 1-minute load 3.6 at start). Probe `probe ok`: `TestParseDocumentRefusesFoldedBlockScalar` and `TestLiteralBlockScalarAndUnrelatedCommentsSurviveFieldEdits` PASS. Green-gate record written for `17dd008b`.

**Red-green validation:**
- `requestmodel` `TestParseDocumentRefusesFoldedBlockScalar`: ✗ at RED `f749eece` (`header ">" parsed; title = ">"`, re-run by the integrator from a `git archive` of that commit) → ✓ at GREEN `e44a4863` and at the merge.

**New tests added:**
- `skills/do-work/tools/do-work-cli/internal/requestmodel/request_model_test.go` `TestParseDocumentRefusesFoldedBlockScalar`

**Heavy verification plan:**
- Range: `da9bd290972c937b4d55b44a330f9b4720e919d5..17dd008b8996f4871cee9b34c2c5b3ef3848c1e3`
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — `request_model.go` and its test matched subtree `skills/do-work/tools/do-work-cli`
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — matched subtree `skills`
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — matched subtree `skills/do-work/tools/do-work-cli`
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — matched subtree `skills/do-work/tools/do-work-cli`

*Verified by work action*

## Review

**Overall: 97%** | 2026-12-05T11:04:20Z

Reviewer: Gemini 4 Neon (thought level high), via T3 `delegate_task`, quick scan (Route A). Report: `do-work/runs/work-2026-12-05-103058/REQ-809-review.md`. The builder was Claude Opus 5.5, so the reviewer is from another model family.

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 95% |
| Test Adequacy | 95% |
| Scope | 100% |
| Risk | None |
| Acceptance | Pass |

**Entry-path sweep:** every non-test caller of `requestmodel.ParseDocument` (discovery and damaged records, `advance` selection, `frontmatter get` exit 2, `frontmatter set` and `req append-section`, inventory, cleanup, doctor, finalization, publication, toolbox commands) now refuses a leading `>`. Quoted `'>'`, `">"`, `'a > b'` and plain `a>b` still read as before. The writer `encodeScalar` single-quotes any value starting with `>`. `git grep -nE "^[a-z_]+: *>" -- do-work/ skills/` prints nothing. Anti-bloat count: 0.

**Important findings:** None
**Minor findings (each checked against the code by the integrator):**
- `request_model.go` `decodeIndentedBlock`: a nested map scalar such as `estimate:` / `  basis: >` still reads as `>`. Confirmed. Out of the REQ's rule (top-level field values), and only CLI-written estimate fields live there → report only
- `request_model_test.go` `TestParseDocumentRefusesFoldedBlockScalar`: does not pin quoted `'>'` or mid-string `a>b`. Confirmed; the reviewer checked both live and the `HasPrefix` condition cannot match them → report only
- Separate parsers outside `do-work-cli` (reviewer's sweep): the board's lenient fallback `queue-kanban/frontmatter.go` `lenientFrontmatterFields` and `bkb_scan.go` still read `>` as `>`. Out of the core-cli scope of UR-219 → report only
**Acceptance:** Pass. Integrator also re-ran the RED commit `f749eece` (fails with `header ">" parsed; title = ">"`) and the probe at the merge (pass).
**Restatement sweep:** not required (not the UR's last integration); the reviewer found no stale restatement of the folded-block rule.
**Follow-ups created:** None (all findings report only)

*Reviewed by review-work action*

## Heavy Verification Plan

- Base: `da9bd290972c937b4d55b44a330f9b4720e919d5`
- Target: `17dd008b8996f4871cee9b34c2c5b3ef3848c1e3`
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — changed files under subtree `skills/do-work/tools/do-work-cli`
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — changed files under subtree `skills`
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — changed files under subtree `skills/do-work/tools/do-work-cli`
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — changed files under subtree `skills/do-work/tools/do-work-cli`

## Heavy Verification Result

- Target: `17dd008b8996f4871cee9b34c2c5b3ef3848c1e3`; execution revision: `17dd008b8996f4871cee9b34c2c5b3ef3848c1e3` (run's detached checkout, `QUEUE_KANBAN_BROWSER` set by `heavy.sh`).
- `do-work-cli-integrations`: executed, exit 0, 81 s
- `staged-skills`: executed, exit 0, 37 s
- `updater`: executed, exit 0, 82 s
- `installer`: executed, exit 0, 36 s

## Lessons Learned

- **What worked:** refusing every unquoted value that starts with `>` (D-02) kept the change to one condition, and the existing parse-error paths gave discovery and `frontmatter get` the right behavior with no new code.
- **What didn't:** nothing beyond the hand-back.
- **Worth knowing:** nested map lines (`decodeIndentedBlock`) and the board's lenient fallback parser have their own value decoding, so a rule about frontmatter values reaches them only if they are changed too.

## Orientation

`internal/requestmodel/` owns lossless REQ/UR frontmatter parsing; `ParseDocument` is the single reader every `do-work-cli` command uses, so a refusal there reaches discovery, `advance`, `frontmatter get` and finalization at once.

## Timing

Observed 2026-12-05T10:32:46Z to 2026-12-05T11:04:21Z: 31m 35s total, 36m 55s attributed across 7 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 23m 24s | 2 |
| verification-gate | 7m 03s | 2 |
| review | 4m 47s | 1 |
| planning | 1m 32s | 1 |
| handback-merge | 9s | 1 |

Slowest stage: builder-work / builder worktree build, 22m 10s, outcome success.
