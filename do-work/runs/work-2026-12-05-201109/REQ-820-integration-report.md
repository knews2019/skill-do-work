# REQ-820 integration report — released 0.335.53

REQ-820 (delete the folded-value refusal and the leading-zero quoting rule) is finalized and released as **0.335.53**. UR-222 is closed.

- **Archive:** `do-work/archive/UR-222/REQ-820-delete-folded-refusal-and-leading-zero-quoting.md`
- **Commits:** run artifacts `b96827e2` (= pre); merge `30907d97532c067bb450714a8a9bc86f84bf6caf` (builder's 4 files plus the brief's line-812 pointer in `core-cli.md`, folded into the merge commit before any gate record); finalization `8f87d8a6163ecb7f4b27226f0d4c8e570a0aa506` (`phase: cleanup_complete`, empty `blocked_paths` and `reason_codes`).
- **TDD:** RED `fa0be622` re-run: folded test fails with the folded-block parse error for `>`, `>-`, `>+`; `0123` case fails with `note: '0123'`. GREEN passes.
- **Acceptance (real CLI, fresh scratch repos):** (a) folded `summary: >-` record: `doctor` and `cleanup --dry-run` print no `BLANKED-RECORD*`; the same repo with pre-REQ code prints `BLANKED-RECORD` and `BLANKED-RECORD-REQUIRES-CONSENT`. (b) `record-commit-hash 0123456` wrote `commit: 0123456` bare; `--verify` → `PROVENANCE-VERIFIED`, exit 0.
- **Gate:** exit 0, 151 s, one run (load 2.95). Probe passed via `advance --probe-file`.
- **Review:** Claude native Agent (general-purpose, foreground, no model override); 95%, Pass. Three minor findings, all verified and report only: line 812 says "reads as `>`" while `>-` reads as `>-` (the line answers the `key: >` question; line 217 is exact); the folded test checks only "no error"; no `0123456` verify unit test (D-03, covered by acceptance b). Restatement sweep clean. Root cause confirmed → one lesson.
- **Heavy lanes (all executed, exit 0, at the merge):** do-work-cli-integrations 78 s, staged-skills 38 s, updater 75 s, installer 39 s.
- **Timing events:** builder-work, handback-merge, verification-gate (gate), review, verification-gate (heavy drain); planning was recorded by the builder. Folded into `## Timing`.
- **Lesson:** one bullet, family `rule-direction-checked-against-callers`, in `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` next to its siblings; `do-work/lessons-index.md` needed no change (family already listed).
- **Cleanup:** `worktree cleanup REQ-820` removed the worktree and branch. `contract-regressions.sh` passed after the closing finalization.
- **Left dirty under ROOT:** only this report (untracked, for the coordinator's checkpoint).
- **Report-only discovered tasks:** none beyond H3 to H11 already recorded in UR-222.
