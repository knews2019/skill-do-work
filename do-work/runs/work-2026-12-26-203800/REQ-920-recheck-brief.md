# Check of the repair of REQ-920

A first independent review of this change raised the findings below. One repair round is merged. You check only that repair. Nobody will repair this change a second time in this run, so a finding that you leave blocking is reported to the user as an open problem.

- Read first the review brief beside this file: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/REQ-920-review-brief.md`. Its rules, hard limits and the request itself stay in force. Two things are different:
  - The version to judge is `6cb97aba3880f0058745e7945f1b92534f2d17ba`. The repair is `git -C /Users/t2/2code/skill-do-work2 diff 75b770796 6cb97aba3`. Take files and your scratch copy (`git archive`) from `6cb97aba3880f0058745e7945f1b92534f2d17ba`.
  - You may read `REQ-920-review.md` in that folder. Do not read any hand-back.
- The findings: F1 a killed installer lost the files of the user on the next run. F2 two installers could delete the only old copy. F3 files that the user added deeper inside `models/` or `mlx/` were lost. F4 the command link was removed before the new one existed. F5 an Intel Node on Apple Silicon removed a working MLX without a word. F6 a broken old MLX without uv blocked the repair of the CPU speech. F7 (not blocking) macOS 14 tried MLX without need.

## What to check
1. Each of F1 to F6: reproduce it against the repaired installer. Say repaired, partly or not.
2. New faults of the repair: the walk `keepOtherFiles`, the process check with `ps`, the clean-up of folders of other runs, the changed reading of the text in `bin/narrate.mjs`. Judge first what can go wrong on the real, working installation of the user.
3. Does `bash _dev/tests/kokoro-install-behavior.sh` pass, and would each new test fail without its repair?
The large downloads were already checked in the first review. Prefer the test's own small stand-ins. At most one short real speech generation, only if you need it, and play nothing aloud.

## Your final message (under 3000 characters)
- First line `VERDICT: APPROVE` or `VERDICT: REQUEST-CHANGES`.
- One line for each of F1 to F6.
- `BLOCKING:` new or remaining findings with `path:line`, the command that shows it and the smallest fix, or `none`.
- `NOT BLOCKING:` one line. `CHECKS RUN:` commands and results. `RISK:` Low, Medium or High with one reason.
