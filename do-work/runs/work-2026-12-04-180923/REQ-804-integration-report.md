# REQ-804 integration report (gallery sample designs collapse like the month groups)

- **Release:** 0.335.34, "Report Gallery Sample Designs Collapse Like the Month Groups".
- **Archive:** `do-work/archive/UR-216/REQ-804-gallery-sample-designs-collapse.md`. UR-216 is closed: `input.md` moved to `do-work/archive/UR-216/`.
- **Commits:** run artifacts `8d6bd67d` (= pre); merge 1 `f4e61ace`; review fix `b4649faa` on the builder branch; merge 2 `43fc6f45ee866c9ac29b8f8105ec3ff5af6b3e67` (implementation hash, merge 1 passed as `--earlier-merge-hash`); finalization `de6fa727` (`cleanup_complete`, no blocked paths, no reason codes). `finalize --auto-manifest` with `--release-manifest` worked first try.
- **RED:** re-ran the three named tests on an export of `b5b5fb00`. Both new tests fail for the stated reason; the search test passes. D-08 (narrowed no-samples check) still pins the same markup.
- **Qualification:** qualify and scope-drift satisfied; the four Scope files and no others.
- **Gate:** exit 0 at merge 1 (180 s, load 3.3) and at merge 2 (187 s). No budget flake. Probe passes (heavy test PASS, not SKIP).
- **Heavy:** 4 lanes, all executed, exit 0, no skips. At merge 2: do-work-cli-integrations 95 s, staged-skills 40 s, updater 74 s, installer 35 s.
- **Review:** Gemini 4 Neon (high), 94%, Approve. Checks (a)–(h) pass; entry-path sweep clean; anti-bloat 0.
  - F1 (fixed): `decodeURIComponent` on the URL hash ran unguarded at the top of the page script, so a malformed `%` escape (`#%E0%A4%A`) stopped the search and preview dialog at load. The reviewer marked it report only; I fixed it because this change adds the regression and the fix is two lines. A new browser check in `TestAIReportGalleryInPageLinksOpenTheirGroup` failed before the fix and passes after. Re-merged, re-gated, re-drained, and I re-reviewed the 17-line delta.
- **UR-216 Restatement Sweep:** `git grep -n -i "sample design" skills/` finds no stale prose.
- **Timing events:** builder-work, handback-merge, verification-gate x4 (2 gates, 2 heavy drains), review. Folded into `## Timing` (1h 52m 25s observed).
- **Lesson:** new family `absence-check-matches-script-text` in `lessons-do-work-cli.md`; index row updated, Tokens unchanged (10,000).
- **Cleanup:** `worktree cleanup REQ-804` removed the worktree and branch. `contract-regressions.sh` exit 0 after finalization.
- **Left dirty under ROOT (not mine):** REQ-805's working file, its hand-back and probe, and the inbox suggestion file. This report is untracked for the coordinator.
- **Report only:** open a regenerated gallery in Firefox and Safari (the suite finds only Chromium). The tracked `docs/report-gallery/index.html` is not regenerated (D-09).
