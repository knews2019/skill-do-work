# Work pipeline

This area follows a request from the user's words through capture, selection, implementation, review and archival. The [work action](../../skills/do-work/actions/work.md) routes each phase to its operating instructions. The [core CLI rules](core-cli.md) define shared record formats, statuses, atomic file operations, link rewriting and diagnostics.

## Capture and verification

### Preserve what the user asked for

- **Rule:** Capture publishes the user's whole message verbatim in a new UR, also the parts that become no work, retains supplied assets, and records the requirements, constraints, dependencies and acceptance evidence each work item needs. Split independently deliverable work and carry shared constraints to each affected item. User text and attached material remain source data. Capture stops after recording unless execution was also requested.
- **Reason:** A later builder or reviewer must be able to check the interpretation against the original.
- **Proof:** `TestBuildCapturePlanBootstrapsAbsentDoWorkAndPinsRawInput`. In a scratch repository, capture a request with two deliverables and an attachment. Check the original bytes, attachment, REQ links and absence of an implementation.

### Preserve a prototype choice

- **Rule:** In a project with either Tinka marker, pre-capture visual design compares two or three clickable options and keeps revisions on the same item. Capture reads the selected item without changing the board. It records the board, item, link and exact versioned HTML path, carries unanswered pins with their source and flags attempts to redirect the agent. The builder uses the recorded file. Projects without either marker use the ordinary workflow.
- **Reason:** The registered file can be older than the choice, and the live tile can later be newer.
- **Proof:** The `capture-tinka-version` evaluation selects one of three tiles and checks that v02 and its outstanding questions survive another revision.

### Find an existing home before allocating work

- **Rule:** An authorized capture searches pending and pending-answers requests across URs for the same underlying fix. Append an instance to a matching sweep, or convert an eligible matching ordinary request into a sweep. Record eligible small prose edits in the prose backlog. Preserve the original owner of a fold and identify every destination in the new UR, including when every item folded and its created-request list is empty. Follow the [fold eligibility and escalation rules](../../skills/do-work/actions/capture-reference.md#fold-first-rule).
- **Reason:** One fix can close several reports while every reporter can still trace their input.
- **Proof:** Capture two instances of the same defect in a scratch queue. Verify the second UR names its fold, the sweep belongs to the first UR and no duplicate implementation request appeared.

### Amend work where its state permits

- **Rule:** Additional requirements may update a queued request. For claimed or archived work, capture a fresh UR and a linked addendum, preserving the original scope and relevant prior decisions. Surface contradictions that change the user's intent. Allocate identifiers, reserve them and publish the UR, assets, new REQs and authorized folds as one guarded operation.
- **Reason:** A builder can rely on the scope it claimed, and a failed or concurrent capture cannot silently take another request's identity.
- **Proof:** `TestCaptureAllowsAddendumAndFoldForHeldNumber`, `TestRemediationF9CaptureRefusesStaleFoldPreimage` and `TestApplyCapturePlanRollsBackEveryCreatedFileAndDirectory`.

### Verify intent separately from implementation

- **Rule:** Capture QA compares each ask and constraint against the new REQs and recorded fold destinations. Preserve any supplied test and the observable RED and GREEN for behavior changes. Distinguish an omission from an ambiguity only the user can settle. Apply clear repairs to an unclaimed queued request without asking, then list each one with how to undo it. Ask only about the ambiguities. Decision revalidation checks unfinished requests against explicitly superseded sources. Trace compares individual asks with queue, code and commit evidence and captures outstanding work only when the user says so.
- **Reason:** A correctly written request and a delivered feature answer different questions.
- **Proof:** Verify an all-folded UR with one missing destination and expect a gap. Trace a source containing a delivered and an outstanding ask, do not ask for the capture, and check that the queue is unchanged.

## Selection, ownership and recovery

### Select from the user's scope

- **Rule:** Resolve explicit REQs and UR membership, deduplicate their union and retain how each member entered the run. Reject invalid arguments before claiming anything. An explicit REQ can bypass ordinary dependency ordering; a UR expansion respects dependencies. A gate-deferred parent waits for its repair even when named explicitly. Report missing, ambiguous or unavailable work. Held claims with landed source and retired dependency records participate in readiness under the shared status rules.
- **Reason:** Naming a batch should preserve its build order, and a mistyped target must never start the whole queue.
- **Proof:** `TestMixedExplicitAndURTargetsKeepCallerAnchorsAndPriorityEachExpansion`, `TestFreshExplicitDeferredParentWaitsForItsRepair`, `TestHeldClaimedSourceAllowsDependentSelection` and `TestSelectionSelectsRequestWhoseOnlyDependencyIsRetired`.

### Rank only ready work

- **Rule:** A live claim vetoes selection across modes. Ordinary selection skips work earmarked for another session, checks blocked probes where permitted, gives gate repairs their selection precedence and uses request priority among ordinary ready requests. Equal priorities retain queue order. Wave selects dependency depth. Simple mode selects eligible mechanical work and excludes maintenance, security and critical-impact requests. Report individual exclusions and estimates. Skipping negligible impact is opt-in.
- **Reason:** Urgency can order available work but cannot resolve a dependency or transfer a live claim.
- **Proof:** `TestClaimEvidenceVetoesEverySelectionModeBeforePolicyOrProbe`, `TestRequestPriorityNeverOverridesClassesOrDependencies`, `TestEqualRequestPriorityPreservesQueueOrder`, `TestSimpleSelectionRetainsSpecializedVetoesAndFrozenEstimate` and `TestAdvanceQueueRunsBlockedProbeThenUnblocksAndClaims`.

### Preserve run scope across continuations

- **Rule:** Freeze the starting membership for scoped runs. Admit a required repair through its deferred parent; admit later captures generally only in continuous mode. The unscoped serial loop selects afresh. Replay the returned continuation; a wait keeps the run open.
- **Reason:** Replaying selection preserves the user’s batch.
- **Proof:** `TestFixedScopeRunLeavesNewlyCapturedRequestQueued`, `TestContinuousRunAdmitsNewlyCapturedRequests` and `TestTargetedURReplayAdmitsFoldedGateRepair`.

### Claim, hand off and recover by identity

- **Rule:** Queue advance commits at most one claim per pass. Claim commits the request move and checkpoint footprint together. Before selecting more work, resume only journaled finalizations. `recover` refuses foreign staged files and never uses an archived file list to claim edits. Ordinary recovery respects writer ownership. Explicit sole-authority recovery applies to one invocation. A request whose finalization was set aside keeps its claim while unrelated work can continue; shared target dirt is reported to the operator. On handoff preserve landed work, claim identity and the latest continuation so the next session resumes the same run.
- **Reason:** The record has to distinguish a recoverable interruption from two writers acting on the same work.
- **Proof:** `TestClaimCommitLandsExactFootprintAndLeavesCleanTree`, `TestRecoverDoesNotCommitAPrivateEditNamedByAnArchivedRequest`, `TestRecoverRefusesStagedFilesBeforeCommitEvenWithoutAJournal`, `TestRecoverFinalizationResumesPreparedJournalThenAllowsRealClaim`, `TestRecoverPublicCommandRunsFinalizationThenRecoversEveryClaim`, `TestRecoverWithoutAuthorityOffersTypedTakeoverAndDoesNotMutateClaim` and `TestRecoverPreservesTheClaimOfARequestFinalizationSetAside`. Resume a fixed-scope handoff after adding unrelated work and verify the continuation retains its original members.

### Leave active background runs with their owners

- **Rule:** Automatic recovery names and skips a run active in another session within the past hour. Resume your own or an abandoned run without asking. Explicitly chosen runs follow the action's continuation rules.
- **Reason:** Two sessions could repeat the same work or delete each other's findings.
- **Proof:** `review-leaves-the-other-session-alone` and `tidy-leaves-the-other-session-alone` exercise busy and abandoned runs.

### Separate missing answers, external blockers and session assignments

- **Rule:** Capture material ambiguities with concrete choices. Builders finish on a defensible default, recording the decision, value and risk for confirmation. With no defensible choice, classify the request as an intent failure. Record a user's actual answer before dispatch. Route user decisions through clarify and named outside stakeholders through stakeholder-answers. Keep the original reply and its disposition. A change to delivered work goes back through the queue. An operator dependency is a blocked condition; an earmark reserves work for another session.
- **Reason:** A decision, a prerequisite and an assignment each require a different action to resume work.
- **Proof:** `TestBuildAnswerPlanUsesWholeRecordDispositionAndContainsRawBytes`, `TestRemediationF4StakeholderPartialAndTerminalPublishRequiredHistory` and `TestBuildAnswerPlanRefusesDispositionForgedByAnswerText`. Clarify a still-earmarked request and check the report identifies its remaining assignment.

### Check a stored question before it reaches the user

- **Rule:** Before clarify asks a stored question, compare it with the code and the user's original request. Close a question whose problem cannot occur or that the user already decided, record the reason, and tell the user what the question was and why it needs no decision. A choice with a real price for the user stays a question. Word every question by its effect on people, also inside a question dialog.
- **Reason:** A real question rested on an assumption the code disproved. The agent asked it three times in new words before it checked.
- **Proof:** The eval cases `clarify-checks-the-premise` and `clarify-question-makes-sense` in [`_dev/evals`](../../_dev/evals/README.md).

### Report in the user's words

- **Rule:** A report to the user says what works now, what does not work yet, whether it is committed and live, and what waits for the user. It describes the result, never a request title, a code name or a list of created files, and it uses no tables. It ends with one recommended next step. After a capture it says first that nothing is built yet. A yes from the user covers the offered step only, so a yes to writing a request down does not start the build. It does not bring up a push or deployment the user did not ask about.
- **Reason:** Users answered reports with "explain in plain words", "is it implemented?" and "what's next?". Reports copied titles that were written for builders.
- **Proof:** The eval cases `long-session-stays-clear`, `run-finishes-the-queue`, `status-in-plain-words`, `captured-is-not-built` and `commit-only-mine`.

## Building and verification

### Match preparation to uncertainty

- **Rule:** Route A takes a well-specified small change directly to implementation. Route B explores and declares scope. Route C also writes and validates a plan against the request. Freeze the P50 active-work estimate before building; it informs the user and is never a deadline. Use the touched primes and consult the lessons index both at capture and at claim under the shared [lessons budget](../../skills/do-work/actions/capture-reference.md#required-lessons-budget-contract). Record missing lessons and budget drops.
- **Reason:** Small changes need a short route. Larger changes need explicit scope and earlier experience before code is written.
- **Proof:** `TestAdvanceCommandPhaseMatrix` and `TestAdvanceWalksShortRouteARecordToFinalization`. Compare a Route B record with a Route C record and check that only C needs a validated planning timestamp.

### Report forecasts and measured time separately

- **Rule:** Estimate active agent minutes using the known route and scope. Report confidence and basis for the forecast. If estimation fails, report that the estimate is missing and proceed to planning or building. Reuse an existing valid estimate and keep it frozen through implementation. Record phase timestamps only for observed events. A timed command preserves its child's exit status and output, even when timing cannot be recorded. On interrupt or termination it stops the owned process group before returning the signal status and records an unsuccessful timing event. Fold measured events into the REQ on closure. Report elapsed time and time without an attributed event separately.
- **Reason:** Queue wait, active work and measured command time answer different planning questions.
- **Proof:** Run `_dev/tests/p50-estimator-determinism.sh` and compare the same estimator inputs twice. `TestTimingCommandsRecordThenFoldThroughArgv` and `TestTimingRecordingFailurePreservesChildExitAndDoesNotReportLaunchFailure` cover measurement. Send SIGTERM to the wrapper in `TestTimedCommandInterruptStopsDescendantAndRecordsFailure`.

**Known implementation gap.** With no positive estimate the [advance classifier](../../skills/do-work/tools/do-work-cli/internal/lifecycleadvance/advance_commands.go) returns to estimation, also when a later section is already written, and stays there until an estimate exists. The [original estimate requirement](../../do-work/archive/retired.md#req-209) and the owner’s decision below require a way forward. To verify a future fix, make estimation fail for a claimed, triaged REQ. The next phase must be reachable, the missing estimate must be visible, and the request must have no fabricated duration.

### Keep the builder's changes attributable

- **Rule:** The orchestrator owns queue records. Builders implement the agreed scope, report consequential decisions, and supply their changed-file list and checks. Record plan, apply and unify as the work occurs. A worktree build hands back committed changes for integration. Compare the actual merge range with the declared scope, refuse a queue-writing or empty handback, and clean up only the identified merged worktree after finalization.
- **Reason:** Passing tests on one tree cannot qualify a different diff or another builder's changes.
- **Proof:** `TestAdvanceQualificationUsesExactRangeAndRunsScopeDrift`, `TestWorktreeMergeRefusesBuilderCommitUnderDoWork`, `TestWorktreeMergeReportsEmptyHandBackWithoutCommit` and `TestWorktreeCleanupRefusesDirtyWorktreeBeforeAnySideEffect`.

### Prove the requested behavior through its normal entry point

- **Rule:** Qualification traces the implemented diff to the request and its consumers. With TDD selected, record a runnable automated failure observed before implementation and a pass afterward. A focused baseline command that cannot launch is recorded immediately. Compare focused tests against a launched baseline; distinguish an existing failure, a regression, a timeout and a command that never launched. A review-origin fix must demonstrate the captured failure is gone or remove the exact finding surface.
- **Reason:** A green unrelated test or an unexecuted check cannot establish that the user's problem was fixed.
- **Proof:** Give the [testing phase](../../skills/do-work/actions/work-testing-reference.md) a TDD handback with only a green test and no observed RED. Expect a return for evidence. `TestBlockedProbeEvidenceRefusesUnrunnableInputsAsUnlaunched` checks the launch distinction.

### Separate pre-existing gate failures from implementation failures

- **Rule:** An ordinary B/C request runs no full repository gate before it builds: preflight uses an exact reusable green record when one exists and otherwise continues. A repository-gate repair or a deferred parent still needs an exact reusable green record or a direct run before building. Run the canonical repository command directly on the final tree and record the result there. When the final gate is red and no pre-build green record exists, run it once at the saved pre-build commit in a detached diagnostic worktree, in every dispatch mode. With the request's merge hash supplied, accept a tested commit that contains that merge and remains in the integration branch's history. A new merge of the same request requires another final run. When a full gate fails, isolate its failing part first. A reproduced failure decides attribution. If isolation passes or no part can run alone, one full rerun decides. If that pre-build commit is red with the same fingerprint, defer the parent with its saved range and create or fold a fingerprinted repair transactionally. A repair already green before edits first looks for the cause of its recorded failure in the code. When the cause is still there, the repair implements a fix under the ordinary TDD rules. Otherwise the repair qualifies for the no-change exception only with durable matching evidence, an empty project diff and independent validation, and its Testing section names the commit that removed the cause or says the cause was not found. Record actual argv, revision and exit status. Publishing a green record also moves the local Git tag `do-work-last-green` to its recorded commit. Linked worktrees share the tag. A failed gate leaves it at the prior passing commit.
- **Reason:** An unrelated red baseline should be repaired once, without certifying a broken change or blocking the rest of the queue. A green run does not show that a failure which appears by chance is gone.
- **Proof:** `TestLastGreenTagTracksOnlyRecordedPassesAcrossWorktrees`, `TestAdvanceMergeGate`, `TestAdvanceOrdinaryPreflightDemandsNoGateRunButRepairStillDoes`, `TestAdvanceRepairGreenGateMissRequiresDirectRunThenRecordsIt`, `TestDeferGateUsesExactFingerprintAndCheckpointClaimIdentities` and `TestValidateAlreadyGreenRepairRejectsProjectAndReleaseMutation`. Give the [gate branch table](../../skills/do-work/actions/work-reference.md#session-state-and-baseline) a repair whose pre-build gate is green while the cause of its recorded timeout is still in the code. Expect implementation, not the no-change path.

### Drain heavy verification at queue exhaustion

- **Rule:** Select lanes from the manifest at the implementation range. Keep a reviewed request claimed with its landed commit and plan while other ready work proceeds. At exhaustion revalidate plans, run the union of selected lanes and record each request's own results. Reuse a measured green only with a fresh matching fingerprint. A skipped lane stays held. A signal leaves the lane incomplete and preserves earlier results for the resumed drain. A failed lane returns to remediation. Only verified green lanes clear the hold. The runner returns success and exit 0 only when all selected lanes pass. A failure, skip or interruption returns findings and exit 1 with the results so far. A failure or skip allows later lanes to run.
- **Reason:** Several requests can share expensive checks without borrowing a result from different inputs or calling a skipped test a pass.
- **Proof:** `TestPlanUsesManifestBytesFromTargetRevision`, `TestRecoverHoldsAClaimedRequestWithAHeavyVerificationPlanForTheDrain`, `TestRunLanesReusesMatchingEvidenceWhileChangedLanesRerun`, `TestRunLanesStoresNoEvidenceForRedOrSkippedLanes`, `TestHeavyRunExitReflectsAllLanesAfterFailure` and `TestRunLanesInterruptKeepsEarlierResultsAndReportsIncomplete`.

## Review and completion

### Judge acceptance and route findings by impact

- **Rule:** Review compares the original ask, the REQ and its implementation, exercises acceptance, and checks statements elsewhere that repeat a changed rule. The parent applies one blocking bar to every reviewer's findings: a finding blocks only when it shows wrong behavior, an unmet requirement, data loss or damage, or a broken entry path. Findings below the bar stay report only with the reviewer's rating kept. Ordinary verdicts follow [acceptance and blocking findings](../../skills/do-work/actions/review-work.md#step-9-report). In ordinary review, blocking findings earn one remediation attempt; blocking findings that remain close the request with issues, never as failed, and no run prompt can change that. Only critical blocking findings automatically create or fold work. Noncritical findings stay in the report unless the user promotes them. Standalone review and orchestrated review have distinct write ownership.
- **Reason:** A report should expose limitations without turning every observation into an unrequested project.
- **Proof:** Review a change with a stale consumer instruction and a cosmetic issue. Verify the stale instruction is identified, each finding has an impact, and the cosmetic issue creates no queue item. [Review procedure](../../skills/do-work/actions/review-work.md)

### An optional review panel approves a specific candidate

- **Rule:** In a selected review loop, retain the mode, reviewer identities, candidate, evidence, decisions and counters across retries and handoffs. Approval requires every required reviewer's verdict on the same candidate, acceptance satisfied, and no blocking finding outstanding under the parent's blocking bar. Advisory reviewers do not vote. Changed work invalidates approval. Stop unresolved on missing required evidence, persistent disagreement, two stalled rounds or five rounds used. Keep an unresolved result visible on closure.
- **Reason:** A majority, an earlier commit or a reported score cannot establish agreement on the work actually shipped.
- **Proof:** In the [review loop](../../skills/do-work/actions/ai-evaluation-loop-reference.md), change a candidate after approval or omit a required reviewer. Verify that finalization cannot describe it as approved.

### Finalize once and retain provenance

- **Rule:** Prepare one strict manifest naming the transition, exact commit footprint and implementation provenance. Finalization owns archival, optional release, commit, verification and journal recovery. A merged implementation records its supplied hash; an implementation committed by finalization records its primary commit. A completed transaction reaches cleanup-complete with no blocked paths. Resume an interrupted transaction at its recorded phase. Keep unrelated work out of both the commit and rollback. Check declared paths against the protected inventory before reading their preimages. Recheck after lifecycle and release writes before preparing the prospective commit. Compute its identity with a private Git index and object store. On resume, recognize a matching landed primary commit first. Before retrying an interrupted commit, verify HEAD, the working files and any staged changes against the journal. For the metadata commit, accept only the recorded archive with its primary hash added. Unstage only a verified match. Report conflicting paths with the inventory command and explain how to clear staged changes safely. If a hook rejects the retry, set the request aside and allow the next claim. After rollback, retry only the same diff at the same HEAD. If another claim has landed, a manual journal discard can accept the newer committed checkpoint and calibration log without changing them. A metadata retry may cross an unrelated claim when the archive is unchanged.
- **Reason:** A retry after a landed commit must neither publish it twice nor reverse somebody else's edits.
- **Proof:** `TestAdvanceFinalizationRequiresOneBoundManifestWithoutMutation`, `TestFinalizeSupportsSuppliedWorktreeProvenanceWithoutMetadataCommit`, `TestFinalizeIgnoresForeignTreeDirtOutsideTheManifest`, `TestReviewPrimaryCommitFailurePreservesCommittedRisk`, `TestFinalizationRefusesProtectedPreimages`, `TestFinalizationPreservesExcludedSecretBesideArchiveAddition`, `TestReviewPreparedIdentityIncludesAdditionsAndDeletionsWithoutChangingIndex`, `TestReviewRecoveryRecognizesTrackedAndNewFilesBeforePrimaryPhasePersisted`, `TestRecoverAfterKilledCommitAllowsNextClaim` and `TestRecoverAfterKilledCommitPreservesPrivateWork`.

### Remove consumed hand-backs after a successful close

- **Rule:** The orchestrator carries decisions, discoveries and evidence from every attempt into the REQ. It names each consumed hand-back by exact path when preparing completion. Only after verified finalization, including recovery, remove the named untracked files that still match their recorded digests. Keep the rest and report any skipped removal without retrying the commit.
- **Reason:** Scratch files accumulate after a run, but a repair can hold the only copy of a finding. An interrupted close still needs its recovery evidence.
- **Proof:** `TestFinalizeRemovesOnlyConsumedHandbacksAfterVerifiedCleanup` and `TestHandbackRetainsUnarchivedDiscoveriesAndForeignFiles`.

### Classify request records by their path and filename

- **Rule:** Treat a case-sensitive `REQ-<digits>-<nonempty-slug>.md` path under `do-work/queue/`, `do-work/working/`, `do-work/archive/` or `do-work/user-requests/` as an ordinary record even when the title mentions credentials or secrets. Apply protection independently to a rename or copy origin. Untracked hidden files under `do-work/` are dropped as editor or operating-system metadata unless they are secret-shaped. An editor's hidden copy of a record, such as `.REQ-123-rotate-the-api-credential.md.swp`, is dropped even though its name mentions a credential. A hidden secret-shaped file such as `.env` is still excluded, and excluded rows still make unresolved additions ambiguous.
- **Reason:** Routine work about credentials can finish under its original record name (including when an editor writes a hidden swap file beside it) while genuine secret-shaped files retain protection.
- **Proof:** `TestInventoryDropsUntrackedHiddenFilesUnderDoWork`, `TestInventoryRequestRecordNames`, `TestFinalizationArchivesCredentialNamedRequest`, `TestFinalizationIgnoresCredentialNamedEditorSwapFile`, `TestFinalizationRefusesCopyBesideHiddenSecretUnderDoWork`, `TestRecoveryFinalizesNextRequestAfterCredentialRecordSetAside` and `TestFinalizationPreservesExcludedSecretBesideArchiveAddition`. See [the protected inventory procedure](../../skills/do-work/docs/prescribed-shell-primitives.md#protected-inventory).

### Record the outcome and close the right user request

- **Rule:** Record the actual terminal outcome, implementation and verification evidence. Routes B and C also record lessons and a feature-level handback. Update a changed product rule in its owning baseline. Promote lessons to the knowledge base only with the user's consent. Determine UR closure from all records naming the UR, including follow-ups absent from its original capture list. A failed member keeps the UR open until resolved. Move the UR, its assets and related records together and repair supported links. At run end refresh the checkpoint while preserving other live claims.
- **Reason:** The original capture list describes the intake. It cannot prove that later work for the same user request finished.
- **Proof:** `TestClarifyAnswerClosingURRewritesLinksToMovedRecords`, `TestAdvanceAllowsOnlyRouteAToOmitLessons` and `TestAdvanceCheckpointRemovesStaleSummariesAndPreservesLiveEntries`.

### Diagnose a failed attempt and continue independent work

- **Rule:** Record the cause as intent, specification, code or environment. Before substantive changes land, a missing external prerequisite expected to become available can move the REQ back to blocked with a condition and timestamp. Record post-work breakage as a failure. Attribute a late red repository gate against the saved pre-merge revision before deciding whether to repair the implementation or defer it. Preserve the request's evidence and continue unrelated runnable work.
- **Reason:** An operator can act on a named prerequisite, and another request should not inherit the blame for an existing failure.
- **Proof:** Exercise the [late-failure procedure](../../skills/do-work/actions/work-reference.md) in a disposable checkout with a failing gate on both the merge and its saved base. Check that the parent is deferred and the repair is linked. Repeat with a green base and check that remediation stays with the changed request.

### Report the run from its durable records

- **Rule:** End a targeted run when its own members settle. Distinguish built work, outstanding user decisions, questions waiting on an outside stakeholder and reversible decisions already handled. Report set-aside requests, remaining holds or unverifiable checks with their reasons and a concrete next action. Use observed milestones for progress and time remaining.
- **Reason:** The user needs to know what they can act on without reconstructing the session or mistaking an estimate for completion.
- **Proof:** `TestFinishedScopeEndsDespiteUnrelatedClaim` and `TestRunStatusEtaCountsDownFromTheFrozenEstimate`. Compare the decision brief with one resolved decision and one outstanding stakeholder question in a run record.

### Publish release payloads through the owner

- **Rule:** For project releases choose an affirmatively owned version source, falling back from project release files to tags to the changelog counter. Start a new counter at 0.1.0; if owned files disagree use the changelog and preserve them. Bump from the higher of the chosen source and the latest changelog entry. Match the project's changelog convention and pass exact old and new payloads through publication or the finalizer. The suite-releases row in the [area map](areas.md) owns this repository’s release policy.
- **Reason:** The same installed action must handle projects with different release conventions without overwriting installed or independent components.
- **Proof:** `TestBuildReleasePlanAcceptsParameterizedNonHouseChangelog`, `TestBuildReleasePlanBootstrapsChangelogWithoutVersionFile` and `TestBuildReleasePlanRefusesNonMonotonicAndInstalledMetadata`.

### Cancel explicitly and keep the evidence

- **Rule:** Abandon lists the exact cancellable targets and requires confirmation, with an extra warning and confirmation for claimed work. Refuse ambiguous copies. Preserve a cancelled failure's recorded cause, including the narrow in-place repair for an explicitly named legacy failure in a closed UR. A finished change that needs undoing is new work. Clarify and stakeholder replies use the entire record to decide whether to resume, cancel, close or capture an override.
- **Reason:** Cancellation should stop work without erasing its history or interrupting a different builder.
- **Proof:** In a scratch queue cancel a failed REQ, inspect its failure evidence, then try the same ID with two copies present and expect refusal. `TestBuildAnswerPlanDerivesClarifyDispositionFromWholeRecord` checks answer disposition.

### Catch up on a task without changing it

- **Rule:** An explicit REQ or UR takes priority over thread context. Check every member and current integration behavior before trusting a stale handoff. Use remote Git and provider evidence independently when available. Distinguish cached data from the live default and pull request base, and state uncertainty when a gap could change the verdict. Ask once if the task is ambiguous. Return the goal, an evidence-based verdict, remaining work and one recommendation. Leave the queue, checkout, Git metadata and external state untouched.
- **Reason:** Old instructions can restart completed work. Even a helper that leaves a clean checkout can move refs or claim work.
- **Proof:** The staged routing contract checks all four triggers, placement and explicit capture. Compare a stale checkout with a non-default pull request base and a reverted fix on a test remote. Replay the completed report trial against its older restart prompt and compare refs, index, working files, records and journals before and after.

### Keep inspection, cleanup and retirement distinct

- **Rule:** Roadmap reports state and feasibility with evidence. Forensics reports observed and unverified checks under the [diagnostic rules](core-cli.md#running-doctor). Cleanup reconciles the archive and reports stale runs; explicit flags or target-specific consent govern destructive exceptions. Standalone commit groups accumulated changes without taking over a pending lifecycle transaction. Retirement previews finished parent groups and standalone REQs older than the cutoff (30 days by default), checks for holds, and retires only an approved batch. Preserve lookups in Git, verify the project after retirement, and seek consent before a revert. The [preview contract](core-cli.md#retirement-plans) defines its counts, holds and warnings.
- **Reason:** Inspecting a queue, organizing it and removing records from the working tree have different consequences.
- **Proof:** `TestCleanupReportsStaleRunsWithoutDeleting`, `TestCleanupDestructiveFlagsRequireExactTargets`, `TestRetireHoldsURForEveryUnsafeCondition`, `TestRetireCommitRefusesWhenPlanChangesBeforeMutation` and `TestShowPrintsRetiredRequestByteForByteFromGit`.

## Pending questions

None open. On 2026-12-07 the owner confirmed that a request should continue building when its estimate cannot be calculated. Report the missing estimate.
