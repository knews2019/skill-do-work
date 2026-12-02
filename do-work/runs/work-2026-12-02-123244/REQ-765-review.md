## Review

**Overall: 78%** | 2026-12-02T12:59:07Z

| Dimension | Score |
|-----------|-------|
| Requirements | 83% |
| Code Quality | 88% |
| Test Adequacy | 82% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Partial |

Verdict in words: **Approve with follow-ups.** The four defects the REQ names are fixed, and each fix has a test that fails without it. The run still ends at the wrong time, or cannot end by its own rules, in a few states the REQ's tests do not cover. Codes F1 to F8 below are this review's findings. The REQ's own four defects are called "defect 1" to "defect 4" here, so the two lists do not mix.

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
- **F1. A run with a member that recovery set aside cannot end by two of the three instruction files.** "Set aside" means recovery could not finish that request and left it claimed in `do-work/working/`. `ownedUnfinishedClaims` (`skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands.go:295-319`) has no set-aside input, so such a member counts as in flight on every replay and the pass reports `members-in-flight` (`queue_commands.go:247`). At 0.334.0 the same state reported `scope-complete` and the run ended. The exception "exit when recovery set aside every claim it names" exists only in `skills/do-work/actions/work-selection-reference.md:98`. `skills/do-work/actions/work-finalization-reference.md:23` (Step 10, the step that owns the exit) says a `members-in-flight` pass "is not the end of the run", and `skills/do-work/actions/fan-out-reference.md:165` says "only `scope-complete`, `nothing-selected` or `no-claimable-member` lets the run go to teardown". Observed by reading the code and the three files, and `skills/do-work/actions/work-reference.md:433` confirms a set-aside request keeps its claim. Not run end to end: I built no set-aside fixture. — impact-user-visible → report only
- **F2. `scope-complete` is still reported while a member of the run is unfinished, and no finding names that member.** The REQ requires "`scope-complete` is reported only when no member of the run is unfinished". A member that went back to the queue stays marked consumed while its dependency is unmet (`queue_commands.go:416-419`), so the end-of-run decision (`queue_commands.go:257-262`) does not see it. Observed states: (a) parent behind a `failed`, `cancelled` or missing dependency: last pass is `scope-complete`, exit status 0, no finding, parent still in the queue (probe P2). For a UR-expanded or default member this is new with this diff: release 0.334.0 reported `no-claimable-member` with a `DEPENDENCIES-UNMET` finding and exit status 1 for the same state. For an explicitly named member the parent now appears only in the top-level `selected` list (probe P11). Decision D-05 records the choice, and `run_scope_capacity_test.go:547-553` does not assert the last pass's stop reason, so nothing pins it. (b) An older saved continuation replayed while the run's own gate repair is being built: `scope-complete`, empty continuation, and `owned_unfinished=[REQ-978]` in the same result (probe P15). (c) A run targeted by REQ ids never admits the gate repair, and ends `scope-complete` with parent and repair both queued (probe P7); 0.334.0 does the same, and `work-selection-reference.md:96` says the scope covers that repair. (d) Members claimed under another writer label end the run at once (probe P14, decision D-02). Only (a) is caused by this diff. — impact-user-visible → report only

**Minor findings:**
- **F3. `no-claimable-member` is now an exit without a condition, but the code reports it while a claim in flight can still free the member.** A member waits on a request this checkout holds as an unfinished claim that is not a member of the run. The pass reports `no-claimable-member` with `owned_unfinished=[REQ-839]`, and the member is claimed as soon as REQ-839 finishes (probe P3). The code result is the same at 0.334.0, but the old Step 10 text waited while `owned_unfinished` was not empty. The new text at `work-finalization-reference.md:23` says "nothing in flight can free them", which is false here (decision D-03). — impact-negligible → report only
- **F4. A member that lost only its `id` line stops the claim loop on every replay, so a claimable member behind it is never claimed.** The claim is refused as `REQUEST-SNAPSHOT-STALE` and the loop breaks (`queue_commands.go:218-220`). The pass reports `no-claimable-member` although REQ-803 (probe P1) and REQ-824 with a free slot (probe P9) are claimable, and Step 10 then exits. This is the behaviour before 0.334.0 (same probe at `9a31c560`), which the REQ asked to restore; at 0.334.0 the later member was claimed. `run_scope_capacity_test.go:581` pins `no-claimable-member` for this shape with two members only, so the stranded member is not visible in the test. — impact-negligible → report only
- **F5. Two unchanged sentences still say a pass with no claimed member means "render the exit summary and stop".** `work-selection-reference.md:94` ("otherwise renders **Composed Exit Summary (Step 1)**") and `work-reference.md:435` ("the only path that continues is one whose typed queue result contains a committed claim"). Both disagree with `capacity-paused` (since 0.334.0) and with `members-in-flight` (this diff). The paragraph at `work-selection-reference.md:98` limits the risk. The second file belongs to REQ-766 (exit-summary rows), whose text covers rows only, not this sentence. — impact-rule-change → report only
- **F6. "The continuation is empty exactly when the run has ended" is not true.** `no-claimable-member` is an exit reason and returns a non-empty continuation (probes P1 and P3; `run_scope_capacity_test.go:584` asserts it). The sentence is in `work-selection-reference.md:96` and in the comment at `queue_commands.go:281`; `fan-out-reference.md:124` says "replayable until the run's last member is finished". — impact-negligible → report only
- **F7. Three behaviours the diff changed have no test.** The last pass after a failed dependency (D-05, see F2). A `--continuous` replay during a build: 0.334.0 returned `nothing-selected`, an exit reason, and the merge returns `members-in-flight` (probe P4), but disabling the fix fails no continuous test. A stale serial replay with the last member still claimed (D-04, probe P6). — impact-negligible → report only
- **F8 (nit). Two texts are narrower than the code.** The `QUEUE-MEMBERS-IN-FLIGHT` evidence says "claimed by this run" (`queue_commands.go:252`), but the rule is any frozen member among this checkout's unfinished claims. `fan-out-reference.md:122` says `members-in-flight` comes "when no member is left to claim", but it also comes when an unclaimed member waits on a build. — impact-negligible → report only

**Acceptance:** Partial — stages covered: Implementation and Integration (merged code, focused Go tests and CLI probes through the built binary). The four defects are fixed end to end; the run-end rule fails in the edge states of F1 to F4. Deployment and Live acceptance: unassessed.
**Restatement sweep:** redefined `scope-complete` (now also needs no member still claimed), `no-claimable-member` (now only with nothing in flight, and an exit without a condition), new `members-in-flight` and `QUEUE-MEMBERS-IN-FLIGHT`, continuation lifetime ("until the run's last member is finished"). Swept `skills/`, `docs/` and `_dev/` outside `_dev/experiments/`. Stale or disagreeing text: F1, F5, F6. `restart-with-parallel-handoff.md`, `work.md`, `docs/work-guide.md`, the 0.334.0 changelog entry and the text renderer (`result_model.go:1295`) agree with the new meaning.
**Suggested testing:** 5 items
**Follow-ups created:** None (8 findings report only)

*Reviewed by review-work action*

### Requirements checklist

- [x] Defect 1: a pass that claims nothing while a member is claimed reports its own stop reason (`members-in-flight`) — delivered
- [ ] Defect 1: `scope-complete` only when no member is unfinished — partially delivered (holds for members this checkout still holds as claims; see F2)
- [ ] Defect 1: every instruction file that reads the stop reason says the new reason means wait — partially delivered (the three files that name it are updated; they disagree on the set-aside exception, F1; two sentences that do not name it are stale, F5)
- [x] Defect 2: a returned member is reopened by the dependency rule selection uses — delivered (`dependencygraph` `DependenciesSatisfied`; the private rule is deleted)
- [x] Defect 3: a damaged member stays in the run and is reported as before 0.334.0 — delivered (checked against `9a31c560`)
- [x] Defect 4: stop reason and continuation agree for a finished scope — delivered
- [x] One regression test per defect, each failing before its fix — delivered (all four fail at `9d15b1b7`; each fails alone when its fix is disabled)
- [x] The 12 existing run-scope tests pass — delivered (16 of 16 pass on the merge). Full CLI suite: builder evidence only, not rerun here by instruction
- [x] Keep the ceiling, fixed scope, `--continuous`, the refusal, the serial loop — delivered (existing tests, probes P4, P6, P10, P13)
- [x] Scope: six declared files, six changed, no other — delivered. P-A-U boxes all checked. Decisions D-01 to D-07 cover every choice visible in the diff
- N/A: version and changelog entry (finalization owns them)

### Decision D-06, checked independently

D-06 is correct, and the REQ's sentence is partly wrong. At `9a31c560` (the commit before 0.334.0) a member file that lost only its `id` line is reported as `REQUEST-SNAPSHOT-STALE`, refused at the claim. A file with no frontmatter is reported as `INVALID-REQUEST`. In both shapes the member stayed in the run. The merged test pins both codes.

### Suggested additional testing

1. Unassessed stage, Deployment: the release (version, changelog) is cut at finalization. Check that the changelog entry names `members-in-flight`.
2. Unassessed stage, Live acceptance: one real `do-work run --coordinate --fan-out 2` on a small UR, and read each periodic tick's `stop_reason` while builders run.
3. A fan-out run with one member set aside by recovery: confirm what the agent does at the last `members-in-flight` pass (F1).
4. A normal `--fan-out` run where a gate repair fails: read the exit summary and confirm the parent is listed (F2a).
5. A restart from the run manifest's saved continuation while a gate repair is claimed (F2b).

### Proposed follow-ups (not created; a maintainer captures them with `do-work capture`)

- F1, F2, F3 share one cause: a waiting member is recorded as consumed, and "in flight" counts only claims of members held by this checkout. One capture could cover them: report a returned member that waits behind a dependency as waiting (with a finding that names it), and state the set-aside exception in Step 10 and in the stall loop.
- F5 fits REQ-766 (exit-summary rows), which is still queued behind this REQ, as an addendum.
- F4: let a refused claim skip to the next member, as an unavailable member already does (`queue_commands.go:179-187`).

## Reviewer evidence

All probes ran through the built CLI binary, from a throwaway `zz_review_probe_test.go` in the builder worktree (same code as the merge: `git diff 93ad56fd HEAD -- skills` is empty there). The file is deleted and `git status --short` in that worktree is empty. Comparison runs used `git archive` copies of `9d15b1b7`, `539af142`, `9a31c560` and `93ad56fd` in the session scratchpad, also deleted.

**Red-green and mutation.**
- At `9d15b1b7` (tests only): `TestMembersInFlightIsNotScopeComplete`, `TestReturnedExplicitMemberStaysOutBehindFailedDependency`, `TestUnparseableMemberStaysInRunAndIsReported`, `TestFinishedScopeEndsDespiteUnrelatedClaim` all FAIL.
- On a copy of `93ad56fd`, one fix disabled at a time, 16 run-scope tests run each time: defect 1 fix off → only `TestMembersInFlightIsNotScopeComplete` fails (line 492); defect 2 fix off → only `TestReturnedExplicitMemberStaysOutBehindFailedDependency` fails; defect 3 fix off → only `TestUnparseableMemberStaysInRunAndIsReported` fails, both subtests, `stop="scope-complete" findings=[]`; defect 4 fix off → only `TestFinishedScopeEndsDespiteUnrelatedClaim` fails.
- On the unchanged copy: 16 run-scope tests PASS, `TestAdvanceQueue*` (8 tests) `ok`, `internal/resultmodel` `ok`, `gofmt -l` empty, `go vet` clean for both packages.

**Probes on the merged code** (fields copied from the output; `frozen` shows each member as open or consumed).
- P1 lost id line, members REQ-801 (finished), REQ-802 (damaged), REQ-803 (pending), `--fan-out 1`: `status=1 outcome=refused stop="no-claimable-member" claimed=[] findings=[REQUEST-SNAPSHOT-STALE] continuation_len=23 owned_unfinished=[] frozen=[REQ-801:consumed REQ-802:open REQ-803:open]`. A second replay gives the same line. With no frontmatter instead: `claimed=[REQ-803] findings=[INVALID-REQUEST STATE-APPLIED]`.
  - Same scenario at 0.334.0 (`539af142`): `claimed=[REQ-803]`, damaged member consumed without a finding. At `9a31c560`: `status=1 outcome=refused claimed=[] findings=[REQUEST-SNAPSHOT-STALE]`, REQ-803 open; no frontmatter: `claimed=[REQ-803] findings=[INVALID-REQUEST STATE-APPLIED]`.
- P2 returned member REQ-811 with `depends_on: [REQ-818]`, REQ-818 archived `failed` (also `cancelled`, also missing), last pass after REQ-812 finished, for explicit, UR and default targeting: `status=0 outcome=success stop="scope-complete" claimed=[] findings=[] continuation_len=0 frozen=[REQ-811:consumed REQ-812:consumed]`, `parent still in queue: true`.
  - Same at 0.334.0, UR and default targeting: `status=1 outcome=refused stop="no-claimable-member" findings=[DEPENDENCIES-UNMET] frozen=[REQ-811:open REQ-812:consumed]`. Explicit targeting at 0.334.0: `claimed=[REQ-811]` (defect 2).
- P11 top-level lists on that last pass: explicit → `selected` holds REQ-811, `findings=[]`; UR → `selected=[]`, `excluded` holds REQ-811 with `DEPENDENCIES-UNMET`, `findings=[]`.
- P3 leftover claim REQ-839 (not a member), member REQ-831 depends on it, `UR-830 --fan-out 3`, REQ-832 finished: `status=1 outcome=refused stop="no-claimable-member" findings=[DEPENDENCIES-UNMET] continuation_len=19 owned_unfinished=[REQ-839] frozen=[REQ-832:consumed REQ-831:open]`. After REQ-839 finished: `claimed=[REQ-831]`. Same two lines at 0.334.0.
- P4 `--fan-out 2 --continuous`, one member, replay during the build: `stop="members-in-flight" findings=[QUEUE-MEMBERS-IN-FLIGHT] continuation_len=14`. After it finished: `stop="nothing-selected" continuation_len=0`. At 0.334.0 the replay during the build gave `stop="nothing-selected"`.
- P6 serial targeted `REQ-871 REQ-872`: last claim `claimed=[REQ-872] continuation_len=0`; stale replay with REQ-872 claimed `stop="members-in-flight" continuation_len=18`; after it finished `stop="scope-complete" continuation_len=0`. Plain serial: `claimed=[REQ-875] continuation_len=0`, then `stop="nothing-selected"`.
- P7 `REQ-881 REQ-882 --fan-out 1`, REQ-881 gate-deferred behind repair REQ-888 (queued), last pass: `status=0 stop="scope-complete" claimed=[] findings=[] continuation_len=0 outside=[]`. Same at 0.334.0.
- P8 member REQ-892 merged and held for heavy lanes, REQ-893 depends on it: `claimed=[REQ-893]`. P13 held member, other member finished: `stop="scope-complete" continuation_len=0 owned_unfinished=[]`.
- P9 `--fan-out 2`, REQ-822 in flight, REQ-823 lost its id line, REQ-824 pending: `status=1 outcome=findings stop="members-in-flight" claimed=[] findings=[REQUEST-SNAPSHOT-STALE QUEUE-MEMBERS-IN-FLIGHT] owned_unfinished=[REQ-822]`. After REQ-822 finished: `status=1 outcome=refused stop="no-claimable-member" claimed=[] frozen=[... REQ-823:open REQ-824:open]`. At 0.334.0 the first of these claimed REQ-824.
- P10 takeover reset (member back in the queue, no dependency): `claimed=[REQ-841]`.
- P14 both members claimed, checkpoint rewritten to `writer: other-host:/somewhere/else`: `status=0 stop="scope-complete" claimed=[] findings=[] continuation_len=0 owned_unfinished=[]`.
- P15 gate repair REQ-978 claimed; latest continuation: `stop="members-in-flight" owned_unfinished=[REQ-978] frozen=[REQ-971:consumed REQ-978:consumed]`; the older continuation: `status=0 stop="scope-complete" continuation_len=0 owned_unfinished=[REQ-978] frozen=[REQ-971:consumed]`.

**Not verified.** F1 end to end (no set-aside fixture; the code path and the prose were read). The full `go test ./...` and the repository gate (not run, by instruction).

## Re-check (range 93ad56fd..80b3b13c)

**Overall: 93%** | 2026-12-02T13:13:34Z

Verdict in words: **Approve.** Every first-review finding the builder says it fixed is fixed, and each code fix has a test that fails without it. The fixes add three small issues (R1 to R3, all Minor, all report only). I found no new way to end a run early, to loop forever, or to claim work nobody authorized. Reviewed: one builder commit `d9098912`, six files, the same six as before.

| Dimension | Score |
|-----------|-------|
| Requirements | 92% |
| Code Quality | 90% |
| Test Adequacy | 92% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Acceptance:** Pass — stages covered: Implementation and Integration (new merge, focused Go tests and CLI probes through the built binary). Deployment and Live acceptance: unassessed, as before.

### Status of the first-review findings

- **F1 (set-aside member, three files disagree): fixed in prose.** `work-finalization-reference.md:23` and `fan-out-reference.md:165` now point at the exception in `work-selection-reference.md:98` and no longer contradict it. The code still cannot see a set-aside claim (decision D-07, unchanged), so the end of such a run stays an agent judgment. Not run end to end.
- **F2a (silent `scope-complete` behind a failed dependency): fixed.** Probe P2, all five gate-deferred shapes: last pass `status=1 stop="no-claimable-member" findings=[DEPENDENCIES-UNMET]`, continuation kept, parent still in the queue. Probe P11: the parent is no longer in the top-level `selected` list.
- **F2b (older continuation during a repair build): fixed.** Probe P15: `stop="members-in-flight" waits_for=[REQ-978]`.
- **F2c (REQ-token run does not admit the repair): not changed by design (D-12), now reported.** Probe P7: last pass `stop="no-claimable-member" findings=[DEPENDENCIES-UNMET]`. The new sentence in `work-selection-reference.md:96` matches this output.
- **F2d (members under another writer label): not changed by design (D-02, D-12).** Not re-run; that code path is unchanged.
- **F3 (`no-claimable-member` while a claim here can free a member): fixed in code.** Probe P3: `stop="members-in-flight" waits_for=[REQ-839]`, in a `--fan-out` run and in a serial targeted run.
- **F4 (damaged member strands the member behind it): fixed.** Probes P1 and P9: `claimed=[REQ-803]` and `claimed=[REQ-824]` past the damaged member, which is still reported. The run ends `no-claimable-member` with the damaged member named.
- **F5: partly, as planned.** `work-selection-reference.md:94` is fixed. `work-reference.md:435` is unchanged and now rides on REQ-766 (exit-summary rows) as a queued addendum, commit `9e152e7c`.
- **F6 (continuation wording): fixed** in `work-selection-reference.md:96` and the comment at `queue_commands.go:289`.
- **F7 (test gaps): fixed.** The failed-repair test asserts the last pass. The damaged-member test has a member behind the damaged one. `TestRunWaitsForClaimItsMemberDependsOn` and `TestReplayDuringBuildWaitsInContinuousAndSerialRuns` are new.
- **F8 (nit): fixed** in the finding text and `fan-out-reference.md:122`.

### New findings

- **R1, Minor. An explicitly named parent that was already gate-deferred when the run started is claimed on the first pass and held on every replay.** `holdDeferredParents` (`queue_commands.go:423-441`) does not check that this run returned the member; it runs on every continuation (`queue_commands.go:64`) and never on the first pass. Observed (probe N9, parent REQ-781 with `gate_deferred: true` and a queued repair): `REQ-781 REQ-782 --fan-out 1` claims REQ-781 first; `REQ-782 REQ-781 --fan-out 1` claims REQ-782, then the replay reports `stop="no-claimable-member" findings=[DEPENDENCIES-UNMET]` for REQ-781; `--fan-out 2` claims both. The same request is forced or refused by token order and ceiling. Decision D-08 says a fresh explicit selection keeps the bypass, and the comment at `queue_commands.go:419-420` assumes the deferral came after the choice. No test covers it. — impact-negligible → report only
- **R2, Minor. A normal wait in the gate-deferral flow now exits 1.** The parent is reopened and reported on every pass, so a tick while the repair is built returns `status=1 outcome=findings stop="members-in-flight" findings=[DEPENDENCIES-UNMET QUEUE-MEMBERS-IN-FLIGHT]` when the ceiling has room (probe N6). At the first merge and at 0.334.0 this tick was `status=0 outcome=success`. Decision D-01 says the waiting pass stays `success`, and the Discovered Task about this noise says "this was so before 0.334.0", which is not true for this flow. The stop reason is still correct, so an agent that reads `stop_reason` waits. — impact-negligible → report only
- **R3, Minor. With a full ceiling, `no-claimable-member` can carry no finding.** The claim loop stops at `queue_commands.go:172` before it reports why a member is not claimable. Observed (probe N4b, held parent behind a failed repair, ceiling filled by an unrelated claim): `status=0 outcome=success stop="no-claimable-member" findings=[] owned_unfinished=[REQ-769]`. `work-selection-reference.md:98` says the reason is "in each phase finding". The reason is in the top-level `excluded` list only (read from the code, not printed by the probe). The same shape existed at 0.334.0 for other waiting members. — impact-negligible → report only

Checked and found correct, no finding: a takeover-reset explicit member with an unmet dependency is claimed again, as on its first pass (N1, D-08); a returned member with status `blocked` is reported as `BLOCKED` and not claimed (N1); a returned explicit member with a failed dependency and no `gate_deferred` flag is claimed again (P2 sixth shape), which D-08 records as the kept explicit bypass; a parent whose repair is merged and held for heavy lanes is claimed, under default and explicit targeting (N3); a parent whose repair is claimed outside the run waits with `waits_for=[REQ-888]` (N3); a held parent with the ceiling full of a member in flight reports `members-in-flight`, not `capacity-paused` (N4a); a `--continuous` run still admits a new capture and ends `no-claimable-member` with the parent named (N5); the plain serial loop has no continuation, so none of the new code runs there.

### Requirements, tests and sweep

- Defect 2 is now enforced for gate-deferred parents only (D-08). The REQ's sentence is wider ("a member that returned to the queue"). The reported scenario and its test are covered; the narrowing is a recorded decision.
- Mutation check on a scratch copy of `80b3b13c`, 18 run-scope tests each time: hold call removed → `TestReturnedExplicitMemberWaitsForItsDependency` and `TestReturnedExplicitMemberStaysOutBehindFailedDependency` fail; dependency part of `claimsRunWaitsFor` off → `TestRunWaitsForClaimItsMemberDependsOn` fails; nil-target skip removed → `TestUnparseableMemberStaysInRunAndIsReported/lost_id_line` fails; dependency check put back into the reopen → `TestReturnedExplicitMemberStaysOutBehindFailedDependency` fails.
- On the new code: 18 run-scope tests and 8 `TestAdvanceQueue*` tests pass (26 PASS), packages `resultmodel`, `nextselection`, `dependencygraph` `ok`, `gofmt -l` empty, `go vet` clean for `lifecycleadvance` and `resultmodel`. The full suite and the gate were not run, by instruction.
- **Restatement sweep:** redefined `members-in-flight` and `QUEUE-MEMBERS-IN-FLIGHT` (now also a claim outside the run that an unclaimed member depends on), `no-claimable-member` ("no claim here can free one"), a returned member (always reopened; a gate-deferred one is excluded as `DEPENDENCIES-UNMET` on replays). The three instruction files and `result_model.go:540-543` agree with the code. Open: `work-reference.md:435` (REQ-766 addendum) and R3.
- **Follow-ups created:** None (3 new findings report only)

### Re-check evidence

Probes ran from a throwaway `zz_review_probe_test.go` in the builder worktree at `d9098912` (`git diff 80b3b13c HEAD -- skills` is empty there). The file is deleted and `git status --short` in that worktree is empty. `waits_for` is the id list of the `QUEUE-MEMBERS-IN-FLIGHT` finding.

- P1 lost id line: replay `status=1 outcome=findings claimed=[REQ-803] findings=[REQUEST-SNAPSHOT-STALE STATE-APPLIED] frozen=[REQ-801:consumed REQ-802:open REQ-803:consumed]`; second replay `stop="capacity-paused"`; after REQ-803 finished `status=1 outcome=refused stop="no-claimable-member" findings=[REQUEST-SNAPSHOT-STALE] continuation_len=23`. No frontmatter: `claimed=[REQ-803] findings=[INVALID-REQUEST STATE-APPLIED]`, then `stop="members-in-flight" waits_for=[REQ-803]`, then `stop="no-claimable-member" findings=[INVALID-REQUEST]`.
- P2 gate-deferred parent REQ-811 behind REQ-818 (`failed`, `cancelled`, missing; explicit, UR, default): replay `status=1 outcome=findings claimed=[REQ-812] findings=[DEPENDENCIES-UNMET STATE-APPLIED] frozen=[REQ-811:open REQ-812:consumed]`; last `status=1 outcome=refused stop="no-claimable-member" claimed=[] findings=[DEPENDENCIES-UNMET] continuation_len=20 frozen=[REQ-811:open REQ-812:consumed]`.
- P2 sixth shape, explicit, failed dependency, no `gate_deferred`: replay `status=0 claimed=[REQ-811]`. Seventh shape, default, no `gate_deferred`: `claimed=[REQ-812] findings=[DEPENDENCIES-UNMET STATE-APPLIED]`, last `stop="no-claimable-member"`.
- P11 last pass: explicit gate-deferred → `selected names REQ-811=false`; UR and default → `excluded` holds REQ-811 with `DEPENDENCIES-UNMET`.
- P3 fan-out: `status=1 outcome=findings stop="members-in-flight" claimed=[] findings=[DEPENDENCIES-UNMET QUEUE-MEMBERS-IN-FLIGHT] waits_for=[REQ-839] owned_unfinished=[REQ-839]`; after REQ-839 finished `claimed=[REQ-831]`. Serial targeted `UR-830`: the same wait line, then `claimed=[REQ-831] continuation_len=0`.
- P9: `status=1 outcome=findings claimed=[REQ-824] findings=[REQUEST-SNAPSHOT-STALE STATE-APPLIED] owned_unfinished=[REQ-822,REQ-824]`; last `stop="no-claimable-member" findings=[REQUEST-SNAPSHOT-STALE] frozen=[... REQ-823:open REQ-824:consumed]`.
- P15: repair claimed `status=1 outcome=findings claimed=[REQ-978] findings=[DEPENDENCIES-UNMET STATE-APPLIED] frozen=[REQ-971:open REQ-978:consumed]`; latest continuation `status=0 stop="members-in-flight" waits_for=[REQ-978]`; older continuation `status=0 stop="members-in-flight" waits_for=[REQ-978] continuation_len=13 frozen=[REQ-971:open]`.
- P7 REQ tokens: replay `claimed=[REQ-882] findings=[DEPENDENCIES-UNMET STATE-APPLIED]`; last `status=1 outcome=refused stop="no-claimable-member" findings=[DEPENDENCIES-UNMET] frozen=[REQ-881:open REQ-882:consumed]`.
- N1 takeover reset, explicit member with `depends_on` from the start: `claimed=[REQ-771]` on the first pass and again after the reset. Returned as `blocked`: `claimed=[REQ-772] findings=[BLOCKED STATE-APPLIED] frozen=[REQ-771:open REQ-772:consumed]`.
- N3: default parent, repair merged and held for heavy lanes: `claimed=[REQ-971]`. Explicit parent, repair claimed outside the run without a commit: `stop="members-in-flight" waits_for=[REQ-888]`; then held for heavy lanes: `claimed=[REQ-881]`.
- N4a ceiling 1 full of member REQ-882, held parent: `status=0 stop="members-in-flight" waits_for=[REQ-882]`. N4b: see R3.
- N5 continuous: `claimed=[REQ-799] findings=[DEPENDENCIES-UNMET STATE-APPLIED]`, last `stop="no-claimable-member" findings=[DEPENDENCIES-UNMET]`.
- N6 default targeting, `--fan-out 2`: tick during the repair build as in R2; after the repair completed `status=0 claimed=[REQ-971]`; end `status=0 stop="scope-complete" continuation_len=0`.
- N9: see R1.
