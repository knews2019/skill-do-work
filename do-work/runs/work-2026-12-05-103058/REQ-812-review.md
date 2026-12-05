## Review: REQ-812 (the not-a-Git-repository finding names no placeholder command)

**Approve** — the finding no longer prints a command with `<git-repository>` in it, and every caller copes with the empty next command.
Route A | merge 641ab817 (RED 05d77698, GREEN e31b80a8)

### What's built
- Outside a Git repository, the Git transaction finding now has an empty `next_argv`. Its stop reason reads "rerun with --repo-root set to the root of a Git repository", and its `verification_argv` stays `git rev-parse --show-toplevel` (`internal/gittransaction/transaction_findings.go:40-47`).
- The placeholder test now rejects any whole `<…>` token in both argv lists of every declared failure kind (`transaction_findings_test.go:133-160`).
- The completeness test pins the empty next step, the new stop reason and the exact verification argv for this kind (`transaction_findings_test.go:68-80`).
- The core-cli product rule lost its Known gap line and names the renamed test (`docs/product-requirements/core-cli.md:510-513`).

### Decisions / risks for you
None.

### Entry-path sweep (check 1)
Every caller that turns a transaction failure into a finding goes through `gittransaction.BuildCommandResult` (`transaction_findings.go:116`), the only place a failure kind becomes a finding. Callers: `publication/publication_commands.go:230`, `doctor/doctor_repair.go:126` and `:162`, `toolboxcommands/mutation.go:46` (also reached from `architecture.go:201`), `requeststate/state_apply.go:132`, `cleanup/cleanup_apply.go:650`, `lifecycleadvance/checkpoint_commands.go:51`, `knowledgecommands/bkb_init.go:637`, `interview_commands.go:352/510/624`, `memory_commands.go:442/576/770`.

- (a) Empty `next_argv` is safe on every path. The JSON normalizer turns nil into `[]` (`resultmodel/result_model.go:1107-1109`). The text renderer prints `next:` only when the list is non-empty, so no broken command line appears; `stopped:` and `verify:` still print (`result_model.go:1215-1226`). `nextCommandVerb` and `advanceArgvCommandVerb` return "" for an empty list (`result_model.go:1133-1136`, `lifecycleadvance/evidence_gates.go:357-360`). No production code indexes a finding's `NextArgv[0]`. No runtime validator requires a non-empty next step for an error finding; the only such check is the test, which now exempts this kind on purpose. No shipped script replays a finding's `next_argv` (only `_dev/coordinated-runs/helpers/dw.sh:22`, which prints the advance record's own `next_argv`). Cleanup copies the whole finding and changes only code, IDs and evidence, so the new stop reason and verification argv survive (`cleanup/cleanup_apply.go:650-664`). Doctor appends the finding unchanged (`doctor_repair.go:126-131`). Finalization never rewrites this finding (it overrides `Findings[0].NextArgv` only for its own journal and collection findings, `finalization_auto_manifest.go:148`, `finalization_apply.go:700`).
- (b) No other gittransaction template carries an angle-bracket token in either argv (`transaction_findings.go:30-101`). The regex `^<[^<>]+>$` would miss an embedded form such as `--x=<y>`, but no current template has one.
- (c) `[]string{"git", "rev-parse", "--show-toplevel"}` is exact (`transaction_findings.go:45`) and pinned with `slices.Equal` (`transaction_findings_test.go:76-79`).
- (d) The cleanup row dropped only `wantNextArgv` (`cleanup/cleanup_apply_test.go:78-89`); nil compares equal to the un-normalized nil from `ApplyPlan`. The row still checks the failure code, the evidence reason (the underlying error text from `git_transaction.go:874`) and the verification argv. It does not check the stop reason (see M2).

### Findings

**Important:**
None.

**Minor:**
- M1 (pre-existing, not changed by this diff): `requeststate/state_apply.go:138-141` stamps `NextJustRecipe = "do-work-<transition> REQ-NNN"` onto every finding, including a not-a-Git-repository one, so lifecycle commands (claim, complete and others) still name a same-command `just` recipe next to the now-empty `next_argv`. The normalizer did not blank it before either, because `ExecuteTransaction` returns outcome `failure` with fixability `manual` (`git_transaction.go:463`, `result_model.go:1116`). — impact-negligible → report only
- M2: the cleanup test row for this kind does not assert `AutomationStopReason`, so cleanup carrying the new rerun guidance is shown by code (`cleanup_apply.go:655`) but not pinned by its own test (`cleanup_apply_test.go:144-154`). The gittransaction test pins the text at the source. — impact-negligible → report only

**Nit:**
- N1: the placeholder regex (`transaction_findings_test.go:137`) matches only whole-token placeholders. No current template has an embedded one, so this is report only. — impact-negligible → report only
- N2 (adjacent, outside this REQ's scope): `lifecycleadvance/advance_commands.go:169` and `evidence_gates.go:44` emit `<count>` tokens in the advance estimate argv. These are agent-filled estimator inputs, not gittransaction findings. — impact-negligible → report only

### Anti-bloat count (check 2)
Zero. No new helper, option or file. One import (`slices`) for the exact-argv check. The cleanup test edit is a one-line expectation change in a consumer of the shared finding (D-02); the core-cli edit is the rule update the REQ asks for. No decorative test was added; the existing placeholder test was renamed and widened.

### Requirements Checklist
- [x] Empty `next_argv` and a plain stop reason that says to rerun with `--repo-root` set to a Git repository root — delivered (`transaction_findings.go:43-45`)
- [x] `verification_argv` stays `git rev-parse --show-toplevel` — delivered
- [x] The placeholder test fails on any `<…>` token in any failure kind's finding — delivered for whole tokens (`transaction_findings_test.go:137-157`)
- [x] Known gap line updated in `docs/product-requirements/core-cli.md`; other UR-219 gaps remain, so `areas.md` correctly stays untouched — delivered

### Acceptance Testing

**Result: Pass** (implementation and integration stages)
- `go test -count=1 ./internal/gittransaction/ ./internal/cleanup/ ./internal/resultmodel/` at HEAD 641ab817: all three `ok`.
- `TestEveryRemediationNamesTheRunningCommandWithoutPlaceholders`, `TestEveryDeclaredFailureKindProducesACompleteFinding` and `TestCleanupPreflightRemediationMatchesEveryReachableFailureKind/not_git_repository` each PASS under `-v`.
- Built the CLI and ran `cleanup`, `memory-remember` and `memory-bootstrap` against a scratch non-Git folder. Each stopped on its own earlier check before the transaction, so the end-to-end text for this exact finding was not observed; the renderer guard at `result_model.go:1218` covers it by reading.

### Suggested Additional Testing
- Integration: run a lifecycle transition (for example `claim`) with `--repo-root` pointed at a non-Git folder that holds a valid queue, and confirm the text output shows `stopped: rerun with --repo-root …` and `verify: git rev-parse --show-toplevel` with no `next:` line.
- Deployment and live acceptance: not applicable (CLI internals, shipped with the next release).

## Review

**Overall: 95%** | 2026-12-05T11:25:25Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 95% |
| Test Adequacy | 90% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
None

**Minor findings:** M1 pre-existing: `requeststate/state_apply.go:138-141` adds a same-command `just` recipe to the not-a-Git-repository finding (unchanged by this diff) — impact-negligible → report only; M2 cleanup test row does not pin the stop reason (`cleanup_apply_test.go:144-154`; code copies it at `cleanup_apply.go:655`) — impact-negligible → report only; N1 placeholder regex misses embedded `--x=<y>` forms, none exist today (`transaction_findings_test.go:137`) — impact-negligible → report only; N2 adjacent `<count>` tokens in advance estimate argv (`advance_commands.go:169`, `evidence_gates.go:44`), outside this REQ — impact-negligible → report only
**Acceptance:** Pass — implementation and integration stages: the named gittransaction, cleanup and resultmodel tests pass at 641ab817; every BuildCommandResult caller and renderer handles an empty next argv.
**Restatement sweep:** redefined the `not_git_repository` finding's `next_argv` (now empty) and stop reason; `git grep` for `<git-repository>`, the old test name and the old stop reason across `skills`, `docs` and `_dev` finds only the updated `core-cli.md` rule and the unchanged underlying error text (`git_transaction.go:874`, used as evidence)
**Suggested testing:** 2 items
**Follow-ups created:** None (4 findings report only)

*Reviewed by review-work action*
