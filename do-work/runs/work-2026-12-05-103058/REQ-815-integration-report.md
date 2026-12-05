# REQ-815 integration report (stage-exact-deletion checks the path before it stages anything)

Released 0.335.48. Archive: `do-work/archive/REQ-815-stage-exact-deletion-checks-before-staging.md` (UR-219 stays open; REQ-816 closes it and moves the record).

- Merges (pre `f31277c4`): `11fa09c0` (builder RED `04a9f22b`, GREEN `465ddac4`), then `620ec972` (review fix `926d0c9d`). Finalization commit `4a9309c0` (single commit, no metadata commit).
- RED confirmed by the integrator: `04a9f22b` fails both tests with "refusal changed index", the stated reason.
- Gate: exit 0 at `11fa09c0` (152 s) and at `620ec972` (151 s); probe passed at both. Shell case `stage-exact-deletion.sh` is in no heavy lane, so it was run by hand with `DO_WORK_MAINTAINER_TIER=heavy`: 2 cases, 0 failures.
- Heavy lanes (planner-selected, all executed, exit 0) at `620ec972`: do-work-cli-integrations 79 s, staged-skills 33 s, updater 74 s, installer 36 s. First drain at `11fa09c0` also green (73/33/71/32 s).
- Review: Claude native Agent (general-purpose, foreground, no model override; the builder was Codex), 94%, Approve. Entry-path sweep clean: the only caller is `scripts/stage-exact-deletion.sh` from `commit.md` Step 5; other deletion-staging code does not have the flaw. Index stayed byte-identical for every refused shape; codes and exit codes unchanged except F1.
  - F1 kept (D-05): a path not in the index now reports `DELETION-STAGE-VERIFY-FAILED` instead of `HELPER-USAGE` (exit 2 both); summary and changelog say so.
  - F2 + F3 fixed (D-04): stale `git add` wording in `core-cli.md` and `commit.md`; new `TestStageExactDeletionRefusalLeavesIndexBytesUnchanged` (mutation-checked). Re-merged, re-gated, re-drained.
  - F4 (pre-existing) -> report only: a `git rm --cached` failure reports `HELPER-USAGE`; only a race reaches it.
- Lesson recorded in `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md`, new family `read-only-check-that-writes` (plain `git diff` refreshes and writes the index); lessons-index row updated (Tokens left at 10,000). `contract-regressions.sh` passed after finalization.
- Timing events: builder-work, handback-merge, verification-gate x3 (two gates, one drain event; the first drain is not a separate event), review; folded into `## Timing`.
- Cleanup: `worktree cleanup REQ-815` succeeded; worktree and branch removed.
- Left dirty under ROOT, not committed by me: `do-work/runs/.../REQ-815-progress.log` (final line written after the commit), this report (untracked), `do-work/working/REQ-814/816-*.md` and `do-work/working/baseline.json` (siblings and coordinator).
- Discovered tasks: none. Report-only: F4. `docs/product-requirements/areas.md` untouched (REQ-816 sets the core-cli row; the REQ-814 Known gap line remains).
