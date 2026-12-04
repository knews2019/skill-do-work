# REQ-799 hand-back — one shared coordinator guide and helper folder

Route A (no pre-flight). Branch `worktree-agent-REQ-799-shared-coordinator-guide-folder`, base `e725151d`, tip `a0fd3db4`. No release: nothing shipped changes (`NO_RELEASE=1`).

## Commits
- `a0fd3db4` [REQ-799] one shared coordinator guide and helper folder at _dev/coordinated-runs/

## Files
- `_dev/coordinated-runs/PREDISPATCH-GUIDE.md` (new) — seeded from the newest run copy; run name, UR, member table, version and scratch path removed; every per-run value is "named in your brief"; the brief model is "the newest `REQ-*-brief.md` under `do-work/runs/`".
- `_dev/coordinated-runs/PLAN-AND-BUILD-GUIDE.md` (new) — same; the pre-flight gate evidence comes from the brief; states that Route A records no pre-flight.
- `_dev/coordinated-runs/INTEGRATOR-GUIDE.md` (new) — same; helper calls go through `H = ROOT/_dev/coordinated-runs/helpers` with `<run id>`; old section 12 split per D-06 into the steps and "Standing notes".
- `_dev/coordinated-runs/DISPATCH-PROMPTS.md` (new) — run setup, the brief values the guides read, the three prompt shapes.
- `_dev/coordinated-runs/helpers/gate.sh`, `heavy.sh` (new) — take `<run-id>` first; derive ROOT from their location; usage line and exit 2 without it.
- `_dev/coordinated-runs/helpers/dw.sh` (new) — ROOT from its location instead of a hard-coded path.
- `_dev/coordinated-runs/helpers/add-lesson.py`, `make-manifests.py` (new) — newest copies; docstring drops "since REQ-794"; one whitespace-only line removed.
- `_dev/coordinated-runs/helpers/insert-section.py`, `pau.py`, `prep-payloads.py`, `set-estimate.py` (new) — byte-identical moves.
- `CLAUDE.md` (modify) — one sentence in Project Structure pointing coordinated runs at the folder.
- Main tree (not in the branch): `RUN/REQ-799-probe.sh`, this hand-back, REQ-799 Triage/Decisions/Plan/estimate.

## Scope changes
- Added `DISPATCH-PROMPTS.md` (the REQ allowed generic prompts) and the `CLAUDE.md` pointer (allowed, D-09). No setup script. `skills/` unchanged (`git diff --stat e725151d a0fd3db4 -- skills` is empty). No `do-work/runs/` folder touched.

## Red-green evidence
- RED at base (ROOT, main): `bash RUN/REQ-799-probe.sh` → FAIL on all 13 missing files, exit 1.
- GREEN at `a0fd3db4` (worktree): `REQ-799 probe PASS (28 required PASS checks)`, 0.35 s. Checks: 13 files exist; no `work-20NN-`, `/Users/` or session scratch id in the folder; `bash -n` and `compile()` on every helper; `gate.sh`/`heavy.sh` print `usage: <name> <run-id> <revision> <log>` and exit 2 with no arguments; INTEGRATOR-GUIDE says "Every per-run value comes from your brief"; nothing under `skills/` cites the folder; 378 lines < 380.
- `gate.sh nosuchrun HEAD /dev/null` exits 97 (missing checkout), never touching a tree.

## Verification
- `shellcheck _dev/coordinated-runs/helpers/*.sh` exit 0; `git diff --check` clean.
- `_dev/tests/quiet-grep-pipeline-audit.sh` exit 0 (1 s, 172 tracked shell files); `_dev/tests/shipped-package-reference-contract.sh` PASS (3 s); `_dev/tests/contract-regressions.sh` passed (52 s). All in the worktree at `a0fd3db4`. Repository gate not run (integrator's job).

## P-A-U
- PLAN: Route A. Seed from `do-work/runs/work-2026-12-04-145905/`, strip per-run values to the brief, run id as a helper argument, one dispatch-prompts file, one CLAUDE.md pointer.
- APPLY: 14 paths as listed in Files, one commit.
- UNIFY: `git show --stat a0fd3db4` lists only `CLAUDE.md` and `_dev/coordinated-runs/*`; grep for run names, REQ/UR ids, versions and `/Users/` in the folder finds only the changelog anchor (D-05); probe, shellcheck and the three contract scripts pass.

## Decisions
D-01 to D-10 are in the REQ. The integrator must know:
- D-03: the helper argv changed: `gate.sh <run-id> <revision> <log>`, `heavy.sh <run-id> <revision> <log> <lane>...`. This run's integrators still use the run folder's own copies until the coordinator switches.
- D-07: the REQ-800 backtick trap note stays in `PREDISPATCH-GUIDE.md` step 6 and `INTEGRATOR-GUIDE.md` section 4. Whichever of REQ-799 and REQ-800 integrates second deletes those two sentences once REQ-800's rule is on main.
- No release (`NO_RELEASE=1`), closes UR-214 only if it is the last of REQ-798/799/800 to integrate.

## Discovered Tasks
- `dw.sh` writes raw output to one fixed `${TMPDIR:-/tmp}/dw-last.json`, so parallel agents calling it overwrite each other's file. Pre-existing, unchanged → report only.

## Proposed CHANGELOG entry
None: maintainer-only material under `_dev/`, no release. What changes for an installed copy: nothing.

## Proposed lesson
- [family: moved-prose-loses-its-anchor] Moving a per-run guide into a shared one: phrases like "this run", "the last run" and cited REQ ids lose their meaning; replace each with the value's source ("from your brief"), not with today's value.
