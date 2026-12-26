# Points left over from this run

Seen during the run and not captured as requests. Nothing here stops the daily use. The first group is worth a request. The second group is worth one when somebody works in that area.

## Worth a request

State on 2026-12-26: the user declined point 1, because people should not put their own files into the skill folders. Points 2 to 5 are captured in UR-261 as REQ-922 to REQ-927. Point 5 became three requests.

1. **Own files survive an update.** A second installation deletes a user's own files inside the managed folders, for example `.claude/skills/do-work/scripts/my-own.sh`. Tested on 0.385.1 with `install-suite`: the file appears only as a removed file in a long diff. `update-suite` did the same earlier in this run. Smallest repair: name such files in one plain line and stop before anything is written, or keep them.
2. **A stopped commit does not block the queue.** When `finalize` is killed inside the commit hook, its files stay staged. `recover` then refuses and gives an empty list of paths, so nobody sees what to clear.
3. **A fresh session does not take over a running one.** The recovery steps in `skills/do-work/crew-members/background-agents.md` pick the newest unfinished run and start its missing agents again, without a look whether another session is still working on it. The code review got a rule for this in REQ-883 (activity in the last 60 minutes). Reuse that rule. `deep-explore continue` is started by the user on purpose and needs no change.
4. **The voice installer and its errors** (REQ-920, F8, F10, F11). It deletes any folder `~/.local/share/kokoro.install-*`. A `kokoro-say` link through a second link inside `node_modules` breaks with the update. An encoder named by `FFMPEG` is not seen when the old version is tested, so without uv a working MLX is replaced by the CPU version. An error of `kokoro-say` comes after about 80 KB of library source, and `narrate.go` hides the cause.
5. **Three one-line repairs.** The board shows a wrong phrase for a lone `/` (`remainingAbsolutePath` in `skills/do-work-board/tools/queue-kanban/generate.go`, REQ-902, F4). The evaluation check `request_number_without_description` is too strict (REQ-880, F4). `run-heavy-verification` exits 0 when a group is red.

## Smaller points

### Command line program
- `finalization_release_guard.go` counts test files that are never shipped as shipped files.
- `sharedFinalizationPath`, `PrivateUntrackedTargetPaths` and `RecordPublished` have no caller outside tests. `requeststate.requestPathFor` is a fourth copy, `sectionLines` returns an error that is always nil.
- The warning about a foreign folder prints "stopped: cleanup cannot prove this repair is safe" beside a success.
- `advance` prints `recover-finalization` for an archived request without a commit hash. A successful `complete` prints a next command that is refused.
- `cleanup` exits 2 in a fresh installation without `do-work/`. `cleanup-req-reservations` exits 1 when the store is linked. `dream-scan` without a path fails on this repository.
- `CHECKPOINT.md` keeps about 30 blank lines under its last heading.
- `doctor`, `cleanup`, `run-status`, `heavyverification`, `publication` and `optionValue` in `toolboxcommands` still read their options by hand; the last one accepts `--out ""`. `lifecycletiming` has its own search for sections.
- `git_transaction.go:703` has an edge case in the rollback. A new section can land inside a code block that was never closed. The retired fields of REQ-898 can go after one release.
- The state name `invalidated_by_non_gate_log_commit` no longer fits. `completionAnomalyReason` prints a commit without a date word for word.
- The message for a release that is not published yet does not say that waiting helps.
- `archivefetch` lacks one test (REQ-908). `answer_test.go` finds `status: pending` also inside a longer word. The update test copies the new program into the "old" installation.

### Instructions and guides
- `do-work/lessons-index.md` lists the removed family `shipped-module-test-self-containment`. The topic index lacks ADR-019. Links to ADR-021 lead nowhere.
- `forensics.md` jumps from Step 1 to checks 10 and 14. `roadmap.md` explains a circle of dependencies only when the status says so. The guide still says that `defrag` splits.
- `AGENTS.md` and `prime-action-files.md:15` still say "earned sections". `prime-do-work-update.md` describes a launcher check by time that is gone. Comments in the board's `verify.go` still say "Step 3.6".
- The decision-log prompt invents alternatives, pushes by default and has an alias `architecture-decisions` that the router does not know.
- `narrate.md` has the rule about missing facts twice in Step 2. Three lists of narration sources do not name Git commits. `ai-report-guide.md:36` does not say that a finished report gets a summary.
- Some design checks are still in `ui-review.md`. `prompt-injection.md:75` has a clumsy sentence. `work.md` and `kb-lessons-handoff.md` have double blank lines.

### Board, reports, evaluations
- The board's advice shows the placeholder `<skill-root>`.
- The report publisher skips the audio when Chrome is slow and does not name the load as the cause. `KOKORO_BACKEND=mlx` without MLX prints a Node stack trace.
- `--regrade` on a round without `home` folders overwrites the saved results. The rounds `req-883-claude` and `req-883-claude-2` have no `home` folders any more, so do not regrade them.
- No evaluation checks that a continued old review is mentioned (REQ-883). The shared zsh check misses suppressed errors. Session handoff: Gemini failed the long-session case 3 of 3 times on 0.365.0. In the case "captured is not built", Claude failed `ends_with_the_start_command` 1 of 3 times.
- The reflection helper changes nested lists of its caller.
- The voice pauses after "Dr.", because it takes it for a whole sentence. The user checked the voices and found them good. The definition of `format_checks` is copied three times.
