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
required_lessons: [_dev/primes/lessons-releases.md]
write_set: [_dev/coordinated-runs/helpers/make-manifests.py, _dev/coordinated-runs/helpers/prep-payloads.py, _dev/coordinated-runs/INTEGRATOR-GUIDE.md]
related: [REQ-802, REQ-803]
batch: run-5-prose-reduction
claimed_at: 2026-12-04T18:09:22Z
dispatch_at: 2026-12-04T18:09:40Z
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
