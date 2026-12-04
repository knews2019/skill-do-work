---
id: REQ-801
title: '[impact-rule-change] Coordinated runs build the finalization manifest with finalize --auto-manifest and delete make-manifests.py'
status: claimed
created_at: 2026-12-04T18:07:51Z
user_request: UR-215
domain: general
prime_files: [_dev/primes/prime-releases.md]
tdd: false
maintenance: true
impact: impact-rule-change
effort_estimate: effort-mechanical
route: B
required_lessons: [_dev/primes/lessons-releases.md]
write_set: [_dev/coordinated-runs/helpers/make-manifests.py, _dev/coordinated-runs/helpers/prep-payloads.py, _dev/coordinated-runs/INTEGRATOR-GUIDE.md]
related: [REQ-802, REQ-803]
batch: run-5-prose-reduction
estimate:
  p50_active_minutes: 15
  confidence: medium
  calculated_at: 2026-12-04T18:11:34Z
  basis:
    - Route B
    - 3-file write set
    - 4 acceptance criteria
claimed_at: 2026-12-04T18:09:22Z
dispatch_at: 2026-12-04T18:09:40Z
builder_handback_at: 2026-12-04T18:31:13Z
---
# Coordinated Runs Use finalize --auto-manifest and Delete make-manifests.py
## What
The coordinated-run integrator builds its finalization manifest with `finalize --auto-manifest` instead of `_dev/coordinated-runs/helpers/make-manifests.py`, and `make-manifests.py` is deleted. `prep-payloads.py` stays, because auto-manifest does not build release payloads (Capture Decisions).
## Capture Decisions
Verified in the code on 2026-12-04:
- **Auto-manifest covers the whole finalization half of `make-manifests.py`.** `finalization_auto_manifest.go` fills request id and path, both digests, `completed_at`, `release_at`, the writer label, and `commit_paths` from the dry-run planner (`prepareManifestJournal`: lifecycle targets, which include the archive move, UR closure moves, `do-work/CHECKPOINT.md` and `do-work/calibration-log.tsv`, plus every release target). So the `UR_CLOSES` switch, the archive-path argument, the hard-coded commit paths and the CHECKPOINT writer scrape all go.
- **Judged inputs stay with the integrator:** `--message-file` (commit message), `--provenance supplied_commit --implementation-hash <merge>`, `--earlier-merge-hash`, `--terminal-status`, `--release-manifest` (omit for no release), and one `--extra-path` each for the lessons satellite, `do-work/lessons-index.md`, the progress log and run artifacts.
- **Auto-manifest does not cover release payloads.** It takes `--release-manifest <path>` only, and no CLI command builds a release manifest (checked `internal/publication/`). The VERSION bump, the `version.md` line, the CHANGELOG entry and its mirror stay in `prep-payloads.py`. Move the release-manifest JSON block of `make-manifests.py` into `prep-payloads.py`, so one helper writes the payloads and `release-manifest.json`. No new helper.
- **NO_RELEASE bug is confirmed and ends by construction.** `make-manifests.py` builds the release dict, which hashes the payload files, before it checks `NO_RELEASE`, so it crashes without them (REQ-799 integration report D-12, `do-work/runs/work-2026-12-04-145905/REQ-799-integration-report.md`). With auto-manifest, a no-release REQ skips `prep-payloads.py` and passes no `--release-manifest`.
- Writer: auto-manifest defaults to `<hostname>:<repo root>`. The builder checks that this matches the claim's writer for an integrator running in ROOT, and passes `--writer` only if it does not.
- The copies under `do-work/runs/*/helpers/` are past run artifacts; leave them.
## Red-Green Proof
**RED prompt/case:** An integrator finalizes a no-release REQ with section 9 of `_dev/coordinated-runs/INTEGRATOR-GUIDE.md`.
**Why RED now:** `make-manifests.py` crashes under `NO_RELEASE=1` unless placeholder payload files exist, and the guide needs a 10-argument call plus `UR_CLOSES` and archive-path judgment that the planner already does.
**GREEN when:** `git grep -n make-manifests -- _dev skills` prints nothing; guide section 9 runs `prep-payloads.py` only for a release, then one `finalize --auto-manifest REQ-NNN --emit <out>/finalization-manifest.json` call; a dry check on the next real integration (or a fixture REQ in a scratch repo) emits a manifest that `advance --finalization-manifest` accepts, with and without a release. The diff deletes more lines than it adds.
**Validation:** Inferred during capture
## Required Lessons — Dropped for Budget
- `_dev/primes/lessons-action-files.md` — 10,000 tokens, `slugged: partial` so no targeted form — matched because the REQ rewrites coordinator guide prose; over the 2,000 budget after the selected 1,000-token releases satellite.
## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: (A1) coordinated runs use finalize --auto-manifest and delete make-manifests.py (and prep-payloads.py if covered)*
## Full Context
See `do-work/user-requests/UR-215/input.md`.

## Triage

**Route: B** - Exploration-guided

**Reasoning:** Three maintainer files under `_dev/coordinated-runs/`: one helper deleted, its release-manifest block moved into `prep-payloads.py`, and one guide bullet rewritten. The CLI command already exists and is tested; the only reads needed are its flags and the release-manifest fields the finalizer checks. No Go code and nothing shipped under `skills/` changes.

**Planning:** Not required

## Decisions

- **D-01 (DECIDE & STATE, plan)** — `prep-payloads.py` writes `<out>/release-manifest.json` itself, with the same `release` block `make-manifests.py` built, and keeps its argv (`<repo-root> <out-dir> <entry-file>`). The release `commit_message` is dropped: finalization clears it (`internal/finalization/finalization_prepare.go:373`). `entry_title` becomes the entry heading without `## `, which holds the new version, so it is unique in the new changelog and absent from the old one, as the publisher requires (`internal/publication/release.go:103`). Value: no new argv, no title argument. Risk: the changelog `entry_title` text differs from the old helper's (title only); the publisher checks only uniqueness.
- **D-02 (DECIDE & STATE, plan)** — No `--writer`. The default label is `<hostname>:<repo root>` (`internal/requeststate/state_plan.go:374`), and for an integrator running in ROOT it equals the claim writer in `do-work/CHECKPOINT.md` (`t2s-Virtual-Machine.local:/Users/t2/Desktop/e1-experimental-repos/skill-do-work2`). The guide does not mention `--writer`; its general rule (a refusal names the input to fix) covers a mismatch.
- **D-03 (DECIDE & STATE, plan)** — The integrator writes the commit message to `<out>/message.txt` in the old helper's form: `[REQ-NNN] complete: <title>`, plus ` (<new version>)` for a release.
- **D-04 (DECIDE & STATE, plan)** — Guide section 9 drops "The index must be empty before finalization": auto-manifest refuses `FINALIZATION-INDEX-NOT-EMPTY` and names the staged paths (`internal/finalization/finalization_auto_manifest.go:133-139`). It adds one `--earlier-merge-hash` per earlier merge of the REQ (the section 2 re-merge), an input the old helper had no slot for.
- **D-05 (DECIDE & STATE, plan)** — No Go change, so no new Go test and no RED commit of tests: the GREEN check is the shell probe `do-work/runs/work-2026-12-04-180923/REQ-801-probe.sh`. It (1) asserts `git grep -n make-manifests -- _dev skills` prints nothing, (2) asserts guide section 9 names `finalize --auto-manifest` and `prep-payloads.py` and no `NO_RELEASE`, and (3) runs `prep-payloads.py` on a temporary copy of the five release files and checks that `release-manifest.json` exists and every `sha256` matches its payload file. At base the probe fails at check (1). The red-green evidence is that probe, red at base and green at the tip.
- **D-06 (DECIDE & STATE, plan)** — The end-to-end proof runs in a scratch clone of main under the scratch folder, never in ROOT: `finalize --auto-manifest REQ-801 ... --emit`, once without and once with `--release-manifest` from `prep-payloads.py`, then `finalize --manifest` on each emitted file in its own clone. The output goes into the hand-back.

- **D-07 (DECIDE & STATE, build)** — Observed in the D-06 proof: the planner, not the integrator, decides the commit paths. With no release and an open UR it listed only `do-work/CHECKPOINT.md`, the working REQ and its flat archive path, not `do-work/calibration-log.tsv`; with a release it added the five release files. The guide therefore says the command fills "the planner's paths"; its list in parentheses names what the planner may add, not what it always adds. The scratch finalizations also succeeded with a writer label (`<hostname>:<clone path>`) that differs from the claim writer, so a ROOT integrator is safe on either reading of D-02.

<!-- D-XX counter: last used D-07. Next decision: D-08. -->

## Plan

**Planning not required** - Route B: Exploration-guided implementation

*Skipped by work action*

## Exploration

Checked at main HEAD `dd03a70d`. CLI paths are under `skills/do-work/tools/do-work-cli/internal/`.

**Required lessons consult.** `_dev/primes/lessons-releases.md` read in full. The family that applies is `canonical-link-outlives-its-target`: a closing finalization moves records, and REQ-785 and REQ-789 made the finalizer rewrite those links and accept dirty linking documents listed in `commit_paths`. The new guide text keeps the lessons satellite and `do-work/lessons-index.md` as `--extra-path` values for that reason. `_dev/primes/prime-releases.md` line 5: only a change to shipped files is a release, so this REQ itself finalizes with no release, the case the old helper crashed on. `skills/do-work/crew-members/maintenance.md` read (`maintenance: true`): the change is a deletion, and the one addition (`--earlier-merge-hash`) names an input the CLI already requires for a re-merged REQ. `git log` on both helpers: only `a0fd3db4` (REQ-799, moving the helpers to `_dev/coordinated-runs/`).

**Code.**
- `finalization/finalization_auto_manifest.go:39-74` flags: `--auto-manifest`, `--transition`, `--terminal-status`, `--message-file`, `--provenance`, `--implementation-hash`, `--release-manifest`, `--writer`, `--emit`, repeated `--extra-path` and `--earlier-merge-hash`.
- `finalization_auto_manifest.go:80-104` required judged inputs; `:133-139` refuses a non-empty index; `:174-189` fills `completed_at`, the writer default, both digests, and `release_at` only with `--release-manifest`; `:196-200` the dry planner returns the required commit paths, merged with each `--extra-path`; `:211` a second dry prepare on the final manifest; `:214-216` writes `--emit`. It never finalizes.
- `requeststate/state_plan.go:374-377` default writer `<hostname>:<repo root>`; `do-work/CHECKPOINT.md:10` claim writer `t2s-Virtual-Machine.local:/Users/t2/Desktop/e1-experimental-repos/skill-do-work2` (equal for ROOT, D-02).
- `finalization/finalization_prepare.go:368-373` decodes the release manifest and clears its `commit_message` (D-01); `publication/release.go:103` requires `entry_key` and `entry_title` once in the new changelog and absent from the old.
- `finalization/finalization_journal.go:78` `release_at` and `release_manifest_path` go together; auto-manifest sets both or neither.
- Existing tests that pin this path: `finalization/finalization_auto_manifest_test.go:69,107,124,151,169,196` (the pre-flight probe runs all six).

**Helpers and guide.**
- `_dev/coordinated-runs/helpers/make-manifests.py:1-59` whole file: release dict `:9-32` (moves to `prep-payloads.py`), the `NO_RELEASE` crash (`:27` builds hashes before the check at `:33`), and the finalization half `:36-58` that auto-manifest replaces.
- `_dev/coordinated-runs/helpers/prep-payloads.py:1-33` writes the payload files and prints OLD NEW.
- `_dev/coordinated-runs/INTEGRATOR-GUIDE.md:62` the make-manifests bullet; `:63` the empty-index line (D-04); `:66` section 10 stays (REQ-802 may edit nearby lines).
- `git grep -n make-manifests -- _dev skills` at base: `INTEGRATOR-GUIDE.md:62` and the helper's own usage line `make-manifests.py:3`. Copies under `do-work/runs/*/helpers/` are past run artifacts and stay.

*Generated by plan-and-build agent (direct reads; no subagent)*

## Scope

**Files I will touch:**
- `_dev/coordinated-runs/helpers/make-manifests.py` (delete) — the finalization half is replaced by `finalize --auto-manifest`; the release block moves
- `_dev/coordinated-runs/helpers/prep-payloads.py` (modify) — also writes `release-manifest.json` (D-01)
- `_dev/coordinated-runs/INTEGRATOR-GUIDE.md` (modify) — section 9 manifest bullet: `prep-payloads.py` only for a release, then one `finalize --auto-manifest` call; the empty-index line goes (D-04)

**Files I will NOT touch:** anything under `skills/` (the CLI and the action files already describe auto-manifest), `do-work/runs/*/helpers/` (past run artifacts), `VERSION` and changelogs (integrator; this REQ ships no release).

**Acceptance criteria (restated from REQ):**
- [ ] `git grep -n make-manifests -- _dev skills` prints nothing.
- [ ] Guide section 9 runs `prep-payloads.py` only for a release, then one `finalize --auto-manifest REQ-NNN ... --emit <out>/finalization-manifest.json` call.
- [ ] In a scratch clone, auto-manifest emits a manifest that the finalizer accepts, with and without a release (D-06).
- [ ] The diff deletes more lines than it adds.

## Pre-Flight

**Git:** ✓ Clean outside `do-work/` at `dd03a70d` (main HEAD, the UR-215 claim and run-manifest commits); only the claimed working files, `do-work/working/baseline.json`, the run directory and the untracked `do-work/inbox/` suggestion are changed
**Tests baseline:** ✓ Focused probe green (`bash do-work/runs/work-2026-12-04-180923/REQ-801-preflight-probe.sh`: the 6 existing `finalize --auto-manifest` tests, about 3s); repository gate `bash _dev/tests/maintainer-verify.sh` exit 0 (141s) at `4e2403a4` (REQ-797's review-fix re-merge, run by its integrator). Since that revision only release files (`CHANGELOG.md`, `VERSION`, `skills/do-work/CHANGELOG.md`, `skills/do-work/VERSION`, `skills/do-work/actions/version.md`), one CLI lesson and `do-work/` records changed; no code
**Dependencies:** ✓ None added

*Checked by work action (plan-and-build agent)*
