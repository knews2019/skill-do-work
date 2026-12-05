## Review: REQ-808 (making `frontmatter set` write canonical names and safely quoted scalars)

**Approve (Pass — 95%)** — The change meets all requirements, passes all 35 Go packages, proves RED before GREEN, and leaves existing callers and records intact.
Route A | `b21dae95` (diff `5dc34dcd..b21dae95`, RED `041eaf7a`, GREEN `c50d68a6`)

### What's built
- `frontmatter set` now refuses read-only alias field names with `FRONTMATTER-FIELD-ALIAS` (naming the canonical key) and non-canonical values on vocabulary fields with `FRONTMATTER-VALUE-NOT-CANONICAL` (naming the canonical value for aliases/casing or listing allowed values otherwise). Both exit 1 and leave the file unchanged.
- `requestmodel.isPlainScalar` now single-quotes a lone `-`, values starting with `-` or `:`, values ending with `:`, and all-digit values with a leading zero (such as `0123`).
- Both REQ-808 Known gap lines in `docs/product-requirements/core-cli.md` are removed and replaced with test proofs. `docs/product-requirements/areas.md` stays `not covered` because 7 other Known gap lines remain in `core-cli.md`.

### Decisions / risks for you
- **D-03 (alias refusal wording):** On an alias or case mismatch (`domain back_end`, `domain Backend`), the finding names the one canonical value (`backend`) instead of listing all allowed values. Value: tells callers the exact replacement directly. Risk: low (see F1).
- **Short all-digit commit hashes:** An all-digit short SHA starting with `0` (such as `0123456`, ~0.37% of 7-char hashes) now writes as `'0123456'` instead of bare `0123456`. That prevents YAML 1.1 parsers from turning it into an octal integer. Every `commit:` reader in `do-work-cli` and `queue-kanban` decodes single-quoted scalars, and no raw `^commit:` shell grep exists in `skills/` or `_dev/tests/`.

### Targeted Check Results
1. **Other `SetScalar` / `isPlainScalar` callers and `frontmatter set` consumers:** `isPlainScalar` is only called through `encodeScalar` by `SetScalar` and `SetList` (`publication/answer.go`, `publication/defer_gate.go`, `doctor/doctor_timestamps.go`, `requeststate/state_apply.go`, `cleanup/cleanup_git.go`, `cleanup/cleanup_plan.go`, `finalization/finalization_*.go`, `corehelpers/request_writers.go`). `*_at` timestamps, versions (`0.305.115`), route letters (`A`/`B`/`C`), REQ IDs (`REQ-808`), and normal hex commit hashes (`0123456789abcdef`) all stay bare. Grepping `skills/` and `_dev/tests/` for `frontmatter set` found only `*_at` stamp writes in `skills/do-work/actions/` and zero calls in `_dev/tests/`.
2. **Legitimate write safety:** `CanonicalValues` returns `nil` for verbatim fields (`deferred_implementation_base`, `deferred_implementation_merge`) and uncontracted fields. No shipped action writes `builder_decided: false` or clears a vocabulary field with `""`. Empty values (`domain ""`) refuse with `FRONTMATTER-VALUE-NOT-CANONICAL` listing allowed values (never misreported as an alias because `NormalizeField` marks empty input `IsDefaulted: true`). `--at now` bypasses the vocabulary check (`!stampRequested`), so `domain --at now` returns `FRONTMATTER-AT-INVALID` and stamp fields succeed.
3. **Result-model parity and signed scalars:** Both new refusals go through `writerRefusal`, emitting the same fields as `FRONTMATTER-FIELD-OWNED` (`outcome: "refused"`, exit 1, `severity: "error"`, `fixability: "safely_refused"`, `affected_paths: [target]`, `automation_stop_reason: "the request file was left unchanged"`, empty `next_argv` and `verification_argv`). Live CLI runs confirmed `-1` stores as `'-1'` and `+1` stores as `'+1'`; both read back unchanged through `frontmatter get`.
4. **Anti-bloat:** Diff is 5 files, +90/-5 lines, with zero unrelated edits or debug artifacts. `D-02` documents editing `request_writers.go` and `schema_normalization.go` instead of `commands.go`.
5. **RED-before-GREEN proof:** Running the two new tests from an archive of RED commit `041eaf7a` exited 1: all 5 refusal subtests failed (`outcome=success`) and all 5 risky-scalar subtests failed (written bare), while the 5 bare-control subtests passed. At `b21dae95`, all pass.

### Findings

**Important:**
- None

**Minor:**
- **F1** (`skills/do-work/tools/do-work-cli/internal/corehelpers/request_writers.go:48-50`) — **Minor** — `impact-negligible` → report only
  - **Evidence:** When a caller passes a casing or whitespace variant (`domain Backend` or `domain " backend "`), `NormalizeField` returns `IsRecognized: true, IsDefaulted: false`, so line 49 reports `domain value "Backend" is a read-only alias; write backend instead`. Calling a casing or padding mismatch a "read-only alias" is imprecise, and the branch omits the full allowed-values list that REQ-808 literally asked for on alias refusals (documented as a choice in D-03 and mirrored in `docs/product-requirements/core-cli.md:346`).
  - **Suggested fix:** Reword line 49 to `"%s value %q is not canonical; write %s instead"` so it fits aliases, casing, and padding accurately (and optionally append the allowed-values list if strict REQ wording is preferred).
- **F2** (`skills/do-work/tools/do-work-cli/internal/schemanormalization/schema_normalization.go:160-166`) — **Minor** — `impact-negligible` → report only
  - **Evidence:** The new exported `CanonicalValues` function has no direct unit test in `internal/schemanormalization/schema_normalization_test.go`. Unlike neighbor `SchemaFieldAliases` (`TestSchemaAliasesAreCentralizedAndDefensivelyCopied`), nothing directly pins that `CanonicalValues` returns `nil` for `verbatim: true` and uncontracted fields or returns a defensive copy.
  - **Suggested fix:** Add a short table test in `schema_normalization_test.go` covering a vocabulary field (with slice-mutation check), a verbatim field (`deferred_implementation_base`), and an uncontracted field.

### Requirements Checklist
- [x] Read-only alias field names refused with exit 1, unchanged file, naming canonical key — delivered
- [x] Out-of-set vocabulary values refused with exit 1, unchanged file; non-vocabulary fields written as given — delivered (alias branch names the canonical value per D-03 rather than the full allowed list)
- [x] `isPlainScalar` single-quotes lone `-`, leading `-`/`:`, trailing `:`, and leading-zero all-digit values while keeping `*_at`, plain integers, kebab-case values, and paths bare — delivered
- [x] Lock-in tests assert unchanged bytes on refusals and set/get round-trip for `foo:`, `-`, `-x`, `0123`, and canonical instant — delivered
- [x] Both REQ-808 Known gap lines updated in `docs/product-requirements/core-cli.md`; `areas.md` left `not covered` while 7 other Known gaps remain — delivered

### Acceptance Testing
**Result: Pass** (Implementation and Integration stages exercised)
- `go test -count=1 ./internal/corehelpers ./internal/requestmodel ./internal/schemanormalization` — PASS
- `go test -count=1 ./...` across `skills/do-work/tools/do-work-cli` — PASS (all 35 packages)
- RED archive check at `041eaf7a` — FAIL as expected on all 10 new assertions (`RED_EXIT=1`)
- End-to-end `skills/do-work/tools/do-work-cli.sh` smoke checks on a temp fixture — PASS for `foo:`, `-`, `-x`, `:x`, `0123`, `-1`, `+1`, `2026-12-05T10:19:49Z`, `0`, `42`, and JSON refusals for `dependencies foo:`, `domain back_end`, `domain ""`, `domain --at now`, `priority urgent`.

### Suggested Additional Testing
- Integration/regression: run `skills/do-work-board/tools/queue-kanban` strict YAML parser (`yaml.v3`) over a fixture written by `frontmatter set` with every newly quoted scalar (`'foo:'`, `'-'`, `'-x'`, `':x'`, `'0123'`, `'-1'`, `'+1'`) to confirm board-side parity.

### Scores (on the record — not the headline)

**Overall: 95%**

| Dimension | Score | Notes |
|-----------|-------|-------|
| Requirements | 95% | All 6 delivered; D-03 narrowed alias refusal text from allowed list to exact canonical value |
| Code Quality | 95% | Clean, minimal, idiomatic; F1 minor wording on case/padding variants |
| Test Adequacy | 90% | Genuine RED-before-GREEN proof and full suite green; F2 missing direct `CanonicalValues` unit test |
| Scope | 100% | 5 files, +90/-5 lines, zero bloat; `write_set` variance explained in D-02 |
| Risk | None | — |
| Acceptance | Pass | Implementation and Integration verified |

### Follow-ups created
- None (2 findings report only)

---

## Review

**Overall: 95%** | 2026-12-05T10:35:57Z

| Dimension | Score |
|-----------|-------|
| Requirements | 95% |
| Code Quality | 95% |
| Test Adequacy | 90% |
| Scope | 100% |
| Risk | None |
| Acceptance | Pass |

**Important findings:** None

**Minor findings:**
- F1: `request_writers.go:48-50` calls case/whitespace mismatches "read-only alias" and omits the allowed-values list on alias refusals — impact-negligible → report only
- F2: `schema_normalization.go:160-166` adds exported `CanonicalValues` with no direct unit test in `schemanormalization` — impact-negligible → report only

**Acceptance:** Pass — Implementation and Integration verified (all 35 Go packages pass, RED commit `041eaf7a` fails all 10 new assertions, live CLI checks pass for `-1`, `+1`, `""`, `--at now`, and JSON refusals).
**Restatement sweep:** redefined `frontmatter set` refusal behavior (`FRONTMATTER-FIELD-ALIAS`, `FRONTMATTER-VALUE-NOT-CANONICAL`) and `isPlainScalar` quoting (`docs/product-requirements/core-cli.md` updated; no stale restatements found).
**Suggested testing:** 1 item
**Follow-ups created:** None (2 findings report only)

*Reviewed by review-work action*
