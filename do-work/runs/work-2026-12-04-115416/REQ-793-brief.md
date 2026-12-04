# Builder brief for REQ-793 — the link refusal names each caller's retry, and stakeholder-answers says planned targets

Build in the assigned worktree. The integrator merges, runs the repository gate, reviews and releases.

- Operative name and branch — `worktree-agent-REQ-793-link-refusal-names-caller-retry`.
- Worktree — `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-793-link-refusal-names-caller-retry`. The coordinator creates it from main HEAD right before dispatch. Do not create it yourself.
- Read the current request, including D-01 to D-09, Exploration and Scope, at `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/working/REQ-793-link-refusal-names-caller-retry.md`. The verbatim source is `do-work/user-requests/UR-209/input.md`.
- Hand-back — `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-115416/REQ-793-handback.md`.
- Progress log — `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-115416/REQ-793-progress.log`. Append a `<UTC> <phase> <command>` line (take the time with `date -u`) before and after each command expected to run for more than a minute.
- The hand-back and the progress log are your only two writable main-tree paths. Keep them out of the index and out of your commits.
- You may be any coding model. Everything below needs only plain shell, git and file edits.

## Read first

1. `CLAUDE.md`, then `skills/do-work/crew-members/{general,coding-guardrails,shared-principles,communication-style,testing}.md`.
2. `skills/do-work/tools/do-work-cli/prime-do-work-cli.md`, and `_dev/primes/prime-action-files.md` before you edit `skills/do-work/actions/stakeholder-answers.md`.
3. The REQ's Exploration: it holds every file:line pointer and the full caller sweep at main `a3c27a21`. REQ-792 (0.335.23) already landed in `move_rewrites.go`; build on main as it is.
4. Lessons: the Lessons Learned of `do-work/archive/UR-207/REQ-788-clarify-and-defer-gate-rewrite-links-to-moved-records.md`; decision D-10 in the archived REQ-789 file (`ls do-work/archive/*/REQ-789-*.md`); and the bullets tagged `[family: guard-on-one-entry-path]` and `[family: rule-direction-checked-against-callers]` in `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (use a fixed-string grep for each tag; the whole satellite is too large).

All Go paths below are under `skills/do-work/tools/do-work-cli/`.

## Commit 1 — RED, tests only

Use exactly these test names (REQ decision D-08). Give the new test a leading comment that names the failure it pins: the defer gate's link refusal said "run the transition again".

| Test | File | Change |
| --- | --- | --- |
| `TestClarifyAnswerRefusesWhenALinkingDocumentIsDirty` | `internal/publication/answer_test.go` (about line 1188) | Extend: `Findings[0].Evidence` joined holds "run the answer command again" and does not hold "transition". |
| `TestDeferGateLinkRefusalNamesTheDeferGateRetry` | `internal/publication/answer_test.go`, next to the test above | New. Seed with `seedClarifyClosureLinkFixture`, dirty `docs/notes.md`, then call `appendMoveLinkRewrites(PublicationPlan{Operation: OperationDeferGate, RepositoryRoot: root, Mutations: []PlannedMutation{{Kind: MutationMove, Path: clarifyClosureRequestPath, DestinationPath: "do-work/working/REQ-2-follow-up.md"}}})`. Assert `Refusal.Code == "LINK-REWRITE-BLOCKED"`, `Refusal.Paths` contains `docs/notes.md`, the reason holds "run the defer-gate command again" and does not hold "transition". |
| `TestURClosureRefusesWhenALinkingDocumentIsDirty` | `internal/requeststate/state_link_rewrite_test.go` (about line 92) | Extend: the evidence holds "run the complete command again" and does not hold "transition". |
| `TestClosingFinalizationNamesADirtyLessonsIndexNotInCommitPaths` | `internal/finalization/finalization_closure_links_test.go` (about line 212) | Extend through its helper `assertNamedLessonsIndexRefusal` (about line 251): no evidence line contains "transition", and the line holding `LINK-REWRITE-BLOCKED` contains "the finalize command". Keep the two existing counts exactly as they are (D-07). |

Check the new test's struct fields against `internal/publication/publication_types.go` before you write it; if a field name differs, keep the test name and record the change as a decision. After the RED commit, run the GREEN probe below and save its failing output: the new assertions fail on "run the transition again".

## Commit 2 — GREEN, wording

1. `internal/markdownlinks/move_rewrites.go`: add a `commandName string` parameter to `PlanMoveRewrites`, second after `repositoryRoot`. The blocked reason at about line 97 becomes `fmt.Sprintf("the %s command moves a file these documents link to, and they have uncommitted changes; commit or restore them, then run the %s command again", commandName, commandName)`. Update the doc comment (about lines 38-47) so it says the caller names its command and the planner still owns the wording. Do not edit the `RefreshLessonsIndexTokens` comment (D-09).
2. `internal/requeststate/state_types.go`: add `RetryCommand string` to `StateOptions`, with a one-line comment: the command a refusal tells the caller to run again; empty means the transition's own command.
3. `internal/requeststate/state_plan.go` `planLinkRewrites` (about line 487): pass `plan.Options.RetryCommand`, or `string(plan.Options.Transition)` when it is empty.
4. `internal/publication/publication_manifest.go` `appendMoveLinkRewrites` (about line 232): pass `string(plan.Operation)`.
5. `internal/finalization/finalization_prepare.go` (about line 145) and `internal/finalization/finalization_apply.go` (about line 275): set `RetryCommand: "finalize"` in the `StateOptions` literal.
6. `skills/do-work/actions/stakeholder-answers.md` line 88 (Step 7): change "stages only its declared paths" to "stages only its planned targets". Change nothing else in that file.

No change to when the refusal fires, which paths block, or the finding code. Grep the CLI module once more for every `PlanMoveRewrites` call and every `requeststate.StateOptions{` literal, and report in the hand-back any caller that is not covered by the Exploration sweep.

## Verify in the worktree

1. From `skills/do-work/tools/do-work-cli`, run `go test -count=1 ./internal/markdownlinks/... ./internal/requeststate/... ./internal/publication/... ./internal/finalization/...` and `go vet` on the same packages, and `gofmt -l` on the nine Go files in Scope. Report package times. If a 30-second per-file budget fails once under load, rerun it once and record both runs.
2. Run `bash /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-115416/REQ-793-probe.sh` with your worktree root as CWD. It must print `REQ-793 probe PASS (4 named tests, planner and Step 7 wording)` within 30 seconds. Record the runtime and output. At base it fails with `Missing PASS for TestDeferGateLinkRefusalNamesTheDeferGateRetry`; on your RED commit it fails on the new assertions.
3. At the worktree root, run `bash _dev/tests/contract-regressions.sh`, `bash _dev/tests/shipped-package-reference-contract.sh`, `bash _dev/tests/quiet-grep-pipeline-audit.sh` and `git diff --check`. Confirm `git diff --stat main...HEAD` lists exactly the ten Scope files and `git status --short` is clean after both commits.

Never run the repository gate `_dev/tests/maintainer-verify.sh`; the integrator runs it.

## Rules

- Write only the ten Scope files and the two main-tree notes above. Commit by exact path (never `git add -A` or `git commit -a`).
- Begin both commit subjects with `[REQ-793]` (RED first: `[REQ-793] RED: …`, then `[REQ-793] GREEN: …`). End both commit messages with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`. Keep the branch local; never push.
- Never edit `skills/do-work/CHANGELOG.md`, `VERSION`, any other `do-work/` path, or anything under `/Users/t2/.claude/`.
- REQ-791's builder or integrator may be working at the same time; never touch its files.
- Never ask a question. Record each open choice as D-10 onward (DECIDE & STATE or ESCALATE, with Value and Risk) and continue.

## Hand-back headings

- `## Commits` — hashes and subjects.
- `## Files` — exact paths and what changed.
- `## Scope changes` — each change and why, or `none`.
- `## Red-green evidence` — the RED probe failure lines and the GREEN probe PASS line.
- `## Verification` — commands, results, runtimes and retries.
- `## P-A-U` — PLAN, APPLY, UNIFY, including the exact branch diff check.
- `## Decisions` — D-10 onward.
- `## Discovered Tasks` — work outside this request, or `none`.
- `## Integration seams` — see below.
- `## Proposed CHANGELOG entry` — a descriptive title and a short "What changes for an installed copy" paragraph: a blocked link rewrite now names the command to run again (answer, defer-gate, the lifecycle command, or finalize) instead of "the transition", and stakeholder-answers Step 7 says planned targets.
- `## Proposed lesson` — one bullet or `none`.
- `## Lessons read` — exact sections used.

## Integration seams

| Seam | What to report |
| --- | --- |
| REQ-792 (released 0.335.23) edited `internal/markdownlinks/move_rewrites.go` lines 85-107 (the lessons-index refresh call and its helper). This REQ edits the same file's signature, doc comment and line 97. | Confirm the branch is based on a main that contains REQ-792's commits and that the merge of `move_rewrites.go` is clean. |
| REQ-791 (stale-run sweep) edits `internal/cleanup/` and may be integrating on main while you build. | No shared file. Confirm `git diff --stat main...HEAD` touches nothing under `internal/cleanup/`. |
| REQ-789's count pin (exactly one evidence line with "commit or restore" and "finalize again") lives in `finalization_closure_links_test.go`. | State that the pin is unchanged and passing (D-07), or record the deliberate update as a decision. |
| `PlanMoveRewrites` gains a parameter; `requeststate.StateOptions` gains a field. | List every call site and `StateOptions` literal you checked, and say which kept the default retry. |

## Notes for the integrator

- Pre-flight baseline: `REQ-793-preflight-probe.sh` passed its 8 named existing tests on main `a3c27a21` in about 5 seconds. The coordinator records pre-flight with the repository gate through `advance`.
- The GREEN probe failed at base in about 2 seconds with `Missing PASS for TestDeferGateLinkRefusalNamesTheDeferGateRetry`, as expected. Run it through `-- --probe-file` after the builder lands. Both probes use here-strings, no `| grep -q` and no process substitution; they are untracked, so the repository quiet-grep audit cannot see them and they were checked by hand.
- The integrator picks the patch version and writes the changelog, its installed mirror and the version files.

Return the branch tip, the RED and GREEN results, the verification, and any decision the integrator needs to resolve.
