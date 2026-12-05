# REQ-809 integrator brief — run work-2026-12-05-103058

- REQ: REQ-809 (the frontmatter reader refuses a folded block value instead of misreading it)
- REQ path: do-work/working/REQ-809-frontmatter-reader-refuses-folded-scalar.md
- UR: UR-219 (do-work/user-requests/UR-219/input.md). UR-219 has ten members: REQ-808 (another session, finalized 0.335.41) and REQ-809..816 (this run).
- Run dir: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-05-103058/
- Shared guide (read it fully first, from main at your start): _dev/coordinated-runs/INTEGRATOR-GUIDE.md; helpers in _dev/coordinated-runs/helpers/ (gate.sh and heavy.sh take the run id first: work-2026-12-05-103058). The run's gate checkout `.git/work-run-work-2026-12-05-103058/drain-head` exists; never create or remove it.
- Hand-back: do-work/runs/work-2026-12-05-103058/REQ-809-handback.md (read it fully)
- Operative name / branch: worktree-agent-REQ-809-frontmatter-reader-refuses-folded-scalar (base 010bab90, tip e44a4863 (RED f749eece, GREEN e44a4863))
- Worktree: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-809-frontmatter-reader-refuses-folded-scalar
- Builder: Claude Opus 5.5 (high), one plan-and-build agent (it recorded pre-flight itself if its route needs one).
- Dispatch instant (for the builder-work timing event): 2026-12-05T10:32:46Z. `dispatch_at` is already stamped in the REQ.
- Route: A (no pre-flight, by design) · tdd: true. Read the REQ's decisions: D-02 (every unquoted value starting with `>` is refused, not only `>`, `>-`, `>+`; no new error type) and D-05 (`docs/product-requirements/core-cli.md` joined write_set; the GREEN commit removes the REQ-809 Known gap line and adds the new test to the Proof line) matter to you.
- Closes its UR: NO (other UR-219 members are still open).
- Release: yes, patch (shipped CLI Go code). Re-read VERSION right before prep-payloads; REQ-808 (0.335.41) and REQ-813 (0.335.42) already released.
- Members finalized before you: REQ-813 (0.335.42, `e8563231`); REQ-808 (another session, 0.335.41, `cef0d408`). Members still in flight: REQ-810, REQ-811, REQ-812 (built, integrating after you, one at a time); REQ-814, REQ-815, REQ-816, REQ-817 (second-wave builders in their own worktrees; they write their own working REQ files and RUN/REQ-81[4-7]-* files). Never stage their files. REQ-808 belongs to another session: never touch its files.
- Last successful integration of its UR: NO.
- Mid-run addendum text: none
- Private scratch folder: /private/tmp/claude-501/-Users-t2-Desktop-e1-experimental-repos-skill-do-work2/af1618c6-6203-4459-b2ba-f86a6b4a1877/scratchpad/integ-REQ-809/ (create it; delete nothing outside it).
- Do NOT run Step 10 (no loop, no `advance --checkpoint`, no `recover`). Nothing under /Users/t2/.claude/ is ever edited. Never push.
- Commit by exact path only (`git commit <paths> -m ...` form when the tree may be shared); other sessions are live in this checkout.

## Points specific to this REQ (rigor matched to size)

1. Probe: `--probe-file do-work/runs/work-2026-12-05-103058/REQ-809-probe.sh`.
2. Heavy lanes: run exactly the lanes the classifier selects; add none on your own. A skip is not a pass.
3. Reviewer: the builder was Claude, so use the guide's Gemini reviewer (one focused quick scan, Route A). Ask it, by name, for the entry-path sweep (every other caller or entry path that reaches the same behavior) and to check: (a) a value starting with `>` fails the parse with an error naming the field and line, in every reader that parses REQ frontmatter (strict reader, board parser if it shares the path, `frontmatter get`, `advance` selection); (b) a quoted `">"` value and a value containing `>` later in the string are still read; (c) REQ-808 (another session, merged at b21dae95) changed the frontmatter WRITER in the same area: check the writer always quotes a leading `>` so a written file reads back; (d) the D-02 widening refuses nothing a real record holds (`git grep -n "^[a-z_]*: >" do-work/` finds nothing).
4. TDD: confirm the RED commit fails for the stated reason.
5. Gate: machine load from other sessions is high. Check `uptime`; if the 1-minute load is above 10, wait inside ONE Bash loop until it drops (`until [ "$(sysctl -n vm.loadavg | awk '{print int($2)}')" -lt 10 ]; do sleep 30; done`) before the gate. A red only on a per-file time budget is the known load flake: rerun once and record both.
6. After finalization, state the released version on the report's first line.
7. Lesson: only if the review finds a real one.
8. Product-requirements note: `docs/product-requirements/core-cli.md` keeps one Known gap line per open UR-219 REQ; REQ-813 (integrated before you, if finalized) also removed its line, so expect a trivial merge conflict there. `docs/product-requirements/areas.md` stays untouched (the last UR-219 member to remove a Known gap line sets the core-cli row).

