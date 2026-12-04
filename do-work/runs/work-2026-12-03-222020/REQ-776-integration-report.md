# REQ-776 integration report (retire command; show prints a retired file)

- **Release:** 0.335.14, "Retire Removes Old Covered Requests From the Archive". UR-202 stays open. Archive `do-work/archive/REQ-776-retire-command-removes-old-covered-archived-urs.md`. Finalization `139588c2`, `cleanup_complete`, no blocked paths or reason codes.
- **Merges:** pre `543dfab7`. Merge 1 `1c9c7380` (builder `a1331559`), no conflict. Merge 2 `e1205c24` (my fix `58cddecf`). `commit:` is `e1205c24`, which ships Go code.
- **Gate:** exit 0 at `1c9c7380` (163 s, load 4.84) and at `e1205c24` (153 s, load 4.82). The probe passed through `advance`. Green record written for `e1205c24`.
- **Heavy at `e1205c24`:** 6 lanes executed, exit 0, no skips: queue-kanban-javascript 6 s, queue-kanban-browser 73 s, do-work-cli-integrations 69 s, staged-skills 31 s, updater 68 s, installer 29 s.
- **Review:** Gemini 4 Neon, 96%, Approve, checks (a) to (f) pass. M1 FIXED (D-32): membership used `==`, so a queued REQ naming `UR-1` did not hold `UR-001/`. A new subtest failed before the fix and passes after. M2, M3, N1 report only (no second-run append test; dry run misses a staged asset `git mv`, which `--commit` still refuses; one dead literal).
- **Safety:** `retire --dry-run` in ROOT refused with `RETIRE-AREA-MAP-MISSING` (D-31). `--commit` ran only in test fixtures.
- **Timing:** recorded the hand-back merge and the first gate. Not recorded (D-30, D-33): builder-work, the review, the re-gate and both drains.
- **Lesson:** `assertion-passes-when-feature-is-dead` bullet in `lessons-do-work-cli.md`. Index row 28091 → 28252 tokens. `contract-regressions.sh` passed after finalization.
- **Cleanup:** `worktree cleanup REQ-776`; no prune.
- **Left dirty, not mine:** the `do-work/inbox/` suggestion. This report is untracked.
- **Report only:** D-23 (reference-style links not rewritten), D-17 (absolute-URL lesson links break if this repo retires a UR).
- **REQ-780 seam:** `skills/do-work/SKILL.md:45` `` | `retire`, `retire old requests`, `show a retired REQ` | `./actions/retire.md` ``; `SKILL.md:4` hint `| cleanup | retire [--older-than Nd] | commit |`; `skills/do-work/actions/help.md:25` `  do-work retire [--older-than Nd]  Remove old finished URs whose areas the baseline covers`.
