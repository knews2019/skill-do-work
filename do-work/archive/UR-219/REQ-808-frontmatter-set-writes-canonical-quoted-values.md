---
id: REQ-808
title: 'frontmatter set writes only canonical names and safely quoted values'
status: completed
created_at: 2026-12-05T10:19:49Z
user_request: UR-219
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
tdd: true
maintenance: false
impact: impact-user-visible
effort_estimate: effort-substantive
write_set: [skills/do-work/tools/do-work-cli/internal/requestmodel/request_model.go, skills/do-work/tools/do-work-cli/internal/corehelpers/commands.go, skills/do-work/tools/do-work-cli/internal/corehelpers/request_writers_test.go]
estimate:
  p50_active_minutes: 15
  confidence: medium
  calculated_at: 2026-12-05T10:27:37Z
  basis:
    - Route A
    - 3-file write set
    - 2 subsystems involved
    - 4 acceptance criteria
claimed_at: 2026-12-05T10:27:27Z
route: A
review_at: 2026-12-05T10:43:39Z
commit: b21dae95c05f6823e7ef524911f1c8aef84cd118
heavy_verified_at: 2026-12-05T10:43:39Z
heavy_verified_revision: b21dae95c05f6823e7ef524911f1c8aef84cd118
completed_at: 2026-12-05T10:43:58Z
release_at: 2026-12-05T10:43:58Z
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
- [x] **[PLAN]:** Alias-key and canonical-value refusals in the set handler, four quoting conditions in isPlainScalar, two lock-in tests (D-02, D-03, D-04).
- [x] **[APPLY]:** Exactly that, plus the core-cli Known gap and Proof lines.
- [x] **[UNIFY]:** git diff --stat 5dc34dcd b21dae95 shows the five planned files; gofmt and go vet clean; go test ./... in the module passes; no debug output.
*Source: see `do-work/user-requests/UR-219/input.md` (owner answers from the core-cli baseline).*

## Decisions
The REQ has no open questions.

- **D-01 (DECIDE & STATE, triage)** — Route A: the REQ names the writer, the quoting function and the test cases. Value: no exploration for a located change. Risk: none.
- **D-02 (DECIDE & STATE, scope)** — The handler lives in `request_writers.go`, not `commands.go` as the `write_set` says, and the allowed-value list needs one new exported reader, `schemanormalization.CanonicalValues`. Both files changed; `commands.go` did not. Value: the check sits beside the other `set` refusals. Risk: none.
- **D-03 (DECIDE & STATE, plan)** — A value must match a canonical value exactly, so a different letter case (`Backend`) is refused like an alias and the finding names `backend`. The finding names the canonical value for an alias and lists the allowed values otherwise. `--at now` is exempt because stamps have no vocabulary. Value: writes are byte-canonical, as the Schema Read Contract's write rule says. Risk: a caller that wrote `builder_decided: false` is now refused (the vocabulary is `true` only, absent reads as false); no shipped action does that.
- **D-04 (DECIDE & STATE, plan)** — Quoting covers exactly the REQ's list: a leading `-` or `:`, a trailing `:`, and an all-digit value with a leading zero. `*_at` instants, plain integers, kebab-case values and paths stay bare. Value: no change to any existing record's bytes. Risk: other YAML-number shapes (`1e3`, `.inf`) still write bare; no field carries them.

<!-- D-XX counter: last used D-04. Next decision: D-05. -->

## Implementation Summary

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/corehelpers/request_writers.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/corehelpers/request_writers_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/requestmodel/request_model.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/schemanormalization/schema_normalization.go` (modified)
- `docs/product-requirements/core-cli.md` (modified)

**What was done:** `frontmatter set` refuses a read-only alias field name with `FRONTMATTER-FIELD-ALIAS` (naming the canonical key) and, for a field with a fixed vocabulary, any value that is not exactly canonical with `FRONTMATTER-VALUE-NOT-CANONICAL` (naming the canonical value for an alias, the allowed list otherwise). `isPlainScalar` now single-quotes a lone `-`, a value that starts with `-` or `:`, a value that ends with `:`, and an all-digit value with a leading zero. Two new tests pin both rules, and the two REQ-808 Known gap lines in the core-cli requirements are gone, with the Proof lines naming the new tests.

## Discovered Tasks

- None.

## Qualification

**Gate records:** `advance REQ-808 --diff-range 5dc34dcd..b21dae95` recorded the `qualify` gate as satisfied with no findings: no debug artifacts, no scope drift.

**Requirement trace against `git diff 5dc34dcd..b21dae95`:**
- Alias field names: the set handler (`request_writers.go`) refuses any key `schemanormalization.CanonicalFieldForAlias` knows, with `FRONTMATTER-FIELD-ALIAS` naming the canonical key, before it reads the file.
- Allowed values: for a field `schemanormalization.CanonicalValues` returns a vocabulary for, a value that is not exactly canonical is refused with `FRONTMATTER-VALUE-NOT-CANONICAL`; an alias or case variant names the canonical value, anything else lists the allowed values (D-03). Fields with no vocabulary are written as given.
- Quoting: `isPlainScalar` (`request_model.go`) quotes a leading `-` or `:`, a trailing `:`, and an all-digit value with a leading zero (D-04).
- Lock-in tests: `TestFrontmatterSetRefusesAliasNamesAndNonCanonicalValues` (five refusals with unchanged bytes, one canonical write) and `TestFrontmatterSetQuotesScalarsYAMLWouldReadAsSyntax` (five quoted and five bare values round-trip through set and get).
- Requirements doc: both REQ-808 Known gap lines in `docs/product-requirements/core-cli.md` are gone; the rule text names both finding codes; the `core-cli` area row stays `not covered` while other Known gap lines remain.

**Scope:** Route A has no `## Scope`. The handler is in `request_writers.go` and the vocabulary reader in `schema_normalization.go`, not `commands.go` (D-02).

## Testing

**Tests run:** `bash _dev/tests/maintainer-verify.sh` at merge `b21dae95` (run's detached checkout); the GREEN probe `do-work/runs/work-2026-12-05-122726/REQ-808-probe.sh` through `advance` (runs the three named tests and requires a PASS line for each).
**Result:** ✓ Repository gate exit 0 (180 s, first run, load 12 at start from a sibling run's agents); probe passed (3 tests); `green-gate` and `run-blocked-check` records satisfied. `go test ./...` across the do-work-cli module passed in the worktree before the merge.

**Red-green validation:**
- `TestFrontmatterSetRefusesAliasNamesAndNonCanonicalValues` (`request_writers_test.go`): ✗ at RED `041eaf7a` (all five refusals ended `success`) → ✓ at GREEN `c50d68a6` and at the merge
- `TestFrontmatterSetQuotesScalarsYAMLWouldReadAsSyntax`: ✗ at RED (`foo:`, `-`, `-x`, `:x`, `0123` written bare) → ✓ at GREEN; the five bare-control rows passed at both
- `TestFrontmatterSetWritesQuotedScalars`: ✓ at RED and GREEN, unchanged

**New tests added:**
- `TestFrontmatterSetRefusesAliasNamesAndNonCanonicalValues`
- `TestFrontmatterSetQuotesScalarsYAMLWouldReadAsSyntax`

**Existing tests updated (cross-REQ impact):** none.

*Verified by work action*

## Review

**Overall: 95%** | 2026-12-05T10:43:39Z (reviewer: Gemini 4 Neon through T3 delegate, report `do-work/runs/work-2026-12-05-122726/REQ-808-review.md`)

**Checks:** every other `SetScalar`/`SetList` caller keeps its bare values (stamps, versions, route letters, REQ ids, hex hashes); no shipped action or test writes a value through `frontmatter set` that is now refused; `--at now` skips the vocabulary check; both refusals carry the same result fields as `FRONTMATTER-FIELD-OWNED`; `-1` and `+1` round-trip; RED really failed; no bloat.

**Minor findings:**
- F1 (`request_writers.go:48-50`): a case or padding variant (`Backend`) is called a "read-only alias" in the finding text. impact-negligible → report only; the finding still names the exact value to write (D-03).
- F2 (`schema_normalization.go:160-166`): the new exported `CanonicalValues` has no direct unit test for verbatim and uncontracted fields. impact-negligible → report only; both paths are exercised through the writer tests.

**Acceptance:** Pass at merge `b21dae95`.
**Follow-ups created:** None.

*Reviewed by review-work action*

## Heavy Verification Plan

- Base: `5dc34dcdbb505789d060a4e4f6dd2ebf5cb15e1b`
- Target: `b21dae95c05f6823e7ef524911f1c8aef84cd118`
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — four do-work-cli files matched subtree `skills/do-work/tools/do-work-cli`
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — four do-work-cli files matched subtree `skills`
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — four do-work-cli files matched subtree `skills/do-work/tools/do-work-cli`
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — four do-work-cli files matched subtree `skills/do-work/tools/do-work-cli`

## Heavy Verification Result

- Target: `b21dae95c05f6823e7ef524911f1c8aef84cd118`; execution revision `b21dae95c05f6823e7ef524911f1c8aef84cd118` (run's detached checkout)
- `do-work-cli-integrations`: executed, exit 0, 95 s
- `staged-skills`: executed, exit 0, 36 s
- `updater`: executed, exit 0, 71 s
- `installer`: executed, exit 0, 31 s
