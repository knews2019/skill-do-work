REQ-797 (report gallery: same-size covers, month groups, in-page search) is completed and released as **0.335.31**. It closed **UR-213**, its only member.

- **Archive:** `do-work/archive/UR-213/REQ-797-report-gallery-same-size-covers-month-groups-search.md` (input.md moved too).
- **Commits:** pre `61b3ff28`; first merge `fc10725b` (clean, no seams with REQ-798 to REQ-800); review fixes `f2326eb1` re-merged as `4e2403a4`; finalization `ab4642e3` (cleanup_complete on the first try).
- **Qualify:** satisfied. Scope-drift named the D-11 fixture file; D-14 declared it in Scope.
- **Gate:** exit 0 at both merges (188 s at load 4.18, then 141 s at load 3.60). No file over 30 s. Probe 4/4. RED re-checked: all 4 tests fail at `d4b9539c`.
- **Review:** Gemini 4 Neon (high), 94%, Approve. Checks (a) to (f) passed. I fixed 3 findings (D-15). F1: month groups picked up the report kit's boxed `details` style; Chrome showed a 14px radius and weight 750 before the fix and 0px and 400 after. F3: a query the browser restored on reload was not applied. F5: the warning said "1 report previews". F2 and F4 are report only.
- **Heavy lanes at 4e2403a4:** all executed, exit 0, none skipped. do-work-cli-integrations 70 s, staged-skills 32 s, updater 70 s, installer 29 s. The first drain also passed.
- **Timing events:** builder-work, handback-merge, gate ×2, review, heavy drain ×2. `## Timing` folded (54m 37s).
- **Lesson:** one bullet in `lessons-do-work-cli.md`, next to the other bullets of the family guard-on-one-entry-path. lessons-index unchanged. contract-regressions.sh passed with no hand fix.
- **Cleanup:** the worktree is removed and the branch is deleted with -d (was f2326eb1).
- **Left dirty:** `REQ-797-progress.log` (lines written after finalization), this report, and the 2026-12-03 inbox file (not mine).

**Acceptance, cards:** Pass. The scratch repo ran the CLI built from the merge, with Chrome. It captured the 3 HTML previews, skipped Markdown, ignored a stale Markdown PNG and showed stripped text. The second run captured nothing. `Design unavailable` count is 0. The light `--ground` is #ffffff and dark is unchanged. The no-Chromium path is covered by a unit test: it gives one warning with the count and still writes the page. I could not run it for real because Chrome is installed. `--capture-previews <entry>` is unchanged except for D-12's message.
**Acceptance, months and search:** Pass. There are 3 closed groups, newest first: "2 reports", "1 report", then Undated. The search box is `hidden` until the script runs. The filter, "N of M" and Escape are covered by a heavy test that passed in a real Chrome.

**Restatement Sweep (UR-213):** the builder fixed `ai-report.md:298` and `ai-report-guide.md:115`. The reviewer's grep and mine of skills/, docs/ and _dev/primes/ found no other stale gallery prose.

**Discovered tasks (report only):** (1) F2: capture runs before a hand-made gallery page refuses the write. (2) F4: a folder month like 2026-13 creates a second Undated group. (3) A worked report's # permalink points into a closed group; Chrome opens the group, other browsers are not checked.
