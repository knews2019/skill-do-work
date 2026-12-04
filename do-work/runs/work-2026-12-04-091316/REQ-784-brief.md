# Builder brief for REQ-784 — the release guard judges every listed merge of a REQ

Build in the assigned worktree. The integrator merges, runs the repository gate, reviews and releases.

- Operative name and branch — `worktree-agent-REQ-784-release-guard-judges-every-merge-of-a-req`.
- Worktree — `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-784-release-guard-judges-every-merge-of-a-req`. The coordinator creates it from main HEAD right before dispatch. Do not create it yourself.
- Read the current request, including D-01 to D-09, Exploration and Scope, at `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/working/REQ-784-release-guard-judges-every-merge-of-a-req.md`. The verbatim source is `do-work/user-requests/UR-205/input.md` (finding F1).
- Hand-back — `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-091316/REQ-784-handback.md`.
- Progress log — `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-091316/REQ-784-progress.log`. Append a `<UTC> <phase> <command>` line (take the time with `date -u`) before and after each command expected to run for more than a minute.
- The hand-back and progress log are your two writable main-tree paths. Keep them out of the index and out of your commits.
- Plain shell, git and file edits are enough. No tool specific to one agent is needed.

## Read first

1. `CLAUDE.md` and `skills/do-work/crew-members/{general,coding-guardrails,shared-principles,communication-style,testing}.md`.
2. The REQ's Exploration (file:line pointers at main `f692b31f`) and Scope. Then read in full, under `skills/do-work/tools/do-work-cli/internal/finalization/`: `finalization_release_guard.go`, `finalization_release_guard_test.go`, `finalization_types.go`, `finalization_auto_manifest.go`, and `finalization_journal.go` lines 46-98 and 269-277.
3. Lessons: `_dev/primes/lessons-releases.md` (both families). In `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md`, read only the bullets for `guard-on-one-entry-path` and `declared-module-is-shipped` (use `grep -n 'family: guard-on-one-entry-path\|family: declared-module-is-shipped'`). The Lessons Learned sections of archived REQ-617 (`do-work/archive/UR-129/`), REQ-625 (`do-work/archive/UR-131/`) and REQ-658 (`do-work/archive/UR-145/`).

## What to build (the design is decided: D-01 to D-07)

- `Manifest` gains `EarlierMergeHashes []string` with JSON key `earlier_merge_hashes,omitempty`, next to `ImplementationHash`. Every existing manifest and journal stays byte-identical.
- The guard (`releaseShippedChangeError`) judges a list of implementation commits: each hash in `earlier_merge_hashes`, then `implementation_hash`. Each commit is read exactly as the supplied hash is read today: its own first-parent diff (or the root diff for an initial commit). The release passes when any path of any of those commits is under a shipped root and is not release metadata only. Keep one guard and one shipped-root computation. Do not diff a range `<base>..<last>`: commits from other work between the merges must never count.
- The release-metadata check for `package.json` / `Cargo.toml` / `pyproject.toml` compares the path across the commit that changed it (`commit^1` against `commit`). Give `implementationIsReleaseMetadataOnly` the commit, or an equivalent shape. `primary_commit` provenance keeps today's code path untouched.
- Keep `implementationPathsForRelease(repositoryRoot, manifest)` valid for a single-hash manifest: `TestReleaseGuardPreservesExactSuppliedCommitPaths` calls it and expects exactly one path. A small helper that reads one commit's paths is the expected refactor.
- `validateManifest` (`finalization_journal.go`): `earlier_merge_hashes` is refused under `primary_commit`. Under `supplied_commit` each entry must be 7 to 40 lowercase hex, resolve to a commit, be a different commit from `implementation_hash` (compare resolved full hashes), appear once, and lie on the first-parent line of `implementation_hash`: the output of `git rev-list --first-parent <implementation_hash>` contains its full hash. Run that `rev-list` once, not once per entry. Error texts name the field `earlier_merge_hashes`.
- `finalize --auto-manifest` gains a repeatable `--earlier-merge-hash <hash>` flag, one hash per flag, parsed like `--extra-path`, which fills the field. The validation above runs through the same `prepareManifestJournal` core, so there is no second check in the auto-manifest code.
- The `RELEASE-WITHOUT-SHIPPED-CHANGE` message gains one clause: when the REQ landed in more than one merge, name the earlier merges in `earlier_merge_hashes` (D-06). Keep the code word and the existing text before it.
- Docs (D-07): in `skills/do-work/actions/work-reference.md` → Commit & Metadata-Commit Procedure, add one or two sentences: a REQ that reached main in more than one merge uses its last merge as the supplied hash and lists the earlier merges of that REQ (oldest first) in `earlier_merge_hashes` (auto-manifest: one `--earlier-merge-hash` each); the release guard reads each listed merge by its first-parent diff, so other work in between never counts. In `skills/do-work/actions/work-finalization-reference.md` step 5, add `--earlier-merge-hash` (repeatable, `supplied_commit` only) to the flag list. Keep the house voice short.

## Commit 1 — RED, tests only

The test names are fixed (D-09); the probe names them. Give each top-level test a leading comment that names the failure it pins (REQ-782: the integrator had to archive the first merge `9ccc9ef5` because the guard refused the last merge `c366ea2c`). D-08: this commit may also add the bare `EarlierMergeHashes` field declaration to `Manifest`, no behavior, so the tests compile and fail on assertions.

| Test | File (under `skills/do-work/tools/do-work-cli/internal/finalization/`) | What it asserts |
| --- | --- | --- |
| `TestReleaseGuardCountsEveryListedMergeOfTheRequest` | `finalization_release_guard_test.go` | Subtests over a seeded maintainer suite (`seedMaintainerSuite`), each building real branches and `--no-ff` merges like `TestReleaseGuardReadsAMergeByItsFirstParent`. `shipped-first-merge-then-maintainer-only`: merge 1 changes `skills/do-work/actions/...`, an unrelated `_dev/` commit lands on main, merge 2 changes only `_dev/...`; manifest `implementation_hash` = merge 2, `earlier_merge_hashes` = [merge 1] → passes. `all-merges-maintainer-only`: both merges `_dev/` only → `RELEASE-WITHOUT-SHIPPED-CHANGE`. `other-work-shipped-between-merges`: both merges `_dev/` only, and another work's commit between them changes `skills/do-work/...` → still refused. `single-merge-unchanged`: merge 2 alone with no list → refused, as today. |
| `TestFinalizationManifestRefusesAnEarlierMergeOffTheFirstParentLine` | `finalization_release_guard_test.go` | `validateManifest` on a full valid `supplied_commit` manifest (copy the field set from `TestValidateManifestRequiresExplicitProvenanceMode` in `finalization_recovery_test.go`). Refused: a commit from the merged side branch (merge 1's second-parent tip), a commit not reachable from `implementation_hash`, the same commit as `implementation_hash`, a duplicate entry, a non-hex entry, and any entry under `primary_commit`. Accepted: merge 1 on the first-parent line. Each refusal message contains `earlier_merge_hashes`. |
| `TestFinalizeAutoManifestEmitsEarlierMergeHashes` | `finalization_auto_manifest_test.go` | `finalize --auto-manifest ... --provenance supplied_commit --implementation-hash <last> --earlier-merge-hash <first> --emit <path>` succeeds and the emitted manifest's `earlier_merge_hashes` equals [first]. Model on `TestFinalizeAutoManifestEmitsAManifestFinalizeAccepts`; build the two commits on HEAD's first-parent line inside that fixture. If the fixture cannot take `supplied_commit`, write the smallest fixture that can and say so under Scope changes. |

Run the GREEN probe below against the RED commit and save its failing assertion output for the hand-back. On untouched main the same probe fails earlier, with `Missing PASS for TestReleaseGuardCountsEveryListedMergeOfTheRequest` (the tests do not exist there).

## Commit 2 — GREEN, implementation and docs

Implement the section "What to build" above in the six Scope files left (`finalization_types.go`, `finalization_release_guard.go`, `finalization_journal.go`, `finalization_auto_manifest.go`, `skills/do-work/actions/work-reference.md`, `skills/do-work/actions/work-finalization-reference.md`). Keep the change surgical. Update the header comment of `implementationPathsForRelease` so it says what it now reads.

## Verify in the worktree

1. From `skills/do-work/tools/do-work-cli`, run `go test -count=1 ./internal/finalization/...`, `go vet ./internal/finalization/...`, and `gofmt -l internal/finalization/`. Report package times. If a 30-second per-file budget fails once under load, rerun it once and record both runs.
2. With the worktree as CWD, run `bash /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-091316/REQ-784-probe.sh`. It must print `REQ-784 probe PASS (3 new tests)` within 30 seconds. Record runtime and output. Also run the pre-build baseline `bash /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-091316/REQ-784-preflight-probe.sh`: the 12 existing tests must still pass.
3. At the worktree root, run `bash _dev/tests/contract-regressions.sh`, `bash _dev/tests/shipped-package-reference-contract.sh`, `bash _dev/tests/quiet-grep-pipeline-audit.sh`, and `git diff --check main...HEAD`. Confirm `git diff --stat main...HEAD` lists only the eight Scope files and `git status --short` is clean after both commits.
4. Never run the repository gate `_dev/tests/maintainer-verify.sh`. The integrator runs it.

Write only the Scope files and the two main-tree notes above. Commit by exact path (never `git add -A` or `git commit -a`). Begin both subjects with `[REQ-784]` and end both commit messages with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`. Start with the tests-only RED commit, then the GREEN commit. Keep the branch local. Three builders run in parallel in this run. The merge, changelogs and version files belong to the integrator. Never edit `CHANGELOG.md`, `VERSION`, any `do-work/` path other than the hand-back and progress log, or anything under `/Users/t2/.claude/`. Record open choices as D-10 onward and continue unattended.

## Hand-back headings

- `## Commits` — hashes and subjects.
- `## Files` — exact paths and what changed.
- `## Scope changes` — explain each change, or write `none`.
- `## Red-green evidence` — the RED assertion output per test, and the GREEN PASS lines.
- `## Verification` — commands, results, runtimes and retries.
- `## P-A-U` — PLAN, APPLY, UNIFY, including the exact branch diff checks.
- `## Decisions` — D-10 onward, as DECIDE & STATE or ESCALATE with Value and Risk.
- `## Discovered Tasks` — work outside this request, or `none`.
- `## Integration seams` — see below.
- `## Proposed CHANGELOG entry` — a descriptive title (what shipped), then the “What changes for an installed copy” line: integrators can finalize a REQ that reached main in two merges with its last merge, by listing the earlier merge in `earlier_merge_hashes` / `--earlier-merge-hash`.
- `## Proposed lesson` — one bullet, or `none`.
- `## Lessons read` — the exact sections used.

## Integration seams

| Seam | What to report |
| --- | --- |
| REQ-785 (a lifecycle move rewrites links to the moved file, in the same commit) also edits `internal/finalization/` (`finalization_apply.go`) and rules that a transition-made link rewrite never counts as the REQ's shipped change for this guard. | State how your guard behaves when REQ-785 lands: under `supplied_commit` the guard reads only the listed merges' committed first-parent diffs, so finalization-time link rewrites never reach it; the `primary_commit` reading is unchanged by this REQ. Name any line both REQs edit (expected: none, since REQ-784 does not touch `finalization_apply.go`). |
| REQ-786 (test: a second retire run appends to `retired.md`) edits only `internal/cleanup/retire_test.go`. | No shared file. Write `none expected` unless your diff touches `internal/cleanup/`. |

## Notes for the integrator

- Route B. Release member: the change ships Go under `skills/do-work/tools/do-work-cli/` and two action docs, so it takes its own patch release (VERSION was 0.335.16 at run start; the integrator picks the number).
- Pre-build baseline: `REQ-784-preflight-probe.sh` passed 12 existing tests at main `f692b31f` in 6.9 seconds. The coordinator records pre-flight with the repository gate through `advance`.
- The GREEN probe failed at main `f692b31f` as expected (`no tests to run`, then `Missing PASS for TestReleaseGuardCountsEveryListedMergeOfTheRequest`). Run it through `-- --probe-file` after the merge. Both probe scripts are clean under the quiet-grep scanner (checked directly with `quiet_grep_pipeline_offenders`, since the repository audit scans tracked files only).
- If this REQ itself reaches main in more than one merge, it is the first user of its own field: finalize with the last merge and `--earlier-merge-hash` for the first, once the merged binary carries it.
- Timing events went to the tool's own store `.git/do-work-timing/work-2026-12-04-091316/REQ-784.jsonl` (planning 09:14:17Z to 09:17:10Z, exploration-preflight 09:17:10Z to 09:17:51Z).

Return the branch tip, RED and GREEN results, verification, and any decision the integrator needs to resolve.
