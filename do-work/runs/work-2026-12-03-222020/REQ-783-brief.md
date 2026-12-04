# Builder brief for REQ-783 — test binaries remove their CLI temp directories

Build in the assigned worktree. The integrator merges, runs the repository gate, reviews and releases.

- Operative name and branch — `worktree-agent-REQ-783-test-binaries-remove-their-cli-temp-folder`.
- Worktree — `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-783-test-binaries-remove-their-cli-temp-folder`. The coordinator creates it from main HEAD immediately before dispatch.
- Read the current request, including D-01–D-04 and Scope, at `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/working/REQ-783-test-binaries-remove-their-cli-temp-folder.md`. The verbatim source is `do-work/user-requests/UR-204/input.md`.
- Hand-back — `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-222020/REQ-783-handback.md`.
- Progress log — `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-222020/REQ-783-progress.log`. Append a `<UTC> <phase> <command>` line before and after each command expected to run for more than a minute.
- The hand-back and progress log are your two writable main-tree paths. Keep them out of the index and your commits.

## Read first

1. `CLAUDE.md` and `skills/do-work/crew-members/{general,coding-guardrails,shared-principles,communication-style,testing}.md`.
2. The current REQ's Exploration and Scope. Read `internal/suiteinstall/suite_commands_test.go:619-658` within the CLI module for the owner and teardown pattern. Read the Lessons Learned sections in archived REQ-607, REQ-609 and REQ-506 for shared fixture lifetime and proof of teardown.
3. For the dropped lessons, read the individual bullets in `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` on `fixture-cost-is-subprocess-spawning`, `shipped-module-test-self-containment`, and `assertion-passes-when-feature-is-dead`. Use `disk-space-blind-spot` in the board satellite for the reason to measure residue in a private temp root.

## Commit 1 — RED, tests only

Use these exact names and subtests from D-03. Give each top-level test a leading comment that describes the leak it catches.

| Test | File under the CLI module | Subtests |
| --- | --- | --- |
| `TestAdvanceCLIBinaryTempDirCleanup` | `internal/lifecycleadvance/advance_commands_test.go` | `pass`, `fail` |
| `TestNextSelectionCLIBinaryTempDirCleanup` | `internal/nextselection/next_commands_test.go` | `pass`, `fail` |
| `TestFinalizationSharedTempDirCleanup` | `internal/finalization/finalization_commands_test.go` | `pass`, `fail`, `semantic-setup-fail`, `planned-setup-fail` |

- In the parent, give each row its own `t.TempDir()` and re-exec the current package test binary from `os.Executable()`, with `-test.run` anchored to that top-level test and `-test.v`. Pass the private root via the child's environment as `TMPDIR` and a request-specific child-mode variable with the row name. The child-mode check runs before spawning anything. Keep the parent tests for nextselection and finalization behind `DO_WORK_HEAVY_TESTS=1` and skip them in short mode, as the existing CLI callers do.
- The child calls that package's real CLI builder. Verify its returned binary exists in a directory under the private temp root and emit a distinctive build-complete marker. For finalization's `pass` row, also initialize both lazy templates. Return from the `pass` row. Use `t.Fatal` with a distinctive intentional-failure marker after the successful build in the `fail` row. Both return control to the real `m.Run()`.
- In the two finalization setup-failure rows, set `GIT_CONFIG_COUNT=invalid` in the child test body, after `TestMain` has created its primary template. Call the relevant lazy initializer. Both reach `git add` after their allocation. Verify exit status 1 and diagnostic evidence of the intended `git add` failure, for example the helper's `git [add .]` and Git's `GIT_CONFIG_COUNT` diagnostic. Treat a returned initializer as failure of the fixture. The two rows run in separate child processes.
- When the child exits, check its expected status and markers, then read the private root before the parent's `t.TempDir()` cleanup. A passing row must exit 0. Failed rows must exit 1 for the specific intended reason. Assert the private root is empty and print residual entry names on failure. Missing builds, setup failures before the injected point, skips, launch errors, and killed processes must fail the parent test.
- Run the absolute GREEN probe below against your RED commit. Base code plus these tests must fail on leftover `advance-cli-test-*`, `do-work-cli-test-*`, `finalization-semantic-legacy-template-*`, and `finalization-planned-template-*` entries in the corresponding rows. Save the assertion output. The same probe on untouched main fails earlier because the named tests are absent.

## Commit 2 — GREEN, cleanup

- Record the created CLI directory in a package variable immediately after each successful `os.MkdirTemp`, before build. In lifecycleadvance and nextselection, add a package `TestMain` using suiteinstall's shape. Capture `m.Run()`'s status, remove the recorded directory if present, and pass the same status to `os.Exit`.
- In finalization, add the CLI directory to the existing post-run teardown and give it the same status-independent cleanup. Register each lazy template root immediately after its allocation, before copying or seeding. The existing `TestMain` already removes those roots after `m.Run()`. Keep the primary template's existing startup failure cleanup.
- Search the CLI module again for any test-owned `os.MkdirTemp` shared through `sync.Once` or a package variable, including non-CLI allocations. Trace every successful allocation through setup failures and process exit. Report any needed scope change or why the remaining matches already clean up. The REQ's Exploration records the current candidates and their owners.

## Verify in the worktree

1. From `skills/do-work/tools/do-work-cli`, run `go test -count=1 ./internal/lifecycleadvance/... ./internal/nextselection/... ./internal/finalization/...` and `go vet` on the same packages. Run `gofmt -l` on the four Scope files. Report package times. If a 30-second per-file budget fails once under load, rerun it once and record both runs.
2. Run `bash /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-222020/REQ-783-probe.sh` with your worktree as CWD. It must print `REQ-783 probe PASS (11 required PASS checks)` within 30 seconds. Record the runtime and output.
3. At the worktree root, run `bash _dev/tests/contract-regressions.sh`, `bash _dev/tests/shipped-package-reference-contract.sh`, `bash _dev/tests/quiet-grep-pipeline-audit.sh`, and `git diff --check`. Read the branch diff and confirm `git diff --stat main...HEAD` lists the four Scope files and `git status --short` is clean after both commits.

Write only the Scope files and the two main-tree notes above. Commit by exact path. Begin both subjects with `[REQ-783]` and end both commit messages with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`. Start with the failing tests-only commit, then the cleanup commit. Keep the branch local. Up to three builders share this run. The repository gate `_dev/tests/maintainer-verify.sh`, merge, changelogs, and version files belong to the integrator. Keep all other `do-work/` paths and `/Users/t2/.claude/` outside the builder's writes. Record open choices as D-05 onward and continue unattended.

## Hand-back headings

- `## Commits` — hashes and subjects.
- `## Files` — exact paths and what changed.
- `## Scope changes` — explain each change or write `none`.
- `## Red-green evidence` — leaked entries on RED, observed child statuses and PASS checks on GREEN.
- `## Verification` — commands, results, runtimes and retries.
- `## P-A-U` — PLAN, APPLY, UNIFY, including exact branch diff checks.
- `## Decisions` — D-05 onward, using DECIDE & STATE or ESCALATE with Value and Risk.
- `## Discovered Tasks` — outside this request, or `none`.
- `## Integration seams` — see below.
- `## Proposed CHANGELOG entry` — descriptive title and a short “What changes for an installed copy” paragraph describing test temp cleanup and its audience.
- `## Proposed lesson` — one bullet or `none`.
- `## Lessons read` — exact sections used.

## Integration seams

| Seam | What to report |
| --- | --- |
| REQ-782 verifies deferred claims through nextselection and lifecycleadvance. REQ-778 affects downstream dependency resolution. Their behavior can share the same tested packages. | Use the current integrated selectors in the focused suites and compare the four exact paths in the branch diff. |
| REQ-775 through REQ-781 rely on normal CLI and finalization paths during integration. | This request's changes belong to test files. Report the full finalization package result and the two lazy-fixture failure cases. |
| Suiteinstall is the teardown reference. Publication uses a separate shared template. | Record the repeat audit results and report any new match under Scope changes or Discovered Tasks as appropriate. |

## Notes for the integrator

- The focused baseline passed five named tests on main `3b0ad00c` in 4.32 seconds and reproduced all three CLI leaks in an owned temp directory. The baseline cleans that directory after observation. Record it with the repository gate via `advance`.
- The GREEN probe failed on untouched main in 0.85 seconds with `Missing PASS for TestAdvanceCLIBinaryTempDirCleanup`, as expected. Run it via `-- --probe-file` after the builder lands. Both scripts passed the quiet-grep scanner directly and the repository audit passed.
- The integrator picks the patch version and writes the root changelog, its installed mirror and version metadata.
- `REQ-783-timing.jsonl` captures the CLI events redirected to scratch to honor the write boundary. The actual planning span was 02:02:48Z to 02:05:41Z. The planning event was appended after the exploration event and its duration includes that handoff, so use the stated span for planning attribution.

Return the branch tip, RED and GREEN results, verification, and any decision the integrator needs to resolve.
