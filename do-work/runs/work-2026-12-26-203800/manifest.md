# Work run work-2026-12-26-203800

Status: working
Scope: `do-work run` (the whole queue). The coordinator is the user's Claude Code session in T3 Code (claude-opus-5-6). Builders, reviewers and helpers are T3 delegates. At most 9 builders at once. Requests are claimed in groups that do not share files.
Stop rules from the user: one fix round per request, stop when nothing can move or after 20 minutes without movement, no push.
Model rules from the user: build = Astra, Opus, Sonnet, Neon in turn; writing = Terra; mechanical = Haiku or Luna; review = Astra, or Opus when Astra, Terra or Luna built it. Not Sol. Report: `do-work/model-report.md`.
Gate: `bash _dev/tests/maintainer-verify.sh`, run by the coordinator, one at a time.

Continuation (group 1): `do-work-cli --format json advance REQ-884 REQ-886 REQ-887 REQ-889 REQ-891 REQ-894 REQ-915 REQ-916 --run-member REQ-884 --run-member REQ-886 --run-member REQ-887 --run-member REQ-889 --run-member REQ-891 --run-member REQ-894 --run-member REQ-915 --run-member REQ-916`

Trees: T3 makes each builder's worktree, and the builder renames its branch to the operative name. The hand-back of REQ-NNN is `REQ-NNN-handback.md` in this folder.

## Members

| REQ | Route | Builder (effort) | Operative name | Dispatch | Status |
|---|---|---|---|---|---|
| REQ-884 | A | gpt-6.1-terra (medium) | worktree-agent-REQ-884-no-text-asks-for-the-request-size | 2026-12-26T18:36:58Z | merged d039019f3..e17010216, reviewed: approve, waits for the gate |
| REQ-886 | A | gpt-6.3-astra (high) | worktree-agent-REQ-886-recover-commits-only-journaled-finalizations | 2026-12-26T18:36:58Z | merged 45641a2f3..ff8c98fb2, reviewed: approve, waits for the gate |
| REQ-887 | A | gemini-4-neon (medium) | worktree-agent-REQ-887-answer-reads-open-questions-by-section | 2026-12-26T18:36:58Z | merged dcb28766d..248570f4c, reviewed: approve, waits for the gate |
| REQ-889 | A | claude-haiku-5-5 (medium) | worktree-agent-REQ-889-move-old-changelog-entries-to-the-archive | 2026-12-26T18:36:58Z | merged 248570f4c..4163dfc8b, reviewed: approve, fix round 1 done, waits for the gate |
| REQ-891 | A | claude-sonnet-5-6 (high) | worktree-agent-REQ-891-remove-the-interview-tool | 2026-12-26T18:36:58Z | merged f02207849..f49b5ba72, reviewed: approve, waits for the gate |
| REQ-894 | A | claude-opus-5-6 (high) | worktree-agent-REQ-894-remove-board-copies-of-cli-commands | 2026-12-26T18:36:58Z | merged f49b5ba72..a06200b18 and ff8c98fb2..26c7514e8, fix round 1 done, waits for the gate |
| REQ-915 | A | gpt-6.1-terra (medium) | worktree-agent-REQ-915-core-narration-routing-and-help | 2026-12-26T18:36:58Z | merged c40c41451..ba7e682b2, reviewed: approve, waits for the gate |
| REQ-916 | A | gpt-6.1-terra (medium) | worktree-agent-REQ-916-narration-playback-reminder | 2026-12-26T18:36:58Z | merged 98b82c2dd..d933eafec, reviewed: approve, waits for the gate |
| REQ-882 | A | gpt-6.3-astra (high) | worktree-agent-REQ-882-new-stories-for-the-failure-test | 2026-12-26T18:37:28Z | merged 5671275bd..6b26f3caa and c1a00852d..a179d8f04, fix round 1 done, waits for the gate |
| REQ-888 | A | gemini-4-neon (high) | worktree-agent-REQ-888-test-files-stay-out-of-installs | 2026-12-26T18:38:27Z | merged 4163dfc8b..9a1921b56 and 7647d290c..c406d8a75, fix round 1 done, waits for the gate |
| REQ-898 | A | claude-opus-5-6 (high) | worktree-agent-REQ-898-simpler-publishing-of-records | 2026-12-26T18:39:14Z | merged 7a19a1544..2a8f798fa and 7d9874d01..18c394b58, fix round 1 approved, waits for the gate |
| REQ-907 | A | claude-sonnet-5-6 (high) | worktree-agent-REQ-907-replace-metadata-repairs-with-a-hand-edit | 2026-12-26T18:39:14Z | merged a54e37df0..4986646e4, reviewed: approve, waits for the gate |
| REQ-917 | A | gpt-6.1-terra (medium) | worktree-agent-REQ-917-narrate-read-only-git-evidence | 2026-12-26T18:39:14Z | merged 864aa69bb..aeda7ea7f, reviewed: approve, waits for the gate |
| REQ-900 | A | gemini-4-neon (high) | worktree-agent-REQ-900-compare-the-suite-manifest-directly | 2026-12-26T18:39:52Z | merged 9a1921b56..02f4ab32b, reviewed: approve, waits for the gate |
| REQ-892 | A | claude-sonnet-5-6 (high) | worktree-agent-REQ-892-remove-the-memory-engine | 2026-12-26T18:43:26Z | merged ba6adad84..e43cc451e and 84f523554..fc832461f, fix round 1 approved, waits for the gate |
| REQ-906 | A | gemini-4-neon (high) | worktree-agent-REQ-906-remove-the-portfolio-and-video-tool | 2026-12-26T18:43:26Z | merged 4ac6705a8..ad4c5f7d9 and a179d8f04..ba6adad84, reviewed: approve, waits for the gate |
| REQ-880 | A | gpt-6.1-terra (high) | worktree-agent-REQ-880-roadmap-verify-abandon-answer-in-plain-words | 2026-12-26T18:44:22Z | merged 437c07a35..77b7ddbf3 and 2ef3604e2..cc608a204, fix round 1 done, one finding left open, waits for the gate |
| REQ-902 | A | claude-sonnet-5-6 (high) | worktree-agent-REQ-902-remove-leftovers-from-the-board | 2026-12-26T18:46:41Z | closed with one open finding (F4), released 0.377.0 |
| REQ-905 | A | gemini-4-neon (medium) | worktree-agent-REQ-905-cleanup-leaves-foreign-folders-alone | 2026-12-26T18:46:41Z | merged db8e64c0c..78c26e738, d36ece676..bb73fd75d and 7807bc0f3..7d9874d01, fix round 1 approved, waits for the gate |
| REQ-908 | A | gpt-6.3-astra (high) | worktree-agent-REQ-908-remove-launchers-nobody-starts | 2026-12-26T18:51:39Z | merged 2c4763463..98b51528d, reviewed: approve, waits for the gate |
| REQ-881 | A | claude-opus-5-6 (high) | worktree-agent-REQ-881-searches-survive-a-pattern-without-matches | 2026-12-26T19:01:36Z | merged f109187dd..b1f2b3d68 and f970f6099..75ffb3e27, fix round 1 done, waits for the gate |
| REQ-883 | A | gpt-6.3-astra (high) | worktree-agent-REQ-883-review-leaves-another-sessions-review-alone | 2026-12-26T19:01:36Z | merged bdcb20c1b..e4a6e65bd and 0d1a3bd24..ab0a91610, fix round 1 approved, waits for the gate |
| REQ-890 | A | gpt-6-luna (medium) | worktree-agent-REQ-890-remove-the-unused-prompt-library | 2026-12-26T19:22:14Z | merged 5fe842162..a060ea617, a78fdae7e..cb33b7c16, reviewed, 1 fix round, waits for gate |
| REQ-893 | A | claude-opus-5-6 (high) | worktree-agent-REQ-893-one-copy-of-each-crew-file | 2026-12-26T19:22:14Z | closed, released 0.375.0 |
| REQ-896 | A | claude-sonnet-5-6 (high) | worktree-agent-REQ-896-remove-dead-options-and-code-from-the-cli | 2026-12-26T19:22:14Z | full test run green, waits for slow tests or release |
| REQ-901 | A | claude-sonnet-5-6 (high) | worktree-agent-REQ-901-smaller-knowledge-base-setup | 2026-12-26T19:22:14Z | closed, released 0.376.0 |
| REQ-895 | A | gpt-6.1-terra (medium), then claude-opus-5-6 (medium) | worktree-agent-REQ-895-shorten-long-comments-in-the-board-code | 2026-12-26T19:28:27Z | full test run green, waits for slow tests or release |
| REQ-903 | A | gpt-6.1-terra (high), then gpt-6.3-astra (high) | worktree-agent-REQ-903-shorten-the-core-instructions | 2026-12-26T19:31:46Z | full test run green, waits for slow tests or release |
| REQ-904 | A | gpt-6.1-terra (high) | worktree-agent-REQ-904-shorten-the-toolbox-instructions | 2026-12-26T19:31:46Z | full test run green, waits for slow tests or release |
| REQ-919 | A | gpt-6.1-terra (medium) | worktree-agent-REQ-919-preserve-readings-and-explain-summary-gaps | 2026-12-26T19:40:32Z | full test run green, waits for slow tests or release |
| REQ-897 | A | gemini-4-neon (high) | worktree-agent-REQ-897-one-place-for-result-defaults | 2026-12-26T19:40:32Z | full test run green, waits for the slow tests |
| REQ-920 | A | claude-opus-5-6 (high) | worktree-agent-REQ-920-install-and-upgrade-shared-kokoro-with-mlx | 2026-12-26T19:46:56Z | full test run green, waits for the slow tests |
| REQ-910 | A | gpt-6.3-astra (high) | worktree-agent-REQ-910-raise-the-minimum-go-version-to-1-25 | 2026-12-26T19:51:19Z | full test run green, waits for the slow tests |
| REQ-921 | A | claude-sonnet-5-6 (high) | worktree-agent-REQ-921-verify-kokoro-narration-and-measure-mlx-savings | 2026-12-26T20:01:50Z | fix round 1 running (commands and proof for the other checks) |
| REQ-899 | A | claude-opus-5-6 (high) | worktree-agent-REQ-899-one-copy-of-each-helper | 2026-12-26T20:04:30Z | repaired and merged, waits for the last full test run |
| REQ-909 | A | gpt-6.3-astra (high) | worktree-agent-REQ-909-call-the-cli-directly-instead-of-ten-launchers | 2026-12-26T20:04:31Z | full test run green, waits for the slow tests |

## Log
- 18:34Z recover found nothing to repair. Group 1 claimed one pass at a time; REQ-882 and REQ-888 added while slots were free.
- 18:58Z another session captured REQ-918 (UR-258) during the run. Its text says that the user authorized the capture only, so it is left for the end.
- 19:12Z REQ-906 stood still for 22 minutes: its background test was paused by the system (it read from the terminal). The builder was told to end it, commit, join main and run the checks without a terminal.
- 19:18Z the packaging check staged-skills-contract.sh failed since REQ-905 changed an example path. The coordinator added the path to its list of examples.
- 19:22Z REQ-890, 893, 896 and 901 start in their own worktrees from the merged tree. They are merged only after the full gate of the first group.
- 19:27Z the full gate runs on 84d7fb3a7 in .git/work-run-work-2026-12-26-203800/gate for every request merged before it. REQ-902 and the repair of REQ-881 came later and get the next run.
- 19:31Z REQ-890, 893 and 901 are merged before the first group is closed, because five waiting requests need them. The heavy lanes run once on the tree that holds both groups.
- gate run 1 on 84d7fb3a7: red only on time (report_second_opinion_test.go 30.70 s, limit 30 s, load 15-34); gate run 2 on cb33b7c16: green, 372 s
- 22 requests closed: releases 0.365.1 to 0.374.0, REQ-882 and REQ-889 without a release, REQ-880 completed-with-issues
- full gate 3 on 8fdf301cf: no failing test, red only on time (two test files over 30 s, load 20 to 37). Repeated on a newer version
- 22:33 the disk was full (230 MB free). Three groups of slow tests on 6d40e97ae failed for that reason. 22:38 the computer restarted, which freed 34 GB and removed the temporary folders. The helper scripts were rebuilt from the log of the conversation. The three running agents went on by themselves
- full gate 5 on eda52821b: green, 345 s; it holds the nine requests 895, 896, 897, 903, 904, 909, 910, 919 and 920
