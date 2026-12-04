REQ-793 (link-rewrite refusal names each caller's retry; stakeholder-answers Step 7 says "planned targets") is completed and released as **0.335.25**. It closed UR-209.

- **Archive:** `do-work/archive/UR-209/REQ-793-link-refusal-names-caller-retry.md`.
- **Commits:** run artifacts `aec36e3a` (pre), merge `b7b7dab604fe6f6402f264d1155746aa6ad30d1e` (clean, no seams), finalization `e146ca04` (`cleanup_complete`, no blocked paths or reason codes, first try).
- **RED re-check:** all four named tests fail at RED `21f37ad5` with "run the transition again".
- **Gate:** exit 0, 168 s, first run (load 4.97). Probe passed through `advance`; green gate recorded.
- **Review:** Gemini 4 Neon (high), 98%, Approve. Checks (a)-(h) and entry-path sweep passed, no bloat; hold and unblock never move a file, so "the hold-archive-collision command" cannot appear. Nothing rejected.
- **Heavy (executed, exit 0, no skips):** do-work-cli-integrations 92 s, staged-skills 38 s, updater 75 s, installer 33 s.
- **Lesson:** one bullet in `lessons-do-work-cli.md` (family guard-on-one-entry-path, after REQ-792), linking the UR-209 path; index row 29915 to 30201 tokens. Contract checks pass after finalization with no hand fix.
- **Timing:** builder-work, handback-merge, gate, review, heavy drain recorded; `## Timing` folded (25m 35s).
- **Cleanup:** worktree removed; branch deleted with `-d` (was `1ad0baa6`).
- **Left dirty (not mine):** the inbox suggestion file; this report (untracked by design).

**Restatement Sweep (UR-209), D-12:**
- (a) REQ-791: fixed 3 sentences that still said mixed stale runs are refused: `skills/do-work/actions/cleanup.md` (Pass 4 revalidation + split paragraph), `skills/do-work/docs/cleanup-guide.md` ("Mixed or durable dirty targets" now scoped to consumed runs), `lessons-do-work-cli.md` (the non-rollback-deletion bullet). In `e146ca04`.
- (b) REQ-792: no contradiction. `retire.md` Step 4 omits the token refresh (F5): report only.
- (c) REQ-793: no shipped copy of "run the transition again" or "stages only its declared paths" outside history. `capture.md:216` is still true (D-09).

**Discovered tasks (all → report only):**
- F1 (narrows the builder's lifecycleadvance gap): advance claim, recover and recover-finalization name the inner commands claim, recover-claim and finalize. All are real commands, but not the wrapper the user ran.
- F5: `retire.md` Step 4 could say that retire refreshes lessons-index Tokens cells (REQ-792).
