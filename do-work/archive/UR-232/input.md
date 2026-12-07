---
id: UR-232
title: 'Test-gate cost follow-ups and a findable last green commit'
created_at: 2026-12-07T19:12:00Z
requests: [REQ-843, REQ-844, REQ-845, REQ-846, REQ-847, REQ-848]
word_count: 3366
---
## Summary

The user triaged their own idea with `do-work validate-feedback`: a test app that runs on file changes, a recorded tested commit for bisect, and an opt-in deploy from that commit. The triage accepted one finding (Finding 3: make the last green commit findable with plain git) and pushed back on the rest. The user asked to capture Finding 3 with a dependency on follow-up request 1 of the committed prompt `docs/run-prompts/2026-12-07-test-gate-cost-follow-ups.md`. None of that prompt's five requests was captured yet, so capture asked how to proceed; the user chose to capture all five plus the tag fix and run the whole batch.

## Extracted Requests

| REQ | Title | Source |
|-----|-------|--------|
| REQ-843 | An ordinary request does not run the full gate before building | Follow-up prompt, request 1 |
| REQ-844 | Delete the unused background gate runner | Follow-up prompt, request 2 |
| REQ-845 | A stopped test command leaves no child process behind and is not reported as a code failure | Follow-up prompt, request 3 |
| REQ-846 | A red full gate reruns the failing part first | Follow-up prompt, request 4 |
| REQ-847 | The testing guide says what a good test is and what must survive a cut | Follow-up prompt, request 5 |
| REQ-848 | The last green commit becomes findable with plain git | Triage Finding 3; depends on REQ-843 and REQ-844 |

Triage verdicts for the user's feedback (2026-12-07): Finding 1 (an app that starts tests when files change) — Push back; Finding 2 (tests skip when their files did not change) — Already done; Finding 3 (record the tested commit) — Accept, captured as REQ-848; Finding 4 (help AI coders bisect) — Push back, covered by Finding 3; Finding 5 (deploy from the tested commit, opt-in) — Push back for do-work, belongs in the project's own deploy script. No Discuss items.

## Batch Constraints

- The redesign in the original nine-point proposal is not wanted. Each request asks for the smallest change that closes its gap; REQ-843 and REQ-844 mostly delete things.
- No request changes the format of a stored record, so no migration is needed.
- Not wanted in any request: a separate integration branch, review before merge, or batch merges (ADR-018); a receipt for every tested commit (left out in UR-227); a test scheduler, a machine-wide lock or a lock daemon; a rule that every commit under `do-work/` is safe for tests.
- Seen but not captured, on purpose (from the follow-up prompt): `record-green-gate` trusting the caller's exit status; a later red run not removing an older green record; `preflight` dropping the first run's output; `_dev/tests/probe-batch.sh` having no worker cap; `GOFLAGS=-p=2` blocking stage reuse.
- Sequencing: REQ-848 waits for REQ-843 (the user's stated dependency) and REQ-844 (capturer's judgment: the runner records the wrong commit). REQ-843 to REQ-847 have no order between them.

## Full Verbatim Input
> ```
> Message 1 — the user's feedback, triaged with `do-work validate-feedback`:
> 
> can't we make an app that triggers these tests, exactly when the files change, but if the files did not change, then these tests are not running?
> 
> The reason why I want to record the commit SHA of the test that run against the source code with the commit SHA is because then we will know exactly at which point in the git history. Yeah, right? No. Yeah? No. Because then we will know exactly at which point in the Git history our code was stable. So at any point that it breaks, it will also help the AI coder. So cloud code and codecs and stuff to do that. a git bisect to find out what broke it because it will already have the proof for it. Also, when we do the deployment, we could have, so the deploy script could do a branch on that commit that was tested and switched to it and we could deploy from there for example. But at the moment make that opt-in meaning I just want to deploy the code. I just want to deploy it. not block me until we don't have a very well tested and approved solution.
> 
> Finding 3 of the triage report (the block the user's capture command names):
> 
> ### Finding 3: Record the commit SHA the tests ran against, so we know where the code was stable · no severity
> - **Verdict:** Accept (half of it already exists)
> - **Evidence:** The green record already stores the exact tested commit (`recorded_revision`, [gate_evidence.go:33](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/gateevidence/gate_evidence.go)). REQ-833 (the final gate stays bound to the commit it tested) makes it write from the checkout where the gate ran. But each gate command has only one record, and each new green run overwrites it. The record is a private JSON file at `.git/do-work-green-gates/<hash>.json` ([gate_evidence.go:21](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/gateevidence/gate_evidence.go)). `git log`, `git tag` and `git branch` cannot see it. Claude Code or Codex will only find it if they know the do-work CLI.
> - **Reasoning:** The gap is that you cannot find the tested commit, not that it is missing. One moving pointer to the newest green commit is enough for both of your uses:
>   - `git bisect` needs one known-good commit, and the newest green ancestor is the best choice.
>   - A deploy script needs one commit to check out.
> 
>   A history of every tested commit is something you excluded on purpose in UR-227, the request that produced REQ-833 ("per-commit record storage", [input.md:19](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/archive/UR-227/input.md)). A single pointer is not per-commit storage, so this does not go against that decision.
> - **Order matters:** Request 1 of your follow-ups removes the `--gate-exit-status 0` shortcut at pre-flight. Until then, a green record can name a commit that never ran the gate. Capture this request after request 1, or make it depend on request 1.
> - **Surface-cost:** N/A. It moves one pointer when a record is written, with no new store and no new guard.
> - **Remedy:** When a green gate record is written, the tested commit becomes findable with plain `git` and no do-work CLI. Worktrees share it because they share the record. It only moves when a newer green record is written.
> 
> Message 2 — the user's capture command:
> 
> Keep Finding 3's claim, Evidence and Surface-cost together in the capture payload.
> do-work capture-request: \[Finding 3 block above, plus "depends on follow-up request 1 (pre-flight stops writing a green record for an untested commit)"]   Capture it as a request
> do-work run                                            Build the captured request
> 
> Capture-phase clarification, asked before writing:
> 
> Question: The tag fix has to wait for another fix that is not in the queue yet. Today any caller can save a fake 'tests passed' record for a commit that was never tested, and the coordinated-run guides tell agents to do that. The other fix removes that shortcut. It is one of the five follow-ups in the prompt you wrote today, and none of the five are captured yet. If the tag ships first, it can point at an untested commit, so bisect and an opt-in deploy would trust a lie. How should I capture and run?
> Answer: (Recommended) Capture all five follow-ups plus the tag fix, make the tag fix wait for the shortcut fix, then run the whole batch. Safe order, but it is a long run (six requests).
> 
> Source of follow-up requests 1 to 5 — docs/run-prompts/2026-12-07-test-gate-cost-follow-ups.md at commit 1a84e72e, full text:
> 
> # Capture prompt: five small fixes for test-gate cost and stopped test runs
> 
> ## How to run this prompt
> 
> Capture the five requests below with `do-work capture-request`. Do not build them in the capture session. Run unattended: when something is unclear, park it as a pending answer and continue. If nothing moves for 20 minutes, stop and report what blocked. Operator steps are left out on purpose.
> 
> Before you capture, list `do-work/queue/` and read `git log -n 10`. The queue was empty at commit `f06fb23a` (version 0.340.4). If a request for the same change exists by then, add to it instead of capturing a second one.
> 
> ## Background
> 
> A consumer project has a test suite that takes about 40 minutes. Several sessions committed on one branch while an integrator tried to finish five requests. The final test gate kept restarting, and the five requests stayed unfinished for more than seven hours.
> 
> The first fix for that already shipped: REQ-833 (the final gate stays bound to the tested commit when the branch tip moves), commit `c62eb50f`. A later commit by anyone else no longer restarts a coordinated final gate.
> 
> The maintainer then pasted a nine-point proposal into `do-work validate-feedback`. The proposal asks for a redesign: a dedicated integration branch with batch merges, a receipt store for every tested commit, and a test scheduler. Two verification passes against this repository found that most of it already exists, belongs to the consumer project's own wrapper script, or goes against decisions already made here. Five small gaps are real. They are the five requests below.
> 
> The redesign is **not** wanted. Each request asks for the smallest change that closes its gap, and the first two mostly delete things.
> 
> No request changes the format of a stored record. So no migration is needed, and a request that is in progress keeps every record it already has.
> 
> ## Who said what
> 
> The nine-point proposal is feedback the maintainer pasted for checking. Each request quotes the sentences of that feedback it answers. Treat those quotes as the intent.
> 
> The maintainer's own words in the session were:
> 
> > Propose and explain the solutions. Think about a good yagni solution.
> 
> > check it again, and provide the capture-request prompt
> 
> Everything else in a request (Problem, Evidence, Wanted, Proof) is the assistant's notes, not the maintainer's words. When you write a REQ, keep the quoted feedback sentence as the requirement and put the rest under "Capturer's notes, not the user's words".
> 
> ## The requests
> 
> ### 1. An ordinary request does not run the full gate before building
> 
> Feedback sentences: "Remove mandatory full-suite runs before implementation." and "Do not fabricate direct-command provenance, copy a passing label to another SHA, or disable meaningful checks."
> 
> - **Problem:** for a Route B or Route C request, the suite demands a green record of the full repository gate at the current commit before the builder starts. Claiming a request commits files under `do-work/`, and a green record survives only commits that touch `_dev/gate-runs/`. So the record from the last request never matches, and every request pays one full gate run before any code is written.
> - **Evidence:**
>   - The rule: `skills/do-work/actions/work-exploration-reference.md` → **Pre-Build Evidence Judgment** ("A matching green record authorizes dispatch; otherwise run that argv directly").
>   - The enforcement: `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/evidence_gates.go`, the `CommandPreflight` case, which always adds `composeGreenGate`.
>   - The workaround this cost produced: `_dev/coordinated-runs/PLAN-AND-BUILD-GUIDE.md` (Part 1, Step 7) and `_dev/coordinated-runs/PREDISPATCH-GUIDE.md` (final message) tell the agent to pass `--gate-exit-status 0` at pre-flight for a gate run that happened on an older commit. That writes a record saying the current commit passed a run it never had.
> - **Wanted:**
>   1. For an ordinary request, pre-flight uses a matching green record when one exists. When none matches, pre-flight continues without a full gate run. The focused baseline probe, the working-tree check and the dependency checks stay as they are.
>   2. When the final gate is red and there is no pre-build green record, late attribution runs the gate once at the saved pre-build commit in a detached diagnostic worktree. `skills/do-work/actions/work-reference.md` → **Late attribution** already describes this run for worktree dispatch. It must work the same way in every dispatch mode.
>   3. Delete the `--gate-exit-status 0` pre-flight instruction from both maintainer guides, together with the "gate evidence pre-flight cites" part of the brief.
> - **Keep:** a request with `repository_gate_repair: true` still runs the gate before building, because proving the gate red or already green is that request's whole job. The rows for deferred parents in the branch table of **Repository Gate Deferral and Resumption** keep their current rule.
> - **Cost to state in the REQ:** the green path saves one full run per request. A red final gate costs one extra run at the pre-build commit. A repository that is already red is found after the build, not before it, and the built work is kept through the existing saved-range resume proof.
> - **Constraint:** the branch table row "Ordinary REQ, still non-zero after its one retry → Defer before source edits" no longer has a pre-build run to read. Update the table, `work-exploration-reference.md`, and the "skip pre-build evidence" row in `skills/do-work/actions/work.md` together, so no file still demands the run.
> - **Proof:** Go tests on a small temporary Git repository with a fake gate command. An ordinary Route B request with no green record passes pre-flight and no gate run is demanded. A `repository_gate_repair: true` request still gets the demand. Name the real failure each test pins.
> 
> ### 2. Delete the unused background gate runner
> 
> Feedback sentence: "The tested identity is the exact integration commit SHA, not whichever commit happens to be HEAD later."
> 
> - **Problem:** the shipped SessionStart hook starts a background script when the project has a file at `_dev/tests/gate-runner.sh` (`skills/do-work/hooks/session-start.sh`, lines 14 to 33). That script runs the full gate in the live checkout once for each new HEAD and records a green result. It has three defects:
>   - It records whatever HEAD is when the run ends, not the commit it tested.
>   - Its `trap` removes the pid file on `INT` and `TERM` but does not exit, so the loop keeps running and a second runner can start.
>   - It runs in the live checkout, beside any integrator.
> - **Evidence:** the runner is not in use. This repository registers no do-work SessionStart hook, no `do-work-gate-runs` folder exists in the temp directory, and no consumer project ships a file at that path. Its only purpose was to pre-record a green branch tip for the pre-build check that request 1 removes.
> - **Wanted:** delete the launch block from `skills/do-work/hooks/session-start.sh` and delete `_dev/tests/gate-runner.sh`. Do not repair the three defects.
> - **Proof:** `_dev/tests/session-start-hook-behavior.sh` still passes. A plain-text search for `gate-runner` finds only changelog and history files.
> 
> ### 3. A stopped test command leaves no child process behind and is not reported as a code failure
> 
> Feedback sentences: "Fix process supervision and recovery so cancellation cannot silently leave owned test descendants running outside the lock." and "After interruption, preserve partial results and mark the attempt incomplete." and "Verify process ownership using more than a reusable numeric PID. Never kill unrelated processes."
> 
> - **Problem and evidence, three places:**
>   1. `run-timed-command` is the wrapper the suite recommends for the full gate (`skills/do-work/actions/work-reference.md` → **One retry before classification**, and `work-testing-reference.md`). It starts the child with a plain `exec.Command` and handles no signal (`skills/do-work/tools/do-work-cli/internal/lifecycletiming/lifecycle_timing.go`, `RunTimedCommand`). When the wrapper is stopped, the test command and its children keep running. This is the shape of the incident in the feedback: the recorder stopped, its lock was released, and a test child ran on under the next run.
>   2. `run-heavy-verification` already stops a lane's whole process group on a signal. But it reports the stopped lane with the code `HEAVY-RUN-LANE-RED` (`internal/heavyverification/heavy_run.go`, `RunLanes` and `runOneLane`). `skills/do-work/actions/work-heavy-testing-reference.md` then treats it as **Red**: withdraw the `commit:` pointer and start remediation. A lane that was only stopped is handled as broken code.
>   3. The stall loop removes `full-gate.lock` after the coordinator stops a silent integrator (`skills/do-work/actions/fan-out-reference.md` → **Stall loop**, repeated in `restart-with-parallel-handoff.md`). It does not look for test processes that integrator left running.
> - **Wanted:**
>   1. `run-timed-command` starts the child through the existing `internal/ownedprocess` package, the same way `runOneLane` does. On an interrupt or terminate signal it ends the whole group, waits until the group is gone, records the timing event as not successful, and exits with 128 plus the signal number.
>   2. A lane that a signal stopped gets its own finding code, not `HEAVY-RUN-LANE-RED`. `work-heavy-testing-reference.md` gains one outcome: an interrupted lane is incomplete, so run that lane again. It never starts remediation and never counts as green. Lanes that finished before the signal keep their results, as they do today.
>   3. The stall loop keeps `full-gate.lock` until no test process is still running inside that run's own checkouts (its worktrees and its detached gate checkout). The coordinator may stop only processes whose working directory is inside those checkouts. It reports anything else and leaves it alone. `restart-with-parallel-handoff.md` points to this rule instead of repeating it.
> - **Not wanted:**
>   - A process id or a start time inside `full-gate.lock`. The lock holds a writer label and a UTC start by rule, and REQ-073 forbids lock-liveness machinery. Go code that checks whether a lock owner's process is dead was cancelled in the 2026-10-10 queue triage.
>   - A watcher for a wrapper that dies from `SIGKILL`. No such case was seen in the suite, and `skills/do-work/crew-members/testing.md` already makes a background test worker bound its own lifetime.
>   - A new command that runs the gate and records it in one step.
> - **Proof:** a Go test where a fake command starts a long-running child, the wrapper receives `SIGTERM`, and the test asserts that the child is gone, the exit status is 143 and the timing event is not a success. The existing heavy-lane interrupt test asserts the new code. The tests in `internal/ownedprocess/` show the pattern. Part 3 is prose and is checked in review.
> 
> ### 4. A red full gate reruns the failing part first
> 
> Feedback sentences: "A failure stays visible. Diagnose the smallest relevant case before automatically repeating a long suite." and "Define bounded retry behavior; do not loop until green."
> 
> - **Problem:** two shipped rules disagree about a red full gate.
>   - `skills/do-work/actions/work-reference.md` → **One retry before classification** says: run the exact same full gate once more, at once, before anything else.
>   - `skills/do-work/actions/fan-out-reference.md` → **Coordinated run rules** → *Red full gate* says: rerun the failed suites alone, and run one more full gate only when they pass alone.
> 
>   With a 40-minute gate the first rule costs 40 minutes for every red, including a real regression that the second run cannot fix.
> - **Second problem:** `preflight` reruns its baseline command after any non-zero exit, including 126 and 127, which mean the command never started (`skills/do-work/tools/do-work-cli/internal/corehelpers/checks.go`, `handlePreflight`). A rerun cannot help a command that does not exist.
> - **Wanted:**
>   1. One rule, kept in `work-reference.md`, and `fan-out-reference.md` points to it. On a red full gate, rerun only the failing test file or suite alone. If it fails alone, the failure is real: classify it with no second full run. If it passes alone, the failure came from machine load: run the full gate exactly once more, and that run decides. When the gate output names no part that can run alone, today's rule stays: one full rerun. There is never more than one full rerun, and every exit status is recorded in the REQ's `## Testing` section, as today.
>   2. `preflight` does not rerun a baseline command that did not launch.
> - **Constraint:** **Late attribution**, **Session state and baseline** and `work-exploration-reference.md` all say that the second run supplies the status, output and fingerprint. State, for each branch of the new rule, which run supplies them.
> - **Not wanted:** per-stage receipts or a stage dependency graph. Heavy lanes and fast stages already rerun one at a time.
> - **Proof:** a `preflight` Go test with a command that cannot launch: the result has the not-launched finding and no retried finding. The rule text is prose and is checked in review.
> 
> ### 5. The testing guide says what a good test is and what must survive a cut
> 
> Feedback sentences: "The skill should encourage tests that detect concrete product defects, not test-count growth." and "Do not impose a percentage deletion quota or delete tests solely because they are slow. Preserve unique evidence for data integrity, recovery, authorization, concurrency, and important user behavior." and "Prefer deterministic synchronization over sleeps."
> 
> - **Problem:** `skills/do-work/crew-members/testing.md` has a core principle and a list of anti-patterns. It says nothing about fixed sleeps, about test count, or about what to check before a slow test is removed. `skills/do-work/actions/work-testing-reference.md` demands that every test-file invocation stays under 30 seconds, and an agent can meet that by deleting the slow test. `skills/do-work-toolbox/actions/maintainability-audit.md` Step 5, item 4 names three signals of a weak test and misses the rest of the feedback's list.
> - **Wanted:**
>   1. About eight short lines in `skills/do-work/crew-members/testing.md`: a new test names the product defect it would catch; a test waits for a condition, not for a fixed time; there is no deletion quota; slow is never a reason by itself; before a test is deleted or shrunk, another test must still prove the same thing for data integrity, recovery, authorization, concurrency and important user behavior.
>   2. `skills/do-work-toolbox/crew-members/testing.md` is a near copy that already points to the core file for one section. Give it a pointer for the new lines, not a second copy.
>   3. Item 4 of the audit's Step 5 gains the feedback's candidates as illustrative signals, with the same no-quota guard. The feedback's list, verbatim:
>      > - source-text, formatting, or layout assertions duplicating stronger checks;
>      > - assertions that merely verify mock wiring;
>      > - tests of framework or language behavior;
>      > - checks already enforced by types or static analysis;
>      > - duplicate scenarios with no distinct failure signal;
>      > - arbitrary sleep and wall-clock assertions;
>      > - expensive process fixtures where a smaller test proves the same contract.
> - **Constraint:** read `_dev/primes/prime-action-files.md` first. Key each rule on its condition and mark the list as illustrative.
> - **Proof:** none that a program can run. This is prose, checked in review. Do not add a lock-in test for it.
> 
> ## Not wanted in any request
> 
> - A separate integration branch, review before merge, or several requests merged into one test run. Serial integration is a kept decision (ADR-018), and a shared batch makes it hard to tell which request broke the gate.
> - A receipt for every tested commit with hashed logs, environment identity and queue-wait times. The maintainer left out "pin file, exact-match mode, per-commit record storage, run-kind label, commits-after list" when REQ-833 was captured (UR-227).
> - A test scheduler, a machine-wide lock or a lock daemon. In this suite builders already run only focused tests in their own worktrees. The 40-minute lock that held small tests back belongs to the consumer project's wrapper script.
> - A rule that every commit under `do-work/` is safe for tests. The Kanban board tests read files under `do-work/`.
> 
> ## Seen but not captured
> 
> These were checked and are left alone on purpose. Do not turn them into requests.
> 
> - `record-green-gate` trusts the caller's exit status and does not check for a dirty working tree. After request 1 the only callers run the gate themselves first.
> - A later red run on a commit does not remove an older green record for that commit.
> - `preflight` keeps the first exit status of a retried baseline in its finding but drops the first run's output.
> - `_dev/tests/probe-batch.sh` starts all contract probes at once with no worker cap.
> - Coordinator briefs in the 2026-12-07 run set `GOFLAGS=-p=2` for the gate. `_dev/tests/heavy-runtime-fingerprint.py` refuses to fingerprint a run with `GOFLAGS` set, so those runs cannot reuse a finished stage.
> ```
