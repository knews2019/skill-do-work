---
id: REQ-799
title: '[impact-rule-change] One shared coordinator guide and helper folder, with no per-run copies'
status: completed
created_at: 2026-12-04T15:22:53Z
user_request: UR-214
domain: general
prime_files: [_dev/primes/prime-shell-commands.md]
tdd: false
maintenance: true
impact: impact-rule-change
effort_estimate: effort-substantive
route: A
related: [REQ-798, REQ-800]
batch: retrospective-yagni-fixes
estimate:
  p50_active_minutes: 25
  confidence: medium
  calculated_at: 2026-12-04T15:27:27Z
  basis:
    - Route A
    - 13-file write set
    - 5 acceptance criteria
claimed_at: 2026-12-04T15:25:07Z
dispatch_at: 2026-12-04T15:25:27Z
builder_handback_at: 2026-12-04T15:38:42Z
integration_at: 2026-12-04T15:38:53Z
review_at: 2026-12-04T15:43:57Z
commit: fa0f3d1db9b34a70d21a14fca779b86513fab8c5
kb_status: pending
heavy_verified_at: 2026-12-04T15:48:36Z
heavy_verified_revision: fa0f3d1db9b34a70d21a14fca779b86513fab8c5
completed_at: 2026-12-04T15:48:57Z
---
# One Shared Coordinator Guide and Helper Folder, with No Per-Run Copies
## What
Coordinated runs in this repository copy the coordinator guides and helper scripts into every `do-work/runs/<run>/` folder and hand-edit them there. Replace that with one shared, tracked set of guides, helpers and dispatch prompts under `_dev/coordinated-runs/`, with no run name inside any of them, so they never need a per-run edit. Everything that differs per run lives only in each REQ's fresh brief.

## Why
The copies drift. Measured at capture across the seven run folders that carry helpers (`work-2026-12-03-163126` to `work-2026-12-04-145905`): `gate.sh` and `heavy.sh` exist in 7 distinct versions each, because each copy hard-codes its run name (for example `helpers/gate.sh:5` `head="$main/.git/work-run-work-2026-12-04-145905/drain-head"`). `add-lesson.py` and `make-manifests.py` exist in 2 versions each; coordinator context names the `add-lesson.py` drift as the case that showed the problem. The guides carry the run name in their titles and commands (`INTEGRATOR-GUIDE.md:1`, `:19`, `:37-38`, `:54`, `:65`, `:67-74`; `PREDISPATCH-GUIDE.md:1`, `:4`, `:31`, `:43-49`, `:54`; `PLAN-AND-BUILD-GUIDE.md:1`, `:3`, `:10`, `:13`), so every run starts by copying and editing them.

## Detailed Requirements
- Create `_dev/coordinated-runs/` (maintainer-run material, not shipped) holding:
  - the guides `PREDISPATCH-GUIDE.md`, `INTEGRATOR-GUIDE.md`, `PLAN-AND-BUILD-GUIDE.md`;
  - `helpers/` (`add-lesson.py`, `dw.sh`, `gate.sh`, `heavy.sh`, `insert-section.py`, `make-manifests.py`, `pau.py`, `prep-payloads.py`, `set-estimate.py`);
  - the dispatch prompts the coordinator sends (if it keeps generic ones), with every per-run value left to the brief.
- Seed every file from the latest run folder, `do-work/runs/work-2026-12-04-145905/` (the newest copy of each), then remove every run name, member list, version number, branch name and REQ id from them. Each value they still need arrives from the REQ's brief or as a helper argument (for example the run name or the drain-head path as an argument of `gate.sh` and `heavy.sh`).
- Per-run material lives only in each REQ's fresh brief (`REQ-NNN-brief.md`, `REQ-NNN-integrate.md`) and the run's `manifest.md`, which `actions/fan-out-reference.md` already defines (`:167-184`). Guide section "12. Run-specific notes" (`INTEGRATOR-GUIDE.md:67-74`) moves into the briefs.
- Run setup is `mkdir` for the run folder and `git worktree add` (or `worktree new`) for each builder. No setup script, and no copy step.
- Existing run folders under `do-work/runs/` are run records and stay as they are. Do not delete or rewrite their copies.

## Constraints
- Net smaller: one copy instead of one per run, and no new script beyond the moved helpers.
- Shipped files never cite `_dev/` (it is export-ignored). `skills/do-work/actions/fan-out-reference.md` stays unchanged (Capture Decisions).
- Do not touch the per-REQ brief contract in `fan-out-reference.md`; the shared guides read alongside the briefs, as they do now.

## Dependencies
None. Related to REQ-800 (the qualify check reads a backticked token as a path only when it looks like one): the guides carry a trap note that REQ-800 makes stale (`PREDISPATCH-GUIDE.md:18`: "every backticked token in a 'Files I will touch' bullet is read as a path"; `INTEGRATOR-GUIDE.md:81`: "keep Go identifiers, flags and field names out of backticks there"). If REQ-800 has already shipped when this REQ is built, leave that note out of the shared guides; otherwise keep it, and REQ-800 deletes it.

## Builder Guidance
- Where the folder lives was decided at capture: `_dev/coordinated-runs/` (two-word, findable name per the naming rule; beside `_dev/primes/` and `_dev/tests/`). The builder may pick another `_dev/` name only with a stated reason.
- A one-line pointer to the folder in the maintainer `CLAUDE.md` (Project Structure) is allowed, not required. Nothing under `skills/` may point at it.
- `dw.sh`, `insert-section.py`, `pau.py`, `prep-payloads.py` and `set-estimate.py` were identical in all seven runs, so they need only the move. `gate.sh` and `heavy.sh` need the run name or drain-head path as an argument. `add-lesson.py` and `make-manifests.py`: take the newest version.
- Shell helpers follow `_dev/primes/prime-shell-commands.md`.
- No release: nothing shipped changes. A plain `[REQ-799]` commit.

## Capture Decisions
- **Where the shared folder lives:** `_dev/coordinated-runs/`. Reason: maintainer-run material, not shipped skill files; `_dev/` is the maintainer tree.
- **`fan-out-reference.md` says nothing about per-run guides, and keeps saying nothing.** Checked at capture: it defines the run directory, `manifest.md`, the per-REQ `REQ-NNN-brief.md` and `REQ-NNN-integrate.md`, hand-backs and progress logs (`:61`, `:72`, `:142`, `:148`, `:167-184`), and never mentions `PREDISPATCH-GUIDE.md`, `INTEGRATOR-GUIDE.md`, `PLAN-AND-BUILD-GUIDE.md` or `helpers/` (`grep` finds none of them under `skills/`). The guides are this repository's maintainer practice, and a consumer has no `_dev/` to point at.
- **Classification:** `domain: general`. `tdd: false`: moved prose and scripts with no project test harness for them. `impact-rule-change`: it changes how every coordinated run in this repository is set up. `effort-substantive`: three guides and nine helpers to de-specialize. `maintenance: true`: the goal is removing drifting copies of instruction files. No `priority:`: the input ranks no timing.

## Red-Green Proof
**RED prompt/case:** `ls _dev/coordinated-runs/helpers/gate.sh && grep -rln 'work-20[0-9][0-9]-' _dev/coordinated-runs/`
**Why RED now:** the folder does not exist; every guide and two helpers exist only as per-run copies carrying their run name.
**GREEN when:** the `ls` succeeds and the `grep` prints nothing (no run name in any shared file); `bash -n` passes on each shell helper and `python3 -m py_compile` on each Python helper; a dry read of `INTEGRATOR-GUIDE.md` finds every per-run value named as "from your brief".
**Validation:** Inferred during capture

## Required Lessons — Dropped for Budget
- `_dev/primes/lessons-shell-commands.md` — cost 10,000 tokens (bare only: `slugged: partial`); matches "Changing … publication scripts"; relevant family `guard-on-one-entry-path`.

## Full Context
See `do-work/user-requests/UR-214/input.md` for complete verbatim input.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** Route A. Seed the shared folder from the newest run folder, strip every per-run value to the brief, make the run id a helper argument, add one dispatch-prompts file and one CLAUDE.md pointer. (from the builder hand-back)
- [x] **[APPLY]:** One commit a0fd3db4 adds 13 files under _dev/coordinated-runs/ (4 guides, 9 helpers) and one sentence in CLAUDE.md, 14 paths in all. (from the builder hand-back)
- [x] **[UNIFY]:** git show --stat a0fd3db4 lists only CLAUDE.md and _dev/coordinated-runs/*; a grep for run names, REQ/UR ids, versions and /Users/ in the folder finds only the changelog anchor (D-05); the probe (28 checks), shellcheck and the three contract scripts pass. (from the builder hand-back)
*Source: (2) one shared coordinator guide and helper folder with no per-run copies*

## Triage

**Route: A** - Simple

**Reasoning:** The REQ names every file and every change: move three guides and nine helpers from the newest run folder to `_dev/coordinated-runs/`, strip the per-run values, and make `gate.sh` and `heavy.sh` take the run name. Nothing shipped changes, no Go code changes, and there is no test harness for maintainer run material, so exploration and pre-flight add nothing.

**Planning:** Not required

## Decisions

The REQ has no Open Questions. Choices the capture left open, fixed by the plan-and-build agent:

- **D-01 (DECIDE & STATE)** — Route A: no Exploration, Scope or pre-flight. The REQ names every file and every change, nothing shipped changes and no Go code changes. Value: no ceremony for moved prose. Risk: no scope-drift gate; the hand-back lists the 14 touched paths instead.
- **D-02 (DECIDE & STATE)** — One commit, no tests-only RED commit: `tdd: false` and there is no test harness for maintainer run material. The red-green proof is `RUN/REQ-799-probe.sh`: it fails at base (the folder is missing) and passes at the branch tip (28 checks). Value: honest evidence without a decorative test. Risk: none.
- **D-03 (DECIDE & STATE)** — `gate.sh` and `heavy.sh` take the run id as their first argument and derive the gate checkout `ROOT/.git/work-run-<run id>/drain-head`; a call without it exits 2 with a usage line. `dw.sh`, `gate.sh` and `heavy.sh` find ROOT from their own location (three folders up), not a hard-coded path. Value: no per-run edit, and an old-style call fails loudly. Risk: a helper run from a worktree copy points at that worktree and exits 97; the guides call it from ROOT.
- **D-04 (DECIDE & STATE)** — Machine and session values leave the guides too: ROOT, the worktrees folder, the scratch folder and the commit trailer come from the brief, like the run id. The reviewer target (Gemini) and the Chrome path in `heavy.sh` stay: they are this machine's standing defaults, not per-run values.
- **D-05 (DECIDE & STATE)** — Historical REQ-id cites are dropped (worktree prune, UR-closure links, the lessons Tokens rule in `add-lesson.py`); the rule text stays. The changelog insertion anchor `CHANGELOG-2026-04-07-up-to-v0.49.0.md` in `prep-payloads.py` and `make-manifests.py` stays: a repository constant, not a run version.
- **D-06 (DECIDE & STATE)** — Integrator section 12 is split: its per-run bullets (members, builder model, drain-head path, scratch path) become brief fields listed in `DISPATCH-PROMPTS.md`; its standing bullets (quiet machine, gate checkout, known traps, entry-path sweep, anti-bloat, lessons map, questions) move into the step each applies to, and the rest stay as "Standing notes".
- **D-07 (ESCALATE to the integrator)** — REQ-800 has not shipped, so the backtick trap note stays (`PREDISPATCH-GUIDE.md` step 6, `INTEGRATOR-GUIDE.md` section 4 "Traps"). REQ-800's branch cannot see this folder, so whichever of REQ-799 and REQ-800 integrates second deletes those two sentences once REQ-800's rule is on main.
- **D-08 (DECIDE & STATE)** — `DISPATCH-PROMPTS.md` (17 lines) holds run setup (`mkdir`, the drain-head `git worktree add --detach`, one worktree per builder), the brief values the guides read, and the three prompt shapes. No README: each file's first lines say how it is used.
- **D-09 (DECIDE & STATE)** — One pointer sentence in the maintainer `CLAUDE.md` Project Structure (the REQ allows it). Reason: old run folders still hold guide copies, and a coordinator copying the newest one would bring the drift back. Nothing under `skills/` points at the folder.
- **D-10 (DECIDE & STATE)** — Seven helpers are byte-identical to the newest run copy except `add-lesson.py` (docstring drops "since REQ-794") and `make-manifests.py` (one whitespace-only line removed; `git diff --check` rejects it). Total 378 lines against 380 for one run's guides and helpers, with a fourth file added.

- **D-11 (DECIDE & STATE, integrator)** — The hand-back's Decisions are the same D-01 to D-10 already in this section, so the integrator did not copy them a second time. D-07 applied: REQ-800 has not released at this merge, so the two backtick-trap sentences stay in the shared guides for REQ-800's integrator to delete.

<!-- D-XX counter: last used D-11. Next decision: D-12. -->

## Plan

**Planning not required** - Route A: Direct implementation

*Skipped by work action*

## Implementation Summary

**Files changed:**
- `_dev/coordinated-runs/PREDISPATCH-GUIDE.md` (created)
- `_dev/coordinated-runs/PLAN-AND-BUILD-GUIDE.md` (created)
- `_dev/coordinated-runs/INTEGRATOR-GUIDE.md` (created)
- `_dev/coordinated-runs/DISPATCH-PROMPTS.md` (created)
- `_dev/coordinated-runs/helpers/gate.sh` (created)
- `_dev/coordinated-runs/helpers/heavy.sh` (created)
- `_dev/coordinated-runs/helpers/dw.sh` (created)
- `_dev/coordinated-runs/helpers/add-lesson.py` (created)
- `_dev/coordinated-runs/helpers/make-manifests.py` (created)
- `_dev/coordinated-runs/helpers/insert-section.py` (created)
- `_dev/coordinated-runs/helpers/pau.py` (created)
- `_dev/coordinated-runs/helpers/prep-payloads.py` (created)
- `_dev/coordinated-runs/helpers/set-estimate.py` (created)
- `CLAUDE.md` (modified)

**What was done:** Coordinated runs now read one shared, tracked set of guides, helpers and dispatch prompts from the new maintainer folder, so no run copies and edits them again. The three guides were seeded from the newest run folder, and every run name, member list, version, scratch path and REQ cite was replaced by "named in your brief". The old run-specific section of the integrator guide was split into the steps it applies to and a short standing-notes list (D-06). The gate and heavy helpers now take the run id as their first argument, derive the main checkout from their own location, and exit 2 with a usage line without it (D-03). Five helpers moved byte-identical, and two took the newest copy with one docstring cite and one whitespace line removed (D-10). A new dispatch-prompts file holds run setup, the brief values the guides read and the three prompt shapes (D-08). The maintainer CLAUDE.md gained one pointer sentence in Project Structure (D-09). Nothing under skills/ changed, and no existing run folder was touched. The folder holds 378 lines against 380 for one run's copies. Builder commit a0fd3db4, merged as fa0f3d1d.

## Discovered Tasks

*(from the builder hand-back)*

- The run helper dw.sh writes its raw output to one fixed file under the temp folder, so parallel agents calling it overwrite each other's output. Pre-existing, unchanged → report only.

## Qualification

Passed. The merge range edf9f1fa..fa0f3d1d holds 14 files, 379 insertions and 1 deletion: 13 new files under `_dev/coordinated-runs/` and one changed line in `CLAUDE.md`. This matches the hand-back file manifest exactly. Route A, so there is no Scope list and no scope-drift comparison.

**Gate records:** the qualify gate reported no P-A-U, debug-marker or scope findings. It reported 14 QUALIFY-REPORTER-OUTPUT warnings (print calls in add-lesson.py, dw.sh and heavy.sh) and 2 QUALIFY-LIBRARY-OUTPUT errors (one print each in make-manifests.py and prep-payloads.py). Accepted by the integrator: every flagged file is a standalone script that an agent runs by path, and each print line is the script's intended terminal output (the compact CLI view, the per-lane heavy summary, the OLD NEW version pair the guide tells the integrator to read). All of them moved unchanged from the run copies. They are contract output, not leftover instrumentation, and no source change was made only to quiet the heuristic.

**Requirement trace (checked against the real files at fa0f3d1d):**
- Shared folder with the three guides, the nine named helpers and a dispatch-prompts file: present (13 files).
- No run name, member list, version, branch name or REQ id: a grep for run names, REQ-7/REQ-8 ids and the 0.335 version over the folder prints nothing; the only repository constant left is the changelog insertion anchor (D-05).
- Per-run values come from the brief: INTEGRATOR-GUIDE.md line 5 lists them; DISPATCH-PROMPTS.md lists what every brief names. Old section 12 is split into the steps (D-06).
- Helpers take the run id: gate.sh and heavy.sh take it first and exit 2 with a usage line when called with no arguments (run by the integrator). Every guide call site passes the run id first (INTEGRATOR-GUIDE.md lines 41 and 55).
- Run setup is mkdir plus git worktree add, with no setup script and no copy step: DISPATCH-PROMPTS.md line 5; no new script beyond the moved helpers.
- Existing run folders untouched and nothing shipped changed: the diff touches no path under do-work/runs/ or skills/, and nothing under skills/ cites the folder.
- Net smaller: 378 lines against 380 for one run's guides and helpers.
- D-07: REQ-800 has not released at this merge, so the two backtick-trap sentences stay (PREDISPATCH-GUIDE.md step 6, INTEGRATOR-GUIDE.md section 4) for REQ-800's integrator to delete.

## Testing

**Tests run:** repository gate `bash _dev/tests/maintainer-verify.sh` at merge fa0f3d1d in the detached run checkout (stage reuse off), exit 0, 162 s, first run, 1-minute load 3.87 at start. Slowest test file per Go module: do-work-cli run_scope_capacity_test.go 25.09 s, queue-kanban strict_behavior_regression_test.go 24.57 s; none over the 30 s budget. The REQ probe `do-work/runs/work-2026-12-04-145905/REQ-799-probe.sh` passed through advance (exit 0), which recorded the green gate. The integrator also ran gate.sh and heavy.sh with no arguments: each printed its usage line and exited 2.
**Result:** pass.
**Red-green validation (tdd: false, moved material):** from the hand-back, the probe at base e725151d failed on all 13 missing files (exit 1); at the builder tip a0fd3db4 and at the merge it passes (28 checks).
**New/updated tests:** none (REQ D-02: no test harness for maintainer run material; the probe is the evidence).
**Heavy verification plan:** range edf9f1fa149e40716f757d40b7241172b7147e85..fa0f3d1db9b34a70d21a14fca779b86513fab8c5; the classifier marked coverage uncertain for the nine new helper files (no lane covers the folder) and selected all six lanes, each with argv `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane <lane>`: queue-kanban-javascript, queue-kanban-browser, do-work-cli-integrations, staged-skills, updater, installer.

## Review

**Overall: 98%** | 2026-12-04T15:43:57Z

Reviewer: Gemini 4 Neon (high thought level) through a T3 delegate, Route A quick scan, read-only; full report in `do-work/runs/work-2026-12-04-145905/REQ-799-review.md`.

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 95% |
| Test Adequacy | N/A (moved material; probe only) |
| Scope | 100% |
| Risk | None |
| Acceptance | Pass |

**Named checks:** (a) the grep for run names, REQ-7/REQ-8 ids and the 0.335 version over the folder prints nothing; a wider grep finds only the D-04/D-05 standing constants (the Gemini reviewer target, the Chrome path in heavy.sh, the changelog insertion anchor). (b) gate.sh and heavy.sh with no arguments print their usage line and exit 2 (the integrator re-ran both). (c) a diff of the three guides and nine helpers against the run copies finds no dropped rule, trap or argv; old section 12 moved into its steps and the standing notes; the backtick trap stays per D-07. (d) no path under skills/ changed, nothing under skills/ cites the folder, and CLAUDE.md gained one sentence. (e) anti-bloat: no setup script, 378 lines in 13 files against 380 in 12 for one run copy, and 0 unrequested helpers, options, files or tests. Entry-path sweep: every helper call in the guides (dw.sh, pau.py, insert-section.py, gate.sh, heavy.sh, add-lesson.py, prep-payloads.py, make-manifests.py, set-estimate.py) and the run setup line in DISPATCH-PROMPTS.md match the new argv, with the run id first for gate.sh and heavy.sh; no other caller exists outside run records.

**Important findings:** None
**Minor findings:**
- PREDISPATCH-GUIDE.md step 9 reads "the worktrees folder your brief names", but neither the guide's opening list of brief values nor the "All" line of DISPATCH-PROMPTS.md names that folder. Verified by the integrator (grep finds the folder only at that one line). A coordinator writing a brief from the dispatch-prompts list can leave it out. One phrase in the shared folder; REQ-800's integrator edits the same two guides and can add it → report only
- (Nit) PREDISPATCH-GUIDE.md step 3 cites helpers/set-estimate.py without the folder prefix, and that guide defines no H shorthand. Verified; the file name is unique, so a reader finds it → report only
**Rejected findings:** None
**Acceptance:** Pass. Live acceptance (the next coordinated run driven only from the shared folder) is unassessed.
**Restatement sweep:** not run (not the last UR-214 integration).
**Follow-ups created:** None (2 findings report only)
**Verdict:** Approve

## Heavy Verification Plan

Base edf9f1fa149e40716f757d40b7241172b7147e85, target fa0f3d1db9b34a70d21a14fca779b86513fab8c5.
- queue-kanban-javascript: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — coverage is uncertain for the nine new files under _dev/coordinated-runs/helpers/ (no lane covers that folder)
- queue-kanban-browser: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — coverage is uncertain for the nine new files under _dev/coordinated-runs/helpers/ (no lane covers that folder)
- do-work-cli-integrations: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — coverage is uncertain for the nine new files under _dev/coordinated-runs/helpers/ (no lane covers that folder)
- staged-skills: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — coverage is uncertain for the nine new files under _dev/coordinated-runs/helpers/ (no lane covers that folder)
- updater: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — coverage is uncertain for the nine new files under _dev/coordinated-runs/helpers/ (no lane covers that folder)
- installer: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — coverage is uncertain for the nine new files under _dev/coordinated-runs/helpers/ (no lane covers that folder)

## Heavy Verification Result

Target fa0f3d1db9b34a70d21a14fca779b86513fab8c5, execution revision fa0f3d1db9b34a70d21a14fca779b86513fab8c5, no lane skipped.
- queue-kanban-javascript: executed, exit 0, 7 s
- queue-kanban-browser: executed, exit 0, 81 s
- do-work-cli-integrations: executed, exit 0, 79 s
- staged-skills: executed, exit 0, 32 s
- updater: executed, exit 0, 71 s
- installer: executed, exit 0, 38 s

## Lessons Learned

**What worked:** seeding from the newest run copy and checking it with a grep probe for run names and home paths made "no per-run value left" a mechanical check, not a reading exercise.
**What didn't:** the de-specialized guide still says "the worktrees folder your brief names" in one place, while the lists of brief values leave that folder out (review minor finding, report only).
**Worth knowing:** when a per-run guide becomes a shared one, phrases like "this run" and cited REQ ids lose their meaning; replace each with the value's source ("from your brief"), not with today's value. Also, no heavy lane covers _dev/coordinated-runs/, so any change there selects all six lanes.

## Orientation

`_dev/coordinated-runs/` is the one source of coordinator guides, helpers and dispatch prompts for coordinated runs in this repository; per-run values live only in each run's briefs and manifest. [MAP CHANGED]

## Timing

Observed 2026-12-04T15:25:27Z to 2026-12-04T15:48:37Z: 23m 10s total, 33m 40s attributed across 6 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 13m 15s | 1 |
| verification-gate | 8m 16s | 2 |
| planning | 7m 08s | 1 |
| review | 4m 41s | 1 |
| handback-merge | 20s | 1 |

Slowest stage: builder-work / builder worktree build, 13m 15s, outcome success.
