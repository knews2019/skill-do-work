# Builder brief for REQ-786 — a test pins that a second retire run appends to retired.md

Build in the assigned worktree. The integrator merges, runs the repository gate, reviews and decides the release.

- Operative name and branch — `worktree-agent-REQ-786-retire-second-run-append-test`.
- Worktree — `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-786-retire-second-run-append-test`. The coordinator creates it from main HEAD right before dispatch. Do not create it yourself.
- Read the current request, including D-01–D-06, Exploration and Scope, at `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/working/REQ-786-retire-second-run-append-test.md`. The verbatim source is `do-work/user-requests/UR-205/input.md` (finding F4).
- Hand-back — `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-091316/REQ-786-handback.md`.
- Progress log — `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-091316/REQ-786-progress.log`. Append a `<UTC> <phase> <command>` line (take the time with `date -u`) before and after each command expected to run for more than a minute.
- The hand-back and progress log are your only writable main-tree paths. Never stage or commit them.
- You may be any coding model. Everything below needs only plain shell, git, Go and file edits.

## Read first

1. `CLAUDE.md` and `skills/do-work/crew-members/{general,coding-guardrails,shared-principles,communication-style,testing}.md` (skip any that is missing).
2. The REQ's Exploration and Scope. Then, under `skills/do-work/tools/do-work-cli/`: `internal/cleanup/retire_plan.go:608-656` (`planChanges`), `internal/cleanup/retire_apply.go:36-216` (`commitRetirePlan`, `writeRetiredList`, `verifyRetiredList`), `internal/cleanup/retire_commands.go:116-120` (change kind), and `internal/cleanup/retire_test.go:37-200` and `:520-552` (helpers and the rollback test pattern).
3. `do-work/archive/UR-202/REQ-776-retire-command-removes-old-covered-archived-urs.md` § Lessons Learned. In `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md`, the bullets tagged `[family: assertion-passes-when-feature-is-dead]` (REQ-770, REQ-776) and `[family: smoke-vs-characterization]` (REQ-583).

## The one commit — tests only (D-06)

The tests pass on current code (`tdd: false`), so there is no failing RED commit. The red evidence is the mutation runs below. Edit only `skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go`. Append the helper and the two tests with exactly these names (D-02):

| Test | Pins |
| --- | --- |
| `TestRetireSecondCommitAppendsBatchAndKeepsEarlierBytes` | earlier bytes are an exact prefix; exactly one new `## ` heading naming the second batch commit; `ParseRetiredRecords` reads `REQ-1,REQ-2,UR-1,UR-2`; each id's lookup carries its own batch commit; the change kind for `do-work/archive/retired.md` is `append` |
| `TestRetireSecondCommitRollbackKeepsExistingRetiredList` | a second run whose second delete fails leaves `retired.md` byte for byte as the first run left it, the tree unchanged, HEAD unmoved, the index empty; the hook proves the list was already appended when the failure fired (D-05) |

The pre-dispatch agent verified the code below at main `f692b31f` through `go test -overlay` (both PASS, about 0.8 s each; `go vet` clean; `gofmt` clean). Use it as the starting point. Fit it into `retire_test.go` (add only the imports the file lacks: none are missing today), give each test a leading comment that names the failure it catches, and keep the names.

```go
// retireSecondRunFixture retires UR-001 once, then commits an old covered UR-002, so the next
// retire --commit takes the append branch. It returns the list bytes and batch commit of the
// first run and the HEAD the second run will name.
func retireSecondRunFixture(t *testing.T) (repositoryRoot string, firstList []byte, firstBatch, secondBatch string) {
	t.Helper()
	repositoryRoot = retireBaseFixture(t)
	commitCleanupFixture(t, repositoryRoot)
	firstBatch = runCleanupGit(t, repositoryRoot, "rev-parse", "HEAD")
	if result, _, output := runRetireCLI(t, repositoryRoot, "json", "retire", "--commit"); len(retireFindingsFor(result, "RETIRE-COMMITTED", "")) != 1 {
		t.Fatalf("first retire --commit did not commit; codes %v\n%s", retireCodes(result), output)
	}
	firstList, err := os.ReadFile(filepath.Join(repositoryRoot, "do-work/archive/retired.md"))
	if err != nil {
		t.Fatal(err)
	}
	writeCleanupFile(t, repositoryRoot, "do-work/archive/UR-002/input.md", retireInput("UR-002"))
	writeCleanupFile(t, repositoryRoot, "do-work/archive/UR-002/REQ-002-x.md", retireRequest("REQ-002", "completed", "UR-002", retireOldTime, retireAlphaPrime, ""))
	commitCleanupFixture(t, repositoryRoot)
	secondBatch = runCleanupGit(t, repositoryRoot, "rev-parse", "HEAD")
	return repositoryRoot, firstList, firstBatch, secondBatch
}

func TestRetireSecondCommitAppendsBatchAndKeepsEarlierBytes(t *testing.T) {
	repositoryRoot, firstList, firstBatch, secondBatch := retireSecondRunFixture(t)
	result, _, output := runRetireCLI(t, repositoryRoot, "json", "retire", "--commit")
	if len(retireFindingsFor(result, "RETIRE-COMMITTED", "")) != 1 {
		t.Fatalf("second retire --commit did not commit; codes %v\n%s", retireCodes(result), output)
	}
	kind := ""
	for _, change := range result.Changes {
		if change.Path == "do-work/archive/retired.md" {
			kind = change.Kind
		}
	}
	if kind != "append" {
		t.Errorf("retired.md change kind = %q, want append", kind)
	}
	secondList, err := os.ReadFile(filepath.Join(repositoryRoot, "do-work/archive/retired.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(secondList), string(firstList)) {
		t.Fatalf("earlier bytes are not a prefix:\n--- first\n%s--- second\n%s", firstList, secondList)
	}
	appended := string(secondList[len(firstList):])
	wantHeading := "\n" + repositorymodel.FormatRetiredBatchHeading(secondBatch, retireTestNow) + "\n\n"
	if !strings.HasPrefix(appended, wantHeading) || strings.Count(appended, "\n## ") != 1 {
		t.Errorf("appended text is not one batch heading naming %s:\n%s", secondBatch, appended)
	}
	records := repositorymodel.ParseRetiredRecords(string(secondList))
	if keys := strings.Join(records.IDKeys(), ","); keys != "REQ-1,REQ-2,UR-1,UR-2" {
		t.Errorf("retired ids = %s", keys)
	}
	for id, wantCommit := range map[string]string{"UR-001": firstBatch, "REQ-001": firstBatch, "UR-002": secondBatch, "REQ-002": secondBatch} {
		if lookup, found := records.Lookup(id); !found || lookup.Commit != wantCommit {
			t.Errorf("Lookup(%s) = %+v, %t; want commit %s", id, lookup, found, wantCommit)
		}
	}
}

func TestRetireSecondCommitRollbackKeepsExistingRetiredList(t *testing.T) {
	repositoryRoot, firstList, _, secondBatch := retireSecondRunFixture(t)
	treeBefore := retireTreeBytes(t, repositoryRoot)
	deleteCalls := 0
	appendedBeforeFailure := false
	beforeRetireDelete = func(path string) error {
		deleteCalls++
		if deleteCalls == 2 {
			// The list must already hold the new batch here, or the rollback had nothing to undo.
			onDisk, readError := os.ReadFile(filepath.Join(repositoryRoot, "do-work/archive/retired.md"))
			appendedBeforeFailure = readError == nil && len(onDisk) > len(firstList)
			return errors.New("injected delete failure for " + path)
		}
		return nil
	}
	t.Cleanup(func() { beforeRetireDelete = nil })
	result, exitCode, output := runRetireCLI(t, repositoryRoot, "json", "retire", "--commit")
	if len(retireFindingsFor(result, "RETIRE-TRANSACTION-FAILED", "")) != 1 || exitCode == 0 || result.Outcome == resultmodel.OutcomeSuccess {
		t.Fatalf("exit %d outcome %s codes %v\n%s", exitCode, result.Outcome, retireCodes(result), output)
	}
	if deleteCalls != 2 || !appendedBeforeFailure {
		t.Errorf("delete hook calls = %d, appended before the failure = %t; want 2 and true", deleteCalls, appendedBeforeFailure)
	}
	listAfter, err := os.ReadFile(filepath.Join(repositoryRoot, "do-work/archive/retired.md"))
	if err != nil || string(listAfter) != string(firstList) {
		t.Errorf("retired.md after rollback differs (err %v):\n%s", err, listAfter)
	}
	requireSameTree(t, "rollback", treeBefore, retireTreeBytes(t, repositoryRoot))
	if head := runCleanupGit(t, repositoryRoot, "rev-parse", "HEAD"); head != secondBatch {
		t.Errorf("HEAD moved to %s", head)
	}
	requireEmptyIndex(t, repositoryRoot)
}
```

## Mutation runs (the red evidence)

Apply each mutation alone in the worktree, run the probe command below, save the failing output into the hand-back, then revert with `git checkout -- <file>` on that one file and confirm `git status --short` shows only `retire_test.go`. Never commit a mutation. Paths are under `skills/do-work/tools/do-work-cli/`.

1. Prepend (D-03), `internal/cleanup/retire_plan.go:644`: build `after` as the new heading and lines followed by the earlier bytes. Expected: only `TestRetireSecondCommitAppendsBatchAndKeepsEarlierBytes` fails ("earlier bytes are not a prefix"). Also run the existing retire tests to show they all still pass under this mutation; that is the proof the new assertion is not decorative.
2. Drop the earlier bytes, `internal/cleanup/retire_plan.go:640`: start `after` from `retiredListHeader`. Expected: the append test fails because `verifyRetiredList` rolls the transaction back (codes `RETIRE-TRANSACTION-FAILED`).
3. Skip the tracked restore, `internal/gittransaction/git_transaction.go:1221` (`restoreTrackedFromHead`): return early when the path ends in `retired.md`. Expected: only `TestRetireSecondCommitRollbackKeepsExistingRetiredList` fails ("retired.md after rollback differs"); the existing `TestRetireCommitRollsBackWhenAnyDeleteFails` still passes.

If any test fails WITHOUT a mutation, that is a real defect: the REQ says fix it here. Record the fix as a scope change (new path, reason) and a D-07 decision, and note in `## Proposed CHANGELOG entry` that the release is then needed.

## Verify in the worktree

1. From `skills/do-work/tools/do-work-cli`, run `go test -count=1 ./internal/cleanup/...` and `go vet ./internal/cleanup/`, and `gofmt -l internal/cleanup/retire_test.go`. Report the package time. If a 30-second per-file budget fails once under load, rerun it once and record both runs.
2. From the worktree root, run `bash /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-091316/REQ-786-probe.sh`. It must print `REQ-786 probe PASS (2 named tests)` in under 30 seconds. Record runtime and output. (On untouched main it fails with `Missing PASS for TestRetireSecondCommitAppendsBatchAndKeepsEarlierBytes`, as expected.)
3. At the worktree root, run `bash _dev/tests/quiet-grep-pipeline-audit.sh` and `git diff --check`. Confirm `git diff --stat main...HEAD` lists only `skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go` and `git status --short` is clean after the commit.
4. Never run the repository gate `_dev/tests/maintainer-verify.sh`: the integrator runs it. Three builders share this machine.

Commit by exact path (`git add skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go`, never `-A`). The subject starts with `[REQ-786]`, and the message ends with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`. Keep the branch local; never push. Never edit `CHANGELOG.md`, `VERSION`, any `do-work/` path other than the hand-back and progress log, or anything under `/Users/t2/.claude/`. Record any open choice as D-07 onward and continue unattended; never wait for an answer.

## Hand-back headings

- `## Commits` — hash and subject.
- `## Files` — exact paths and what changed.
- `## Scope changes` — each change with its reason, or `none`.
- `## Red-green evidence` — the three mutation outputs (which test failed, the assertion line), and the clean PASS run.
- `## Verification` — commands, results, runtimes and retries.
- `## P-A-U` — PLAN, APPLY, UNIFY, including the branch diff checks.
- `## Decisions` — D-07 onward with Value and Risk, or `none`.
- `## Discovered Tasks` — outside this request, or `none`.
- `## Integration seams` — see below.
- `## Proposed CHANGELOG entry` — a descriptive title and a one-line "What changes for an installed copy". With no production fix, say: nothing changes for an installed copy (test only), so this is a no-release member (D-04).
- `## Proposed lesson` — one bullet or `none`.
- `## Lessons read` — the exact sections used.

## Integration seams

| Seam | What to report |
| --- | --- |
| REQ-785 (one shared link rewriter) moves `rewriteMarkdownTargets` out of `internal/cleanup/` to a lower package; `planChanges` calls it. | Confirm the new tests write no document links and call no rewriter, so they pass whichever package holds it. If REQ-785 lands first, its merge may also touch `retire_test.go` or other cleanup tests; report that the two tests are appended at the end of the file and conflict only by position. |
| REQ-784 (release guard reads every merge of a REQ) changes `internal/finalization/`. | No shared file. A test-only REQ-786 ships no path, so the guard has nothing to judge; if a production fix lands, name its path for the integrator. |

## Notes for the integrator

- Pre-flight baseline: `do-work/runs/work-2026-12-04-091316/REQ-786-preflight-probe.sh` passed five named existing retire tests at main `f692b31f` in 4.5 s. Record it with the repository gate via `advance`.
- GREEN probe: `REQ-786-probe.sh` fails on untouched main with `Missing PASS for TestRetireSecondCommitAppendsBatchAndKeepsEarlierBytes`, as expected. Run it via `-- --probe-file` after the merge. Both probes passed the quiet-grep scanner directly; the repository audit scans tracked files only.
- Release: test only, so a no-release member unless the hand-back reports a production fix (D-04).

Return the branch tip, the mutation results, the verification results, and any decision the integrator needs to resolve.
