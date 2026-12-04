## Review: REQ-801

**Approve** — REQ-801 (coordinated-run finalization through `finalize --auto-manifest`) deletes `make-manifests.py`, moves release-manifest generation into `prep-payloads.py`, and replaces Integrator Guide section 9 cleanly for both release and no-release runs.
Route B | `9dc4d7d8` (`f2cbd968..9dc4d7d8`, 3 files, +20 −56)

### What's built
- `_dev/coordinated-runs/helpers/make-manifests.py` is deleted, ending the `NO_RELEASE=1` crash and removing 52 lines of hand-built manifest code.
- `_dev/coordinated-runs/helpers/prep-payloads.py` keeps its 3-argument interface (`<repo-root> <out-dir> <entry-file>`) and now writes `<out>/release-manifest.json` matching the Go publication decoder.
- `_dev/coordinated-runs/INTEGRATOR-GUIDE.md` section 9 runs `prep-payloads.py` only for a release, then runs one `finalize --auto-manifest` call for both release and no-release integrations.

### Decisions / risks for you
- **D-01 (`entry_title` text):** `prep-payloads.py` sets `entry_title` to the entry heading without `## ` (for example `0.335.33 — Title (2026-12-04)`). Value: keeps the 3-argument helper signature and guarantees uniqueness in `publication/release.go:103`. Risk: because the new version sits inside `entry_title`, `release.go:103` no longer catches a reused bare title phrase from an earlier changelog entry; the integrator still enforces title uniqueness per `_dev/primes/prime-releases.md:7`.

### Findings

**Important:**
- None

**Minor:**
- `_dev/coordinated-runs/INTEGRATOR-GUIDE.md:63` — The closing sentence ("It fills the digests, writer, timestamp and the planner's paths (archive move, UR closure, CHECKPOINT, calibration log) and refuses with the path or input to fix: fix it and call again.") repeats the refusal rule already stated at `_dev/coordinated-runs/INTEGRATOR-GUIDE.md:13` and restates planner internals already documented at `skills/do-work/actions/work-finalization-reference.md:15` — `impact-rule-change` → report only
- `_dev/coordinated-runs/INTEGRATOR-GUIDE.md:61` — Pre-existing bullet `CHANGELOG entry text` has no `(release only)` tag directly above line 62 (`Release payloads (release only)`), so a no-release integrator reads entry instructions before learning the release step is skipped — `impact-rule-change` → report only

**Nit:**
- `_dev/coordinated-runs/INTEGRATOR-GUIDE.md:60` — Pre-existing wording "right before building the manifests" stays plural when a no-release run builds one manifest — `impact-negligible` → report only

### Requirements Checklist
- [x] Delete `_dev/coordinated-runs/helpers/make-manifests.py` and leave zero live references (`git grep -n make-manifests -- _dev skills` empty) — delivered (`make-manifests.py` deleted; 0 hits in `_dev/` and `skills/`).
- [x] Keep `prep-payloads.py` and move the release-manifest JSON block into it with no new helper (UR-215 A1, Capture Decisions, D-01) — delivered (`prep-payloads.py:32-46`).
- [x] Rewrite `_dev/coordinated-runs/INTEGRATOR-GUIDE.md` section 9 so `prep-payloads.py` runs only for a release, followed by one `finalize --auto-manifest REQ-NNN ... --emit <out>/finalization-manifest.json` call with no `NO_RELEASE` or placeholder payloads — delivered (`INTEGRATOR-GUIDE.md:62-63`).
- [x] Drop the empty-index prose rule and add `--earlier-merge-hash` for re-merges (D-04) — delivered (`INTEGRATOR-GUIDE.md:63`).
- [x] Scratch-clone finalization accepts the emitted manifest with and without a release (D-06) — delivered and independently reproduced.
- [x] Diff deletes more lines than it adds (UR-215 batch constraint) — delivered (+20 −56 = −36 lines overall; guide −14 words / −19 bytes).

### Named Checks

**(a) `git grep -n make-manifests -- _dev skills` and live callers — Pass**
- `git grep -n make-manifests -- _dev skills` prints nothing.
- `git grep -n make-manifests -- ':!do-work' ':!ai-reports'` prints nothing.
- Remaining matches in the repository are only allowed history and active REQ-801/UR-215 records (`do-work/runs/*/helpers/`, `do-work/archive/`, `ai-reports/`, `do-work/CHECKPOINT.md:10`, `do-work/user-requests/UR-215/input.md`, `do-work/working/REQ-801-coordinated-runs-finalize-auto-manifest.md`).

**(b) Release manifest schema, payload digests, and D-01 `entry_title` rule — Pass**
- Decoded by `skills/do-work/tools/do-work-cli/internal/publication/publication_manifest.go:19-52` with `decoder.DisallowUnknownFields()` (`:21`) via `adoptReleaseManifest` (`skills/do-work/tools/do-work-cli/internal/finalization/finalization_prepare.go:359-422`).
- Every JSON key and nesting level in `prep-payloads.py:32-46` matches `publication_types.go:19-31, 100-126` with zero unknown fields:
  - Top level: `operation` (`"release"`), `release` object. `commit_message` is omitted (`omitempty` in `publication_types.go:21` and cleared at `finalization_prepare.go:373`).
  - `release`: `maintainer_release` (`true`), `old_version`, `new_version`, `project_owned_targets` (`["VERSION", "CHANGELOG.md"]`), `required_mirrors` (`["skills/do-work/VERSION", "skills/do-work/actions/version.md", "skills/do-work/CHANGELOG.md"]`), `targets` (3 items), `changelogs` (2 items). Ownership partitions all 5 targets cleanly (`publication/release.go:136-210`).
  - Each target in `targets` carries `path`, `expected_payload`, `new_payload`, `old_version`, `new_version`.
  - Each target in `changelogs` carries `path`, `expected_payload`, `new_payload`, `insertion_anchor`, `entry_key`, `entry_title`.
- Every payload (10 `PayloadFile` entries across the 6 written files `VERSION.{old,new}`, `version-md.{old,new}`, `CHANGELOG.{old,new}`) carries `source_path` and lowercase hex `sha256` computed from the file bytes on disk (`prep-payloads.py:32-33`).
- D-01 `entry_title` rule: line 11 asserts `entry.startswith('## ' + new + ' ')`; line 43 slices `entry.splitlines()[0][3:]` (heading without `## `). Line 29 asserts `'## ' + new + ' '` is absent from `CHANGELOG.md`. `publication/release.go:103` is the sole non-test consumer of `EntryTitle` in `do-work-cli` and checks only that `entry_key` and `entry_title` are non-empty, absent from old bytes, and occur once in new bytes.

**(c) Section 9 of `_dev/coordinated-runs/INTEGRATOR-GUIDE.md` — Pass (with 1 pre-existing Minor finding)**
- Lines 62–63 present one flow for both paths: run `prep-payloads.py` only for a release (`No release: skip it.`), then run one `finalize --auto-manifest` call, adding `--release-manifest <out>/release-manifest.json` for a release.
- Zero mentions of `NO_RELEASE` or placeholder payloads (`git grep -n NO_RELEASE -- _dev skills` prints nothing).
- Every flag named on line 63 exists in `skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest.go:39-74`: `--auto-manifest`, `--transition`, `--terminal-status`, `--message-file`, `--provenance`, `--implementation-hash`, `--emit`, `--release-manifest`, repeatable `--earlier-merge-hash`, and repeatable `--extra-path`.
- Minor seam noted above: untouched line 61 (`CHANGELOG entry text`) does not carry `(release only)`.

**(d) Guide length and CLI-refusal restatements — Pass (with 1 Minor finding)**
- `_dev/coordinated-runs/INTEGRATOR-GUIDE.md` shrank from 79 lines / 2,450 words / 17,566 bytes to 79 lines / 2,436 words / 17,547 bytes (−14 words, −19 bytes).
- Old restatements of `FINALIZATION-INDEX-NOT-EMPTY` ("The index must be empty before finalization") and planner archive-path rules are gone.
- Minor seam noted above: line 63's new closing sentence repeats line 13's refusal rule and restates planner fields from `work-finalization-reference.md:15`.

### Entry-Path Sweep
Every live caller, doc, script, and command reaching `make-manifests.py`, `prep-payloads.py`, or Integrator Guide section 9:
1. `_dev/coordinated-runs/DISPATCH-PROMPTS.md:17` — dispatches integrators to `INTEGRATOR-GUIDE.md`. Checked: clean, no mention of `make-manifests.py`.
2. `CLAUDE.md:27` — points `--coordinate` runs to `_dev/coordinated-runs/`. Checked: folder-level pointer, valid.
3. `_dev/coordinated-runs/INTEGRATOR-GUIDE.md:5` — defines `H = ROOT/_dev/coordinated-runs/helpers`. Checked: matches line 62 `H/prep-payloads.py`.
4. `_dev/coordinated-runs/INTEGRATOR-GUIDE.md:61-63` — section 9 release/manifest flow. Checked: line 62 matches `prep-payloads.py` argv and outputs; line 63 flags all exist in `finalization_auto_manifest.go:39-74`; minor prose notes on lines 60, 61, 63 recorded under Findings.
5. `_dev/coordinated-runs/INTEGRATOR-GUIDE.md:66` — section 10 reads `<out>/finalization-manifest.json` via `advance --finalization-manifest`. Checked: matches `--emit` path on line 63.
6. `_dev/coordinated-runs/helpers/prep-payloads.py` — standalone CLI entrypoint (`<repo-root> <out-dir> <entry-file>`, optional `BUMP=minor`). Checked: both patch and minor bumps produce valid `release-manifest.json` and matching `OLD NEW` stdout.
7. `_dev/coordinated-runs/helpers/make-manifests.py` — deleted; 0 callers remain in `_dev/`, `skills/`, or anywhere outside `do-work/` and `ai-reports/`.
8. `skills/do-work/actions/work-finalization-reference.md:15` (and `_dev/tests/instruction-reading-volume.py:158`) — canonical `finalize --auto-manifest` contract. Checked: aligns with section 9 flags and semantics.
9. `do-work/runs/work-2026-12-04-180923/REQ-801-probe.sh` — GREEN probe calling `prep-payloads.py` and checking grep and section 9. Checked: RED at `f2cbd968`, GREEN at `9dc4d7d8`.
10. `do-work/runs/work-2026-12-04-180923/REQ-801-integrate.md:7,14,15,26` — current run brief pointing to `INTEGRATOR-GUIDE.md` and directing the integrator to use the merged section 9. Checked: no broken call (`UR_CLOSES=0` on line 14 is unused brief metadata).
11. `_dev/coordinated-runs/PREDISPATCH-GUIDE.md` and `_dev/coordinated-runs/PLAN-AND-BUILD-GUIDE.md` — read in full; neither references `make-manifests.py`, `prep-payloads.py`, or guide section 9.
12. `do-work/runs/*/helpers/` and `do-work/archive/` — historical run artifacts; explicitly kept by REQ-801 Capture Decisions and Scope.

### Anti-Bloat Count
- **0.** Zero new helpers (1 deleted), zero new CLI options or script arguments (`prep-payloads.py` kept its 3-arg signature; unused `re` import removed), zero extra files outside the 3-file declared write set, and zero decorative tests.

### Acceptance Testing
**Result: Pass** (Implementation and Integration stages exercised)
- Pre-merge RED check: ran `bash do-work/runs/work-2026-12-04-180923/REQ-801-probe.sh` inside a temporary clone checked out at `f2cbd968` → failed (exit 1, `make-manifests` still present).
- Merged GREEN check: ran `bash do-work/runs/work-2026-12-04-180923/REQ-801-probe.sh` at `9dc4d7d8` → exit 0 (`no make-manifests reference, guide section 9 uses auto-manifest, release manifest digests match`).
- Syntax check: `uv run python3 -m py_compile _dev/coordinated-runs/helpers/prep-payloads.py` → exit 0 (cleaned temporary `__pycache__`).
- End-to-end no-release test in temporary scratch clone of `9dc4d7d8`: `finalize --auto-manifest REQ-801 ... --emit` returned `FINALIZATION-MANIFEST-EMITTED` (planner supplied `do-work/CHECKPOINT.md`, flat archive path, `do-work/calibration-log.tsv`, working REQ); `finalize --manifest` returned `FINALIZATION-COMPLETE`, phase `cleanup_complete`, empty `reason_codes`.
- End-to-end release test in temporary scratch clone (with 1 shipped commit under `skills/do-work/README.md`): `prep-payloads.py` printed `0.335.32 0.335.33` and wrote `release-manifest.json`; `finalize --auto-manifest ... --release-manifest` emitted all 5 release targets plus lifecycle paths; `finalize --manifest` returned `FINALIZATION-COMPLETE`, phase `cleanup_complete`, empty `reason_codes`; `VERSION` and `skills/do-work/VERSION` both read `0.335.33`; root and mirror `CHANGELOG.md` were byte-identical.
- Minor-bump check: `BUMP=minor` on `prep-payloads.py` printed `0.335.32 0.336.0` and wrote `entry_title: "0.336.0 — Minor Bump Check (2026-12-04)"`.

### Suggested Additional Testing
- **Live acceptance (unassessed):** Finalize REQ-801 itself in ROOT using the merged section 9 no-release flow (`finalize --auto-manifest` without `prep-payloads.py` or `--release-manifest`, then `advance --finalization-manifest`), and verify a release run (such as REQ-802 if it ships changes) exercises `prep-payloads.py` + `--release-manifest` live.
- **Edge case:** Run one re-merged REQ with `--earlier-merge-hash` per section 9 to confirm the guide wording matches a real multi-merge finalization.

### Scores (on the record — not the headline)

**Overall: 97%**

| Dimension | Score | Notes |
|-----------|-------|-------|
| Requirements | 100% | All REQ-801 and UR-215 A1 requirements delivered with net deletion |
| Code Quality | 93% | Clean Python and exact Go schema match; 2 minor prose seams in guide section 9 |
| Test Adequacy | 95% | Probe verified RED/GREEN and scratch clones verified both paths; probe checks JSON in Python rather than invoking Go decoder directly |
| Scope | 100% | Exact 3-file write set, 0 bloat, D-01 to D-07 documented |
| Risk | None | Maintainer-only `_dev/` files; strict Go schema and digest checks enforce correctness |
| Acceptance | Pass | Implementation and Integration stages verified end-to-end in scratch clones |

### Follow-ups created
- None (3 findings report only)

## Review

**Overall: 97%** | 2026-12-04T18:50:14Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 93% |
| Test Adequacy | 95% |
| Scope | 100% |
| Risk | None |
| Acceptance | Pass |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
- None

**Minor findings:** `_dev/coordinated-runs/INTEGRATOR-GUIDE.md:63` closing sentence repeats line 13's refusal rule and restates planner internals from `work-finalization-reference.md:15` — `impact-rule-change` → report only; `_dev/coordinated-runs/INTEGRATOR-GUIDE.md:61` pre-existing `CHANGELOG entry text` bullet lacks `(release only)` above line 62 — `impact-rule-change` → report only; (Nit) `_dev/coordinated-runs/INTEGRATOR-GUIDE.md:60` pre-existing plural "manifests" — `impact-negligible` → report only
**Acceptance:** Pass — Implementation and Integration stages verified (`REQ-801-probe.sh` RED at `f2cbd968` and GREEN at `9dc4d7d8`; scratch-clone no-release and release `finalize --auto-manifest` + `finalize --manifest` both reached `cleanup_complete`; `BUMP=minor` verified).
**Restatement sweep:** redefined coordinated-run manifest generation (`make-manifests.py` deleted, `prep-payloads.py` writes `release-manifest.json`, `INTEGRATOR-GUIDE.md` section 9 uses `finalize --auto-manifest`)
**Suggested testing:** 2 items
**Follow-ups created:** None (3 findings report only)

*Reviewed by review-work action*
