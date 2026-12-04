# REQ-793 hand-back — the link refusal names each caller's retry, and stakeholder-answers says planned targets

Branch `worktree-agent-REQ-793-link-refusal-names-caller-retry`, tip `1ad0baa6`, based on main `9247ac30` (main had not moved at 2026-12-04T12:27Z).

## Commits

- `21f37ad5` [REQ-793] RED: link refusal tests name each caller's retry
- `1ad0baa6` [REQ-793] GREEN: link refusal names each caller's retry command

## Files

All Go paths are under `skills/do-work/tools/do-work-cli/`.

- `internal/markdownlinks/move_rewrites.go` — `PlanMoveRewrites(repositoryRoot, commandName, moveMap, blockingDirtyPaths)`. The blocked reason is now `fmt.Sprintf("the %s command moves a file these documents link to, and they have uncommitted changes; commit or restore them, then run the %s command again", commandName, commandName)`. The doc comment says the caller names its command and the planner still owns the wording. The `RefreshLessonsIndexTokens` comment is untouched (D-09).
- `internal/requeststate/state_types.go` — `StateOptions.RetryCommand string` with a one-line comment (placement: D-10).
- `internal/requeststate/state_plan.go` — `planLinkRewrites` passes `RetryCommand`, or `string(plan.Options.Transition)` when empty.
- `internal/publication/publication_manifest.go` — `appendMoveLinkRewrites` passes `string(plan.Operation)`.
- `internal/finalization/finalization_prepare.go`, `internal/finalization/finalization_apply.go` — `RetryCommand: "finalize"` in each `StateOptions` literal.
- `internal/publication/answer_test.go` — `TestClarifyAnswerRefusesWhenALinkingDocumentIsDirty` extended; new `TestDeferGateLinkRefusalNamesTheDeferGateRetry`.
- `internal/requeststate/state_link_rewrite_test.go` — `TestURClosureRefusesWhenALinkingDocumentIsDirty` extended ("run the complete command again", no "transition").
- `internal/finalization/finalization_closure_links_test.go` — `assertNamedLessonsIndexRefusal` gains two checks: no evidence line says "transition", and the `LINK-REWRITE-BLOCKED` line names "the finalize command". The two existing counts are unchanged.
- `skills/do-work/actions/stakeholder-answers.md` — Step 7: "stages only its declared paths" became "stages only its planned targets". Nothing else changed.

## Scope changes

none

## Red-green evidence

RED (on `21f37ad5`, probe exit 1, about 1 s):

```
answer_test.go:1208: refusal evidence "the transition moves a file … then run the transition again": want the answer command's retry and no "transition"
--- FAIL: TestClarifyAnswerRefusesWhenALinkingDocumentIsDirty
answer_test.go:1245: refusal reason "the transition moves a file … then run the transition again": want the defer-gate command's retry and no "transition"
--- FAIL: TestDeferGateLinkRefusalNamesTheDeferGateRetry
state_link_rewrite_test.go:112: refusal evidence "the transition moves a file … then run the transition again": want the complete command's retry and no "transition"
--- FAIL: TestURClosureRefusesWhenALinkingDocumentIsDirty
finalization_closure_links_test.go:228 and :242: evidence line "lifecycle plan refused: LINK-REWRITE-BLOCKED: the transition moves a file … run the transition again" says "transition" / does not name the finalize command
--- FAIL: TestClosingFinalizationNamesADirtyLessonsIndexNotInCommitPaths
```

GREEN (on the GREEN tree, probe exit 0, 4 s): `REQ-793 probe PASS (4 named tests, planner and Step 7 wording)`

## Verification

Run from the worktree, all on the GREEN tree. No retries were needed.

| Command | Result | Time |
| --- | --- | --- |
| `go test -count=1 ./internal/markdownlinks/... ./internal/requeststate/... ./internal/publication/... ./internal/finalization/...` | ok: markdownlinks 1.1 s, requeststate 13.7 s, publication 33.3 s, finalization 72.4 s | 73 s wall |
| `go vet` on the same four packages, then `go vet ./...` (whole module, catches any other `PlanMoveRewrites` caller) | clean | <5 s |
| `gofmt -l` on the nine Go files in Scope | empty | — |
| `bash REQ-793-probe.sh` | PASS line above | 4 s |
| `bash _dev/tests/contract-regressions.sh` | "Contract regression checks passed." | 28 s |
| `bash _dev/tests/shipped-package-reference-contract.sh` | PASS | 1 s |
| `bash _dev/tests/quiet-grep-pipeline-audit.sh` | passed (158 tracked shell files) | 1 s |
| `git diff --check main...HEAD` | clean | — |
| `git merge-tree --write-tree main HEAD` | clean | — |

The publication and finalization package times exceed 30 s as whole packages; no per-file budget applies to a plain `go test`, and nothing failed.

## P-A-U

- **PLAN:** Follow D-04 to D-08 exactly: the planner takes a command name, request-state passes `RetryCommand` or the transition, publication passes its operation, finalization sets "finalize". Tests first, with the four names fixed by D-08.
- **APPLY:** RED commit `21f37ad5` holds only the three test files. GREEN commit `1ad0baa6` holds the six code files and the action file. No change to when the refusal fires, which paths block, or the finding code: the only changed expression is the `Reason` string, and the two other refusal reasons (cannot list, cannot read) are unchanged.
- **UNIFY:** `git diff --stat main...HEAD` lists exactly the ten Scope files (58 insertions, 11 deletions). `git status --short` in the worktree is clean. I read every hunk of the diff: no debug output, and the only comment changes are the planner doc comment and the new field comment.

## Decisions

- **D-10 (DECIDE & STATE)** — `RetryCommand` sits after `RecordCommitHashOnly`, in the struct's commented-field section, not second after `Transition`. A commented field right after `Transition` makes gofmt break the alignment block and rewrite the `Transition` line too. Value: a two-line diff that matches how the struct already documents fields. Risk: none; field order has no effect on keyed literals.
- **D-11 (DECIDE & STATE)** — Call-site sweep after the change (grep `PlanMoveRewrites(` and `StateOptions{` over the module, `go vet ./...` clean). `PlanMoveRewrites` has exactly two callers: `requeststate/state_plan.go` and `publication/publication_manifest.go`. `StateOptions` literals outside tests: `finalization_prepare.go:145` and `finalization_apply.go:275` set "finalize". These keep the default (the transition name): `requeststate/state_commands.go:41` (the lifecycle commands themselves: claim, recover-claim, unblock, complete, fail, cancel), `lifecycleadvance/queue_commands.go:160,216,234` (hold, unblock, claim through `applyQueueState` at line 690), `lifecycleadvance/recovery_commands.go:125`, `repairvalidation/already_green.go:255`. Test literals in `requeststate/*_test.go` keep the default. No caller outside the Exploration sweep; `state_commands.go:41` is the CLI entry the Exploration implied through `refusalResult`. Value: every caller is accounted for. Risk: none found.

## Discovered Tasks

- Inherited from D-06, report only: when `advance` (claim, unblock, hold) or `recover` reaches a dirty linking document, the refusal says "the claim command" or, for a hold, "the hold-archive-collision command", which is an internal transition name and not a CLI command. Whether a hold moves a file at all was not checked. One `RetryCommand: "advance"` line per `lifecycleadvance` literal would fix it if it matters.

## Integration seams

- **REQ-792:** the branch base `9247ac30` contains `a78af31d` (REQ-792 complete, 0.335.23). `git merge-tree --write-tree main HEAD` is clean; `move_rewrites.go` changes touch the signature, doc comment and the blocked-reason line only, not REQ-792's lessons-index lines.
- **REQ-791:** `git diff --stat main...HEAD -- skills/do-work/tools/do-work-cli/internal/cleanup` is empty. No shared file.
- **REQ-789 count pin (D-07):** unchanged and passing. The inner line now reads "lifecycle plan refused: LINK-REWRITE-BLOCKED: the finalize command moves … then run the finalize command again", which does not contain "finalize again", so exactly one line still holds both "commit or restore" and "finalize again". The helper's new check fails loudly if a later reword breaks that.
- **Signature and field:** see D-11 for every call site and literal and which kept the default.

## Proposed CHANGELOG entry

**Link-rewrite refusals name the command to run again**

What changes for an installed copy: when a move is blocked because a document that links to the moved file has uncommitted changes, the `LINK-REWRITE-BLOCKED` reason now names the command to run again — the answer command, the defer-gate command, the lifecycle command (for example complete), or the finalize command — instead of "the transition". When the refusal fires, which paths it names and its finding code are unchanged. `stakeholder-answers` Step 7 now says the answer command stages only its planned targets, which include link rewrites.

## Proposed lesson

- [family: guard-on-one-entry-path] A shared planner that owns a refusal sentence must take the caller's name as input: wording written for its first caller ("run the transition again") reads wrong for every caller that joins the planner later, and the caller is the only place that knows its own retry.

## Lessons read

- `do-work/archive/UR-207/REQ-788-clarify-and-defer-gate-rewrite-links-to-moved-records.md` — builder D-08 and review F1 (the wording kept byte-identical, report only), and Lessons Learned (key the rule on the chokepoint; the defer gate had no dirty-document test).
- `do-work/archive/UR-207/REQ-789-closing-finalization-names-and-accepts-dirty-link-docs.md` — D-05 and D-10 (the count pin and its predicted break if the inner reason says "finalize again").
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — bullets tagged `[family: guard-on-one-entry-path]` (lines 9-12, 26, 28, 80, 81, 181) and `[family: rule-direction-checked-against-callers]` (lines 59, 82), found by fixed-string grep.
- `_dev/primes/prime-action-files.md` — Traps (`alternate-writer-contract-drift`: I grepped for other copies of "stages only its declared paths"; only archived records hold it) and Stakes.
