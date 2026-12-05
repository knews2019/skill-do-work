Released 0.335.43 (REQ-809, the frontmatter reader refuses a folded block value).

- Archive: `do-work/archive/REQ-809-frontmatter-reader-refuses-folded-scalar.md`
- Commits: run artifacts `da9bd290` (pre), merge `17dd008b`, finalization `029cbd4e` (VERSION, CHANGELOG and mirrors, archive move, CHECKPOINT, calibration log, hand-back, review, progress log).
- Merge: clean, no seams needed. `core-cli.md` auto-merged beside REQ-813's earlier Known gap removal.
- TDD: RED `f749eece` re-run by the integrator, fails with `header ">" parsed; title = ">"` (the stated reason). GREEN passes; probe `probe ok` at the merge.
- Gate: `maintainer-verify.sh` at `17dd008b` exit 0, 171 s, one run (1-minute load 3.6 at start). Green-gate record written.
- Heavy lanes (all executed, exit 0): do-work-cli-integrations 81 s, staged-skills 37 s, updater 82 s, installer 36 s.
- Review: Gemini 4 Neon (high), quick scan, 97% Approve. Entry-path sweep covered every `ParseDocument` caller; writer quotes `>`; no record holds an unquoted `>` value; anti-bloat 0. Two minor findings, both confirmed against the code, both report only: nested map scalars (`decodeIndentedBlock`) still read `>`; the test does not pin quoted `'>'` or mid-string `a>b`.
- Report-only discovered task (from the review sweep, outside core-cli scope): the board's lenient fallback parser (`queue-kanban/frontmatter.go` `lenientFrontmatterFields`) and `bkb_scan.go` still read a folded `>` as `>`.
- Timing events recorded by the integrator: builder-work, handback-merge, verification-gate (gate), verification-gate (heavy drain), review. `fold-timing-summary` folded 31m 35s over 7 events into `## Timing`.
- Lesson: none (the builder proposed none; the review found none that rises to the satellite).
- Worktree and branch removed with `worktree cleanup REQ-809`. `contract-regressions.sh` exit 0 after finalization.
- Left dirty under ROOT, not mine: `do-work/working/baseline.json` and the sibling working REQ files and RUN files of REQ-810..817. This report is untracked for the coordinator to commit.
