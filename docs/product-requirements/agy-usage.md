# AGY usage

These are the suite's rules for using Antigravity CLI (AGY). The [usage prime](../../skills/do-work-toolbox/docs/prime-agy-usage.md) retains the commands, documentation links and dated field observations. The consuming project owns scope, permissions, orchestration and acceptance.

## Model and permissions

### Choose a model from the installed catalog

- **Rule:** Resolve the executable on PATH and read its catalog. Use an explicit user selection when given. Otherwise choose the newest Gemini Flash release, then Low effort for routine work or Medium for harder work or when Low is unavailable. Stop and report an ambiguous or unavailable selection. Pin the complete slug at launch and continuation.
- **Reason:** Catalog order and saved defaults can select a different release, family or effort.
- **Proof:** Present a catalog whose newest Flash has only High and whose older release has Low. The default selector must refuse. With Low and Medium on the newest release it must prefer Low for routine work.

### Confirm both model and effort

- **Rule:** Before submitting work, query the effective selection without a model turn. Require both the model ID and the separately reported effort to match the intended selection. Recheck after switching or resuming, record the result and read only the configuration fields needed. This includes automated report runs (owner decision, 2026-12-07).
- **Reason:** A slug can still be resolved through an alias or an effort override.
- **Proof:** In a report adapter fixture, give the model query the expected ID and a conflicting or absent effort. The generation subprocess must never start. This is an acceptance check for the gap below.

**Implementation gap.** The [report adapter](../../skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_second_opinion.go) compares the model ID and discards the separate effort field. Its existing native-identity test does not establish this preflight guarantee.

### Keep permissions explicit

- **Rule:** Enable unattended tool approval only for authorized work. Supply the absolute project and input paths, phase, permitted writes, deliverables and checks in the prompt. For programmatic runs use an argument list, the project working directory, closed stdin, separate output files and a separately managed process session.
- **Reason:** A broad prompt or inherited shell state can send a worker outside the intended task.
- **Proof:** Inspect the launch arguments and initial event of an authorized headless run. Verify location, permission mode, selected model and an explicit timeout against its brief.

## Execution and handoff

### Check the process and its work

- **Rule:** Submit a one-shot task with print mode and a task-appropriate timeout. Keep streamed stdout separate from stderr. Check initial metadata, tool events, terminal SUCCESS, exit status, denied actions and truncation warnings. Independently run the acceptance checks. Report accepted warnings and unresolved findings with their disposition. For schema output verify the terminal structured output.
- **Reason:** A timed-out process can exit zero, and a successful agent can leave a command finding unresolved.
- **Proof:** Compare the historical run and independent verification linked in the prime. For stream handling run `TestSecondOpinionRejectsUnverifiedIdentityAndInvalidAGYCompletion`.

### Resume only outstanding work

- **Rule:** Give each background run one owner and a unique directory for the prompt, PID, conversation ID and logs. Inspect fresh activity, tree, commits and project phase before interrupting. Record intentional interruptions. Once inactive, reconcile what landed and resume the recorded conversation with the outstanding checks and authorized permissions. For persistent JSON transport, wait for a result before sending the next turn and close stdin at the end.
- **Reason:** A worker can land work after its last progress message. Replaying a task or attaching a second writer can duplicate it.
- **Proof:** Compare the commit, interruption time, conversation ID and continuation brief for the September run linked from the prime.

## Escalation and delegation

### Match the escalation to the problem

- **Rule:** Check inputs, permissions, quota and tooling before escalating reasoning. Use Medium for cross-file reasoning and High for a bounded hard case on the same Flash release. Record the reason and return to routine effort afterward. Use Boost only when available and actual dispatch is observable. Teamwork requires an authorized multi-milestone task, explicit workspace and reviewable scope.
- **Reason:** More reasoning cannot restore missing inputs or permissions. A workflow name is insufficient evidence of independent investigation.
- **Proof:** Review a handback for a quota failure and one for a failed reasoning check. Only the latter justifies raising effort on that evidence.

### Verify each worker's context

- **Rule:** Supply the worker with its own scope, absolute paths and checks. Inventory HEAD, tracked edits and relevant untracked files and establish what each checkout received. Keep one integration owner. Verify effective worker models and effort or disclose unknown routing. Use separately pinned processes when every worker must be pinned. Observe workers, background tasks and quota through their respective status commands.
- **Reason:** An inherited tier or an isolated checkout does not prove which model or candidate the worker used.
- **Proof:** Compare the coordinator's candidate and model record with each worker's report. An all-pinned claim requires evidence for each worker.
