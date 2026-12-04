# REQ-784 integration report (run work-2026-12-04-091316)

REQ-784 (the release guard judges every listed merge of a REQ) is completed, archived and released as **0.335.17**.

- **Archive:** `do-work/archive/REQ-784-release-guard-judges-every-merge-of-a-req.md` (flat; UR-205 stays open, UR_CLOSES=0).
- **Commits:** run artifacts `7c9755f2` (= pre), merge `42198437504a590e3124e89f1dc855e85d71bd63`, finalization `d4f101f8341d8c2538ebcf6fda31364d67411dbb` (phase `cleanup_complete`, no blocked paths, no reason codes). Archived `commit:` = the merge.
- **Dogfood (brief point 2):** not used. The REQ reached main in one merge (no review fix), so the manifest has no `earlier_merge_hashes`.
- **Gate:** `maintainer-verify.sh` at the merge, exit 0, 187 s, first run (1-minute load 3.17). Probe PASS (3 new tests); green gate recorded by `advance`.
- **Red evidence:** I checked out RED `aebae4e4` in the builder worktree: all 3 new tests failed (4 guard subtests, 6 validation subtests, unknown-flag refusal); worktree returned to `7a042b7c`, clean.
- **Review:** Gemini 4 Neon (high), 96%, Approve, 0 important. Its plain-range mutation overlay made the other-work-between-merges control fail, so it is a real pin. Entry-path sweep: one guard caller, three validator callers, one validation path (builder D-12 confirmed); old journals decode (omitempty). Report only: M1, auto-manifest runs the dry planner (with the guard) before the validator, so a bad earlier hash plus a release manifest refuses with a guard code instead of FINALIZATION-AUTO-INPUT (fails closed; order predates this REQ). M2, missing subtests (unresolved valid hex, earlier-merge metadata-only, two-flag round trip); the reviewer covered them by overlay.
- **Heavy lanes (all executed, exit 0):** do-work-cli-integrations 120 s, staged-skills 53 s, updater 72 s, installer 36 s.
- **Timing events:** builder-work, handback-merge, verification-gate (gate), review, verification-gate (heavy drain); folded into `## Timing`.
- **Decisions:** D-13, removed backticks around the field, flag and Go type names in Scope and Implementation Summary (classifier read them as paths).
- **Lesson:** bullet under `guard-on-one-entry-path` in `lessons-do-work-cli.md`, right after the REQ-772 bullet; index tokens 28728 → 28930. `contract-regressions.sh` passed after finalization.
- **Cleanup:** worktree removed, branch `-d` deleted (was `7a042b7c`).
- **Left dirty under ROOT (not mine):** REQ-787's working file and its run files (brief, hand-back, probe, progress log), the inbox suggestion file, this report (untracked by design).
- **Discovered tasks:** none.
