---
id: REQ-809
title: 'Frontmatter reader refuses a folded block value instead of misreading it'
status: claimed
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
