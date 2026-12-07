## Review: REQ-849

**Approve** — REQ-849 (renaming the handoff action to `session-handoff` and surveying commits in every linked worktree) meets every requirement in UR-233 (session-handoff rename and linked-worktree commit survey), passes canonical and live acceptance checks across all entry paths, and has zero must-fix defects.
Route B | `07d65c0881647b6b6196f8c106130b9489483eac..3838e82c6a1d91866ff1f57a3bf865bb5492ddb8`

### What's built
- Renamed `skills/do-work/actions/restart-with-parallel-handoff.md` to `skills/do-work/actions/session-handoff.md` (`# Session Handoff Action`), updated `skills/do-work/SKILL.md` routing (`handoff`, `hand off`, `restart prompt`, `session-handoff`; dropped `run-parallel-handoff`, `phandoff`, `restart-with-parallel-handoff`), kept `do-work handoff` in `skills/do-work/actions/help.md` and `SKILL.md`, and updated `skills/do-work/crew-members/communication-style.md` and `skills/do-work/actions/work-reference.md`.
- Updated `handoff-state-survey` in `skills/do-work/tools/do-work-cli/internal/corehelpers/handoff.go` to parse NUL-delimited `git worktree list --porcelain -z`, emit linked worktrees first with `HANDOFF-WORKTREE-AHEAD` and `HANDOFF-WORKTREE-COMMIT` for any branch name or detached `HEAD`, preserve `HANDOFF-MERGED-BUILDER` / `HANDOFF-UNMERGED-BUILDER` for orphaned `worktree-agent-*` branches, read the 15 recent commits from `refs/heads/<integrationBranch>`, and emit `HANDOFF-WORKTREE-STATUS-ERROR` warnings instead of aborting on per-worktree status failures.
- Updated `skills/do-work/actions/session-handoff.md` Steps 2–3 (required `--integration-branch <name>` flag, new finding codes, positive `HANDOFF-WORKTREE-CLEAN` removal gate) and added four focused Go tests in `skills/do-work/tools/do-work-cli/internal/corehelpers/handoff_test.go`.

### Decisions / risks for you
- None. All five builder/qualification decisions (`D-01` through `D-05`) are documented and match the diff. Selected heavy lanes (`do-work-cli-integrations`, `staged-skills`, `updater`, `installer`) are still pending in the integration drain.

### Findings

**Must-fix (Critical / Important):**
- None.

**Minor (report only):**
- **F1:** `skills/do-work/tools/do-work-cli/internal/corehelpers/handoff.go:146,159,172,186,204,225` — `HANDOFF-WORKTREE`, `HANDOFF-WORKTREE-AHEAD`, `HANDOFF-WORKTREE-COMMIT`, `HANDOFF-WORKTREE-COMMITS-ERROR`, and `HANDOFF-WORKTREE-STATUS-ERROR` interpolate raw `record.path` into `Evidence`, whereas `HANDOFF-WORKTREE-DIRTY` (line 245) quotes it with `strconv.Quote(record.path)`. When a worktree directory name contains a literal newline (as in the odd-path fixture `odd\nworktree`), JSON stays valid and `verify:` argv stays quoted, but `observed_evidence` carries raw `\n` and splits text-mode `finding` lines across two lines (violating the single-line evidence check enforced in `handoff_test.go:38,174,347`, which `TestHandoffSurveyUsesExplicitIntegrationBranchFromLinkedCheckout` omitted). — `impact-negligible → report only`
- **F2:** `skills/do-work/tools/do-work-cli/internal/corehelpers/handoff.go:166-178` — `HANDOFF-WORKTREE-COMMITS-ERROR` adds an unrequested sibling warning path for failed `git log` reads (documented in `session-handoff.md:59`), but no unit test in `handoff_test.go` exercises that branch. — `impact-negligible → report only`

**Nit (report only — zero score impact):**
- **F3:** `skills/do-work/tools/do-work-cli/internal/corehelpers/handoff.go:78,83` — pre-existing `git branch --merged/--no-merged` check still passes bare `integrationBranch`, while lines 50, 87, and 164 qualify `refs/heads/` + `integrationBranch`; only matters if a tag shares the integration branch name. — `impact-negligible → report only`
- **F4:** `skills/do-work/actions/session-handoff.md:66` — Step 3 writes `git worktree remove <path>` without showing `--` or shell quoting for paths with spaces or leading dashes. — `impact-negligible → report only`

### Requirements Checklist
- [x] Rename `skills/do-work/actions/restart-with-parallel-handoff.md` to `skills/do-work/actions/session-handoff.md` titled `# Session Handoff Action` — delivered (`git diff --no-renames` confirms delete + add; REQ-845 `full-gate.lock` bullet preserved on line 37).
- [x] Keep `do-work handoff` as main menu command — delivered (`skills/do-work/actions/help.md:34`, `skills/do-work/SKILL.md:4,33`).
- [x] Update shorthand in `skills/do-work/crew-members/communication-style.md` to `session-handoff` — delivered (line 100).
- [x] Update every shipped reference outside changelogs and archived `do-work/` records; keep `handoff`, `hand off`, `restart prompt`, `session-handoff` in `SKILL.md` and drop `run-parallel-handoff`, `phandoff`, `restart-with-parallel-handoff` — delivered (`SKILL.md:33`, `work-reference.md:447`, `communication-style.md:100`; zero live shipped matches remain; historical `_dev/primes/lessons-action-files.md:9` and `docs/run-prompts/2026-12-07-test-gate-cost-follow-ups.md:72,76` left untouched).
- [x] Report ahead count and unmerged commits for every linked worktree returned by `git worktree list` regardless of branch name or detached `HEAD` — delivered (`handoff.go:67-71,152-210`).
- [x] Keep `worktree-agent-*` branch check for orphaned branches whose worktree folder is gone — delivered (`handoff.go:73-85`).
- [x] Print linked worktree findings before the 15 main-branch commits (`HANDOFF-RECENT-COMMIT`) and main-tree dirty files (`HANDOFF-WORKTREE-DIRTY`) — delivered (`handoff.go:65-100`).
- [x] Emit a warning finding when reading status fails on one worktree and continue surveying the rest — delivered (`handoff.go:219-231`, returns `OutcomeSuccess`).
- [x] Do not scan outside `git worktree list` for separate clones — delivered.
- [x] Update `session-handoff.md` Step 2 and Step 3 (including `--integration-branch <name>` and safe removal guidance) — delivered (`session-handoff.md:45-68`).
- [x] Add unit tests in `handoff_test.go` covering non-`worktree-agent-*` branch commits, detached worktree commits, and status failure continuation — delivered (plus qualification test `TestHandoffSurveyUsesExplicitIntegrationBranchFromLinkedCheckout`).

### Entry-Path Sweep
Every caller, wrapper, alias, flag mode, and output consumer was checked:
1. **Shell wrapper (`skills/do-work/scripts/handoff-state-survey.sh`):** forwards `"$@"` to `do-work-cli.sh --format text handoff-state-survey`. Verified from a linked checkout (`linked with spaces`) with `--integration-branch=release/train` (exit 0, linked worktrees first, `HANDOFF-RECENT-COMMIT` shows `release/train`), positional `release/train` rejected with `HELPER-USAGE` (exit 2), missing default branch rejected with `HELPER-USAGE` (exit 2).
2. **Direct CLI (`skills/do-work/tools/do-work-cli.sh --repo-root <path> --format json|text handoff-state-survey`):** verified default `main` resolution from a linked checkout (`outcome: success`, exit 0, JSON findings in exact linked-first order) and explicit `--integration-branch <name>` (Go tests + live fixture).
3. **Core skill router and help (`skills/do-work/SKILL.md:4,33`, `skills/do-work/actions/help.md:34`):** `handoff`, `hand off`, `restart prompt`, and `session-handoff` route to `./actions/session-handoff.md`; `argument-hint` and help menu keep `do-work handoff`; dropped names (`run-parallel-handoff`, `phandoff`, `restart-with-parallel-handoff`) are absent from all live shipped files.
4. **Always-on alias (`skills/do-work/crew-members/communication-style.md:100`):** standalone `session-handoff` points to `actions/session-handoff.md`.
5. **Action cross-references (`skills/do-work/actions/work-reference.md:447`):** stop-before-end reference points to `actions/session-handoff.md`.
6. **Output consumers:** `skills/do-work/actions/session-handoff.md` Steps 2–3 (matches every emitted code including `HANDOFF-WORKTREE-AHEAD`, `HANDOFF-WORKTREE-COMMIT`, `HANDOFF-WORKTREE-STATUS-ERROR`, `HANDOFF-WORKTREE-COMMITS-ERROR`, `HANDOFF-WORKTREE-CLEAN`); `skills/do-work/tools/do-work-cli/internal/corehelpers/commands_test.go:322` (verifies JSON/text parity and non-info `NextArgv`/`VerificationArgv`); `commands.go:421` (`HANDOFF-WORKTREE-MISSING` defaults); `handoff_test.go` (6 unit tests). No other Go package, shell script, or sibling skill parses `HANDOFF-*` output.

### Anti-Bloat Count
- **Files beyond ask:** `0` (exact 7-file match with declared Scope and `write_set`; 1 deleted + 1 added rename + 5 modified).
- **CLI flags/options beyond ask:** `0` (`--integration-branch` unchanged).
- **Helpers/types beyond ask:** `0` unneeded abstractions (`handoffWorktreeRecord`, `handoffCommitRecord`, `parseWorktreeRecords`, `parseCommitRecords`, `worktreeHeaderFinding`, `surveyLinkedWorktreeCommits`, `surveyWorktreeStatus`, `singleLineText` are all single-purpose, reused across call sites or required by the two-pass ordering and NUL parsing, and replace deleted `nonemptyNULFields`; all new identifiers satisfy Coding Guardrails §5 Naming for Reach).
- **Defensive surface beyond explicit ask:** `1` (`HANDOFF-WORKTREE-COMMITS-ERROR` fallback in `handoff.go:166-178` — small, consistent with non-aborting survey resilience, noted in F2 for lacking a unit test).
- **Decorative tests beyond ask:** `0` (3 builder tests directly pin UR-233 fixtures; 1 qualification test `TestHandoffSurveyUsesExplicitIntegrationBranchFromLinkedCheckout` pins two real bugs proved by RED replay in `integration-edge-red.log`).

### Restatement Sweep
- **Redefined elements (this diff only; UR-233 has only REQ-849, no earlier wave integration, REQ-842 is independent and unintegrated):**
  1. Handoff action filename, title, routing triggers, and shorthand alias (`restart-with-parallel-handoff` / `run-parallel-handoff` / `phandoff` → `session-handoff`, keeping `do-work handoff`).
  2. `handoff-state-survey` output ordering (linked worktrees first), finding set (`HANDOFF-WORKTREE-AHEAD`, `HANDOFF-WORKTREE-COMMIT`, `HANDOFF-WORKTREE-STATUS-ERROR`, `HANDOFF-WORKTREE-COMMITS-ERROR`), required `--integration-branch <name>` flag (no positional branch argument), and positive `HANDOFF-WORKTREE-CLEAN` removal gate.
- **Sweep result:** Grepped `skills/`, `suite/`, `docs/`, `_dev/coordinated-runs/`, `_dev/primes/`, `_dev/tests/`, and `README.md` (outside changelogs and archived `do-work/` records) for old names, `RESTART-PROMPT`, `handoff-state-survey`, `HANDOFF-*`, and positional integration-branch wording. Verified zero stale shipped restatements; `bash _dev/tests/shipped-package-reference-contract.sh` passed. Historical matches (`_dev/primes/lessons-action-files.md:9`, `docs/run-prompts/2026-12-07-test-gate-cost-follow-ups.md:72,76`) remain untouched per REQ-849 Constraints.

### Acceptance Testing
**Result: Pass** (Implementation and Integration stages exercised)
- Verified builder RED replay logs (`/tmp/do-work-coordinated-20261207/integrate-REQ-849/REQ-849-red.log`, `integration-edge-red.log`), GREEN probe logs (`REQ-849-tip-probe.log`, `integration-edge-green.log`), and pinned full gate evidence at `3838e82c` (`gate-record.json`, exit 0).
- Re-ran `go test -count=1 -v -run 'TestHandoffSurvey' ./internal/corehelpers/` (6/6 PASS in 1.432s), `bash do-work/runs/work-2026-12-07-coordinated/REQ-849-probe.sh` (PASS in 0.814s), and `bash _dev/tests/shipped-package-reference-contract.sh` (PASS).
- Ran a live disposable multi-worktree fixture under `/tmp` via both `skills/do-work/scripts/handoff-state-survey.sh` and `skills/do-work/tools/do-work-cli.sh --format json` from a linked checkout (`linked with spaces`) with: arbitrary non-`worktree-agent-*` branch, detached `HEAD`, space path, newline path (`odd\nworktree`), corrupt-index worktree (status failure), deleted/prunable worktree with unmerged commit, clean merged worktree (`ahead=0`), orphaned merged + unmerged `worktree-agent-*` branches, dirty main worktree, explicit `--integration-branch=release/train`, default `main`, and positional branch rejection (exit 2). All linked worktrees appeared before orphaned branches, `HANDOFF-RECENT-COMMIT` (showing the integration branch, not linked `HEAD`), and main `HANDOFF-WORKTREE-DIRTY`; status failure emitted `HANDOFF-WORKTREE-STATUS-ERROR` and continued with exit 0; newline path surfaced F1.

### Suggested Additional Testing
- **Deployment / Live acceptance: unassessed.** Run the four pending heavy lanes (`do-work-cli-integrations`, `staged-skills`, `updater`, `installer`) in the integration drain and verify an installed copy routes `session-handoff` and `do-work handoff` to `actions/session-handoff.md` with no stale `restart-with-parallel-handoff.md` file left behind.
- **Edge case:** Run `handoff-state-survey` in a repository whose primary checkout is a bare repository (`git init --bare` with linked worktrees) if bare-repo handoffs are expected in consumer setups.

### Scores (on the record — not the headline)

**Overall: 96%**

| Dimension | Score | Notes |
|-----------|-------|-------|
| Requirements | 100% | Every REQ-849 and UR-233 requirement delivered and verified |
| Code Quality | 93% | Clean decomposition and NUL parsing; minor inconsistency leaving `record.path` unquoted in 6 `Evidence` sites (F1) |
| Test Adequacy | 92% | Strong RED-before-GREEN proof and 4 focused tests; `HANDOFF-WORKTREE-COMMITS-ERROR` untested and newline test skips single-line evidence assertion (F1, F2) |
| Scope | 100% | Exact 7-file Scope/`write_set` match, P-A-U complete, D-01–D-05 recorded |
| Risk | None | Read-only survey, safe removal gate requires positive `HANDOFF-WORKTREE-CLEAN`, shipped references verified |
| Acceptance | Pass | Implementation and Integration stages passed across Go tests, probe, contract check, and live multi-worktree CLI/wrapper fixture |

### Follow-ups created
- None (4 findings report only)

---

## Review

**Overall: 96%** | 2026-12-07T20:54:18Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 93% |
| Test Adequacy | 92% |
| Scope | 100% |
| Risk | None |
| Acceptance | Pass |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
None

**Minor findings:**
- Unquoted `record.path` in `Evidence` (`skills/do-work/tools/do-work-cli/internal/corehelpers/handoff.go:146,159,172,186,204,225`) produces multiline `observed_evidence` and splits text-mode finding lines when a worktree path contains `\n` (unlike `strconv.Quote(record.path)` on line 245) — impact-negligible → report only
- Unrequested `HANDOFF-WORKTREE-COMMITS-ERROR` fallback branch (`skills/do-work/tools/do-work-cli/internal/corehelpers/handoff.go:166-178`) has no unit test in `handoff_test.go` — impact-negligible → report only
- Nit: pre-existing `git branch --merged/--no-merged` check (`skills/do-work/tools/do-work-cli/internal/corehelpers/handoff.go:78,83`) passes bare `integrationBranch` instead of `refs/heads/` + `integrationBranch` — impact-negligible → report only
- Nit: Step 3 removal template (`skills/do-work/actions/session-handoff.md:66`) writes `git worktree remove <path>` without `--` or quoting guidance for paths with spaces/leading dashes — impact-negligible → report only

**Acceptance:** Pass — Implementation and Integration stages verified (6 Go tests, `REQ-849-probe.sh`, `shipped-package-reference-contract.sh`, full gate at `3838e82c`, and live multi-worktree wrapper/CLI fixture across linked checkout, detached HEAD, odd paths, orphaned `worktree-agent-*` branches, and corrupt-index status failure); Deployment and Live acceptance (pending heavy lanes) unassessed.
**Restatement sweep:** redefined handoff action filename/title/routing/alias (`session-handoff`, keeping `do-work handoff`) and `handoff-state-survey` output/flag/ordering/removal contract
**Suggested testing:** 2 items
**Follow-ups created:** None (4 findings report only)

*Reviewed by review-work action*
