# REQ-776 hand-back (retire command removes old covered archived URs)

Branch `worktree-agent-REQ-776-retire-command-removes-old-covered-archived-urs`, tip `a1331559a2b010af0486a7f0edc8f7948a0121cd`, base `4845d03c`.

## Commits

- `0a0c31ba` [REQ-776] RED: retire, show, area map and retired lookup tests (tests plus empty stubs so they compile and fail by assertion)
- `a1331559` [REQ-776] GREEN: retire removes old covered archived URs; show prints a retired file

## Files

All under `skills/do-work/tools/do-work-cli/internal/` unless the path says otherwise.

- `repositorymodel/area_map.go` (new): `AreaMapRelativePath`, `type AreaMap`, `ParseAreaMap`, `AreasForRequest`, `AreaState`. The one Go reader of the area map; doc comment says the baseline action owns the format.
- `repositorymodel/area_map_test.go` (new): the three D-16 tests.
- `repositorymodel/retired_records.go`: `ParseRetiredRecords` keeps its id behavior and also records per id the path field and the nearest heading's commit; new `type RetiredLookup`, `Lookup`, `IDKeys`, `FormatRetiredBatchHeading`, `FormatRetiredRequestLine`, `FormatRetiredUserRequestLine`.
- `repositorymodel/retired_records_test.go`: two new tests appended; both marked fixture blocks untouched (0 changed lines inside them).
- `cleanup/retire_plan.go` (new): `buildRetirePlan` (read-only), candidates, every D-03 hold, Git state (HEAD, `ls-files`, HEAD tree, `worktreeDirtyPaths`), the reference scan, the lookup lines, deletions and link rewrites.
- `cleanup/retire_apply.go` (new): seams `retireNow`, `beforeRetireDelete`, `afterRetirePlan`; `commitRetirePlan` (one `gittransaction.ExecuteTransaction`, recheck, write, delete, rewrite, parse back), empty-directory removal after commit.
- `cleanup/retire_commands.go` (new): `handleRetire`, `parseRetireOptions`, the plan result, `handleShow`.
- `cleanup/retire_test.go` (new): the eight D-16 tests.
- `cleanup/cleanup_commands.go`: `retire` and `show` added to `Handlers()`.
- `cleanup/cleanup_git.go`: `rewriteMarkdownTargets` lets a destination's `#fragment` replace the link's own.
- `skills/do-work/actions/retire.md` (new, 53 lines).
- `skills/do-work/SKILL.md`: line 4 argument hint gains `retire [--older-than Nd]` after `cleanup`; line 45 new routing row after the cleanup row.
- `skills/do-work/actions/help.md`: line 25, one menu line after cleanup.
- `_dev/tests/staged-skills-contract.sh`: `skills/do-work/actions/retire.md` in `core_files` after `cleanup.md`.

## Scope changes

none. `git diff --stat main...HEAD` lists exactly the 14 Scope files.

## Red-green evidence

RED at `0a0c31ba` (`go test -run '...' ./internal/repositorymodel/ ./internal/cleanup/`), every failure an assertion:

```
--- FAIL: TestParseAreaMapReadsBothTablesByTheParseContract   AreaState("billing") = "", want "not covered"
--- FAIL: TestParseAreaMapRefusesMalformedMaps                 malformed map was accepted
--- FAIL: TestAreaMapMapsRequestOnlyWhenEveryPrimeMatchesOrAssigned
--- FAIL: TestRetiredRecordLinesRoundTripThroughTheSharedParser  heading = ""
--- FAIL: TestRetiredRecordsLookupReadsPathAndBatchCommit     Lookup("REQ-001") = {ID: Path: Commit:}, false
--- FAIL: TestRetireDryRunListsOnlyOldCoveredURAndNamesEachHoldReason
    retire_test.go:213: [retire --dry-run]: eligible findings = []resultmodel.CommandFinding{}; codes [UNKNOWN-COMMAND()]
--- FAIL: TestRetireCommitRemovesFolderWritesLookupLinesAndRepointsLinks  commits made = 0, want 1; codes [UNKNOWN-COMMAND()]
--- FAIL: TestShowPrintsRetiredRequestByteForByteFromGit       retire --commit did not commit; codes [UNKNOWN-COMMAND()]
--- FAIL: TestRetireHoldsURForEveryUnsafeCondition            no RETIRE-HELD-UR-RECORD finding for UR-001; codes [UNKNOWN-COMMAND()]
```

The RED commit carries empty stubs (`ParseAreaMap`, `AreasForRequest`, `AreaState`, `RetiredLookup`, `Lookup`, `IDKeys`, the three `Format*` writers, and the three seams in `retire_apply.go`) so the tests compile.

GREEN at `a1331559`: all 13 new tests pass, plus the kept tests. Two test edits after RED, both in the GREEN commit message: the parse-contract case now puts spaces outside the backticks (D-20), and the hold test asserts each subtest's condition is UR-001's **only** hold (each of the 17 subtests passes that stricter check).

Probe: at base (`git archive 4845d03c` into a scratch tree) `REQ-776 probe FAIL: .../cleanup/retire_test.go does not exist`; at the tip `REQ-776 probe PASS (5 model tests, 8 retire tests, 6 kept tests, fixture blocks identical)` (6 s).

## Verification

In `skills/do-work/tools/do-work-cli`:
- `gofmt -l internal`: empty. `go vet ./internal/repositorymodel/... ./internal/cleanup/...`: clean. `go build ./...`: ok.
- `go test -count=1 ./internal/repositorymodel/... ./internal/cleanup/...`: ok (repositorymodel 0.5 s, cleanup 26.2 s, 26.4 s wall). No retries.

From the worktree root:
- `bash _dev/tests/contract-regressions.sh`: exit 0 (23 s).
- `bash _dev/tests/shipped-package-reference-contract.sh`: PASS (2 s), run with `retire.md` intent-to-add before the commit.
- `bash _dev/tests/staged-skills-contract.sh`: exits 2 without `DO_WORK_MAINTAINER_TIER=heavy` ("heavy-only"). Run as the single script with that variable (not the gate): `staged skills contract: PASS` (42 s). See D-28.
- `python3 _dev/tests/instruction-reading-volume.py`: exit 0.
- `bash _dev/tests/quiet-grep-pipeline-audit.sh`: passed.
- `git diff --check`: clean. `git status --short`: clean.

Hand walk of the Red-Green Proof on a throwaway repo in the session scratchpad (URs 001 old+alpha, 002 old+beta, 003 recent, hold/004, plus `docs/guide.md` linking REQ-001):
- `bash skills/do-work/tools/do-work-cli.sh --repo-root <dir> --format json retire --dry-run`: exit 1, `findings`: `RETIRE-ELIGIBLE [UR-001, REQ-001]`, `RETIRE-HELD-NOT-COVERED [UR-002, REQ-002]`, `RETIRE-HELD-TOO-RECENT [UR-003]`, `RETIRE-HELD-IN-HOLD-FOLDER [UR-004]`, `RETIRE-PLAN` (stop reason names `retire --commit`).
- `... retire --commit`: exit 1 (holds remain), `RETIRE-COMMITTED commit=ffc71434…`, heading `## Retired 2026-12-04 from commit 751f0b75…` (the previous HEAD); one commit `do-work: retire 1 archived user requests (UR-001)`.
- `... --format text show REQ-001` vs `git -C <dir> show HEAD~1:do-work/archive/UR-001/REQ-001-x.md`: `cmp` prints nothing.
- `docs/guide.md` now reads `See [it](../do-work/archive/retired.md#req-001).`
- `... --format json cleanup --dry-run` on that repo: exit 0, `success`, 0 changes, no findings, no mention of retire.

## P-A-U

- **PLAN:** Followed the brief's order and D-01 to D-18. Code in package `cleanup` (no new package), parser and writers in `repositorymodel`.
- **APPLY:** RED (tests + stubs), then GREEN. Only the 14 Scope files.
- **UNIFY:** `git diff --stat main...HEAD`: the 14 Scope files, 2345 insertions, 6 deletions. Checked each: no debug output, no stray file, both fixture blocks unchanged, `cleanup_git.go` change is the one D-09 extension and the two existing link tests pass unchanged, `cleanup_commands.go` change is the one map entry.

## Decisions

- **D-20** (DECIDE & STATE) Area-map cells follow `baseline.md` byte for byte: trim, then strip one pair of backticks, and the value inside is not trimmed again. My first RED case put spaces inside the backticks; I moved them outside. Also: a separator row is any row whose cells are only dashes and colons, and a second area table or second request table is refused (fail closed; not in D-02's list).
- **D-21** (DECIDE & STATE) The title sanitizer turns every em dash into `-`, a superset of D-07's ` — ` → ` - `. Reason: a title that ends in `—` would otherwise merge with the next separator and shift the path field.
- **D-22** (DECIDE & STATE) Extra fail-closed holds under existing codes: `input.md` that cannot be parsed, or whose `id` differs from the folder name, is `RETIRE-HELD-UR-RECORD`; a loose member that Git does not track is `RETIRE-HELD-UNCOMMITTED`. The reference scan skips tracked symlinks and tracked files missing from the checkout.
- **D-23** (ESCALATE) Reference-style Markdown links (`[label]: path`) and angle-bracket targets are neither rewritten nor held, exactly as cleanup's rewriter treats them today. Value: no new link grammar in this REQ. Risk: such a link to a retired REQ becomes a broken relative link. Follow-up if wanted: treat a reference definition into the UR as an `RETIRE-HELD-ASSET-LINK` hold.
- **D-24** (DECIDE & STATE) `show` matches ids by number with the same whole-token rule as `HasID` (`show REQ-1` finds `REQ-001`), instead of the exact `RequestsByID` key; a file whose filename id and frontmatter id differ matches on either, and two matches refuse as `SHOW-AMBIGUOUS`.
- **D-25** (DECIDE & STATE) Outcomes: `RETIRE-USAGE` and `RETIRE-DISCOVERY-FAILED` are `failure` (exit 2); area-map, unreadable-input and reference-scan refusals are `refused` (exit 1); `RETIRE-PLAN-CHANGED` is `refused`; any other transaction failure keeps the transaction's outcome (`rolled_back` exit 3, `committed_state_risk` exit 4) as `RETIRE-TRANSACTION-FAILED`. A successful commit adds `RETIRE-COMMITTED` with `next_argv` `git show --stat <sha>`.
- **D-26** (DECIDE & STATE) A doc that needs a link rewrite but is already dirty is not a planner hold: the transaction refuses the dirty target before any change. Value: one dirt rule, owned by the transaction. Risk: a dry run can list a UR as eligible that `--commit` then refuses with `RETIRE-TRANSACTION-FAILED`.
- **D-27** (DECIDE & STATE) `--older-than` takes its value as the next argument only (`--older-than 30d`), not `--older-than=30d`; giving it twice is `RETIRE-USAGE`.
- **D-28** (DECIDE & STATE) I ran `staged-skills-contract.sh` alone with `DO_WORK_MAINTAINER_TIER=heavy`, because the brief lists it as a builder check and the script refuses without the variable. I did not run `maintainer-verify.sh`.

## Discovered Tasks

none

## Integration seams

- **REQ-780 (cleanup routes "delete old requests" to retire):** `SKILL.md` line 4 (argument hint: `| cleanup | retire [--older-than Nd] | commit |`) and line 45 (the new row `` | `retire`, `retire old requests`, `show a retired REQ` | `./actions/retire.md` | ``). REQ-780 adds its trigger words to the line-45 row. `cleanup.md` untouched.
- **REQ-782 (claim and board use shared rules):** none of its files touched; `worktreeDirtyPaths` only called, signature and behavior unchanged; `RequestRecord.DependsOn` only read. New files add no package: all are in `package cleanup` (`retire_plan.go`, `retire_apply.go`, `retire_commands.go`, `retire_test.go`) and `package repositorymodel` (`area_map.go`, `area_map_test.go`). Package-level names added to `cleanup`: `retiredListPath`, `retiredListHeader`, `retireNow`, `beforeRetireDelete`, `afterRetirePlan`, `retireDryRunArgv`, `retireCandidate`, `retirePlan`, and `retire*`/`showIDPattern` helpers; a sibling test helper must not reuse them.
- **REQ-779 / REQ-774:** none (no shared file).
- **REQ-777 / REQ-778:** both marked blocks (`retired-grammar-fixture`, `retired-id-fixture`) are byte-identical to the board's copies (probe step 2 passes). `ParseRetiredRecords` returns the same ids for every existing input: `TestParseRetiredRecordsReadsIdsAndIgnoresEverythingElse`, `TestRetiredRecordsHasIDMatchesWholeIDTokensOnly` and `TestSnapshotIsRetiredIDFailsClosedWhenRetiredFileUnreadable` pass unchanged. The board module is untouched.
- **Router budget:** `instruction-reading-volume.py` exit 0, `contract-regressions.sh` exit 0, `staged-skills-contract.sh` PASS (D-28).

## Proposed CHANGELOG entry

**Retire Removes Old Covered Requests From the Archive** (no earlier entry uses this title)

What changes for an installed copy: a new `do-work retire` action and `do-work-cli retire [--older-than Nd] [--dry-run] [--commit]` remove archived UR folders whose REQs are all finished, older than the limit (default 30 days), and mapped to `covered` areas in `<project-root>/docs/product-requirements/areas.md`. Each removal leaves one line per id in `do-work/archive/retired.md` and one commit. Repo docs that linked a removed REQ point at its line. Nothing is removed without `--commit`, and a repo with no area map gets a refusal that names `baseline-areas`. `do-work-cli show REQ-NNN` prints a removed file from Git.

## Proposed lesson

- When a test has one subtest per refusal or hold reason, assert that the expected code is the fixture's **only** reason, not just that it is present; otherwise a fixture that trips a second, unrelated reason passes while proving nothing about its own (REQ-776's hold test was tightened this way before GREEN).

## Lessons read

Fixed-string grep in `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` for `[family: destructive-next-argv]` (REQ-629, REQ-660, REQ-781), `[family: commit-preflight-before-side-effect]` (0.305.49, 0.303.5, REQ-483, REQ-707), `[family: guard-on-one-entry-path]` (REQ-772, REQ-722, REQ-769, 0.305.31, REQ-658, REQ-593), `[family: alternate-writer-contract-drift]` (REQ-489, REQ-547, REQ-504, REQ-659, REQ-706), `[family: paired-predicate-drift]` (REQ-777); and in `_dev/primes/lessons-action-files.md` `[family: example-path-read-as-citation]` (REQ-676, REQ-775). Also the action template in `_dev/primes/lessons-action-files.md` § Template and `skills/do-work-knowledge/actions/baseline.md` § The Area Map.
