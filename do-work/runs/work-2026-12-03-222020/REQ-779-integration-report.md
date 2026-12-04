# REQ-779 integration report (a REQ that changes a rule edits its baseline home at close)

- **Release:** 0.335.12, "Closing a REQ That Changes a Rule Updates Its Requirements File". UR-202 stays open (UR_CLOSES=0). Archive `do-work/archive/REQ-779-rule-change-edits-baseline-home-at-close.md`. Finalization commit `c5ec11e9`, phase `cleanup_complete`, no blocked paths or reason codes.
- **Merge:** pre `85f4fc8e`, merge `34ee5bd7` (builder `6d19a735`, GPT-6.2 Sol). Range: 1 file, `skills/do-work/actions/work-review-reference.md`, +2/-0. No re-merge.
- **Gate:** exit 0 at `34ee5bd7`, 162 s, load 4.44, first run. Green record and probe through `advance`: `BLOCKED-PROBE-SUCCEEDED`, about 29 s.
- **Heavy at `34ee5bd7`:** 1 lane selected and run: `staged-skills` executed, exit 0, 35 s, no skip.
- **Review:** Gemini 4 Neon (high), T3 delegate. 100%, Approve, 0 findings. Named checks all pass: silent without `docs/product-requirements/`, `baseline.md` link resolves, D-01 clause kept (I confirmed the `--extra-path` to `CommitPaths` route in `finalization_auto_manifest.go:58-60,190`), restatement sweep clean, anti-bloat 0.
- **Timing:** recorded hand-back merge (15 s) and heavy drain (35 s), each in the call that ended it. Not recorded: builder-work (D-07: hand-back was 23:15:35Z, long before my entry), the gate span and the review span (D-09: not recorded in their ending call). Folded 5 events. D-08 corrects pre-dispatch D-06: the timing stream lives in `.git/do-work-timing/<run>/`, not the run folder; it held a duplicate planning event.
- **Lesson:** the builder proposed none; no bullet, no index change. `contract-regressions.sh` passed after finalization.
- **Cleanup:** `worktree cleanup REQ-779` removed the worktree and branch. No prune.
- **Left dirty, not mine:** the inbox suggestion, REQ-776's progress log, REQ-782's hand-back and progress log. This report is untracked.
- **Discovered tasks:** none. Report only: the reviewer's suggested live acceptance (close a rule-changing REQ in a project with `areas.md`).
