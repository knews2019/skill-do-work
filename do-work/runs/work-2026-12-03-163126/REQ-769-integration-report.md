# REQ-769 integration report (cleanup Pass 5: hidden tracked edits, invoking-checkout claims, offline locked worktree)

- **Release:** 0.335.2 (patch), "Cleanup Keeps a Checkout With Hidden Edits and Passes an Offline Locked Worktree". Committed by the finalization commit `[REQ-769] complete: … (0.335.2)`.
- **Archive:** `do-work/archive/REQ-769-cleanup-pass-5-hidden-edits-invoking-checkout-offline-locked-worktree.md` (flat; UR-199 stays open for REQ-770).
- **Merges:** pre `19eb9e1d`; first merge `4cccab39`; review fix `915db62a` on the builder branch, re-merged at `78664bf3` (the recorded implementation commit).
- **Review:** Gemini 4 Neon, 95%, Approve. Two minor findings, both verified true. F1 (no clean test with a present flagged file, so the hash path never ran clean) was fixed with a control subtest; a mutation check confirmed it fails when every flagged file is treated as dirty. F2 (`worktree cleanup` suggests `git status --short` for a hidden edit, which prints nothing) is report only.
- **Gate:** green at both merges (167 s at load 3.91, 169 s at load 4.88). The green record is at `78664bf3`.
- **Heavy lanes at `78664bf3`:** do-work-cli-integrations 82 s, staged-skills 35 s, updater 73 s, installer 30 s, all executed and exit 0, none skipped. They were also green at `4cccab39`.
- **Timing events:** handback-merge, verification-gate ×2, review, heavy drain. Builder-work was skipped because the coordinator had already recorded it.
- **Decisions:** D-10 keeps the blob comparison, so an executable-bit-only change on a flagged file is not detected and no content is lost.
- **Report-only discovered tasks:** (1) detect a mode-only change on a flagged file; (2) give a `git ls-files -v` hint for a hidden-edit `WORKTREE-DIRTY`.
- **Lesson:** `guard-on-one-entry-path` bullet in `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md`, beside REQ-722. The index row was refreshed to 26763 tokens. Note for the REQ-770 integrator: closing UR-199 may move this REQ into `do-work/archive/UR-199/`, and the lesson link uses the flat path. REQ-509's link already shows this stale pattern.
- **Left dirty:** REQ-770's untracked run files (`REQ-770-handback.md`, `REQ-770-progress.log`) belong to the sibling and were not touched.
