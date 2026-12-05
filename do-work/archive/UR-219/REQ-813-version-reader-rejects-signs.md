---
id: REQ-813
title: 'The strict version reader rejects a plus or minus sign'
status: completed
created_at: 2026-12-05T10:19:49Z
user_request: UR-219
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
tdd: true
maintenance: false
impact: impact-user-visible
effort_estimate: effort-mechanical
write_set: [skills/do-work/tools/do-work-cli/internal/sharedprimitives/shared_primitives.go, skills/do-work/tools/do-work-cli/internal/sharedprimitives/shared_primitives_test.go, docs/product-requirements/core-cli.md]
route: A
estimate:
  p50_active_minutes: 10
  confidence: medium
  calculated_at: 2026-12-05T10:34:00Z
  basis:
    - Route A
    - 3-file write set
    - 3 acceptance criteria
claimed_at: 2026-12-05T10:31:42Z
dispatch_at: 2026-12-05T10:32:48Z
builder_handback_at: 2026-12-05T10:36:47Z
integration_at: 2026-12-05T10:37:05Z
review_at: 2026-12-05T10:47:15Z
kb_status: pending
commit: 1cb118254284ca85cca800799cfbd8f76c35ecaa
heavy_verified_at: 2026-12-05T10:50:44Z
heavy_verified_revision: 7af5aff0525b9d36dff54d14733fe87894a4e847
completed_at: 2026-12-05T10:50:57Z
release_at: 2026-12-05T10:50:57Z
---
# The Strict Version Reader Rejects a Plus or Minus Sign
## What
`ParseSemanticVersion` (`internal/sharedprimitives/shared_primitives.go`, near line 86) says "digits only" but uses `strconv.Atoi`, which accepts a sign. `+1.0.0`, `+01.0.0` and `-0.0.0` parse as valid versions. Make every part digits only.
## Requirements
- Each of the three parts must be one or more ASCII digits, with no leading zero on a multi-digit part. A `+` or `-` anywhere is refused.
- `TestParseSemanticVersionAcceptsBareThreePartVersionsOnly` gains rows for `+1.0.0`, `+01.0.0`, `-0.0.0` and `1.+0.0`, all refused.
- When this REQ completes, update the Known gap line of the rule `### Versions compare strictly` in `docs/product-requirements/core-cli.md`. If no Known gap line remains in that file, set the `core-cli` row of `docs/product-requirements/areas.md` to `covered`.
## Why
The reader's own comment promises digits only, and version comparisons decide install and release steps. The owner ruled on 2026-12-05 to fix the code.
## Red-Green Proof
**RED prompt/case:** Add `+1.0.0` to the refused rows of `TestParseSemanticVersionAcceptsBareThreePartVersionsOnly`.
**Why RED now:** `strconv.Atoi("+1")` returns 1, so the version parses.
**GREEN when:** Every signed row is refused and every existing row keeps its answer.
**Validation:** Checked during the core-cli baseline on 2026-12-05.
## Required Lessons — Dropped for Budget
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — cost 10,000 tokens (over the 2,000 budget; `slugged: partial`, so no targeted form). Matching reason: its index row covers do-work-cli internals, alternate writers and exact-basename authority.

## Capture Decisions
- `effort-mechanical`: a focused change in the named files.
- No `depends_on`, no `priority`.
## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** Check each version part byte by byte for ASCII 0-9 before strconv.Atoi; keep Atoi for the number and its overflow refusal; drop the now-dead negative check; add the four signed rows to the existing refused list; delete the REQ-813 Known gap line in core-cli.md (D-03, D-04, D-05).
- [x] **[APPLY]:** RED 60ee3ac4 added the four rows; GREEN 0b552300 changed ParseSemanticVersion and its doc comment only and removed the Known gap line. No change outside the write set.
- [x] **[UNIFY]:** git diff --stat: 3 files. gofmt -l and go vet clean; sharedprimitives, publication and knowledgecommands tests pass; no debug artifacts. Verified shared_primitives.go (digit loop, Atoi error check), shared_primitives_test.go (four rows), core-cli.md (one line removed).
*Source: see `do-work/user-requests/UR-219/input.md` (owner answers from the core-cli baseline).*

## Decisions
The REQ has no open questions. The choices capture left open are fixed here so the builder and the GREEN probe agree.

- **D-01 (DECIDE & STATE, triage)** — Route A: the REQ names the function, the cause (`strconv.Atoi` accepts a sign), the test that gains rows, and the doc line to update. No pre-flight (Route A records none). Value: no exploration for a located one-function fix. Risk: none; triage is advisory.
- **D-02 (DECIDE & STATE, lessons)** — The capture-time drop of `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` stands. It is still over the budget, and `slugged: partial` allows no targeted form, so the existing `## Required Lessons — Dropped for Budget` section stays as the current drop and `required_lessons` stays omitted.
- **D-03 (DECIDE & STATE, plan)** — In `ParseSemanticVersion` (`skills/do-work/tools/do-work-cli/internal/sharedprimitives/shared_primitives.go`), each part is checked byte by byte for ASCII `0`-`9` before it is converted. `strconv.Atoi` stays only for the number and its overflow refusal. The now-unreachable negative check goes. The doc comment names "no sign" beside "digits only".
- **D-04 (DECIDE & STATE, plan)** — The lock-in is the four rows the REQ names (`+1.0.0`, `+01.0.0`, `-0.0.0`, `1.+0.0`) added to the refused list of the existing test TestParseSemanticVersionAcceptsBareThreePartVersionsOnly. No new test function. The GREEN probe `do-work/runs/work-2026-12-05-103058/REQ-813-probe.sh` runs that test and the two comparator tests by name and requires a PASS line for each. At base it passes, because the new rows are not there yet; RED is the RED commit's test run.
- **D-05 (DECIDE & STATE, scope)** — `docs/product-requirements/core-cli.md` joins `write_set`, because the REQ's third requirement edits it. The builder deletes the REQ-813 Known gap line under `### Versions compare strictly`, since the code then meets the rule. Other Known gap lines remain (REQ-809 to REQ-812, REQ-814, REQ-815), so the `core-cli` row of `docs/product-requirements/areas.md` stays `not covered` and that file is not touched.

- **D-06 (DECIDE & STATE, integration)** — The gate and the heavy drain ran at `7af5aff0`, the merge `1cb11825` plus the coordinator's standalone test fix for the zero-probe browser lane timeout. The implementation hash, the qualification range and the heavy plan stay `968e930d..1cb11825`, so the plan selects the four lanes that REQ-813's files reach; the two board lanes that only the test fix reaches belong to that fix, not to this REQ. The run-artifacts commit `968e930d` took only the manifest and REQ-813's own files; the sibling probe files stay for their integrators. Value: the REQ record shows only its own change. Risk: none; the gate ran with both.

<!-- D-XX counter: last used D-06. Next decision: D-07. -->

## Implementation Summary

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/sharedprimitives/shared_primitives.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/sharedprimitives/shared_primitives_test.go` (modified)
- `docs/product-requirements/core-cli.md` (modified)

**What was done:** `ParseSemanticVersion` now checks each of the three parts byte by byte for ASCII `0`-`9` before `strconv.Atoi` runs, so a `+` or `-` sign is refused. `Atoi` stays only to convert the number and to refuse a part too large for an int; the `parsed < 0` check is gone because no sign can reach it (D-03). The doc comment says "ASCII digits only (so no "+" or "-" sign)". `TestParseSemanticVersionAcceptsBareThreePartVersionsOnly` gains the refused rows `+1.0.0`, `+01.0.0`, `-0.0.0` and `1.+0.0` (D-04). The REQ-813 Known gap line under `### Versions compare strictly` is deleted; six other Known gap lines remain, so `docs/product-requirements/areas.md` is untouched (D-05).

**Decisions:** D-01 to D-05 above were written at plan time; the builder hand-back adds none and changes none.

## Discovered Tasks

None (from the builder hand-back).

## Qualification

**Gate records:** `advance REQ-813 --diff-range 968e930d..1cb11825` recorded the `qualify` gate as satisfied with no findings: no debug artifacts, no scope drift.

**Requirement trace against `git diff 968e930d..1cb11825`:**
- Each part is one or more ASCII digits, no leading zero on a multi-digit part, no sign: the empty-part and leading-zero check is unchanged, and the new byte loop refuses any byte outside `0`-`9` before `strconv.Atoi`, so `+1.0.0`, `-0.0.0` and `1.+0.0` are refused. `Atoi` still refuses a part too large for an int.
- The test rows: `+1.0.0`, `+01.0.0`, `-0.0.0` and `1.+0.0` are in the refused list of `TestParseSemanticVersionAcceptsBareThreePartVersionsOnly`; every earlier row is unchanged. RED `60ee3ac4` fails on `+1.0.0` (re-run by the integrator from a clean export of that commit).
- The Known gap line for REQ-813 is gone from `docs/product-requirements/core-cli.md`. Other Known gap lines remain, so `docs/product-requirements/areas.md` keeps the `core-cli` row as it is.
- Callers: `publication/release.go` and `knowledgecommands/interview_commands.go` (through `CompareSemanticVersions`) and `publication/release_mirrors.go` (directly) all get the stricter answer with no code change.

**Scope:** Route A has no `## Scope`. The diff touches exactly the three `write_set` files.

## Testing

**Tests run:** `bash _dev/tests/maintainer-verify.sh` at `7af5aff0` (run in the run's detached checkout); the GREEN probe `do-work/runs/work-2026-12-05-103058/REQ-813-probe.sh` through `advance` (runs the reader test and the two comparator tests by name and requires a PASS line for each).
**Result:** ✓ Repository gate exit 0 (163 s, first run, 1-minute load about 3.4 at start); probe passed (3 tests); `green-gate` and `run-blocked-check` records satisfied. Builder runs in the worktree: `sharedprimitives`, `publication` and `knowledgecommands` tests passed; `gofmt -l` and `go vet` clean.

**Gate base repair (not REQ-813 work):** the gate ran at `7af5aff0`, which is the REQ-813 merge `1cb11825` plus the coordinator's standalone test fix `d17009ca` (merged as `7af5aff0`, `[UR-219] merge standalone test fix`). That fix raises the child timeout of `TestLegacyStrictEntryPointsRejectZeroProbes/browser` in `skills/do-work-board/tools/queue-kanban/strict_behavior_regression_test.go` to 120 s; the base gate had gone red twice on that test only, under load. It is outside this REQ's range `968e930d..1cb11825`.

**Red-green validation:**
- `TestParseSemanticVersionAcceptsBareThreePartVersionsOnly` (`shared_primitives_test.go`): ✗ at RED `60ee3ac4` (`ParseSemanticVersion("+1.0.0") accepted a version the strict rules reject`, re-run by the integrator from a clean export of that commit) → ✓ at GREEN `0b552300` and at the merge
- `TestCompareSemanticVersionsUsesTheStandardOrientation`, `TestCompareSemanticVersionsReportsUnparseableInputInsteadOfScoringItEqual`: ✓ at RED and GREEN, unchanged

**New tests added:** none (four refused rows added to the existing test, D-04).

**Existing tests updated (cross-REQ impact):** `TestParseSemanticVersionAcceptsBareThreePartVersionsOnly` (four rows only).

**Heavy verification plan:**
- Range: `968e930d625a669bb1c70a1d656e330b9d57966e..1cb118254284ca85cca800799cfbd8f76c35ecaa`
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — the two `sharedprimitives` files matched subtree `skills/do-work/tools/do-work-cli`
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — the two `sharedprimitives` files matched subtree `skills`
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — the two `sharedprimitives` files matched subtree `skills/do-work/tools/do-work-cli`
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — the two `sharedprimitives` files matched subtree `skills/do-work/tools/do-work-cli`

*Verified by work action*

## Review

**Overall: 100%** | 2026-12-05T10:47:15Z (reviewer: Gemini 4 Neon through T3 delegate, quick scan for Route A; report `do-work/runs/work-2026-12-05-103058/REQ-813-review.md`)

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 100% |
| Test Adequacy | 100% |
| Scope | 100% |
| Risk | None |
| Acceptance | Pass |

**Entry-path sweep:** `ParseSemanticVersion` is reached directly from `publication/release_mirrors.go` and through `CompareSemanticVersions` from `publication/release.go` and `knowledgecommands/interview_commands.go`. All three get the stricter answer and none relied on a sign. `skills/do-work-board/tools/queue-kanban` has its own comparator in a separate module and is not affected. Checks (a) to (e) from the brief all hold: digits checked before `Atoi`, an oversize part still refused by `Atoi`, the removed `parsed < 0` check was dead after the digit loop, every caller stricter, and the `core-cli.md` rule text matches the code. Anti-bloat count: zero (no new helper, option, file or test function).

**Important findings:** none.

**Minor findings:**
- F1 (`internal/knowledgecommands/interview_commands.go:813-814`, `semverMajor` at line 1527): a second, lenient version reader. `semverMajor` calls `strconv.Atoi` on the major part only, so on the cross-major path of `migrateInterviewSession` a signed major part such as `+1.0.0` is still read. Confirmed in the code by the integrator. It predates REQ-813 and is outside its write set — impact-negligible → report only.
- F2 (`shared_primitives_test.go:98`): no oversize-part row in the test. D-04 scoped the lock-in to the four signed rows, and `Atoi`'s range error is unchanged by this REQ — impact-negligible → report only.

**Acceptance:** Pass. Every requirement is met at merge `1cb11825`.
**Follow-ups created:** None (both findings report only).

*Reviewed by review-work action*

## Heavy Verification Plan

- Base: `968e930d625a669bb1c70a1d656e330b9d57966e`
- Target: `1cb118254284ca85cca800799cfbd8f76c35ecaa` (drained at `7af5aff0525b9d36dff54d14733fe87894a4e847`, the gate revision: this merge plus the standalone test fix)
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — the two `sharedprimitives` files matched subtree `skills/do-work/tools/do-work-cli`
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — the two `sharedprimitives` files matched subtree `skills`
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — the two `sharedprimitives` files matched subtree `skills/do-work/tools/do-work-cli`
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — the two `sharedprimitives` files matched subtree `skills/do-work/tools/do-work-cli`

## Heavy Verification Result

- Target: `1cb118254284ca85cca800799cfbd8f76c35ecaa`; execution revision `7af5aff0525b9d36dff54d14733fe87894a4e847` (the gate revision: this merge plus the standalone test fix), run in the run's detached checkout with `QUEUE_KANBAN_BROWSER` set.
- `do-work-cli-integrations`: executed, exit 0, 76 s
- `staged-skills`: executed, exit 0, 36 s
- `updater`: executed, exit 0, 70 s
- `installer`: executed, exit 0, 31 s

## Lessons Learned

- **What worked:** a byte loop before `strconv.Atoi` is the smallest way to make a "digits only" promise true; `Atoi` alone accepts a sign.
- **Worth knowing:** `knowledgecommands` still has its own lenient `semverMajor` (review F1); "every version reader is strict" is true only of the shared one.
- None beyond the hand-back otherwise.

## Orientation

`sharedprimitives` holds the one strict version reader that the release guard, the release-mirror check and interview-template migration share; `prime-do-work-cli.md` is still the map.

## Timing

Observed 2026-12-05T10:32:48Z to 2026-12-05T10:50:44Z: 17m 56s total, 22m 59s attributed across 7 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| review | 9m 45s | 1 |
| verification-gate | 6m 46s | 2 |
| builder-work | 5m 09s | 2 |
| planning | 1m 03s | 1 |
| handback-merge | 16s | 1 |

Slowest stage: review / review (Gemini quick scan), 9m 45s, outcome success.
