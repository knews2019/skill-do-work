## Review: REQ-810 (`now` JSON carries the instant)

**Approve**. `do-work-cli --format json now` now returns the instant in a top-level `utc_instant` string. The text form is byte-for-byte unchanged, and no other command's JSON changed.
Route B | merge `dbeb0793` (RED `c8d762f6`, GREEN `51843cd9`)

### What's built
- `handleNow` takes one clock reading. It puts the instant in `UTCInstant` and the same instant plus one newline in `ExactTextOutput` (`skills/do-work/tools/do-work-cli/internal/corehelpers/commands.go:74-76`).
- `CommandResult` gains `UTCInstant string \`json:"utc_instant,omitempty"\`` (`skills/do-work/tools/do-work-cli/internal/resultmodel/result_model.go:792`).
- Two runtime tests and the product rule update. Nothing is missing.

### Decisions / risks for you
- None. The builder's decisions D-01 (top-level `utc_instant` string), D-02 (replay one observed result so a second boundary cannot break the test) and D-03 (remove only this Known gap) match the diff.

### Checks asked for by the coordinator

**C1. Entry-path sweep.** Every path into `handleNow` or into `now` output:
- Go dispatch: `Handlers()` registers `CommandNow: handleNow` (`commands.go:66`). It is the only caller. `commandruntime.Run` renders it. The default format is text (`command_runtime.go:117`), so a bare `do-work-cli now` still prints text.
- Shell launcher `skills/do-work/tools/do-work-cli.sh`: ran `--format text now` (bytes `2026-12-05T11:09:33Z\n`) and `--format json now` (`utc_instant` present). Both work. The launcher caches its binary in GOCACHE, outside the repository.
- Action prose: `skills/do-work/actions/work-reference.md:71` (the Timestamp rule) uses `--format text now`. Unchanged output, so it still works.
- Board remedy text: `skills/do-work-board/tools/queue-kanban/verify.go:818` names `do-work-cli.sh --format text now`, and `timestamp_test.go:198` pins that string. Unaffected.
- Board's own `now` (`skills/do-work-board/tools/queue-kanban/timestamp.go`): a separate module with its own `formatCanonicalTimestamp`. It does not call `do-work-cli`. Unaffected.
- `finalization_auto_manifest.go:174` takes its own `time.Now()` reading for `completed_at`. It does not call `handleNow`. Unaffected. `frontmatter set --at now` uses `requestmodel` (`request_model.go:433`), also separate.
- Scripts: no script under `skills/`, `_dev/` or `suite/` runs `now --format json`. No caller parsed the old empty JSON.

**C2. (a) Same clock reading.** Confirmed by code: `instant` is formatted once, and `output := instant + "\n"`. Hands-on: the built binary printed `"utc_instant": "2026-12-05T11:09:23Z"` in JSON and `2026-12-05T11:09:23Z\n` in text.

**C3. (b) No other command's JSON changed.** The field is `omitempty`, and only `handleNow` sets it. `--format json version` and `--format json doctor` carry no `utc_instant` (checked with the built binary). No golden or JSON-shape file lists `CommandResult` fields. `go test -count=1 ./...` in the module: exit 0, 34 packages ok, 1 package with no test files. `go vet` of `corehelpers` and `resultmodel`: clean.

**C4. (c) Arguments still exit 2 with `HELPER-USAGE`.** `now extra` exits 2 in both formats. The JSON finding is `HELPER-USAGE` and has no `utc_instant`. `TestNowRejectsArguments` pins it.

**C5. (d) Documented readers of `now`.** Same list as C1. Every documented reader uses the text form, which is unchanged.

**C6. (e) REQ-811 overlap (audit-archive-timestamps report-only exits nonzero).** HEAD has no conflict markers in the four files. REQ-810's hunk in `commands.go` is lines 74-76, inside `handleNow` only. REQ-811's branch changes `runTimestampCommand` near line 710. `git merge-tree --write-tree HEAD <REQ-811 branch>` exits 0, so REQ-811 merges cleanly on top, including `core-cli.md`.

**C7. Anti-bloat count: 0.** No new helper (the test reuses `hasFinding` from `inventory_test.go:628`), no new option, no new file. The two tests are the two the REQ named.

**C8. TDD.** I rebuilt the RED commit `c8d762f6` from `git archive` in the scratchpad. `TestNowRendersSameUTCInstantInTextAndJSON` failed with `outcome "success" and utc_instant ""`. That is the defect and nothing else. `TestNowRejectsArguments` passed at RED, as expected for a lock-in test. The parity test is not racy: it captures the result from the JSON run and replays that same result in text mode, so a second boundary between two calls cannot occur. `Handlers()` returns a new map each call, so the test's handler swap does not leak into other tests.

### Findings

**Important:** None.

**Minor:** None.

**Nit:**
- F1. `skills/do-work/tools/do-work-cli/internal/corehelpers/commands_test.go:30-67`: the parity test wraps the handler map and replays the result through a second runtime run. Calling `handleNow` once and rendering it with `resultmodel.RenderResult` in both formats would prove the same thing in fewer lines. The current form does also exercise the runtime, so this is style only — impact-negligible → report only

### Requirements Checklist
- [x] `--format json now` carries the instant (`YYYY-MM-DDTHH:MM:SSZ`, UTC, whole seconds) in one stable, named place — delivered (top-level `utc_instant`)
- [x] Smallest change that keeps one result for text and JSON — delivered (one field, one result, both renderings)
- [x] `--format text now` byte-for-byte the same — delivered (checked with `od -c`)
- [x] Lock-in test: both formats, JSON value equals parsed text value, argument fails with `HELPER-USAGE` — delivered
- [x] Known gap line in `docs/product-requirements/core-cli.md` updated — delivered (removed, Proof names both tests)
- [x] `areas.md` row set to `covered` only when no Known gap remains — correctly untouched (6 Known gap lines remain)

### Acceptance Testing

**Result: Pass** (implementation and integration stages)
- Built `cmd/do-work-cli` from HEAD into the scratchpad and ran `now` in text and JSON, with and without an argument. All outputs match the rule.
- Ran `now` through `skills/do-work/tools/do-work-cli.sh` in both formats. Both work.
- Full module `go test -count=1 ./...`: exit 0.
- RED reproduced at `c8d762f6`.

### Suggested Additional Testing
- Deployment: unassessed. After the next release, run `do-work-cli --format json now` from a consumer install and confirm `utc_instant` is present.

### Scores (on the record — not the headline)

**Overall: 98%**

| Dimension | Score | Notes |
|-----------|-------|-------|
| Requirements | 100% | All six requirement lines delivered |
| Code Quality | 100% | Three-line change, one clock reading |
| Test Adequacy | 95% | Meaningful RED, race-free; test wiring slightly heavier than needed |
| Scope | 100% | Touched files equal the declared write set |
| Risk | None | Optional field, only `now` sets it |
| Acceptance | Pass | Text and JSON checked by hand and by tests |

### Follow-ups created
- None (1 findings report only)

## Review

**Overall: 98%** | 2026-12-05T11:11:10Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 100% |
| Test Adequacy | 95% |
| Scope | 100% |
| Risk | None |
| Acceptance | Pass |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
- None

**Minor findings:** None. Nit: `corehelpers/commands_test.go:30-67` parity test wraps the handler map and replays through the runtime, where one `handleNow` call rendered twice would prove the same thing — impact-negligible → report only
**Acceptance:** Pass — implementation and integration stages: built binary and launcher print the same instant in text (`instant\n`) and JSON (`utc_instant`), `now extra` exits 2 with `HELPER-USAGE`, full module `go test ./...` exit 0, RED reproduced at `c8d762f6`
**Restatement sweep:** redefined the JSON shape of `now` (new top-level `utc_instant`); restatements checked: `docs/product-requirements/core-cli.md:186` (updated), `core-cli.md:90` exact-text rule (still agrees), `skills/do-work/actions/work-reference.md:71` and `skills/do-work-board/tools/queue-kanban/verify.go:818` (text form, unchanged); `core-cli.md:816` is the historical owner-answer record and stays
**Suggested testing:** 1 items
**Follow-ups created:** None (1 findings report only)

*Reviewed by review-work action*
