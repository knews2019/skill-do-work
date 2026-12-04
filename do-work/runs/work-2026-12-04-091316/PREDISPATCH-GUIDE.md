# Pre-dispatch guide — run work-2026-12-04-091316, UR-205 (follow-ups from the UR-202 run: release guard reads every merge of a REQ, UR closure rewrites links, retire second-run append test)

ROOT = /Users/t2/Desktop/e1-experimental-repos/skill-do-work2 (the main checkout; you work here, never in a worktree)
RUN = ROOT/do-work/runs/work-2026-12-04-091316
CLI = `bash ROOT/skills/do-work/tools/do-work-cli.sh --repo-root ROOT --format json <command> ...` (always `--format json`; read `findings[].code`, `advance.phase`, `advance.missing_evidence`; a refusal names the missing input: fix it and call again).

You are the pre-dispatch agent for ONE REQ (named in your prompt). The coordinator (the main session) claimed it already. You take it from Triage to a ready builder brief. You do not build, you do not dispatch, you do not integrate. Another pre-dispatch agent works on the sibling REQ at the same time; you never touch its files.

## What you do, in order

Follow `ROOT/skills/do-work/actions/work.md` from Step 3 (Triage) through **Pre-Build Evidence Judgment**, for your REQ only, and read only the `work-reference.md` / `fan-out-reference.md` sections those steps name. Drive every step with the read-only `advance REQ-NNN --request-path do-work/working/<file>.md` classifier: it names the phase and the missing evidence.

1. Read the REQ fully and its UR `input.md` (`do-work/user-requests/UR-205/input.md`; its table maps findings F1, F2, F4 to REQs; the evidence files it cites live in `do-work/runs/work-2026-12-03-222020/`). Use `git log --oneline -- <file>` to find archived REQs that touched the same files, and read their `## Lessons Learned`.
2. Step 3 Triage: write `route:` in frontmatter and `## Triage`. Step 3.5: open questions get best judgment, never a question to the user; record each as a decision (D-01, ...) in the REQ.
3. Estimate: `advance REQ-NNN --request-path P -- --route B --write-set 6 --subsystems 1 --acceptance 4` (integers: counts, not lists; use your own counts). Persist the returned `estimate:` block in frontmatter BEFORE writing `## Plan`, with a fresh `calculated_at`. `effort_estimate:` contains `estimate:`: match `\nestimate:` at line start.
4. `## Plan` (Route C: Step 4 planning; Routes A/B: the short Plan skip note work.md asks for).
5. Step 5: Required-Lessons consult (all routes); `## Exploration` for Routes B/C, with concrete file:line pointers into the code at main HEAD.
6. Step 5.5 Scope (Routes B/C). Traps: every backticked token in a "Files I will touch" bullet is read as a path, so keep commands and flags out of backticks there; and bare (un-backticked) paths are not read at all, so backtick every path. The scope-drift gate compares Scope bullets with Implementation Summary bullets. Include `VERSION`, `skills/do-work/CHANGELOG.md` and the other release paths only if the classifier asks; the integrator writes the release. `frontmatter set REQ-NNN write_set "[...]"` writes a quoted string; edit the `write_set:` line by hand instead.
7. Pre-Build Evidence Judgment (Routes B/C): write `RUN/REQ-NNN-preflight-probe.sh` (the focused pre-build baseline: the existing tests of the package functions you will change, by name, `go test -run '<names>'`) and run it once yourself at the current main HEAD. **Do NOT record pre-flight with advance and do NOT run `_dev/tests/maintainer-verify.sh`.** The coordinator runs the repository gate once and records pre-flight for both REQs serially, because pre-flight rewrites the shared `do-work/working/baseline.json`. Stop there: advance should report phase `preflight`.
8. Write `RUN/REQ-NNN-probe.sh`: the GREEN focused probe the integrator's test gate runs (`-- --probe-file`). Rules: `#!/usr/bin/env bash`, `set -euo pipefail`, paths relative to `git rev-parse --show-toplevel` so it checks whichever tree it runs in, under 30 s, names only this REQ's new tests (never a whole Go package: `go test -count=1 -run '<names>' ./internal/<pkg>/`), asserts PASS lines for each named test (a skip is not a pass), here-strings (`grep -q ... <<<"$output"`) never `| grep -q` (the quiet-grep audit rejects it), no process substitution (advance runs probes via `sh -c`). Fix the new test names now and write them into the brief as a decision, so the builder uses exactly those names. Check the probe with `bash ROOT/_dev/tests/quiet-grep-pipeline-audit.sh` (read the script first to see whether it scans tracked files only; comply by hand if it cannot see an untracked probe). At base the GREEN probe is expected to fail; say so in the brief.
9. Write `RUN/REQ-NNN-brief.md`, the builder brief. Model it on `ROOT/do-work/runs/work-2026-12-03-222020/REQ-783-brief.md` (read it in full for the shape), with these values for this wave:
   - Operative name / branch: `worktree-agent-<REQ file basename without .md>` (that is the name `worktree new` creates; for example `worktree-agent-REQ-786-retire-second-run-append-test`). Worktree path: `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/<operative name>`. The coordinator creates it from main HEAD right before dispatch; the builder must not create it.
   - Hand-back file: `RUN/REQ-NNN-handback.md` by its absolute main-tree path (the one main-tree file a builder may write; never staged or committed by the builder).
   - Progress log: the builder appends `<UTC> <phase> <command>` lines to `RUN/REQ-NNN-progress.log` (absolute main-tree path) before and after any command expected to take over a minute.
   - Up to three builders run in parallel in this run. The builder runs focused Go suites for the packages it touched (`go test ./internal/<pkg>/...` from `skills/do-work/tools/do-work-cli`) and the contract scripts the REQ names, and **never** the repository gate `_dev/tests/maintainer-verify.sh` (the integrator runs it). A 30-second per-file budget that fails once under load is rerun once and both runs are recorded.
   - The builder may be a non-Claude model (OpenAI Codex or Gemini). Write the brief so it needs no Claude-specific tool: plain shell, git and file edits.
   - Commit trailer: `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>` (keep it even for another model; the integrator may reword). Commit subjects start with `[REQ-NNN]`. RED commit (tests only, failing) first, then GREEN.
   - A builder never edits `CHANGELOG.md`, `VERSION` or any `do-work/` path except its hand-back and progress log; nothing under `/Users/t2/.claude/` is ever edited.
   - Hand-back headings: `## Commits`, `## Files`, `## Scope changes`, `## Red-green evidence`, `## Verification`, `## P-A-U`, `## Decisions`, `## Discovered Tasks`, `## Integration seams`, `## Proposed CHANGELOG entry` (descriptive title, the "what changes for an installed copy" line), `## Proposed lesson` (one bullet or "none"), `## Lessons read`.
   - Integration seam section: from the sibling table below.
10. Record your timing spans with `record-timing-event --request-path P --category <planning|exploration-preflight> --operation "<short>" --started-at <the UTC instant you took when that span began>` (it times start to now; record each span right as it ends; always `date -u`). Use `--run work-2026-12-04-091316` if the command asks for a run identity.

## Write boundary (strict)
- You may write ONLY: your REQ file `ROOT/do-work/working/REQ-NNN-*.md`, and files in RUN whose names start with `REQ-NNN-`.
- Scratch files go in a private folder: `/private/tmp/claude-501/-Users-t2-Desktop-e1-experimental-repos-skill-do-work2/31b3af1f-ca9d-4785-a93a-b4d24cdc0d2e/scratchpad/predispatch-REQ-NNN/`. Never delete anything outside it.
- Never `git add`, `git commit`, `git stash`, `git checkout`, `git worktree`, or anything that changes the index or HEAD. The coordinator commits your files by exact path.
- Never edit `do-work/CHECKPOINT.md`, `do-work/working/baseline.json`, `RUN/manifest.md`, the sibling REQ, or any file outside `do-work/`.
- Never run `recover` (any form), `advance` without your REQ id, `advance --fan-out`, `advance --checkpoint`, `cleanup`, or the repository gate.
- Building Go scratch binaries is fine only under your private scratch folder.

## This run's members

The run is `do-work run UR-205 --coordinate --fan-out 3 --continuous`: all three members are claimed and pre-dispatched in parallel. Later captures may join.

| REQ | What | Code area | Depends on |
| --- | --- | --- | --- |
| REQ-784 | the release guard judges the union of the REQ's own merges, not only the last merge's first-parent diff | `internal/finalization/` (`finalization_release_guard.go`, `finalization_types.go`, the manifest doc for integrators) | — |
| REQ-785 | a lifecycle transition that moves a tracked file rewrites links to it (relative and blob URL) in the same commit; one shared rewriter moved out of `internal/cleanup/` | `internal/requeststate/state_plan.go`, `internal/finalization/finalization_apply.go`, `internal/cleanup/cleanup_git.go` (rewriter moves to a lower package) | — |
| REQ-786 | test: a second `retire --commit` run appends to `retired.md` and rollback keeps it byte for byte | `internal/cleanup/retire_test.go` | — |
| REQ-787 (UR-206, `do-work/user-requests/UR-206/input.md`; joined mid-run 2026-12-04, `maintenance: true`, so load `skills/do-work/crew-members/maintenance.md`) | the blocking-question rule in `fan-out-reference.md` (coordinator shape) becomes a pointer to `work-selection-reference.md` Step 3.5; the Intent failure row in `work-reference.md` names "no defensible choice exists" as its condition | action prose: `skills/do-work/actions/fan-out-reference.md`, `work-selection-reference.md`, `work-reference.md` | — (REQ-784 edits `work-reference.md` and `work-finalization-reference.md` manifest prose; REQ-785 may touch `work-finalization-reference.md` in its sweep: name both in Integration seams) |

Seams to name in Integration seams:
- REQ-784 and REQ-785 both edit `internal/finalization/`. REQ-785 says a link rewrite is bookkeeping and never counts as a shipped change for the release guard; REQ-784 rewrites how that guard collects paths. Each builder states how its change behaves when the other lands (the guard must keep ignoring transition-made link rewrites, whichever way it collects paths).
- REQ-785 moves `rewriteMarkdownTargets` out of `internal/cleanup/`; REQ-786 adds tests in `internal/cleanup/retire_test.go`. REQ-786 must not depend on the rewriter's location.

Each REQ releases separately (REQ-786 may be a no-release member if it changes only tests: say so in the brief); integrators run serially and each picks its own patch version at finalization (VERSION is 0.335.16 at run start). Neither builder writes release files.

Unattended run: never ask the user a question. An open choice becomes a D-XX decision in the REQ and one line in your final message.

## Your final message to the coordinator (under 1500 characters)
Route; operative name; the files you wrote; the last `advance` phase and code; the exact pre-flight argv the coordinator should record (`advance REQ-NNN --request-path P --gate-arg bash --gate-arg _dev/tests/maintainer-verify.sh --gate-exit-status 0 -- bash do-work/runs/work-2026-12-04-091316/REQ-NNN-preflight-probe.sh`), or "Route A, no pre-flight"; any open choice you made that the coordinator should know.
