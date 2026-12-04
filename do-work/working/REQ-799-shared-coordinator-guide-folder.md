---
id: REQ-799
title: '[impact-rule-change] One shared coordinator guide and helper folder, with no per-run copies'
status: claimed
created_at: 2026-12-04T15:22:53Z
user_request: UR-214
domain: general
prime_files: [_dev/primes/prime-shell-commands.md]
tdd: false
maintenance: true
impact: impact-rule-change
effort_estimate: effort-substantive
related: [REQ-798, REQ-800]
batch: retrospective-yagni-fixes
claimed_at: 2026-12-04T15:25:07Z
dispatch_at: 2026-12-04T15:25:27Z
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
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: (2) one shared coordinator guide and helper folder with no per-run copies*
