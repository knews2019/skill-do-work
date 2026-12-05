## Review: REQ-809 (frontmatter reader refuses folded block values)

**Approve** — `ParseDocument` refuses unquoted leading `>` values with field and line, zero bloat, tests pass.
Route A | `da9bd290..17dd008b`

### Checks
1. **Entry-path sweep:** All 11 non-test `ParseDocument` callers refuse `>`: `repository_model.go:570,599,618` (`DamagedRecords`/`ParseFailure` -> `next_selection.go:179`, `advance_commands.go:52`, `doctor_scan.go:447`, `retire_plan.go:142`, `baseline_areas.go:88`), `commands.go:113` (`frontmatter get`, exit 2), `request_writers.go:243` (`frontmatter set`/`req append-section`), `inventory.go:303`, `cleanup_git.go:102,128`, `doctor_timestamps.go:170`, `finalization/*`, `publication/*`, `state_apply.go`, `toolboxcommands/{periodic_check,report_gallery}.go`. Separate parsers (out of `core-cli` scope): `queue-kanban/frontmatter.go:82` uses `yaml.v3` (folds valid `>` blocks), though its salvage fallback `lenientFrontmatterFields:127` still reads `>` silently; `bkb_scan.go:308` (BKB wiki) still reads `>` as `>`.
2. **Quoted/mid-string `>`:** Live `frontmatter get /dev/stdin` decodes `title: '>'`, `other: ">"`, `mid: 'a > b'`, `note: a>b` as `>`, `>`, `a > b`, `a>b`.
3. **Writers:** `encodeScalar`/`isPlainScalar` (`request_model.go:676-719`, REQ-808 quoting at `b21dae95`) single-quotes single-line `>` and literal-blocks multiline values, so all `SetScalar`/`SetList` writers round-trip. Non-REQ CLI writers (`checkpoint_commands.go:141`, `interview_commands.go:434,461`, `capture_files_example.go:73`) never emit unquoted `>`.
4. **D-02 widening:** `git grep -nE "^[a-z_]+: *>" -- do-work/ skills/` -> 0 matches (`[A-Za-z0-9_-]+` also 0).
5. **Anti-bloat:** 0 (0 helpers/options/extra files/decorative tests; 3 declared files, +32/-3; `core-cli.md` updated, `areas.md` stays `not covered` with 5 gaps left).
6. **Claimed test:** `TestParseDocumentRefusesFoldedBlockScalar` (`request_model_test.go:174`) PASSES; `requestmodel`, `repositorymodel`, `corehelpers` suites PASS.

## Review

**Overall: 97%** | 2026-12-05T11:02:01Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 95% |
| Test Adequacy | 95% |
| Scope | 100% |
| Risk | None |
| Acceptance | Pass |

**Important findings:** None
**Minor findings:**
- `request_model.go:548-550` (`decodeIndentedBlock`): nested map scalars bypass the leading-`>` refusal — `impact-negligible` → report only
- `request_model_test.go:174`: test pins folded headers and `|` control, not quoted `'>'`/`">"` or mid-string `a>b` — `impact-negligible` → report only
**Acceptance:** Pass — Implementation and Integration verified (`go test` green; live `frontmatter get` exits 2 on `title: >` and decodes quoted/mid-string `>`).
**Restatement sweep:** redefined folded-block `key: >` parsing in `core-cli.md` (no stale restatements in `docs/` or `skills/`).
**Suggested testing:** 0 items
**Follow-ups created:** None (2 findings report only)

*Reviewed by review-work action*
