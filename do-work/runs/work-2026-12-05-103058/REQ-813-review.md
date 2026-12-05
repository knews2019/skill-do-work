# Review: REQ-813 (the strict version reader rejects a plus or minus sign)

**Approve** — `ParseSemanticVersion` now checks every part for ASCII digits before `strconv.Atoi`, all four signed test cases pass, and the stale Known gap line is gone from `core-cli.md`.
Route A | `968e930d..1cb11825` (RED `60ee3ac4`, GREEN `0b552300`)

### What's built
- `ParseSemanticVersion` rejects any byte outside `'0'`..`'9'` in each dot-separated part before calling `strconv.Atoi`, so signed versions (`+1.0.0`, `+01.0.0`, `-0.0.0`, `1.+0.0`) fail to parse.
- `TestParseSemanticVersionAcceptsBareThreePartVersionsOnly` pins all four signed cases as refused, and `docs/product-requirements/core-cli.md` drops the REQ-813 Known gap line while keeping `docs/product-requirements/areas.md` on `not covered` (six other Known gap lines remain).

### Decisions / risks for you
- None. All five decisions (D-01 to D-05) are recorded in the REQ and followed without drift.

### Entry-Path Sweep

Every caller of `ParseSemanticVersion` and `CompareSemanticVersions` in the repository:

1. `skills/do-work/tools/do-work-cli/internal/sharedprimitives/shared_primitives.go:66-67` (`CompareSemanticVersions` -> `ParseSemanticVersion`)
   - Gets the stricter answer directly; any signed input on either side now returns `(0, false)`.
2. `skills/do-work/tools/do-work-cli/internal/publication/release.go:27` (`BuildReleasePlan` -> `sharedprimitives.CompareSemanticVersions`)
   - Reached by CLI commands: `release`, `finalize`, `advance` (finalize phase), `recover-finalization`, and `recover`.
   - Gets the stricter answer: a signed `oldVersion` or `newVersion` is now refused with `RELEASE-VERSION-NOT-INCREASING`. None of these commands relied on accepting a sign.
3. `skills/do-work/tools/do-work-cli/internal/publication/release_mirrors.go:110` (`plainVersionFileValue` -> `sharedprimitives.ParseSemanticVersion`, called from `isReleaseMirror` -> `undeclaredReleaseMirrors` -> `BuildReleasePlan`)
   - Reached by the same five CLI commands: `release`, `finalize`, `advance` (finalize phase), `recover-finalization`, and `recover`.
   - Gets the stricter answer: a `VERSION` or `version.md` carrying a sign is no longer treated as a valid version file, and `oldVersion` itself cannot carry a sign. None relied on accepting a sign.
4. `skills/do-work/tools/do-work-cli/internal/knowledgecommands/interview_commands.go:825` (`migrateInterviewSession` -> `sharedprimitives.CompareSemanticVersions`)
   - Reached by CLI commands: `interview-status`, `interview-export`, and `interview-ingest`.
   - Gets the stricter answer on the same-major branch (`oldMajor == newMajor`): signed versions such as `+1.0.0` vs `1.0.0` or `1.+0.0` vs `1.0.0` now fail with `INTERVIEW-MIGRATION-UNAVAILABLE`. None relied on accepting a sign. See F1 for the pre-existing `semverMajor` check on cross-major pairs.

Separate comparators outside `sharedprimitives`:
- `skills/do-work-board/tools/queue-kanban/release.go:40,239` (`compareSemanticVersions`): **Not affected** by REQ-813. It is a separate Go module and already rejects signs via `^(\d+)\.(\d+)\.(\d+)$` (RE2 `\d` matches ASCII `0-9` only).
- `skills/do-work/tools/do-work-cli/internal/suiteinstall/update_transaction.go:239` (`compareSemanticVersions`): **Not affected** by REQ-813. It is private to the `suite-update` area, and callers validate inputs first with `suitemanifest.IsSemanticVersion` (`^[0-9]+\.[0-9]+\.[0-9]+$`), which also rejects signs.

Named verification checks (a)-(e):
- **(a) ASCII digit check before `strconv.Atoi`:** Verified at `shared_primitives.go:94-103`. Empty parts and leading zeros fail first; the byte loop rejects any byte outside `'0'`..`'9'` (blocking `+`, `-`, whitespace, suffixes, and non-ASCII UTF-8 bytes) before `strconv.Atoi` runs. `+1.0.0`, `+01.0.0`, `-0.0.0`, and `1.+0.0` are all refused.
- **(b) Integer overflow still refused:** Verified at `shared_primitives.go:104-107`. `strconv.Atoi` still runs on the all-digit string and returns `strconv.ErrRange` when a part exceeds `math.MaxInt`, returning `(components, false)`.
- **(c) Removed `parsed < 0` check was dead:** Verified. After the non-empty `'0'`..`'9'` loop, Go's `strconv.Atoi` can only succeed with a value in `[0, math.MaxInt]` or fail with `strconv.ErrRange`. A negative `parsed` with `parseError == nil` was unreachable.
- **(d) Every caller gets the stricter answer:** Verified across all three callers and their test suites; none relied on accepting a sign.
- **(e) `docs/product-requirements/core-cli.md` matches the code:** Verified at `core-cli.md:571-574`. The rule text ("three parts of ASCII digits only, no sign, no leading zero, no `v` prefix, no pre-release or build suffix") matches `ParseSemanticVersion` and `CompareSemanticVersions`. Only the REQ-813 Known gap line was deleted. Six other Known gap lines remain (lines 189, 221, 516, 589, 627, 794 for REQ-809 to REQ-812, REQ-814, REQ-815), so `docs/product-requirements/areas.md` stays `not covered`.

### Anti-Bloat Count
- New helpers added: 0
- New options or flags added: 0
- Extra files touched beyond `write_set`: 0 (3 files changed, exact match to `write_set`)
- Decorative or unnamed tests added: 0 (only the 4 named rows added to the existing `rejected` slice)
- **Total bloat:** 0

### Findings

**Important:**
- None.

**Minor:**
- **F1** (`skills/do-work/tools/do-work-cli/internal/knowledgecommands/interview_commands.go:813-814,1527-1534`) — `migrateInterviewSession` calls its local `semverMajor` helper (`strconv.Atoi(parts[0])`) before calling `sharedprimitives.CompareSemanticVersions`. When majors differ (for example `+1.0.0` to `2.0.0` or `-1.0.0` to `0.0.0`), the cross-major branch skips `CompareSemanticVersions`, so a signed major part still passes `semverMajor`. This is pre-existing code in the `knowledge-base` area outside REQ-813's `core-cli` scope. — `impact-negligible` → report only

**Nit:**
- **F2** (`skills/do-work/tools/do-work-cli/internal/sharedprimitives/shared_primitives_test.go:98`) — `TestParseSemanticVersionAcceptsBareThreePartVersionsOnly` covers the four required signed rows but has no overflow row (such as `"99999999999999999999.0.0"`) pinning the `strconv.Atoi` range check. Omitting it follows D-04 (no extra rows beyond the REQ), so zero score impact. — `impact-negligible` → report only

### Requirements Checklist
- [x] Each of the three parts is one or more ASCII digits, no leading zero on a multi-digit part, and `+` or `-` is refused anywhere (`shared_primitives.go:87-111`) — delivered
- [x] `TestParseSemanticVersionAcceptsBareThreePartVersionsOnly` refuses `+1.0.0`, `+01.0.0`, `-0.0.0`, and `1.+0.0` (`shared_primitives_test.go:98`) — delivered
- [x] REQ-813 Known gap line removed under `### Versions compare strictly` in `docs/product-requirements/core-cli.md`, and `areas.md` kept `not covered` while other Known gap lines remain — delivered
- [x] Matches UR-219 (core CLI fixes from the core-cli baseline) owner ruling to fix the code, with RED `60ee3ac4` before GREEN `0b552300` — delivered

### Acceptance Testing
**Result: Pass** (Implementation and Integration stages exercised)
- Ran `bash do-work/runs/work-2026-12-05-103058/REQ-813-probe.sh`: `REQ-813 probe: 3 tests passed` (exit 0).
- Ran `gofmt -l ./internal/sharedprimitives/` and `go vet ./internal/sharedprimitives/...`: clean (exit 0).
- Ran `go test -count=1` from `skills/do-work/tools/do-work-cli`:
  - `./internal/sharedprimitives/...` — ok (0.155s)
  - `./internal/publication/...` — ok (35.966s)
  - `./internal/knowledgecommands/...` — ok (13.183s)
  - `./internal/finalization/...` — ok (85.929s)
  - `./internal/lifecycleadvance/...` — ok (70.189s)

### Suggested Additional Testing
- Edge case (optional): add an integer-overflow row (e.g., `"99999999999999999999.0.0"`) to `TestParseSemanticVersionAcceptsBareThreePartVersionsOnly` if `shared_primitives_test.go` is next edited.

### Scores (on the record — not the headline)

**Overall: 100%**

| Dimension | Score | Notes |
|-----------|-------|-------|
| Requirements | 100% | All 3 REQ items and UR-219 intent met; RED before GREEN verified |
| Code Quality | 100% | Minimal 5-line ASCII byte loop, dead check removed, doc synced, vet/fmt clean |
| Test Adequacy | 100% | Exact 4 named rows added; probe and all 5 caller/downstream packages pass |
| Scope | 100% | Exact 3-file `write_set`; anti-bloat count 0; D-01..D-05 honored |
| Risk | None | Strict refusal narrows invalid inputs only; callers unaffected |
| Acceptance | Pass | Implementation and Integration verified via probe and `go test` |

### Follow-ups created
- None (2 findings report only)

---

## Review

**Overall: 100%** | 2026-12-05T10:41:00Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 100% |
| Test Adequacy | 100% |
| Scope | 100% |
| Risk | None |
| Acceptance | Pass |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
- None

**Minor findings:**
- F1 (`skills/do-work/tools/do-work-cli/internal/knowledgecommands/interview_commands.go:813-814,1527-1534`): pre-existing `semverMajor` calls `strconv.Atoi(parts[0])` directly, so cross-major pairs in `migrateInterviewSession` bypass `CompareSemanticVersions` and still accept a signed major part (outside REQ-813 `core-cli` scope) — impact-negligible → report only
- F2 (`skills/do-work/tools/do-work-cli/internal/sharedprimitives/shared_primitives_test.go:98`, Nit): no integer-overflow test row in `TestParseSemanticVersionAcceptsBareThreePartVersionsOnly` (D-04 intentionally scoped to the four signed rows) — impact-negligible → report only

**Acceptance:** Pass — Implementation and Integration verified (`REQ-813-probe.sh` and `go test -count=1` pass across `sharedprimitives`, `publication`, `knowledgecommands`, `finalization`, and `lifecycleadvance`; `gofmt`/`go vet` clean).
**Restatement sweep:** nothing redefined
**Suggested testing:** 1 item
**Follow-ups created:** None (2 findings report only)

*Reviewed by review-work action*
