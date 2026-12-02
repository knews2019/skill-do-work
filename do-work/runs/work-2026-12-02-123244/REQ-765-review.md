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
