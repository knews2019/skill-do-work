## Commits

- RED `c8d762f6` adds two runtime tests.
- GREEN `51843cd9` adds and documents `utc_instant`.
- Branch `worktree-agent-REQ-810-now-json-carries-the-instant` has a clean working tree at `51843cd9`.

## Files

- `skills/do-work/tools/do-work-cli/internal/corehelpers/commands.go` (modified) — only handleNow changed. It uses one clock reading for both result fields. REQ-811's timestamp-audit functions are separate.
- `skills/do-work/tools/do-work-cli/internal/corehelpers/commands_test.go` (modified) — covers exact text and JSON rendering and the argument refusal.
- `skills/do-work/tools/do-work-cli/internal/resultmodel/result_model.go` (modified) — adds one optional JSON field.
- `docs/product-requirements/core-cli.md` (modified) — names the public field and its tests and removes the REQ-810 Known gap.

## Scope changes

All four paths match the declared Scope. The planning write set added the result-model field and the required product-rule update to the two captured implementation paths. Six Known gap entries remain, so the core-cli coverage row stays as is.

## Red-green evidence

- `TestNowRendersSameUTCInstantInTextAndJSON` failed at RED because JSON reported success with an empty `utc_instant` while text returned a valid instant and one newline. It passes at GREEN.
- `TestNowRejectsArguments` passed at RED and GREEN with exit 2 and `HELPER-USAGE`.

## Verification

- Focused baseline registration probe passed on main. The coordinator gate at `b21dae95c05f6823e7ef524911f1c8aef84cd118` reported `GATE-EXIT=1 WALL=111s`. Pre-flight remains unrecorded.
- GREEN probe passed. The corehelpers, resultmodel and commandruntime package suites passed with `go test -count=1`.
- `go vet ./...`, the quiet-grep audit, Bash syntax checks for both probes and `git diff --check 010bab90 HEAD` passed.
- The CLI launcher emitted the same UTC second in JSON and text. Text ended in one newline. The argument invocation emitted `HELPER-USAGE`, omitted the instant and exited 2.
- P-A-U: Traced the handler, runtime and result contract. Made the four scoped edits. Reviewed all four files for behavior, proof, scope and debug artifacts.

## Decisions

- D-01. Use the top-level `utc_instant` string. Its value has no newline. Text adds one newline to that same value.
- D-02. The probe names the two runtime tests. The parity test replays the same observed command result through the text runtime to avoid a second-boundary race.
- D-03. Remove the resolved REQ-810 gap and cite the tests in the product rule. Other open gaps still govern the area row.

## Discovered Tasks

None.

## Proposed CHANGELOG entry

**The now command returns its UTC instant in JSON**

Installed copies expose the whole-second UTC timestamp in the `utc_instant` field when callers run `do-work-cli --format json now`.

## Proposed lesson

None.
