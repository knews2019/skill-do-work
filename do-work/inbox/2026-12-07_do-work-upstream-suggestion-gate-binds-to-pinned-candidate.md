# Upstream suggestion for `knews2019/skill-do-work` — the final gate binds to a pinned candidate commit, not to the moving branch tip

**How to use this file:** paste everything below the horizontal rule into a Claude Code session opened in a
clone of `knews2019/skill-do-work`. It is written to be actionable cold, with no reference back to the
consumer repo it was authored in. Observed against **v0.337.1**; all line numbers are from that tag. Still
present in v0.337.2.

---

## Request

Today a green gate record counts only at the commit it was recorded on, or at a descendant whose extra
commits touch nothing but `_dev/gate-runs/`. That is right for one session working alone in one checkout:
the tip is the thing that was tested. It goes wrong when the gate is long and other sessions commit on the
same integration branch while it runs. Every such commit makes the record
`invalidated_by_non_gate_log_commit`, so the integrator re-targets the gate at the new tip and runs it
again. With a 35-minute gate and three sessions in one checkout, the tip never held still long enough. In
one consumer repo a batch of five built and merged requests stayed claimed for more than 7 hours, the gate
was re-targeted twice, and the user stopped it by hand with: "no moving target please, run it on an isolated
worktree".

The suite's own contract already says a mid-run commit should not matter (`actions/work-reference.md:31`),
and the CLI can already check a record at a named revision (`CheckGreenGateAtRevision`). The two are not
joined for the final gate.

Please make three changes:

1. **C1, coordinated run rules** (`actions/fan-out-reference.md:144`, next to the Full-gate lock rule at
   `:149`): add a "Pinned candidate" rule. The integrator pins one commit, runs every gate command in a
   detached worktree at that commit, and a later commit on the integration branch never restarts the gate.
2. **C2, gate evidence** (`tools/do-work-cli/internal/gateevidence/gate_evidence.go:144-173` and
   `tools/do-work-cli/internal/lifecycleadvance/evidence_gates.go:196-201`): let `advance` take the pinned
   candidate as the revision the green record is checked at, and accept it when the candidate holds the
   request's merge and is an ancestor of the branch tip.
3. **C3, late attribution** (`actions/work-reference.md:360`): say that under a pinned candidate the
   "current tree" of the final gate is the candidate worktree, and where a gate-created log commit goes.

Nothing here changes the single-session case: without a pinned candidate the record stays bound to HEAD,
the `_dev/gate-runs/` descendant rule stays, and the baseline record is still never used in place of a
direct final run.

## What happened, in one consumer repo (timeline)

A consumer repo that runs coordinated fan-out daily, on suite 0.337.1, with a full gate of two commands:
an everyday suite (5 to 10 minutes) and a slow operations suite (30 to 35 minutes). Requests A to E are a
backup test suite, three small code fixes and a ledger entry. R0, R1 and R2 are three commits on the
integration branch. All times are Dec 6, UTC.

| When (UTC) | Event |
| --- | --- |
| 15:17 | A run orchestrator merges the five builder branches of A to E. |
| 19:59 | An integrator resumes the batch, makes a detached checkout at R0 and starts the gate there. Everyday 320 s twice, operations 1,787 s. Three failures, all platform differences in test fixtures, each given a narrow approved fix. |
| 21:17 to 21:20 | Two other sessions in the same checkout commit three product changes on the integration branch (a health-check fix, a deploy flag, a report-link fix). The integrator writes: "The earlier ops and Go results remain tied to their tested commits. [...] the final everyday and ops gates and the affected Go package checks will run at the then-current committed source." |
| 21:33 to 22:25 | The gate runs again at R1, the new tip with the three foreign commits: everyday 591 s and 337 s, operations 2,045 s. |
| 22:18, 22:20 | A session commits one new standalone script. Another commits a vendored suite update. The integrator writes: "The gate-recording guard will report no green claim evidence if the then-current head still differs outside the allowed paths." The coordinator rules "one more full everyday and ops bind". |
| about 22:30 | The board's run-level finding reads "6 requests claimed, none finished for 8h13m (threshold 2h0m)". |
| 22:33 | The user: "no moving target please, run it on an isolated worktree". The integrator pins R2 by hand and writes: "The typed gate will record green evidence from the pinned checkout itself, preserving the actual tested SHA." |

Cost: two gate rounds re-targeted (3,832 s of operations runs and 1,568 s of everyday runs became
"diagnostic for the earlier revision"), a third round still to run, and one machine-wide test lock held
through all of it while other sessions queued behind it. Not all of the delay was the moving tip: the first
round was red on three fixture differences that needed fixes. But each fix round should have re-run on the
same candidate plus the fix. The candidate itself moved twice for commits that no member of the batch made.

The consumer had already softened the rule by hand: its run rules say a commit touching only documents,
`do-work/` or report folders does not cancel a gate, and the integrator compares the two commits itself
with those paths excluded. The CLI knows nothing of that list, so even the pipeline's own capture commit
under `do-work/` invalidates the record.

Reproduced in an empty repository with the installed CLI, one commit between each line:

```
record-green-gate --gate-exit-status 0 -- just test         state: recorded
check-green-gate -- just test                               state: exact_revision_match
check-green-gate, after a commit under _dev/gate-runs/      state: gate_log_descendant_match
check-green-gate, after a commit under do-work/queue/       state: invalidated_by_non_gate_log_commit
```

## Where the behaviour lives today

- `tools/do-work-cli/internal/gateevidence/gate_evidence.go:44-60` (`RecordGreenGate`): the record's
  `RecordedRevision` is the HEAD of the checkout that invokes it. A detached candidate worktree therefore
  already records the candidate. Recording is not the problem.
- `tools/do-work-cli/internal/gateevidence/gate_evidence.go:74-81` (`CheckGreenGate`): "This is the
  HEAD-bound rule every ordinary REQ uses." The check target is the current HEAD.
- `tools/do-work-cli/internal/gateevidence/gate_evidence.go:144-173` and `:371-386`
  (`interveningCommitsAreGateLogs`): a record matches at the exact revision, or at a descendant when every
  path of every intervening commit starts with `_dev/gate-runs/` (`gateLogPathPrefix`, line 24). Any other
  path gives `invalidated_by_non_gate_log_commit`. There is no notion of who made the commit or whether it
  belongs to the request.
- `tools/do-work-cli/internal/lifecycleadvance/evidence_gates.go:196-201` (`composeGreenGate`): `advance`
  calls the check handler with the gate argv only, so the target is always HEAD.
- `actions/work-reference.md:360` (Late attribution): "Return the exact argv and exit status through the
  current advance phase; require its request-bound green-gate record before continuing." Combined with the
  HEAD-bound check, "before continuing" means "while nobody else has committed".
- `actions/fan-out-reference.md:113`: "each merge invalidates the previous REQ's post-merge verification,
  so those checks re-run per REQ." True for the batch's own merges. The text is silent on commits from
  outside the batch.
- `actions/fan-out-reference.md:149` (Full-gate lock): serialises full suites between integrators. It
  cannot keep the tip still, and should not try to.
- The sibling that already handles the neighbouring case:
  `tools/do-work-cli/internal/gateevidence/gate_evidence.go:84-88` (`CheckGreenGateAtRevision`): "an
  unrelated commit moving HEAD can never make it the cause of a red gate — its evidence stays verifiable at
  its own recorded revision." Only the already-green repair path uses it
  (`tools/do-work-cli/internal/repairvalidation/already_green.go:214`).
- The contract this contradicts: `actions/work-reference.md:31` (Current-REQ relevance): "a commit that
  lands mid-run [...] matters **only** when it prevents the active REQ from being implemented, tested,
  archived, or committed. [...] **Never probe for a concurrent session**". The pipeline may not ask other
  sessions to stop committing, yet its evidence rule only works when they do.

## Proposed direction

Option A (smaller): widen the exempt path list from `_dev/gate-runs/` to a consumer-configured list. It
fixes bookkeeping commits and nothing else. A foreign product commit still restarts the gate, and the list
becomes a judgment about which paths "cannot break tests". Option B matches the suite's own contract: the
gate proves one named commit, and a commit made after it is covered by the next gate, as in any merge
queue. This report asks for Option B.

**C1. `actions/fan-out-reference.md:149`, add after the Full-gate lock rule:**

> - **Pinned candidate.** Before the first full gate of an integration, the integrator pins the candidate:
>   the integration-branch commit that holds every merge and seam of the requests being integrated. It
>   writes the full hash and the UTC time to `gate-candidate` in the run directory, creates a detached
>   worktree at that commit, and runs every gate command there. A commit that lands on the integration
>   branch after the pin never restarts, cancels or re-targets the gate, whoever made it. Finalization
>   lists such commits under "landed after the gate", and the next integration's gate covers them. The
>   candidate changes only for a fix to a failure this gate found. The integrator then appends the new hash
>   and the reason to `gate-candidate` and re-runs from that commit. Remove the worktree without force
>   after the last gate command.

**C2. Code.** `advance` gains `--gate-revision <commit>`. `composeGreenGate` passes it to the existing
check handler, which already accepts a target revision (`gate_commands.go:24-34`). On top of the exact
match that `CheckGreenGateAtRevision` gives, `advance` requires two ancestry facts and refuses with a named
state when either fails:

- the candidate is an ancestor of the integration branch tip (the tested commit was not rewritten away);
- the request's `<merge_hash>` is an ancestor of the candidate (the tested commit contains this request).

A match reports match basis `pinned_candidate` and a new list `commits_after_candidate` (hash and paths), so
finalization can print "landed after the gate" from typed output. Tests to write first: a fixture with a
green record at C and a later commit touching `src/x` on the branch matches with `--gate-revision C` and
stays `invalidated_by_non_gate_log_commit` without it; a candidate that is not an ancestor of the tip is
refused; a request merged after the candidate is refused.

**C3. `actions/work-reference.md:360`, append to the Late attribution paragraph:**

> Under a pinned candidate (`actions/fan-out-reference.md` → *Coordinated run rules*), "the current tree" is
> the candidate worktree: run the final gate there, pass `--gate-revision <candidate>` to `advance`, and
> keep a gate-created log in the run directory instead of committing it on the detached worktree.

## Acceptance check

- `grep -n 'Pinned candidate' skills/do-work/actions/fan-out-reference.md` finds the new rule.
- In a fixture repository: record green in a detached worktree at C, commit an unrelated file on the
  branch, run `advance <request> --gate-revision C --gate-arg ...`. The green-gate record is satisfied,
  with basis `pinned_candidate` and one entry in `commits_after_candidate`.
- The same call for a request whose merge commit is newer than C is refused, and names the reason.
- Unchanged: an ordinary serial request in one checkout, with no `--gate-revision`, behaves exactly as
  today, including `gate_log_descendant_match` and `invalidated_by_non_gate_log_commit`.

## Out of scope

- No lock, hook or commit guard on the integration branch, and no probe for other sessions. With a pinned
  candidate they may keep committing.
- No change to which command is the gate, to the one-retry rule or to fingerprinting.
- Whether a later foreign commit conflicts in meaning with the batch is that commit's own gate to find.
  This report does not ask the batch's gate to prove the tip.
- A board label for "built and merged, waiting on the gate" (today the card only says claimed) is a
  separate suggestion.
- The consumer pins the candidate by hand until this lands.
