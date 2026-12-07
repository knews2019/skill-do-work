## Review: REQ-851

**Approve** — Retired `--fan-out`, `--active-ceiling`, `FAN-OUT-LIMIT`, and capacity/dispatch-bound output are cleanly removed with zero reproducible blockers; queue-mode `advance` claims at most one request per pass while preserving serial selection, saved-scope replay, continuous admission, checkout ownership, repair priority, collision holds, and per-request worktree commands.
Route C | `4c7f0c37e40e7f1c53aa95a4ee06c77609b1c662` (base `ef52adf19a55a0ae1c39a67eb2e25b61bf8fd546`, RED `64e6706a5752c08843b2058171dd38be1b4b4264`)

### What's built
- `do-work-cli next` and queue-mode `do-work-cli advance` now reject `--fan-out` and `--active-ceiling` (spaced, `=`, and bare forms) with exit `2`, typed usage findings (`NEXT-USAGE` / `ADVANCE-USAGE`) naming the exact unrecognized token, and zero queue or Git writes.
- Queue-mode `advance` commits at most one claim per pass, removes `QueueAdvanceCapacity` / `capacity`, `DispatchBound` / `dispatch_bound`, `bound=` text output, `QUEUE-CAPACITY-PAUSED`, and synthetic `FAN-OUT-LIMIT` exclusions, while keeping saved `--run-member` continuations, `--continuous` admission, `QUEUE-UNFINISHED-CLAIMS-FIRST` for fresh untargeted `--wave`/`--simple`, symlink-equivalent ownership, repair precedence, archive-collision/cycle holds, partial-progress reporting, and all `worktree` commands intact.
- No reproducible blockers. Two Minor and three Nit findings are report-only (`impact-negligible`), including one integrator note to avoid copying the hand-back's inaccurate proposed lesson verbatim.

### Decisions / risks for you
- **Integrator lesson note (non-blocking):** `REQ-851-handback.md` D-01 and its proposed lesson claim plain `advance` previously discovered lower-ranked archive collisions via `FAN-OUT-LIMIT` exclusions and now relies on `serialRemainder` from `KeepFirstSelection`. In reality, `dependencygraph.BuildGraph` (`internal/dependencygraph/dependency_graph.go:61-65`) marks every queue+archive duplicate `IsAmbiguous: true`, and `evaluateCandidate` (`internal/nextselection/next_selection.go:282-289`) always excludes it as `DEPENDENCY-AMBIGUOUS` in untargeted passes, so it never enters `Selected` or `serialRemainder`. Do not record the inaccurate proposed lesson in `lessons-do-work-cli.md`.

### Findings

**Reproducible blockers:** None.

**Important:** None.

**Minor:**
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands.go:60-66,540,563-568` and `skills/do-work/tools/do-work-cli/internal/nextselection/next_selection.go:93-101`: `KeepFirstSelection`'s `serialRemainder` return and `freezeQueueMembers`'s `serialRemainder` loop are unreachable for archive collisions. `KeepFirstSelection` runs only when `!options.fixedScope` (`explicit == false`), where `DependenciesBinding(false)` is always `true` (`internal/requestmodel/request_model.go:97-99`) and any queue+archive duplicate has `len(RequestsByID[id]) > 1` → `node.IsAmbiguous == true` (`internal/dependencygraph/dependency_graph.go:61-65`), so it always lands in `selection.Excluded` (`DEPENDENCY-AMBIGUOUS`), never in `Selected`/`serialRemainder`. Behavior is correct and `TestPlainAdvanceHoldsLowerRankedArchiveCollisionBeforeClaim` still proves lower-ranked collision holds work without `FAN-OUT-LIMIT`, but the dead branch and exported helper add minor unnecessary surface (and D-01 / proposed lesson misstate the mechanism) — `impact-negligible` → report only
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/advance_commands.go:43-69`: replaying a pre-0.342.0 explicit-REQ continuation whose leading REQ is already in `working/` or `archive/` (for example `advance REQ-001 REQ-003 --active-ceiling 2 --run-member REQ-001 --run-member REQ-003`) fails `parseQueueAdvanceOptions`, falls through to per-REQ `executeAdvanceEvidenceGates` / `executeAdvanceFinalization`, and rejects with exit `1` (`ADVANCE-GATE-USAGE` naming `"REQ-003"` or `"--active-ceiling"`, zero writes) instead of exit `2` `ADVANCE-USAGE`. This matches existing routing for pre-0.335.3 `--dispatch-bound` / `--frozen-member` continuations and stays fail-closed without mutating state — `impact-negligible` → report only

**Nit:**
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands.go:314`: `sameQueueWriter` comment retains residual ceiling phrasing (`"frees a slot it still holds"`) — `impact-negligible` → report only
- `skills/do-work/actions/session-handoff.md:86` *(UR-234 sweep, carried from REQ-850)*: step numbering jumps from `### Step 4:` to `### Step 6:` after Step 5 removal; no live reference depends on the number — `impact-negligible` → report only
- `skills/do-work/docs/work-guide.md:78` *(UR-234 sweep)*: mentions `"normal run selectors and dispatch flags"` where only selector/scope flags (`--wave`, `--continuous`, `--skip-impact-negligible`) remain — `impact-negligible` → report only

### Requirements Checklist
- [x] Delete `--fan-out` parsing, `FanOutLimit`, `FAN-OUT-LIMIT`, and `--fan-out` verification argv from `internal/nextselection/` — delivered (`next_commands.go`, `next_selection.go`, `next_types.go`)
- [x] `do-work-cli next --fan-out ...` rejected as unknown option (`NEXT-USAGE`, exit `2`, exact token, no writes) — delivered
- [x] Delete `--active-ceiling`, `activeCeiling`, `QueueAdvanceCapacity` / `Capacity`, `DispatchBound`, `QUEUE-CAPACITY-PAUSED`, and capacity/bound rendering from `internal/lifecycleadvance/` and `internal/resultmodel/` — delivered (`queue_commands.go`, `result_model.go`)
- [x] Queue-mode `advance --fan-out ...` and `advance --run-member REQ-001 --active-ceiling ...` rejected as unknown options (`ADVANCE-USAGE`, exit `2`, exact token, no writes) — delivered
- [x] Queue-mode `advance` claims at most one request per pass while preserving saved `--run-member` continuations and `--continuous` admission — delivered (`queue_commands.go:174-242, 65-72, 572-591`)
- [x] Keep `QUEUE-UNFINISHED-CLAIMS-FIRST` for fresh untargeted `--wave`/`--simple` with own unfinished claims; bypass for plain serial, explicit `REQ`/`UR`, `--continuous`, saved members, foreign claims, and merged heavy holds — delivered (`queue_commands.go:286-388`)
- [x] Keep `do-work-cli worktree new|status|merge|cleanup`, targeted `REQ`/`UR`, `--wave`, `--simple`, `--continuous`, `--skip-impact-negligible`, `recover`, repair priority, and archive-collision/cycle holds intact — delivered
- [x] Update/delete fan-out/ceiling tests and replace with focused rejection + serial tests; no switch to bring parallel modes back — delivered

### Detailed Audit Notes

**Entry paths (`next`, queue `advance`, per-REQ `advance`):**
- `cmd/do-work-cli/main.go` routes `next` → `nextselection.handleNext` (parses before discovery via `parseNextOptions` → `validateTargetTokens`) and `advance` → `lifecycleadvance.handleAdvance` (`--checkpoint` → valid saved-member queue parse → leading non-queue `REQ-NNN` per-REQ classifier/gates/finalization → `handleQueueAdvance`).
- Queue-mode `advance` parses `--continuous` and `--run-member` in `parseQueueAdvanceOptions` and delegates the rest to `nextselection.ParseOptions`. Any retired flag falls into `validateTargetTokens` and returns `unrecognized argument "<token>"; expected REQ-NNN or UR-NNN` with exit `2` before repository discovery or any write.

**RED-before-GREEN verification at exact commits:**
- RED commit `64e6706a5752c08843b2058171dd38be1b4b4264` sits directly on base `ef52adf19a55a0ae1c39a67eb2e25b61bf8fd546` and touches only `internal/lifecycleadvance/queue_commands_test.go` (`+52` lines: `TestQueueCommandsRejectRetiredOptions` + `fmt` import).
- `git diff 64e6706a..4c7f0c37 -- .../queue_commands_test.go` confirms `TestQueueCommandsRejectRetiredOptions` is **byte-for-byte identical** between RED and GREEN.
- Builder logs (`red-initial.log` before adding the existing `; expected REQ-NNN or UR-NNN` suffix, and `red.log` at `2026-12-07 23:40:16 +0200` matching `64e6706a`'s commit timestamp) both prove all three subtests failed on base code because the CLI exited `0` (`outcome: "success"`). `green.log` and independent re-execution confirm all three pass on tip `4c7f0c37`.

**Consumer audit & deleted vs retained tests:**
- **Consumer sweep (`skills/do-work/tools/do-work-cli/`):** Zero remaining references to `FanOutLimit`, `FAN-OUT-LIMIT`, `QueueAdvanceCapacity`, `DispatchBound`, `dispatch_bound`, `QUEUE-CAPACITY-PAUSED`, `queueCapacity`, `activeCeiling`, `claimBound`, `claimableMemberRemains`, `copySelectionEvidenceToExclusion`, or `queueActiveCeilingOption` outside historical lesson bullets in `lessons-do-work-cli.md`. The only hits for `--fan-out` and `--active-ceiling` are the three rejection rows in `queue_commands_test.go:22-24`.
- **Deleted tests (5, all fan-out/ceiling-only):**
  - `next_selection_test.go`: `TestTargetedURReplayObservesFrozenReadyWorkBeforeApplyingSavedFanOut` (frozen replay without ceiling remains covered by `TestAdvanceQueueTargetLedgerProjectsBeforeClaiming`).
  - `run_scope_capacity_test.go`: `TestFanOutCeilingCountsUnfinishedClaimsAcrossReplays`, `TestOverCapacityClaimsDrainWithoutNewClaims`, `TestBlockedMemberIsReportedAtFullCeiling` (blocked-member reporting without a ceiling remains covered by `TestRunWithOnlyBlockedMembersLeftIsDone` and `TestAdvanceQueueContinuationSkipsUnavailableMemberAndClaimsReadySibling`).
  - `queue_commands_test.go`: `TestAdvanceQueueReportsCommittedPartialClaimBeforeDirtyRefusal` (retired two-claim partial failure; serial partial-result `OutcomeFindings` + `Partial: true` + `["selection", "claim"]` is pinned in `TestAdvanceQueueContinuationSkipsUnavailableMemberAndClaimsReadySibling`).
- **Added / strengthened tests:** `TestQueueCommandsRejectRetiredOptions` (exact 3 RED-GREEN cases + immutability checks), `TestPlainAdvanceHoldsLowerRankedArchiveCollisionBeforeClaim`, `+2` `--skip-impact-negligible` subtests in `TestAdvanceQueueModeClaimsDefaultAndExplicitTargets`, both `--wave 0` and `--simple` refusals + `UR`/`REQ` bypasses in `TestFreshUntargetedScopeRefusesOverOwnedClaims`, saved-member replay + owned-only `QUEUE-MEMBERS-IN-FLIGHT` in `TestQueueOwnershipIgnoresForeignAndHeldClaims`, and single-record estimate pinning in `TestPlainSerialAdvanceContinuesBesideUnfinishedClaim`. All retained ordering, probe, wave, simple, skip-impact, UR closure, repair priority, symlink ownership, malformed-member, older-release continuation, wait/done, recovery, and worktree tests remain covered.

**Anti-bloat count:**
- **REQ-851 (`ef52adf1..4c7f0c37`, 12 files):** `+318 / -589` (**net `-271` lines**) — Production Go (5 files): `+85 / -198` (net `-113`); Test Go (6 files): `+232 / -390` (net `-158`); `lessons-do-work-cli.md`: `+1 / -1` (`0`).
- **REQ-850 (`ec1b3491..761b8b8b`, 51 files / 52 paths `-M0`):** `+129 / -597` (**net `-468` lines**).
- **Combined UR-234 (REQ-850 + REQ-851):** `+447 / -1186` (**net `-739` lines**), with zero opt-in switches or compatibility shims.

**Final UR-234 restatement sweep (archived REQ-850 + REQ-851):**
- Swept all live files under `skills/`, `docs/product-requirements/`, `_dev/`, and `CLAUDE.md` (excluding archives, changelogs, `docs/kb/`, `docs/report-gallery/`, `docs/run-prompts/`, `docs/decisions/`, `_dev/experiments/`, `_dev/reports/`, `ai-reports/`, `testdata/`, and historical lesson entries) for `--fan-out`, `--coordinate`, `--active-ceiling`, `fan-out-reference`, `coordinated-runs`, `FAN-OUT-LIMIT`, `QUEUE-CAPACITY-PAUSED`, `QueueAdvanceCapacity`, `dispatch_bound`, `DispatchBound`, `auto-wave`, `delegated integration`, `wave-end`, and `bound=`.
- Zero stale live instruction, schema, or code consumers remain. `work-selection-reference.md`, `work-finalization-reference.md`, `work.md`, `work-reference.md`, `worktree-isolation-reference.md`, `session-handoff.md`, `run-simple-reqs.md`, `SKILL.md`, `work-guide.md`, `docs/product-requirements/work-pipeline.md`, `prime-do-work-cli.md`, and `lessons-do-work-cli.md` live routing sections all agree on the serial single-claim contract. (Remaining hits are only the 3 CLI rejection test rows, generic non-CLI "fan-out" sub-agent pattern wording in `crew-members/background-agents.md` / `deep-explore.md`, historical REQ-073 citation fixtures in `queue-kanban`, and the active run's transient `do-work/RESTART-PROMPT.md`.)

### Acceptance Testing

**Result: Pass** (stages exercised: Implementation + local CLI acceptance)
- Ran focused Go suites in builder checkout (`/Users/t2/.t3/worktrees/skill-do-work2/t3-a8b0eaf2-149cf926ba9a495c`) with explicit `staff`-group physical `TMPDIR` (`/private/tmp/do-work-coordinated-20261207/review-REQ-851/tmp`) and external logs:
  - `go test -count=1 ./internal/nextselection ./internal/lifecycleadvance ./internal/resultmodel` → **PASS** (`nextselection` 2.557s, `lifecycleadvance` 45.527s, `resultmodel` 0.711s).
  - `DO_WORK_HEAVY_TESTS=1 go test -count=1 -run '^TestNextCommand' ./internal/nextselection` → **PASS** (0.910s).
  - `go test -count=1 -run 'Worktree' ./internal/cleanup` → **PASS** (9.346s; unchanged worktree commands verified).
  - `go vet ./internal/nextselection ./internal/lifecycleadvance ./internal/resultmodel` → **PASS** (0 bytes).
  - `gofmt -l` on all 11 changed Go files → **PASS** (0 unformatted).
- Built temporary binary into external scratch dir and ran hands-on CLI checks against a disposable Git repo (cleaned up afterward):
  - Verified exit `2`, typed usage code, exact unrecognized token, and zero HEAD/index/tree mutation for `next --fan-out 2`, `next --fan-out=2`, `next --fan-out`, `advance --fan-out 2`, `advance --fan-out=2`, `advance --run-member REQ-001 --active-ceiling 2`, `advance --run-member REQ-001 --active-ceiling=2`, `advance --active-ceiling 2`, and queued `advance REQ-001 --fan-out 2`.
  - Verified plain `next` returns only `REQ-001` (`est: 15`, no `FAN-OUT-LIMIT`), plain `advance` holds lower-ranked `REQ-002` (`QUEUE-ARCHIVE-COLLISION-HELD`) and claims only `REQ-001` (`REQ-003` left pending) with no `capacity` or `dispatch_bound` keys, and `--format text advance --wave 0` over owned `REQ-001` prints `QUEUE-UNFINISHED-CLAIMS-FIRST` and `queue advance: members=0 claimed=0 partial=false` with no `bound=` or `capacity:` lines.
  - Verified working-REQ entry paths (`advance REQ-001 --active-ceiling 2 --run-member REQ-001`, `advance REQ-001 REQ-003 --active-ceiling 2 ...`, `advance REQ-001 --fan-out 2`) refuse with exit `1` (`ADVANCE-GATE-USAGE`) and leave `working/REQ-001` and `queue/REQ-003` untouched.
- Confirmed builder checkout remained clean at `4c7f0c37e40e7f1c53aa95a4ee06c77609b1c662` with zero ROOT or builder modifications.

### Suggested Additional Testing
- **Integration (unassessed):** Run full post-merge `bash _dev/tests/maintainer-verify.sh` and any selected heavy lanes (including `do-work-cli-integrations`) on the merged ROOT commit — integrator-owned.
- **Deployment / live acceptance (unassessed):** After release/install (`0.342.0`), verify the live continuation cutover (`do-work-cli --format json advance --continuous --run-member ...` without `--active-ceiling`) completes cleanly in ROOT.

### Scores (on the record — not the headline)

**Overall: 97%**

| Dimension | Score | Notes |
|-----------|-------|-------|
| Requirements | 100% | All 4 requirement groups, 6 scope criteria, and 5 RED-GREEN checks delivered |
| Code Quality | 93% | Clean net deletion (`-113` prod Go), `vet`/`gofmt` clean; minor unreachable `serialRemainder` branch and residual comment |
| Test Adequacy | 95% | Exact byte-identical RED-before-GREEN commit; strong serial/ownership/collision/worktree coverage (`=`/bare forms tested hands-on) |
| Scope | 100% | Exact 12/12 files match `## Scope` and `write_set`; zero drift |
| Risk | None | All consumers audited; no data-integrity or regression risk |
| Acceptance | Pass | Implementation + local CLI acceptance verified; Integration/Deployment integrator-owned |

### Follow-ups created
None (5 findings report only)

---

### Proposed `## Review` Append Block

```markdown
## Review

**Overall: 97%** | 2026-12-07T21:52:46Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 93% |
| Test Adequacy | 95% |
| Scope | 100% |
| Risk | None |
| Acceptance | Pass |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
None

**Minor findings:**
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands.go:60-66,540,563-568` & `internal/nextselection/next_selection.go:93-101`: `KeepFirstSelection`'s `serialRemainder` path is unreachable for archive collisions (untargeted queue+archive duplicates always enter `selection.Excluded` as `DEPENDENCY-AMBIGUOUS`, never `Selected`/`serialRemainder`); D-01 and the hand-back's proposed lesson misstate that mechanism — `impact-negligible` → report only
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/advance_commands.go:43-69`: replaying a retired explicit-REQ continuation whose leading REQ is already in `working/` or `archive/` falls through to per-REQ `ADVANCE-GATE-USAGE` / `ADVANCE-FINALIZATION-USAGE` (exit 1, zero writes) rather than queue-mode `ADVANCE-USAGE` (exit 2), matching pre-existing routing for older retired continuation flags — `impact-negligible` → report only
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands.go:314`: residual ceiling wording (`"frees a slot it still holds"`) in `sameQueueWriter` comment (Nit) — `impact-negligible` → report only
- `skills/do-work/actions/session-handoff.md:86` (UR-234 sweep): heading jumps from Step 4 to Step 6 after Step 5 deletion (Nit) — `impact-negligible` → report only
- `skills/do-work/docs/work-guide.md:78` (UR-234 sweep): residual `"dispatch flags"` wording (Nit) — `impact-negligible` → report only

**Acceptance:** Pass — Implementation and local CLI acceptance verified on builder tip `4c7f0c37e40e7f1c53aa95a4ee06c77609b1c662` (focused Go suites, heavy `TestNextCommand*`, unchanged `cleanup` Worktree tests, `vet`, `gofmt`, hands-on CLI checks, and exact RED-before-GREEN at `64e6706a`); Integration and Deployment remain integrator-owned.
**Restatement sweep:** redefined CLI selection/queue-advance grammar, serial single-claim semantics, `QueueAdvanceResult` JSON/text schema, and `next` synthetic exclusions across UR-234 (REQ-850 + REQ-851); zero stale live consumers found (only residual nits recorded above).
**Suggested testing:** 2 items
**Follow-ups created:** None (5 findings report only)

*Reviewed by review-work action*
```
