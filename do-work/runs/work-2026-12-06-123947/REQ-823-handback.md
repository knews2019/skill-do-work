# REQ-823 hand-back

Route A. Branch `t3/implement-req-823`, worktree `/Users/t2/.t3/worktrees/skill-do-work2/t3-c2d21b67-53167a4d5fbe7b56`, tip `fa43aa345abe3f85a4206fd7088aab1a158bd009`, base `461befda`. Pre-flight recorded: no (Route A).

## Commits

- `fa43aa345abe3f85a4206fd7088aab1a158bd009` `[REQ-823] retire action runs project tests after commit`

No separate RED commit: `tdd: false`, prose-only change in `skills/do-work/actions/retire.md` with no repo test file added. RED evidence is `REQ-823-probe.sh` failing at base `461befda` (below).

## Files

- `skills/do-work/actions/retire.md` (modified; +3/-1 lines) — Step 4 gains one post-commit paragraph instructing the agent to run the project's own test command once (when defined), report any missing-removed-path failure with the exact `git revert <commit>` command from the `RETIRE-COMMITTED` evidence, ask via the ask-user tool whether to revert without reverting automatically, and report unrelated test failures as-is without suggesting a revert. `## Output Format` adds the post-commit test result (and revert prompt when a removed path broke a test).
- Main-tree run/REQ files written (not staged/committed in ROOT): `do-work/working/REQ-823-retire-action-runs-tests-after-commit.md` (`route: A`, frozen `estimate:`, P-A-U boxes ticked, `## Decisions`), `do-work/runs/work-2026-12-06-123947/REQ-823-probe.sh`, and this hand-back.

## Scope changes

None. The branch diff touches only `skills/do-work/actions/retire.md` (the single declared `write_set` entry). No CLI code, no board files (board-prime rules did not apply), no `CHANGELOG.md`, `VERSION`, or `do-work/` paths edited in the worktree.

## Red-green evidence

- RED (base `461befda`): `bash /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-06-123947/REQ-823-probe.sh` -> `FAIL: Step 4 does not tell the agent to run the project's own test command`, exit 1.
- GREEN (commit `fa43aa34`): same probe -> `PASS: REQ-823 retire.md Step 4 runs project tests once after commit and asks before reverting on missing removed path`, exit 0.

## Verification

- `bash /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-06-123947/REQ-823-probe.sh` -> PASS, exit 0.
- `bash -n` and `shellcheck` on `REQ-823-probe.sh` -> PASS, exit 0.
- `bash _dev/tests/shipped-package-reference-contract.sh` -> PASS, exit 0.
- `bash _dev/tests/action-shell-blocks.sh` -> PASS (97 fenced blocks, 35 shipped shell files; ShellCheck enabled), exit 0.
- `bash _dev/tests/quiet-grep-pipeline-audit.sh` -> PASS (207 tracked shell files), exit 0.
- `bash _dev/tests/contract-regressions.sh` -> "Contract regression checks passed.", exit 0 (all scripts under 30 s budget).
- `git diff --stat 461befda..HEAD` (`1 file changed, 3 insertions(+), 1 deletion(-)`), `git diff --check` clean, no debug artifacts.
- No Go packages touched, so no Go suite ran. `_dev/tests/maintainer-verify.sh` was not run (integrator's job).
- Restatement check: grepped `skills/do-work/SKILL.md`, `skills/do-work/actions/help.md`, `skills/do-work/actions/cleanup.md`, and `docs/product-requirements/core-cli.md` — no other file restates Step 4 of `retire.md`.

## Decisions

Recorded as D-01 to D-04 in `do-work/working/REQ-823-retire-action-runs-tests-after-commit.md`:
- D-01: Route A (`tdd: false`, 1-file mechanical prose change); no pre-flight recorded; estimate 10 active minutes (high confidence); planning timing recorded (`record-timing-event`).
- D-02: Kept the post-commit test step inside `### Step 4: Commit` (preserving `### Step 5: Read a retired file` numbering) and updated `## Output Format` to mention the post-commit test result. Verified in `retire_apply.go:124-128` that `RETIRE-COMMITTED` already carries `undo: git revert <commit>`.
- D-03: Handled two edge cases in prose: skip the test run if the project defines no test command, and report unrelated test failures as-is without suggesting revert; never revert without the user's yes via the ask-user tool.
- D-04: `REQ-823-probe.sh` asserts Step 4 behavior and forbids naming repository-specific test commands.

## Integration seams

- Sibling `REQ-821` edits `skills/do-work/actions/retire.md` Step 2 (`retire.md:30`); `REQ-823` edits Step 4 (`retire.md:40`) and `## Output Format` (`retire.md:48`). Step edits are disjoint; if `REQ-821` also touched `## Output Format`, merge both additions on line 48.
- Sibling `REQ-822` touches `retired_records.go` parsers; no overlap with `REQ-823`.

## Lessons read

- Read `_dev/primes/prime-action-files.md` (listed in `prime_files`) and consulted `do-work/lessons-index.md`.
- `_dev/primes/lessons-action-files.md` remained in `## Required Lessons — Dropped for Budget` (10,000 tokens, `slugged: partial`, over the 2,000-token budget), and was read directly under touch-conditional Lessons Discipline (`Template`, `Agent Compatibility`, `Cross-Referencing`, `alternate-writer-contract-drift`, `restated-mechanism-unchecked`).

## Discovered Tasks

None.

## Proposed CHANGELOG entry

**Retire action runs the project's tests after commit.**

What changes for an installed copy: Step 4 of `actions/retire.md` now tells the agent to run the project's own test command once after `retire --commit`, report any failure caused by a missing removed path with the exact `git revert <commit>` command from `RETIRE-COMMITTED`, and ask the user whether to revert (reporting unrelated failures as-is).

## Proposed lesson

none
