# REQ-801 hand-back (plan-and-build agent)

Route B. Branch `worktree-agent-REQ-801-coordinated-runs-finalize-auto-manifest`, tip `84dab63f`, base `a67a3d44`.

## Commits

- `84dab63f` [REQ-801] integrators build the finalization manifest with finalize --auto-manifest

No RED commit: the REQ changes no Go code, so there is no test to commit first (REQ D-05). The red-green evidence is the GREEN probe below.

## Files

- `_dev/coordinated-runs/helpers/make-manifests.py` (deleted) — the finalization half is replaced by `finalize --auto-manifest`; the release block moved.
- `_dev/coordinated-runs/helpers/prep-payloads.py` (modified) — also writes `<out>/release-manifest.json`; argv unchanged.
- `_dev/coordinated-runs/INTEGRATOR-GUIDE.md` (modified) — section 9 only: the make-manifests bullet became a "Release payloads (release only)" bullet and a "Manifest" bullet with one `finalize --auto-manifest` call; the "index must be empty" line is gone (auto-manifest refuses a staged index and names the paths).

Diff: 3 files, 20 insertions, 56 deletions.

## Scope changes

None. The three files match `## Scope`. Section 10 of the guide is untouched, so REQ-802's guide edits should merge cleanly.

## Red-green evidence

`bash do-work/runs/work-2026-12-04-180923/REQ-801-probe.sh`:
- At base (ROOT main `dd03a70d`): exit 1, "make-manifests is still referenced or present" (prints `INTEGRATOR-GUIDE.md:62` and `make-manifests.py:3`).
- At the tip (run in the worktree): exit 0, "no make-manifests reference, guide section 9 uses auto-manifest, release manifest digests match".

## Verification

- End-to-end proof (REQ D-06), two scratch clones of ROOT main `dd03a70d` under the scratch folder, each with the branch diff applied as one commit used as `--implementation-hash`:
  - No release: `finalize --auto-manifest REQ-801 --transition complete --terminal-status completed --message-file … --provenance supplied_commit --implementation-hash <commit> --emit …` → `FINALIZATION-MANIFEST-EMITTED`, commit_paths `do-work/CHECKPOINT.md`, the flat archive path, the working REQ; then `finalize --manifest <emitted>` → `FINALIZATION-COMPLETE`, phase `cleanup_complete`, empty reason codes and blocked paths. No `NO_RELEASE`, no placeholder payloads.
  - Release (the clone's commit also touched one shipped file, so the release guard has a shipped change): `prep-payloads.py` printed `0.335.31 0.335.32` and wrote `release-manifest.json`; auto-manifest with `--release-manifest` emitted, adding the five release files to commit_paths; `finalize --manifest` → `cleanup_complete`, VERSION `0.335.32`, both changelogs identical with the new entry.
- `bash _dev/tests/contract-regressions.sh` in the worktree: exit 0, 30 s.
- `python3 -m py_compile _dev/coordinated-runs/helpers/prep-payloads.py`: ok. `git grep -n make-manifests -- _dev skills`: no output.
- Pre-flight probe (6 existing auto-manifest Go tests): green at main HEAD, about 3 s. No Go code changed, so no Go suite was rerun.
- Kanban prime: not applicable (no board change).

## P-A-U

- PLAN: delete `make-manifests.py`, move its release block into `prep-payloads.py`, rewrite guide section 9 around one `finalize --auto-manifest` call (REQ D-01 to D-06).
- APPLY: done as planned in `84dab63f`; three files, nothing else.
- UNIFY: `git show --stat 84dab63f` (3 files, +20 −56); read each changed file; no debug artifacts; `py_compile` ok; contract regressions exit 0; GREEN probe exit 0; both scratch finalizations `cleanup_complete`.

## Decisions

From the REQ (`## Decisions`), the ones the integrator must know:
- D-01: `prep-payloads.py` keeps its argv and writes `release-manifest.json`; no release `commit_message` (finalization clears it); `entry_title` is the entry heading without `## `.
- D-02 / D-07: no `--writer`; the default label equals the claim writer for ROOT, and the scratch finalizations passed even with a different label.
- D-04: one `--earlier-merge-hash` per earlier merge of the REQ is now in the guide.
- This REQ changes only `_dev/` files, so it finalizes with no release (the RELEASE-WITHOUT-SHIPPED-CHANGE rule in `_dev/primes/prime-releases.md`). Its own integrator should use the new section 9 as merged: skip `prep-payloads.py`, pass no `--release-manifest`.

## Discovered Tasks

none

## Proposed CHANGELOG entry

None: no release. Maintainer-only files changed (`_dev/`). What changes for an installed copy: nothing.

## Proposed lesson

none
