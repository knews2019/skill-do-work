# Points left over from this run

Seen during the run and not captured as requests. Nothing here stops the daily use. The first group is worth a request. The second group is worth one when somebody works in that area.

## Worth a request

1. **Speech installer** (REQ-920, F8, F10, F11): it deletes any folder `~/.local/share/kokoro.install-*`; a `kokoro-say` link through a second link inside `node_modules` breaks with the update; an encoder named by `FFMPEG` is not seen when the old version is tested, so without uv a working MLX is replaced by the CPU version.
2. **Board warning** (REQ-902, F4): `remainingAbsolutePath` in `skills/do-work-board/tools/queue-kanban/generate.go` takes a lone `/` for a path. One-line repair, proposed in the review of REQ-902.
3. **Slow test groups:** `run-heavy-verification` exits 0 when a group is red. The caller must read `exit_status` of every group. In this run that hid three red groups for a while.
4. **Test of plain answers** (REQ-880, F4): the check `request_number_without_description` fails replies that a reader can follow. The proposed sentence is in the review of REQ-880. The definition of `format_checks` is copied three times.
5. **Suite update:** it deletes a user's own files inside managed folders such as `.claude/skills/do-work/scripts/`.
6. **Taking over a run:** `background-agents.md` (recovery) and `deep-explore` (Continue Mode) take over a run without looking whether another session owns it.
7. **Killed commit:** when `finalize` is killed inside the commit hook, files stay staged, and `recover` then refuses with an empty list of paths.
8. **Speech:** `kokoro-say` prints about 80 KB of library source before an error message, `narrate.go` hides the cause of a `kokoro-say` failure, and the voice pauses after "Dr." because it takes it for a whole sentence.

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
