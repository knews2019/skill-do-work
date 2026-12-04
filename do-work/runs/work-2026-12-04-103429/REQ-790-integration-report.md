# REQ-790 integration report (run work-2026-12-04-103429)

REQ-790 (auto-manifest checks provenance and earlier merges before its dry run) is completed and released as **0.335.22**. Its finalization closed UR-208, and REQ-790 was the run's last member.

- **Archive:** `do-work/archive/UR-208/REQ-790-auto-manifest-checks-provenance-before-dry-run.md`. UR-208 `input.md` moved to `do-work/archive/UR-208/`.
- **Commits:** run artifacts `6c3dc20e` (pre), merge `dd364ee9c6c09692289d47cd03c7409a1b4d3374`, finalization `9f27f05d` (`cleanup_complete`, empty blocked paths and reason codes, first try).
- **Lesson in the closing finalization:** the bullet in `lessons-do-work-cli.md` (family commit-preflight-before-side-effect, beside its siblings), the index refresh (Tokens 29262 to 29486) and the F1 prime fix all went into `9f27f05d`. No post-finalization commit. `contract-regressions.sh` exit 0.
- **Gate:** exit 0, 163 s, first run (load 2.39). The probe passed through `advance`, and the green record holds the merge.
- **RED re-check:** I exported RED `dc7a61dc`. All three auto-manifest subtests failed with FINALIZATION-PREPARE-REFUSED. The two coverage tests passed, as D-05 says.
- **Review:** Gemini 4 Neon (high), 98%, Approve. Checks (a) to (d), the entry-path sweep and the Restatement Sweep ran, with no bloat. F1 (the `prime-releases.md` trap bullet named only lifecycle moves as rewriting links): fixed in the finalization. F2 (stakeholder-answers Step 7 "declared paths"): rejected as stale, because the JSON target list carries the rewrites (D-10). F3: report only.
- **Decisions:** D-09: the wider early refusal code (unknown provenance mode, bad implementation hash) is intended, and no caller depended on the old code. D-10: Restatement Sweep results.
- **Heavy (executed, exit 0, no skips):** do-work-cli-integrations 73 s, staged-skills 33 s, updater 71 s, installer 30 s.
- **Timing events:** builder-work, handback-merge, verification-gate (gate), review, verification-gate (heavy drain), with `## Timing` folded. A finalization event was recorded after the fold.
- **Cleanup:** I removed the worktree and deleted the branch with `-d` (it was `291173bc`).
- **Left dirty:** the inbox suggestion file (not mine) and this report (untracked by design).

**Discovered tasks (all → report only):**
- F2: say "planned targets" in `skills/do-work/actions/stakeholder-answers.md` Step 7, because the target list includes link rewrites since 0.335.20.
- F3: add a guarded-fixture auto-manifest subtest for an unknown provenance mode and a bad implementation hash.
