## Review: REQ-850

**Approve** — REQ-850 (deleting `--fan-out` and `--coordinate` from shipped actions, docs, and `_dev/coordinated-runs/`) meets all requirements with zero blockers and one minor report-only numbering finding.
Route C | `274f46df8f75831bd6a17fb3232855da2eb10edd` (pre-merge branch `t3/delete-parallel-doc-instructions`, range `5d7c22adc0d09dd373bf6006382f2bdf75eaf9e9..274f46df8f75831bd6a17fb3232855da2eb10edd`; post-merge verification still pending)

### What's built

- Deleted `_dev/coordinated-runs/` (4 guides and 8 helper scripts) and removed its pointer in `CLAUDE.md`.
- Renamed `skills/do-work/actions/fan-out-reference.md` to `skills/do-work/actions/worktree-isolation-reference.md`, deleted the four parallel-only sections, and kept per-request isolation, claim-anywhere one-releaser rules, hand-back merge, post-merge verification, both cleanup paths, serial run artifacts, and mid-run messages.
- Moved serial late hand-back discovery and live attempt timing rules into `skills/do-work/actions/work-implementation-reference.md` Step 6, trimmed only `--fan-out` and `--coordinate` from `skills/do-work/actions/session-handoff.md`, removed parallel routing and prose across the shipped suite, and updated both documentation contracts (`_dev/tests/shipped-package-reference-contract.sh` and `_dev/tests/instruction-reading-volume.py`).

### Decisions / risks for you

- None blocking. Serial integration still needs to merge `docs/product-requirements/work-pipeline.md` cleanly against current `main`, cut over run helpers from deleted `_dev/coordinated-runs/helpers/` to direct `skills/do-work/tools/do-work-cli.sh`, and run post-merge verification plus the full maintainer gate.

### Findings

**Blockers:**
- None.

**Important:**
- None.

**Minor:**
- `skills/do-work/actions/session-handoff.md:86` — Deleting `Step 5: Decide parallelism, then mirror it into the queue` left `### Step 4: Write and commit do-work/RESTART-PROMPT.md` (line 67) jumping straight to `### Step 6: Announce it` (line 86). No internal or external reference cites `session-handoff.md` Step 6, so nothing breaks, and renumbering to `Step 5` is a one-spot editorial fix — `impact-negligible` → report only.

**Nit:**
- None.

### Requirements Checklist

- [x] Delete `_dev/coordinated-runs/` completely and remove its pointer in `CLAUDE.md` — delivered (12 files deleted, directory absent, `CLAUDE.md:27` updated).
- [x] Replace `skills/do-work/actions/fan-out-reference.md` with a clearly named two-word+ worktree reference (`skills/do-work/actions/worktree-isolation-reference.md`) — delivered (`fan-out-reference.md` absent, all 19 retained headings verified).
- [x] Delete the four parallel-only sections (`Fan-Out Dispatch`, `Delegated integration — the coordinator shape`, `Landed hand-back and dispatch timing`, `Restatement sweep and wave-end set-aside`) — delivered.
- [x] Preserve serial restart and timing rules at `skills/do-work/actions/work-implementation-reference.md` Step 6 (lines 25–35) — delivered. Verified both paths:
  - **Late discovery (line 27):** reconciles active AI-Evaluation-Loop attempt first (line 25), checks exact manifest-listed hand-back path, stamps `builder_handback_at` only if absent (preserving existing `dispatch_at` and `builder_handback_at`), goes straight to **Hand-back merge** even if manifest says `working`, runs 0 dispatches, and records 0 builder-work timing events even if the prior session stopped before recording.
  - **Live dispatch and return (line 35):** holds accepted dispatch instant T2 and writes it to the manifest row when present; stamps `dispatch_at` only if absent (keeping first attempt T1); rejected dispatch adds no stamp; fresh return stamps `builder_handback_at` if absent and appends one `record-timing-event --category builder-work --operation "builder worktree build" --started-at <accepted dispatch instant>` (T2, never reading `dispatch_at` back) before **Hand-back merge**.
- [x] Keep retained serial workflow (worktree isolation ladder, claim-anywhere one-releaser, full merge/qualification/testing/review/release/cleanup path, run artifacts, mid-run messages) — delivered (`work.md`, `work-selection-reference.md`, `work-implementation-reference.md`, `work-testing-reference.md`, `work-review-reference.md`, `work-finalization-reference.md`, `work-reference.md`, `worktree-isolation-reference.md`).
- [x] Keep `skills/do-work/actions/session-handoff.md` and trim only `--fan-out` and `--coordinate` parts — delivered (REQ-849 survey, classification, WIP commits, queue-encoded state, direct `advance REQ-NNN` claim lines, fixed-scope continuation replay, `--continuous`, and two-section restart prompt stay intact).
- [x] Remove `--fan-out`, `--coordinate`, auto-wave, delegated integration, and `--active-ceiling` across shipped suite, live specs, and comments without removing CLI Go flags owned by REQ-851 (deleting `--fan-out` and `--active-ceiling` from `do-work-cli`) — delivered. Four Go files (`worktree_lifecycle.go`, `activity_correlation.go`, `model.go`, `verify.go`) contain comment-only updates; generic background-agent durability (`code-review`, `deep-explore`, `tidy-repo`, detached work builder) stays intact and byte-aligned across core, knowledge, and toolbox crew-members.
- [x] No switch or option to bring parallel modes back; changelogs, archived `do-work/` records, and `docs/kb/` snapshots untouched — delivered.
- [x] Update maintainer documentation contracts cleanly (`_dev/tests/instruction-reading-volume.py` and `_dev/tests/shipped-package-reference-contract.sh`) — delivered.

### Focused Audits

- **Instruction-reading-volume audit (`_dev/tests/instruction-reading-volume.py:142-155`):** Checked all 21 REQ-850 exempted line numbers (`33, 35, 37, 104, 105, 107, 108, 110, 113, 126, 128, 170, 246, 284, 288, 296, 309, 315, 372, 480, 554`) and all 5 prior-REQ exempted line numbers (`258, 583, 346, 457, 460`, already drifted at base `5d7c22ad` from REQ-843/845/846) against `git show afbc8be3:skills/do-work/actions/work.md`. Every line maps to an intentional removal or pointer/timing edit. Zero lines are masked by `worktree-isolation-reference.md` matching `glob('work*.md')`, and zero exemptions are redundant.
- **Entry-path sweep:** Grepped all four `skills/*/SKILL.md` routers, `skills/*/actions/help.md`, `README.md`, `CLAUDE.md`, and `AGENTS.md` for `fan-out`, `coordinate`, `active-ceiling`, `restart-with-parallel`, `coordinated-runs`, and `drive the queue`. Result: 0 matches.
- **Incoming reference and link sweep:** Verified all 27 live incoming references to `worktree-isolation-reference.md` use the exact package-relative depth (`actions/`, `../../actions/`, `../../do-work/actions/`, `../../../do-work/actions/`) and name surviving headings. Live repo sweep outside changelogs, `docs/kb/`, `do-work/`, historical `_dev/experiments/`, `_dev/reports/`, and Go CLI files owned by REQ-851 (deleting parallel limits from `do-work-cli`) found 0 live references to `--fan-out`, `--coordinate`, `--active-ceiling`, `fan-out-reference.md`, `_dev/coordinated-runs/`, `QUEUE-CAPACITY-PAUSED`, `auto-wave`, delegated integration, `full-gate.lock`, `REQ-NNN-integrate.md`, `REQ-NNN-progress.log`, `run-policy.md`, or wave-end sweep. `skills/do-work/actions/status.md:48` and `skills/do-work/docs/status-guide.md:26` retain accurate C3 wording matching `internal/runstatus/run_status.go:341`. Historical lesson entries in `lessons-do-kanban.md` and `lessons-do-work-cli.md` stay preserved.
- **Scope and hygiene check:** Exact 52/52 match across REQ `write_set`, `## Scope`, and diff paths (counting both sides of the rename). All three P-A-U checkboxes (`[PLAN]`, `[APPLY]`, `[UNIFY]`) are checked. `## Decisions` D-01 through D-03 are documented in both the REQ and hand-back. `git diff --check`, `bash -n`, and `gofmt -l` passed with zero issues. Builder checkout is clean at `274f46df8f75831bd6a17fb3232855da2eb10edd`.
- **Anti-bloat count (`5d7c22ad..274f46df`):**
  - Total diff: **-468 lines net** (+243 / -711 without rename folding; +129 / -597 with `-M`), **-85,029 bytes net** (1,188,996 → 1,103,967 bytes).
  - Shipped `skills/`: **-129 lines net**, **-37,336 bytes net** (1,001,799 → 964,463 bytes).
  - `_dev/coordinated-runs/`: **-344 lines net** (12 files → 0), **-42,821 bytes net**.
  - Other maintainer files (`CLAUDE.md`, `docs/product-requirements/work-pipeline.md`, `_dev/tests/`): **+5 lines net**, **-4,872 bytes net**.

### Acceptance Testing

**Result: Pass (Implementation stage; Integration stage pending serial merge)**
- `bash _dev/tests/shipped-package-reference-contract.sh` in builder checkout: `PASS` (exit 0).
- `uv run python _dev/tests/instruction-reading-volume.py` in builder checkout: `Preservation replay: all original non-checklist procedure lines accounted for.` (exit 0; Simple fix 2336 lines / 294,478 bytes, Review only 1080 lines / 102,809 bytes).
- `go test -count=1 ./internal/cleanup -run 'TestWorktree'` (CLI module): `ok` in 5.4s (exit 0).
- `go test -count=1 . -run 'Test.*(WriteSet|Overlap|ActivityCorrelation|Worktree|DiskSpace)'` (`queue-kanban`): `ok` in 3.8s (exit 0).
- `git diff --check`, `bash -n _dev/tests/shipped-package-reference-contract.sh`, `gofmt -l` on all 4 comment-touched Go files: all clean (exit 0).
- Confirmed `_dev/coordinated-runs/` and `skills/do-work/actions/fan-out-reference.md` do not exist on disk at reviewed tip.

### Suggested Additional Testing

- **Integration (unassessed):** Merge `t3/delete-parallel-doc-instructions` (`274f46df8f75831bd6a17fb3232855da2eb10edd`) into ROOT `main`, verify clean merge of `docs/product-requirements/work-pipeline.md`, re-run `_dev/tests/shipped-package-reference-contract.sh`, `_dev/tests/instruction-reading-volume.py`, and the full canonical maintainer gate against the merged tree using direct `skills/do-work/tools/do-work-cli.sh`.
- **Follow-on check (owned by REQ-851):** After REQ-850 lands, verify REQ-851 (deleting `--fan-out` and `--active-ceiling` from `do-work-cli`) removes the Go CLI flags and updates `lessons-do-work-cli.md:210` (`wave/fan-out bounds`).

### Scores (on the record — not the headline)

**Overall: 98%**

| Dimension | Score | Notes |
|-----------|-------|-------|
| Requirements | 100% | All REQ-850 and UR-234 requirements delivered and verified |
| Code Quality | 96% | Clean subtraction (-468 lines / -85 KB), exact paths, one minor step-numbering gap in `session-handoff.md:86` |
| Test Adequacy | 95% | Both doc contracts and focused Go suites pass; post-merge gate pending integration |
| Scope | 100% | Exact 52/52 path match, decisions documented, zero drift |
| Risk | None | No executable logic changed; serial invariants preserved |
| Acceptance | Pass | Implementation stage verified; Integration stage pending merge |

### Follow-ups created

None (1 finding report only)

---

### Review Append Block (for integrator use after merge)

```markdown
## Review

**Overall: 98%** | 2026-12-07T21:20:24Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 96% |
| Test Adequacy | 95% |
| Scope | 100% |
| Risk | None |
| Acceptance | Pass |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
None

**Minor findings:**
- `skills/do-work/actions/session-handoff.md:86` — Deleting `Step 5` left `### Step 4` jumping directly to `### Step 6: Announce it` with no citations requiring `Step 6` — `impact-negligible` → report only

**Acceptance:** Pass (Implementation stage on `274f46df8f75831bd6a17fb3232855da2eb10edd`; Integration stage / post-merge verification pending serial merge) — both documentation contracts, focused Go suites, entry-path sweep, and Step 6 restart/timing audit passed
**Restatement sweep:** redefined `fan-out-reference.md` → `worktree-isolation-reference.md`, deleted `_dev/coordinated-runs/`, removed `--fan-out`/`--coordinate`/`--active-ceiling`/auto-wave/delegated-integration/wave-end rules, narrowed `write_set` gloss, moved Step 6 late hand-back and live timing rules; 0 live stale restatements remaining outside REQ-851 Go scope
**Suggested testing:** 2 items
**Follow-ups created:** None (1 finding report only)

*Reviewed by review-work action*
```
