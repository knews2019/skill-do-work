# REQ-788 integration report (run work-2026-12-04-103429)

REQ-788 (clarify answers and the defer gate rewrite links to the records they move, through one shared planner) is completed and released as **0.335.20**. UR-207 stays open for REQ-789.

- **Archive:** `do-work/archive/REQ-788-clarify-and-defer-gate-rewrite-links-to-moved-records.md` (flat path).
- **Commits:** run artifacts `01bb42a0` (pre), merge `2d7254c1050bc19cc50f72ae0e682d48055d033e`, finalization `169e7f80` (`cleanup_complete`, no blocked paths or reason codes, first try).
- **Gate:** exit 0, 178 s, first run (load 2.96). Probe PASS through `advance`, green record at the merge.
- **RED re-check:** I exported RED `72ea2cc3` and ran the three tests. All three failed on missing behavior, and the package compiled.
- **Review:** Gemini 4 Neon (high), 96%, Approve. Entry-path sweep is clean: every record mover reaches the shared planner, and there is no second planner. I checked F1-F3 against the code. All three are report only (D-11).
- **Heavy (executed, exit 0, no skips):** do-work-cli-integrations 111 s, staged-skills 49 s, updater 77 s, installer 44 s.
- **Timing events:** builder-work, handback-merge, verification-gate (gate), review, verification-gate (heavy drain). `## Timing` folded.
- **Seam for REQ-789:** confirmed. The request-state dirt rule is the inline closure passed to the planner in `skills/do-work/tools/do-work-cli/internal/requeststate/state_plan.go` lines 498-511.
- **Lesson:** a `guard-on-one-entry-path` bullet sits beside the REQ-784 bullet in `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (blob link, like its siblings). Tokens went from 28933 to 29101, and it shipped in the finalization commit. D-12 explains why I used this family and not the brief's releases family.
- **Decisions:** D-11 (findings report only, builder D-08 wording accepted), D-12 (lesson family).
- **Cleanup:** worktree removed, branch deleted with `-d` (was `c26470a6`). `contract-regressions.sh` exit 0, no link fix needed.
- **Left dirty:** the inbox suggestion file (not mine) and this report (untracked by design).

**Discovered tasks (all → report only):**
- F1: LINK-REWRITE-BLOCKED says "the transition ... run the transition again" even for clarify and defer-gate refusals. A later change could pass the command noun into the reason.
- F2: the publication dirt check compares the worktree with HEAD. A staged-then-reverted linking document passes the plan check, and the Git transaction refuses it later.
- F3 (nit): the publication hook asks Git again whether each rewrite path is tracked, though the classifier already returned that list.
- No test covers a defer gate refused by a dirty linking document. It is safe by reading the code (the finalizer refuses before the defer gate accepts dirt), but nothing pins it.
- Builder note: `toolboxcommands/report_organize.go:657` is a second link model, for reports in `ai-reports/`. It could be folded into one model in a later REQ.
