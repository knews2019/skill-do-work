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
write_set: [skills/do-work/tools/do-work-cli/internal/requestmodel/request_model.go, skills/do-work/tools/do-work-cli/internal/requestmodel/request_model_test.go]
claimed_at: 2026-12-05T10:30:59Z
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
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: see `do-work/user-requests/UR-219/input.md` (owner answers from the core-cli baseline).*
