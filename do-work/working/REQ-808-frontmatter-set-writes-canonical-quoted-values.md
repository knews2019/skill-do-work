---
id: REQ-808
title: 'frontmatter set writes only canonical names and safely quoted values'
status: claimed
created_at: 2026-12-05T10:19:49Z
user_request: UR-219
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
tdd: true
maintenance: false
impact: impact-user-visible
effort_estimate: effort-substantive
write_set: [skills/do-work/tools/do-work-cli/internal/requestmodel/request_model.go, skills/do-work/tools/do-work-cli/internal/corehelpers/commands.go, skills/do-work/tools/do-work-cli/internal/corehelpers/request_writers_test.go]
claimed_at: 2026-12-05T10:27:27Z
---
# Frontmatter Set Writes Only Canonical Names and Safely Quoted Values
## What
`do-work-cli frontmatter set` writes whatever field name and value it is given. It wrote `dependencies: foo:` (an old alias name with an unquoted value that ends in a colon) and `domain: back_end` (a value outside the schema) with exit 0. Make it refuse alias field names and values outside a field's allowed set, and quote every scalar a YAML reader would not read back as the same text.
## Requirements
- When the field name is a read-only alias in `internal/schemanormalization/` (for example `dependencies`, `related_reqs`, `amends`), `frontmatter set` refuses with exit 1, writes nothing, and its finding names the canonical field name.
- When the field has an allowed value set in the Schema Read Contract (`skills/do-work/actions/work-reference.md` → Request File Schema), a value outside that set, including an alias value such as `back_end`, is refused the same way and the finding lists the allowed values. Fields with no vocabulary (paths, names, free text) are written as given.
- `isPlainScalar` (`internal/requestmodel/request_model.go`, near line 699) writes a value plain only when a YAML reader reads it back as the same string. At least these are single-quoted: a lone `-`, a value that starts with `-` or `:`, a value that ends with `:`, and an all-digit value with a leading zero such as `0123`. Values every existing record writes plain stay plain: `*_at` instants, plain integers, kebab-case enum values and repository paths.
- A lock-in test runs `frontmatter set` for each refused name and value and asserts the file bytes are unchanged, and round-trips `foo:`, `-`, `-x`, `0123` and a canonical instant through set and get.
- When this REQ completes, update the Known gap line of the rule `### set writes one scalar and prints it` in `docs/product-requirements/core-cli.md`. If no Known gap line remains in that file, set the `core-cli` row of `docs/product-requirements/areas.md` to `covered`.
- Also update the Known gap line of the rule `### How a scalar is written` in the same file.
## Why
The Schema Read Contract says every write path writes the canonical key and value, never an alias (`work-reference.md` → **Write paths are unaffected**), and Frontmatter Quoting says no character of a value may be read as YAML syntax. The owner ruled on 2026-12-05 to fix the code.
## Red-Green Proof
**RED prompt/case:** In `request_writers_test.go`, run `frontmatter set` on a fixture REQ with field `dependencies` and value `foo:`.
**Why RED now:** The command writes `dependencies: foo:` and exits 0.
**GREEN when:** The alias name and the out-of-set value are refused with unchanged bytes, and every risky scalar round-trips through get unchanged.
**Validation:** Checked during the core-cli baseline on 2026-12-05.
## Required Lessons — Dropped for Budget
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — cost 10,000 tokens (over the 2,000 budget; `slugged: partial`, so no targeted form). Matching reason: its index row covers do-work-cli internals, alternate writers and exact-basename authority.

## Capture Decisions
- `effort-substantive`: several refusal cases and a writer change.
- No `depends_on`, no `priority`.
## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: see `do-work/user-requests/UR-219/input.md` (owner answers from the core-cli baseline).*
