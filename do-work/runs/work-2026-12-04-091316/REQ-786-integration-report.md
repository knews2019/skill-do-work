# REQ-786 integration report (run work-2026-12-04-091316)

REQ-786 (a test pins that a second `retire --commit` appends to `retired.md` and rolls back to it) is completed and archived. No release.

- **Release:** none (test-only, D-04). VERSION stays 0.335.16. Finalized with `NO_RELEASE=1`; `make-manifests.py` still hashes the release payloads before it checks `NO_RELEASE`, so I gave it empty placeholder payload files in my scratch folder (unused, no release manifest written).
- **Archive:** `do-work/archive/REQ-786-retire-second-run-append-test.md` (flat; UR-205 stays open).
- **Commits:** run artifacts `e7d77a71` (= pre), merge `2a7bb6ca831260d601a574291373a793651557ec`, finalization `c3ea1a14f3c1df50ea3a93142b3138842b064de8` (phase `cleanup_complete`, no blocked paths, no reason codes).
- **Gate:** `maintainer-verify.sh` at the merge, exit 0, 182 s, first run (1-minute load 4.96). Probe PASS for both tests; green gate recorded by `advance`.
- **Red evidence:** I re-ran M1 (prepend the batch, `retire_plan.go:644`) in the builder worktree: only the append test failed (`retire_test.go:663`); reverted, worktree clean.
- **Review:** Gemini 4 Neon (high), 100%, Approve, 0 findings. Entry-path sweep: `writeRetiredList` is the only writer; create, append and both rollbacks are now covered. D-07 judged a real pin by reviewer and me. Report only: no test for a second run against an empty `retired.md` or one without a final newline (`retire_plan.go:637-643`).
- **Heavy lanes (all executed, exit 0):** do-work-cli-integrations 121 s, staged-skills 45 s, updater 76 s, installer 36 s.
- **Timing events:** builder-work, handback-merge, verification-gate (gate), review, verification-gate (heavy drain); folded into `## Timing`.
- **Decisions:** D-08 — removed backticks around Go identifiers in Scope and Implementation Summary; the classifier read them as paths.
- **Lesson:** bullet added under `assertion-passes-when-feature-is-dead` in `lessons-do-work-cli.md` beside REQ-776; index tokens 28513 → 28728. `contract-regressions.sh` passed after finalization.
- **Cleanup:** worktree removed, branch `-d` deleted (was `47ef7cb7`).
- **Left dirty under ROOT (not mine):** REQ-784/785 hand-backs and progress logs, the inbox suggestion file, this report (untracked by design).
- **Note:** another session committed `3376847c` (UR-206 capture of REQ-787) on main during my run, between my merge and finalization. It touched no file of mine.
- **Discovered tasks:** none.
