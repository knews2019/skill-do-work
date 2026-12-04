## Review: REQ-799 (one shared coordinator guide and helper folder)

**Approve** — `_dev/coordinated-runs/` replaces per-run copies cleanly, shrinks total lines, and leaves `skills/` untouched.
Route A | `edf9f1fa..fa0f3d1d`

### What's built
- Adds `_dev/coordinated-runs/` (4 guides, 9 helpers) seeded from `do-work/runs/work-2026-12-04-145905/`.
- `gate.sh` and `heavy.sh` take `<run-id>` first and derive `ROOT` from script location. `dw.sh` derives `ROOT` too. `CLAUDE.md:27` adds one pointer sentence.

### Focused checks (a)-(e)
- **(a) Leaks:** Pass. `git grep -n "work-2026\|REQ-7\|REQ-8\|0\.335" fa0f3d1d -- _dev/coordinated-runs/` has 0 hits. Broader grep hits only D-04/D-05 constants: `gemini-4-neon` (`INTEGRATOR-GUIDE.md:47`), Chrome path (`heavy.sh:12`), and anchor `CHANGELOG-2026-04-07-up-to-v0.49.0.md` (`prep-payloads.py:13`, `make-manifests.py:26`).
- **(b) Usage:** Pass. No-arg `gate.sh` prints `usage: gate.sh <run-id> <revision> <log>` (exit 2). No-arg `heavy.sh` prints `usage: heavy.sh <run-id> <revision> <log> <lane>...` (exit 2).
- **(c) Rule parity:** Pass. Full diff vs `do-work/runs/work-2026-12-04-145905/` shows 0 dropped rules, traps, or argvs. Old section 12 moved into owning sections and Standing notes. Backtick trap stays per D-07 until REQ-800 (qualify path check for backticked tokens) ships.
- **(d) Shipped boundary:** Pass. `git diff --stat edf9f1fa..fa0f3d1d -- skills` is empty, `git grep coordinated-runs fa0f3d1d -- skills` has 0 hits, and `CLAUDE.md` gained 1 sentence.
- **(e) Anti-bloat:** Pass. No setup script. 378 lines (13 files) vs 380 lines (12 files) in one run copy (-2 lines). Zero unrequested helpers, options, files, or decorative tests.

### Entry-Path Sweep
All callers in `fa0f3d1d` outside archived runs (`H = ROOT/_dev/coordinated-runs/helpers`, `INTEGRATOR-GUIDE.md:5`):
1. `INTEGRATOR-GUIDE.md:13`: `H/dw.sh <command> ...` (ok).
2. `INTEGRATOR-GUIDE.md:34`: `H/pau.py`, `H/insert-section.py` (unchanged).
3. `INTEGRATOR-GUIDE.md:41`: `bash H/gate.sh <run id> <merge-full> <scratch>/gate.log` (`<run id>` first, 3 args, matches `gate.sh:4`).
4. `INTEGRATOR-GUIDE.md:55`: `bash H/heavy.sh <run id> <merge-full> <scratch>/heavy.log <lane-id> [...]` (`<run id>` first, 4+ args, matches `heavy.sh:4`).
5. `INTEGRATOR-GUIDE.md:60`: `H/add-lesson.py` (unchanged).
6. `INTEGRATOR-GUIDE.md:62`: `python3 H/prep-payloads.py ROOT <out> <out>/entry.md` and `REQ_ID=... python3 H/make-manifests.py ...` (match scripts).
7. `PREDISPATCH-GUIDE.md:14`: `helpers/set-estimate.py` (omits `ROOT/_dev/coordinated-runs/`, Nit).
8. `DISPATCH-PROMPTS.md:5`: names `helpers/gate.sh` and `helpers/heavy.sh` checkout `.git/work-run-<run id>/drain-head` (matches line 6).
9. Repo grep outside `do-work/runs/` and `do-work/archive/`: 0 other active callers.

### Suggested Testing
- Live acceptance (unassessed): use `_dev/coordinated-runs/` in the next coordinated run to verify `gate.sh <run-id>` and `heavy.sh <run-id>` end-to-end.

## Review

**Overall: 98%** | 2026-12-04T15:42:15Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 95% |
| Test Adequacy | N/A |
| Scope | 100% |
| Risk | None |
| Acceptance | Pass |

**Important findings:**
None

**Minor findings:**
- `_dev/coordinated-runs/DISPATCH-PROMPTS.md:8` and `PREDISPATCH-GUIDE.md:3`: pre-dispatch brief fields omit the worktrees folder read at `PREDISPATCH-GUIDE.md:21` — `impact-user-visible` -> report only
- (Nit) `_dev/coordinated-runs/PREDISPATCH-GUIDE.md:14`: `helpers/set-estimate.py` omits `ROOT/_dev/coordinated-runs/` prefix — `impact-negligible` -> report only

**Acceptance:** Pass — Implementation and Integration verified (no-arg usage exit 2, 28/28 probe PASS, `shellcheck`, `bash -n`, `python3 -B` compile, `git diff --check`)
**Restatement sweep:** nothing redefined
**Suggested testing:** 1 item
**Follow-ups created:** None (2 findings report only)

*Reviewed by review-work action*
