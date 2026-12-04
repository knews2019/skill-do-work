# REQ-785 integration report (run work-2026-12-04-091316)

REQ-785 (lifecycle moves rewrite links to the moved records) is completed, released as **0.335.18**, and closed UR-205.

- **Archive:** `do-work/archive/UR-205/REQ-785-ur-closure-rewrites-links-to-moved-records.md`.
- **Commits:** pre `b41f5b01`, merge `41b75a3bc3a55f1c8e795f81c5627fa1e5750216`, finalization `ecc90253` (`cleanup_complete`, no blocked paths or reason codes). Plain: `8585b74f` reading-volume anchor, `7642297d` lesson, `a6d62d01` final review wording. D-10 retire.md sentence was `0c66427a` on the builder branch, before the merge.
- **Dogfood: PASS.** The closure rewrote both blob links (REQ-784, REQ-786) in `lessons-do-work-cli.md` plus its index row, inside the finalization commit. Prepare refused once, naming 6 missing `commit_paths`; I added them. contract-regressions, shipped-package-reference-contract and audit-lockins all exit 0 with no hand fix.
- **Gate:** exit 0, 191 s, first run (load 4.55). Probe PASS. RED `b2b2fe6c` re-run by me: all 7 tests failed on missing behavior.
- **Review:** Gemini 4 Neon (high), 93%, Approve. F4 fixed (`_dev/primes/prime-releases.md:13`). M2 rejected (step 3 already states the blob rule). D-12 cost 0.5–1.5 s over 844 files.
- **Heavy (executed, exit 0):** do-work-cli-integrations 93 s, staged-skills 35 s, updater 76 s, installer 33 s.
- **Decisions:** D-13 removed backticks from Go names in Scope and Implementation Summary. D-14 committed the lesson and index after finalization, because a dirty index refuses the closure (F2).
- **Point 9:** reading-volume replay fixed and passing.
- **Lesson:** `canonical-link-outlives-its-target` bullet in `_dev/primes/lessons-releases.md`; tokens 856 → 1061.
- **Cleanup:** worktree removed, branch `-d` deleted (was `0c66427a`).
- **Left dirty:** inbox suggestion file (not mine); this report (untracked by design).

**Discovered tasks (all → report only):**
- F1: clarify's UR closure and defer-gate (`internal/publication/answer.go:400,988`, `defer_gate.go:200`) move records without the rewriter.
- F2: a dirty document in `commit_paths` refuses a closing finalization, and prepare's error drops the paths.
- F3: no prepare check for a rewritten document that is also a release target (cannot fire today).
- M1: no tests for unreadable-doc refusal, malformed index row, retire blob hold. M3: CLI lessons routing omits markdownlinks.
- Builder D-04: retire leaves lessons-index tokens stale.
