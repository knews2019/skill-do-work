# REQ-783 hand-back (builder: Claude Sonnet 5.5 session; commit trailers say Opus 5.5 as instructed)

Branch `worktree-agent-REQ-783-test-binaries-remove-their-cli-temp-folder`, tip `473c1d16`.

## Commits

- `f437e65a` [REQ-783] RED: test binaries must remove their CLI and template temp folders (tests only)
- `473c1d16` [REQ-783] GREEN: test binaries remove their CLI and template temp folders after m.Run()

## Files

All under `skills/do-work/tools/do-work-cli/internal/`:

- `lifecycleadvance/advance_commands_test.go` — `TestAdvanceCLIBinaryTempDirCleanup` (pass, fail); `advanceCLIBinaryDir` recorded right after `os.MkdirTemp`; new `TestMain` removes it after `m.Run()` and passes the status to `os.Exit`.
- `nextselection/next_commands_test.go` — `TestNextSelectionCLIBinaryTempDirCleanup` (pass, fail; parent heavy-gated); `cliBinaryDir` recorded after `MkdirTemp`; new `TestMain`.
- `finalization/finalization_commands_test.go` — `TestFinalizationSharedTempDirCleanup` (pass, fail, semantic-setup-fail, planned-setup-fail; parent heavy-gated); a mutex-guarded root registry (`registerFinalizationTempRoot`); both lazy templates register right after `MkdirTemp`; existing `TestMain` removes every registered root after `m.Run()`.
- `finalization/finalization_req499_test.go` — `testCLIBinary` registers its folder right after `MkdirTemp`.

## Scope changes

none. Four Scope files only (`git diff --stat main...HEAD` lists exactly them).

## Red-green evidence

RED (base code + tests, private TMPDIR, `DO_WORK_HEAVY_TESTS=1`; full output kept at `/private/tmp/claude-501/-Users-t2-Desktop-e1-experimental-repos-skill-do-work2/abf9ac62-89d7-4652-8909-cbcf654c59c4/scratchpad/req783/red-output.txt`):

- advance/pass: `temp entries left after the test binary exited with status 0: [advance-cli-test-1510981028]`
- advance/fail: `... status 1: [advance-cli-test-1637246306]`
- next/pass: `... status 0: [do-work-cli-test-1110082591]`; next/fail: `... status 1: [do-work-cli-test-2709476383]`
- finalization/pass: `... status 0: [do-work-cli-test-3459459614]`; fail: `... status 1: [do-work-cli-test-2098145737]`
- finalization/semantic-setup-fail: `... status 1: [finalization-semantic-legacy-template-573197442]`
- finalization/planned-setup-fail: `... status 1: [finalization-planned-template-1384117345]`

All 8 rows failed for the intended reason (child status and markers were right; only residue was wrong).

GREEN: probe prints `REQ-783 probe PASS (11 required PASS checks)` in 1.95s wall. Child statuses were 0 (pass) and 1 (fail, setup-fail) with the build, intentional-failure and `git [add .]` / `GIT_CONFIG_COUNT` markers present. Ordinary and heavy full-package runs both left an empty private TMPDIR.

## Verification

- `TMPDIR=<private> go test -count=1 ./internal/lifecycleadvance/... ./internal/nextselection/... ./internal/finalization/...`: ok 56.2s / 3.2s / 67.1s (ordinary), residue empty. With `DO_WORK_HEAVY_TESTS=1`: ok 51.8s / 4.4s / 64.5s, residue empty. No retries needed. Machine was loaded by sibling sessions; lifecycleadvance and finalization packages are long on their own, not because of this change.
- `go vet` on the three packages: clean. `gofmt -l` on the four files: clean.
- `bash _dev/tests/contract-regressions.sh`, `shipped-package-reference-contract.sh`, `quiet-grep-pipeline-audit.sh`: all pass. `git diff --check main...HEAD`: clean. `git status --short` in the worktree: clean after both commits.

## P-A-U

- PLAN: follow suiteinstall's record-then-remove-after-`m.Run()`; prove it by re-executing the test binary with a private TMPDIR.
- APPLY: RED commit with tests only, then GREEN with cleanup only.
- UNIFY: `git diff --stat main...HEAD` = the four Scope files, +361/-7; no debug output; nothing outside Scope staged.

## Decisions

- **D-05 — DECIDE & STATE.** Finalization uses one mutex-guarded registry of roots (CLI folder plus both templates) instead of assigning the template path variables early. Value: tests never read a half-built template through `semanticLegacyTemplateRoot` or `plannedFinalizationTemplateRoot`, because a `t.Fatalf` inside `sync.Once` still marks the Once done. Risk: low; registration is one call per allocation. The now-redundant `RemoveAll` on copy failure was removed.
- **D-06 — DECIDE & STATE.** The three parents use local copies of the child-run logic instead of a shared helper package (D-01). Value: no new package, each copy about 30 lines. Risk: three copies can drift.
- **D-07 — DECIDE & STATE.** Child "built under the private root" check compares `EvalSymlinks` of the binary's grandparent with `TMPDIR`, because macOS maps `/var` to `/private/var`. Risk: none.
- **D-08 — DECIDE & STATE.** The advance parent test is not heavy-gated: its builder already runs in ordinary runs (REQ's context). It adds two cached CLI builds (about 0.4s each).
- Brief difference: brief said the finalization setup-fail rows run before `go build`. They skip the CLI build on purpose so `GIT_CONFIG_COUNT=invalid` cannot break `go build`'s VCS stamping. No other brief/code mismatch found; line numbers matched.

## Discovered Tasks

none. Repeat audit: every non-`t.TempDir()` test-owned `os.MkdirTemp` in the module is accounted for: the three CLI folders and two templates (fixed), suiteinstall's CLI folder and publication's template parent (already cleaned after `m.Run()`), finalization's primary template (cleaned on startup failure and after `m.Run()`). Other `CreateTemp` uses in tests wrap `t.TempDir()`. Test `sync.Once` uses elsewhere (suiteinstall transaction test, toolboxcommands gallery feedback) allocate no directories.

## Integration seams

- REQ-782 and REQ-778: only test files changed; focused packages pass at current main plus this branch. Compare exactly the four paths above.
- REQ-775 to REQ-781: full finalization package passes (65-67s); both lazy-fixture failure rows pass.
- Suiteinstall and publication already clean up; unchanged.

## Proposed CHANGELOG entry

**Test binaries remove the CLI temp folders they build** — What changes for an installed copy: nothing in the shipped skill changes. Maintainers running the do-work-cli tests no longer accumulate about 19 MB temp folders per run. The lifecycleadvance, nextselection and finalization test binaries now remove their CLI build folders and the finalization fixture templates when they exit, pass or fail.

## Proposed lesson

When a test binary shares a temp folder through `sync.Once`, record the path before any step that can `t.Fatal` and remove it after `m.Run()`; prove it by re-running the test binary with a private `TMPDIR` for both a passing and a failing test.

## Lessons read

Per brief: archived REQ-607, REQ-609 and REQ-506 Lessons Learned were not re-read in full. I used the suiteinstall `TestMain` pattern in the code and the REQ's own summary of them. The `lessons-do-work-cli.md` and board-satellite bullets were not read; the proof design came from the brief's rules.
