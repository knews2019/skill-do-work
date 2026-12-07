# REQ-842 handback

Route C. Old, finished parent groups and standalone REQs can now retire without product-area coverage or mapping. The approval flow and Git recovery continue through the existing transaction.

## Commits

- Branch `t3/retire-by-age-without-coverage-check`
- Worktree `/Users/t2/.t3/worktrees/skill-do-work2/t3-5cc4c03b-dfabb570ee860db6`
- Base `3d1190ce`
- RED `c7d1ac3a5e546df7173559841915781c59ac2c67`
- GREEN and tip `80673d6232fff84c16211f896c22cfbf6a069d68`

## Files

- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go` — removed the map read, both map holds and both refusals. Reviewed the shared parent and standalone evaluator.
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go` — removed area evidence and recommendation dispatch. Reviewed candidate IDs, paths, age, summary, warnings and commit dispatch.
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_next_steps.go` — removed the recommendation builder and checked for remaining callers.
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/area_map.go` — removed the retirement-only reader and checked for remaining callers.
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/area_map_test.go` — removed tests for the deleted reader.
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go` — checked parent eligibility, no-write preview, exact holds, unreadable-record refusals and Git recovery tests.
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_standalone_test.go` — checked eligibility, summary, sibling ownership and exact bytes from Git.
- `skills/do-work/actions/retire.md` — checked the report fields, approval step and recovery instructions against the CLI.
- `skills/do-work/actions/help.md` — checked the summary against the default preview.
- `skills/do-work-knowledge/actions/baseline.md` — checked that the mapping instructions still describe the knowledge workflow.
- `docs/product-requirements/areas.md` — removed the former retirement policy from the prose. Both tables retain their entries.
- `docs/product-requirements/core-cli.md` — checked the retirement contract and proof names against the tests.
- `docs/product-requirements/knowledge-base.md` — aligned the coverage rule, reason and proof with the baseline's inventory.
- `docs/product-requirements/work-pipeline.md` — checked the cutoff, hold and approval rules.
- `_dev/tests/archive-consumer-behavior.py` — checked invoice eligibility, exact approved deletions, byte-for-byte Git recovery and allocator continuity.
- `_dev/tests/archive-consumer-walkthrough.md` — checked the candidate counts, deleted files and recovered IDs against the installed launcher's output.

## Scope changes

The documentation sweep found two obsolete retirement statements in `docs/product-requirements/areas.md`. The prose edit extends the scope from 15 to 16 paths. Scope and `write_set` reflect all 16 paths. The original estimate remains the planning record.

## Red-green evidence

- `TestRetireDryRunIgnoresCoverageAndKeepsAgeAndHoldFolder` failed because the old implementation held the uncovered UR-002 and unmapped UR-005 and emitted recommendations. GREEN makes both eligible and checks the exact age and hold-folder holds.
- `TestRetireStandaloneDryRunIgnoresCoverage` failed because the old implementation held the uncovered REQ-901. GREEN previews and retires it, keeps the asset-linked REQ-903, and reads REQ-901 back from Git.
- `TestRetireDryRunIgnoresMissingOrInvalidAreaMap` hit both map refusals on RED. GREEN reports the eligible parent group in both cases.
- The probe on the starting revision failed because no named tests ran. The same probe then failed on the three implemented cases on RED and passed on GREEN.

## Verification

- Pre-flight recorded on main at `b2a4b65e5617dd951010979e8528db12af8eb72e`. All five baseline test groups passed directly and through locked `advance`. Changes from the builder base to that main revision were run records. The saved maintainer-gate evidence did not match main, so no repository gate revision was recorded.
- The three proof tests passed at the GREEN tip through Bash and the CLI's probe-file runner. Uncached Go suites for cleanup, repository model and knowledge commands passed, as did `go vet` for all three packages.
- The direct installed-consumer probe passed in 8.65 seconds. The heavy-tier install-suite behavior harness also passed, including its 12.05-second consumer replay. Both confirmed invoice retirement, retained asset and explicit holds, `show`, allocation of ID 991 and exact tree restoration on revert.
- Go formatting, Python AST parsing, Bash syntax, ShellCheck, the quiet-grep audit and `git diff --check` passed. The removal search found none of the four retired codes, two recommendation findings or proposed old-behavior switch outside the excluded history. The builder reviewed all 16 paths and checked for debug artifacts.
- The first per-file budget run failed `TestMovePublicationPreservesCompleteSourceMode/setgid` because the `wheel`-owned scratch path cleared the permission bit. The retry used a scratch subdirectory owned by the process's `staff` group and passed all 186 tests. The slowest file took 12.44 seconds against a 30-second limit.
- The full maintainer gate is reserved for integration. The board allocator ran inside the synthetic consumer. Board code and build outputs were outside this change, so the board versioning, parser and build rules did not apply.

## P-A-U

- [x] **PLAN** Read the CLI and action primes, checked earlier archive lessons, and recorded Route C, scope and pre-flight.
- [x] **APPLY** Landed the tests-only RED and GREEN commits. The implementation uses the existing shared planner and transaction.
- [x] **UNIFY** Matched the committed paths to scope, reviewed each file above, checked formatting and lint, and ran the focused proof and suites.

## Decisions

- **D-01.** Apply every existing safeguard other than coverage and mapping to both candidate kinds.
- **D-02.** Delete the unused Go map reader and the dependent preview fields and recommendations. Keep the area map for the knowledge baseline.
- **D-03.** Use the three named tests above for the focused probe.

## Discovered Tasks

None.

## Integration seams

At REQ-849 tip `988f838c` the two branches shared no changed paths. REQ-849's renamed session-handoff route still supports `handoff`, which is the spelling shown in the shared help action. REQ-842 edits the retirement line in that file.

## Proposed CHANGELOG entry

**Retire old archived requests without a coverage check**

Installed copies can preview and retire old, finished parent groups and standalone REQs regardless of their product-area coverage or mappings. The preview retains age, holds and warnings, and the action still asks before committing deletion.

## Proposed lesson

- When removing an eligibility gate, check the prerequisite's own documentation. The baseline instructions and area-map prose still described the old retirement gate after its obvious callers were located.

## Lessons read

CLI and action-file primes, shell and release primes for the touched surface, and archived retirement lessons from REQ-776, REQ-835 and REQ-836. Both indexed lesson satellites exceeded the request's budget.
