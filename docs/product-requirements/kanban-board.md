# Kanban Board: Product Rules

The rules in force for the `do-work-board` package: the `queue-kanban` tool, its Board, Activity, Calendar, Timeline, Durations and Testing pages, the live and static boards, its terminal subcommands and `verify` probes, and the board action's launcher. Area map row: `kanban-board` in [areas.md](areas.md). Code and traps: [`prime-do-kanban.md`](../../skills/do-work-board/tools/queue-kanban/prime-do-kanban.md) and [`prime-kanban-board.md`](../../_dev/primes/prime-kanban-board.md).

Every Go test named below lives in `skills/do-work-board/tools/queue-kanban/` (package `main`) unless a package path is given. A `TestJavaScriptBehavior…` test runs the shipped client in Node, and a `TestBrowserBehavior…` test drives a real Chromium. Shell case numbers refer to the numbered comments in `_dev/tests/contracts/queue-kanban.sh`.

A **Known gap** line marks a rule the code does not meet yet, with the REQ that fixes it. None is open.

---

**Part 1. The Board page**

## Which column a card lands in

### Columns follow status, never the folder
- **Rule:** The board places each REQ by its normalized `status`. The folder it sits in (`queue/`, `working/`, `archive/`) does not decide the column. Status aliases are folded first: `complete`, `done`, `finished` and `closed` read as `completed`, and `canceled`, `abandoned`, `wont-do` and `wontfix` read as `cancelled`.
- **Reason:** The status field is the pipeline's real state. A REQ can sit in one folder while its status says something else, and the board must show the state the work loop acts on.
- **Proof:** `TestNormalizeStatus` (model_test.go), `TestSyntheticColumnBucketing` and `TestSyntheticLegacyCompleteNormalized` (board_synthetic_test.go), `TestLiveTreeColumnBucketingMatchesStatus` (board_live_test.go).

### Four columns, one place per status
- **Rule:** The board has four columns. `pending` goes to Pending. `claimed` goes to Claimed. `pending-answers`, `blocked`, `blocked-archive-collision`, `blocked-dependency-cycle` and `failed` go to Needs input · Blocked. `completed`, `completed-with-issues` and `cancelled` go to Recently done, but only while they resolved inside the chosen window.
- **Reason:** Needs input · Blocked is the inbox of things a person must act on. Recently done is recent history, not open work.
- **Proof:** `TestBucketColumns` and `TestStatusClassifiers` (model_test.go), `TestSyntheticColumnBucketing` (board_synthetic_test.go).

### One card per REQ id
- **Rule:** When two files carry the same REQ id, the board shows one card. The `queue/` copy wins over `working/`, and `working/` wins over `archive/`. The board raises a data warning that names both files.
- **Reason:** Two cards for one id would contradict each other. The active copy is the one the pipeline would act on.
- **Proof:** `TestDedupeTicketsByRequestId` (model_test.go).

### An unknown status stays visible
- **Rule:** A REQ whose status is not in the schema vocabulary goes to Needs input · Blocked. Its card shows the status with an `invalid` flag. The drawer shows the original text and a Fix row. The board raises a data warning.
- **Reason:** A typo in `status` must never make a REQ disappear from the board.
- **Proof:** `TestSyntheticUnrecognizedStatusFlagged` (board_synthetic_test.go).

### A REQ file outside the scanned folders gets a warning
- **Rule:** A REQ file outside `queue/`, `working/` and `archive/` gets no card. The board raises a data warning that names its path and says where to move it. Scan both flat and banded archives. Prune top-level runs and deliverables, hidden directories, and assets at any depth. REQ-shaped attachments there create neither cards nor stray or duplicate warnings.
- **Reason:** A misplaced REQ would otherwise be invisible with no hint why.
- **Proof:** `TestSyntheticStrayRequestFlagged` (board_synthetic_test.go). `TestEnumerateSkipsAssetsRequestFiles`, `TestSyntheticParsesBothArchiveShapes`.

## Pending: Ready, Waiting and Earmarked

### A dependency is met when its target is source-ready
- **Rule:** A `depends_on` target is met when its status is `completed` or `completed-with-issues`, or when it is `claimed` and carries a non-blank `commit:`. A `claimed` target with no commit is unmet. A `cancelled` target is unmet. An id that names no REQ in the tree is unmet and raises a data warning, unless `do-work/archive/retired.md` has a record for it, in which case it is met with no warning. When `retired.md` cannot be read, retired ids count as unmet and the board warns.
- **Reason:** The board must call a card ready exactly when the work loop would select it. A cancelled dependency never delivered the output its dependent needed.
- **Proof:** `TestPendingSplitsOnDependencyReadiness`, `TestCancelledDependencyNeverSatisfiesGating`, `TestCompletedWithIssuesSatisfiesGating`, `TestClaimedDependencyHoldingItsCommitSatisfiesGating`, `TestClaimedDependencyWithoutACommitBlocksGating`, `TestClaimedDependencyWithAWithdrawnCommitBlocksGating` and `TestDanglingDependencyWarnsAndBlocks` (dependency_test.go), `TestBuildBoardTreatsRetiredDependencyAsMetWithoutWarning` and `TestBuildBoardKeepsRetiredDependencyUnmetAndWarnsWhenRetiredFileUnreadable` (retired_readers_test.go).

### Pending splits into three groups
- **Rule:** Inside Pending, a REQ with any unmet dependency sits under Waiting. Otherwise a REQ with a non-empty `assigned_to` sits under Earmarked. Every other pending REQ sits under Ready. When Waiting and Earmarked are both empty, the column shows a flat list with no group headers.
- **Reason:** Ready promises that the run's default scan can take the REQ. The default scan skips an assigned REQ, so calling it Ready would be false. An earmarked REQ is not the operator's to act on, so it does not belong in Needs input · Blocked either.
- **Proof:** `TestPendingSplitsOnDependencyReadiness` (dependency_test.go), `TestAssignedPendingRequestIsEarmarkedNotReady` (model_test.go).

### A bare blocked REQ with unmet dependencies waits under Pending
- **Rule:** A REQ with exactly `status: blocked` and at least one unmet dependency shows under Pending → Waiting. It keeps its blocked status, its `blocked by` badge and its dependency chips. Once every dependency is met, it moves back to Needs input · Blocked. `pending-answers`, the two `blocked-*` holds, `failed` and unknown statuses stay in Needs input · Blocked whatever their dependencies.
- **Reason:** A blocked card that also waits on unfinished work is not something the operator can act on yet. Questions, repairs and failures are always operator work.
- **Proof:** `TestBlockedDependencyGateControlsColumnsAndInheritedCounts` and `TestOnlyBareBlockedStatusUsesDependencyGate` (model_test.go).

### Priority orders each Pending group
- **Rule:** Each Pending group (Ready, Waiting, Earmarked) is sorted on its own by `priority`: `now`, then `next`, then `later`. The sort is stable, so equal priorities keep their id order. A missing or invalid priority counts as `next`, and an invalid value raises a data warning. Only `now` and `later` show a badge. Priority never changes a card's status or group.
- **Reason:** Priority is the author's queue order inside a group. It must not override dependency readiness.
- **Proof:** `TestPendingGroupsSortByRequestPriority` and `TestParseRequestTicketPriorityContract` (model_test.go), `TestBrowserBehaviorPriorityOrderAndBadges` (priority_browser_probe_test.go).

## Recently done and its window

### The Recently done window is chosen in the browser
- **Rule:** The toolbar offers 24h, 48h and 7d, and 24h is the default. The browser counts the window back from the viewer's clock at render time, not from the time the board was generated. Only `completed`, `completed-with-issues` and `cancelled` REQs with a known resolution instant can appear. Cards run newest first. A done card says `done` or `cancelled` with its instant. Changing the window draws the columns and the open reading again.
- **Reason:** A tab left open must keep meaning "the last 24 hours". A failed or claimed REQ is not done work.
- **Proof:** `TestRecentlyDoneWindowDefaultsTo24h` (generate_test.go), `TestJavaScriptBehaviorRecentlyDoneWindowRefreshesVisibleLens` (javascript_behavior_c_test.go), `TestDatedButOldTicketIsNeitherAnomalyNorRecentlyDone` (completion_anomaly_test.go).

### A completion instant comes from the file, then from git
- **Rule:** The board dates a resolved REQ from `completed_at`. When that is missing or does not parse, it uses the commit date of the REQ's commit hash. It never uses the file's modification time. The drawer's Completed row names which source it used.
- **Reason:** File modification time changes on any edit, so it would invent a completion date.
- **Proof:** `TestResolveCompletionTimeFallbackChain` (model_test.go), `TestLiveTreeCompletionTimeConsistent` (board_live_test.go).

## Strips above the columns

### Notes strip
- **Rule:** Bullet lines of `do-work/notes.md` show as a collapsible Notes strip with a count, in file order. A leading `[YYYY-MM-DD]` becomes the note's date. Headings, prose lines and anything inside an HTML comment are skipped. Notes render as plain text, never as Markdown. The strip is hidden when there are no notes or no file. Notes get no column, no calendar entry and no drawer. The strip sits outside the page panels, so it shows on every page.
- **Reason:** Notes are short hints for the person reading the board, not tickets. Plain text means a pasted tag can never become markup.
- **Proof:** `TestParseQueueNoteLineShapes`, `TestLoadQueueNotesSkipsBoilerplateAndComments`, `TestLoadQueueNotesPreservesAppendOrder`, `TestLoadQueueNotesMissingFileIsNotAnError`, `TestBoardCarriesNotesIntoGeneratedData` and `TestNotesOmittedFromDataWhenAbsent` (notes_test.go).

### Completion anomalies strip
- **Rule:** A resolved REQ is a completion anomaly when its `completed_at` does not parse (even if git rescued the date), when its commit hash cannot be dated, when it has neither field, or when `completed_at` is earlier than `claimed_at`. Each anomaly shows in a strip above the columns with the reason and a card that carries an `anomaly` badge. The strip ignores the filters and the Recently done window, and it shows on every page. The board raises a data warning per anomaly.
- **Reason:** Broken completion bookkeeping is a data bug to fix. A filter or a window must never hide it.
- **Proof:** `TestCompletionAnomaliesFlaggedInBoardModel`, `TestUnparseableCompletedAtStillFlaggedWhenGitRescuesTheDate`, `TestNegativeClaimedToCompletedSpanFlagged`, `TestOrderedOrClaimlessSpansNotFlaggedByNegativeSpanCheck`, `TestCompletionAnomaliesInGeneratedPayload` and `TestCleanSyntheticTreeHasNoCompletionAnomalies` (completion_anomaly_test.go).

### Data warnings banner
- **Rule:** Every data warning the build raised (unknown values, dangling dependencies, duplicates, stray files, future stamps, anomalies) shows in one banner at the top of the board, with a count.
- **Reason:** The board never drops a bad value in silence. The banner is where the reader learns what to fix.
- **Proof:** none yet.

## Card badges and lines

### Schema fields show their value and flag bad ones
- **Rule:** A card shows its UR id and any present domain and route. An absent domain or route adds no badge, warning or filter option. A present unknown domain resolves to `general`, while a present unknown route keeps its uppercased value. Both flag the field as invalid and preserve the declared token in the tooltip and warning. When an alias was normalized, the tooltip shows the declared text. An `effort_estimate` chip shows only for `effort-mechanical` or an invalid value. An `impact` chip shows for any value except the default `impact-user-visible`, and for an invalid value. A sweep REQ shows `sweep N open of M`. A non-empty `assigned_to` shows an `assigned` badge with the value as written. None of these badges moves or sorts a card, except that `assigned_to` places a pending card under Earmarked.
- **Reason:** A typo must leave a visible mark on the card. Chips for default values would turn every card into noise.
- **Proof:** `TestDomainAndRouteProvenanceRenderAtFieldLevel`, `TestBuildGeneratedBoardDataCarriesDomainAndRouteProvenance` and `TestGenerateInlinesImpactAndEffortChipRenderPath` (generate_test.go), `TestUnrecognizedDomainFlagsAndWarns`, `TestUnrecognizedRouteFlagsAndWarns`, `TestUnrecognizedEffortEstimateFlagsAndWarns` and `TestEffortEstimateNeverAffectsColumnPlacement` (model_test.go). `TestParseRequestTicketPreservesAbsentDomain`, `TestParseRequestTicketPreservesAbsentRoute`, `TestUnrecognizedDomainFlagsAndWarns`, `TestUnrecognizedRouteFlagsAndWarns`.

### `blocked by` badge
- **Rule:** A card with `status: blocked` and a `blocked_by` value shows a `blocked by` badge with the condition. Its tooltip adds `blocked_at` and says how the hold clears: the run re-checks it when `blocked_check` is set, and otherwise a person clears it. The badge follows the card into Pending → Waiting. The blocked fields never decide the column.
- **Reason:** The reader must see what external condition holds the card without opening it.
- **Proof:** `TestParseRequestTicketReadsBlockedFields` (model_test.go), `TestGenerateEmitsBlockedFields` (generate_test.go), `TestBrowserBehaviorBlockedBadgeFitsItsCard` (blocked_badge_browser_probe_test.go).

### Dependency chips and the `unblocks` badge
- **Rule:** A card with `depends_on` shows a `needs` line with one chip per dependency, marked met or unmet, with the dependency's status in the tooltip. A card that is not yet resolved shows `unblocks N`, where N counts the REQs that depend on it and are not resolved yet.
- **Reason:** "Why is this waiting?" and "what does this release?" should be answerable from the card.
- **Proof:** `TestDependentsRecordTheReverseEdge` and `TestDependencyStateReachesGeneratedData` (dependency_test.go). The `unblocks` count and the chips themselves have no rendering test.

### `overlaps` badge
- **Rule:** A `pending` or `claimed` card shows `overlaps` with the ids of other `pending` or `claimed` REQs whose `write_set` could touch the same file. Two entries match when the text is identical, or when either one matches the other as a `path.Match` glob. `*` never crosses `/`, `**` is not recursive, a malformed pattern matches nothing except its identical twin, and a directory entry never matches a file inside it. A REQ with no `write_set` never overlaps. The badge never moves, blocks or schedules a card.
- **Reason:** It is a heads-up about declared file contention for a human. The merge, not this badge, proves two builders did not collide. Absence means unknown, and unknown must not look like a conflict.
- **Proof:** `TestAnnotateWriteSetOverlapPairsContendingRequests`, `TestAnnotateWriteSetOverlapMatchesGlobsInBothDirections`, `TestAnnotateWriteSetOverlapGlobStarNeverCrossesSlash`, `TestAnnotateWriteSetOverlapMalformedPatternMatchesNothing` and `TestWriteSetOverlapNeverAffectsColumnPlacement` (model_test.go), `TestGenerateInlinesWriteSetOverlapBadgeRenderPath` (generate_test.go).

### Future stamps are flagged, not trusted
- **Rule:** A lifecycle stamp more than 2 minutes later than the board's generation time marks the card with `⚠ future stamp` and raises a data warning naming the field. A stopwatch whose start is more than 2 minutes ahead of the viewer's clock shows `⚠ clock skew` instead of a frozen `0s`. Both tooltips name the two likely causes and the fix.
- **Reason:** Every elapsed time read from a future stamp is wrong. A clamped `0s` looks like a fresh claim and hides the bug.
- **Proof:** `TestFutureTimestampFieldsFlaggedInBoardModel` and `TestFutureTimestampWarningNamesFieldAndFix` (future_timestamp_test.go), `TestJavaScriptBehaviorFutureStampBadgeTooltipNamesBothCauses`, `TestJavaScriptBehaviorClockSkewTooltipNamesBothCauses` and `TestFutureStampCauseClauseMatchesTheShippedClient` (timestamp_test.go).

### State timer on open cards
- **Rule:** Every card that is not resolved shows how long it has been in its state, ticking every second. A claimed card counts from `claimed_at` (`claimed …`). A `blocked` or `blocked-*` card counts from `blocked_at` (`blocked …`). Other open cards count from `status_changed_at` (`updated …`). Without it, they count from the file's modification time when that is more than 5 minutes after `created_at` (`updated …`), and otherwise from `created_at` (`queued …`). File modification time never outranks `claimed_at` or `blocked_at`.
- **Reason:** The pipeline writes to a claimed file all through the claim, so file time would reset the stopwatch on every write.
- **Proof:** `TestStatusChangedAtAndFileMtimeParsedIntoModel` and `TestStatusChangedAtAndFileMtimeSurviveIntoPayload` (state_timer_source_test.go) pin the inputs. The verb choice has no test.

### `last activity` on claimed cards
- **Rule:** Only a claimed card shows `last activity`, with a ticking stopwatch and the phase it fell in. It is the newest of the REQ's lifecycle stamps and the commits credited to it under the rules in [Commit-to-REQ attribution](#commit-to-req-attribution). Events before `claimed_at` do not count.
- **Reason:** A number that keeps growing tells the reader nobody has touched the claim. Commits outside the REQ's own work must not reset it.
- **Proof:** `TestJavaScriptBehaviorClaimedCardShowsItsLastCorrelatedActivity` (javascript_behavior_b_test.go), `TestRequestActivityAttributesACommitThatTouchesTheRequestFileWithoutAPrefix`, `TestRequestActivityAttributesEveryPrefixTokenInASubject`, `TestRequestActivityCountsALiveWorktreeAgentBranchTip` and `TestServedActivityIgnoresABranchTipTheBranchDoesNotOwn` (activity_correlation_test.go).

### Wall time on done cards, and reversed stamps
- **Rule:** A done card for a `completed` or `completed-with-issues` REQ shows `wall time …` beside its done instant. Go measures the same raw span as [Durations](#a-sample-is-one-finished-reqs-span-from-its-first-work-stamp), from the earliest eligible work stamp to parsed `completed_at`. Missing either endpoint suppresses the span. A long span carries no pause mark. When `completed_at` is earlier than the start, the card shows `reversed stamps` instead of a number. A cancelled card shows no span. The done instant and wall time remain secondary to the title in both themes, with smaller, lighter type, contrast of at least 4.5:1 against the card and page backgrounds, and at most 75% of the title contrast.
- **Reason:** A rewritten claim stamp must not erase the phases before it. A negative duration cannot be true, and the `anomaly` badge already names the stamp to fix.
- **Proof:** `TestJavaScriptBehaviorDoneCardStatesItsImplementationSpan` (javascript_behavior_b_test.go), `TestImplementationSpanOpensAtTheEarliestLifecycleStamp` and `TestImplementationSpanMarksReversedStampsAndRefusesUnparseableOnes` (durations_test.go), `TestGeneratedRequestCarriesTheDoneCardImplementationSpan` (generate_test.go). `TestImplementationSpanAgreesWithTheDurationsAggregate`, `TestGeneratedRequestCarriesTheDoneCardImplementationSpan`, `TestBrowserBehaviorCompletionCompanionsKeepReadableContrast`.

### `testing` badge
- **Rule:** A card that carries a testing record shows `testing <status>`, with the tester's name in the tooltip.
- **Reason:** Testing state is visible on the main board without switching to the Testing page.
- **Proof:** none yet.

## Toolbar filters

### Text filter
- **Rule:** The text filter ignores case. It matches a REQ when its id, title or UR id contains the text. It also matches when the text is a whole ticket id (or a unique short `REQ-NNN` form of a compound id) that the REQ cites in its body or in `depends_on`, `related` or `addendum_to`. A card matched only by a citation shows a `cites <id>` badge. A UR group matches on its UR id, title or citations, and then all its cards stay visible (domain and status still apply). The citation index includes resolved IDs in code spans, fenced and indented code, fence info and authored link labels. It omits URL or path tokens, unknown IDs and ambiguous short IDs. The legacy `dependencies` key supplies citations only when `depends_on` is absent.
- **Reason:** A reader looking for an id should also find the tickets that point at it, and should see why a card matched.
- **Proof:** `TestBrowserBehaviorCitationSearchShowsReasonsAcrossViews` (generate_test.go), `TestGeneratedCitationIndexIncludesResolvedBodyAndFrontmatterReferences` (citations_test.go). `TestGeneratedCitationIndexIncludesResolvedBodyAndFrontmatterReferences`, `TestBrowserBehaviorFenceInfoAndPathReferencesAgreeAcrossSurfaces`.

### Domain and status selects
- **Rule:** The domain and status selects list only the normalized values present in the tree, sorted. A selection keeps cards whose value is exactly equal. A Clear button appears while any filter is set and resets them all.
- **Reason:** A select must not offer a value that matches nothing.
- **Proof:** none yet.

### Filtered columns say so
- **Rule:** While a filter hides cards, a column count reads `shown / total`. An empty column says `No matches` under a filter and `Nothing here` otherwise. Filters do not apply to the Notes strip or the Completion anomalies strip. Filters are not saved in the page link.
- **Reason:** A filtered column must never be mistaken for an empty one.
- **Proof:** none yet.

### Column Copy buttons
- **Rule:** Each column has a Copy button that copies the files of the cards it shows right now, in display order, after filters, Pending grouping and the window. It is disabled when the column shows no card.
- **Reason:** The visible column is what the reader chose, so it is what the clipboard gets.
- **Proof:** `TestBrowserBehaviorBoardColumnCopyAll` (clipboard_browser_probe_test.go).

## Lenses

### Readings of the board
- **Rule:** The Lens control offers Columns, By UR, URs only, Triage, Split pane and UR tracks. Columns is the four-column board and opens first. By UR groups every REQ under its user request, with each group's cards open. URs only is the same grouping with every group folded. Triage sorts the same cards by who has to act. Split pane shows them as a dense list with the details of one card beside it. UR tracks shows one track for each active UR with its cards in four stages. A change of a filter, the window or a testing record draws the open reading again, and the others when the reader opens them. The Lens and Recently done controls show only on the Board page.
- **Reason:** Columns answers "what state is the work in", By UR answers "how is each request going", URs only lets the reader scan many requests at once, Triage answers "what waits on me", Split pane lets the reader go through many cards without opening and closing a drawer, and UR tracks answers "where does each request stand, and which card waits for which".
- **Proof:** `TestGenerateOffersEveryBoardReading` (generate_test.go), `TestJavaScriptBehaviorSharedRedrawReachesEveryBoardReading` (triage_view_test.go), `TestJavaScriptBehaviorUserRequestsOnlyLensFoldsCardsUntilARowIsOpened` (javascript_behavior_a_test.go).

### UR groups come from each REQ's `user_request`
- **Rule:** A REQ belongs to the UR named in its own `user_request` field. Groups run in numeric UR order. When a REQ names a UR with no `input.md`, the board makes a group for it marked `no input.md`.
- **Reason:** The REQ's own field is the membership record. A missing `input.md` must not hide its REQs.
- **Proof:** `TestSyntheticUserRequestLinkage` (board_synthetic_test.go), `TestLiveTreeUserRequestLinkage` (board_live_test.go).

### Group headers fold their own cards
- **Rule:** The group header is a button that folds and unfolds that group's card grid. Several groups can be open at once. A separate Details button beside it opens the UR drawer. Fold state lives only in the page and resets on re-render or reload. Folding never changes the queue.
- **Reason:** A UR with dozens of cards is a wall. One control must not mean two things, so folding and opening details are separate buttons.
- **Proof:** `TestJavaScriptBehaviorByUserRequestLensFoldsAndRestoresItsCards` (javascript_behavior_d_test.go), `TestJavaScriptBehaviorUserRequestsOnlyLensFoldsCardsUntilARowIsOpened` (javascript_behavior_a_test.go).

### Active and All scopes
- **Rule:** In the By UR and URs only readings, Active (the default) shows a UR when it has a REQ that is not resolved, or a REQ that resolved inside the Recently done window. All shows every UR. A note counts the URs Active hid. An empty list says which of three reasons applies: filters matched nothing, Active hid everything (with the count of hidden matches when filters are set), or the tree has no URs.
- **Reason:** On a fully shipped queue, Active must still show the session's work. The reader can only act on the right reason for an empty list.
- **Proof:** `TestJavaScriptBehaviorByUserRequestLensCountsRecentlyDoneAsActive`, `TestJavaScriptBehaviorByUserRequestLensEmptyState` (javascript_behavior_b_test.go), `TestJavaScriptBehaviorByUserRequestLensUsesRecentWindowAtCaller` (javascript_behavior_c_test.go), `TestUserRequestActivityToggleDocumentsWidenedRule` (generate_test.go).

### Group count chip
- **Rule:** In By UR, the header chip shows `n of m shown` only while filters hide cards, and nothing otherwise. In URs only, the chip shows `m REQ`, or `n / m REQ` while filters hide cards.
- **Reason:** By UR states the whole-UR total in its progress strip, so a filter-dependent total beside it would read as a contradiction.
- **Proof:** none yet.

## The UR progress figures

### One rollup for the header and the drawer
- **Rule:** The By UR header shows a progress strip, and the UR drawer shows the same five figures as rows: Grouped REQs, Active, Remaining, Successful and Resolved. Both surfaces render the text of one shared function, so they cannot disagree. The URs only reading shows no strip.
- **Reason:** Two surfaces with their own counting rules would state different numbers for the same request.
- **Proof:** `TestJavaScriptBehaviorUserRequestSummaryAgreesOnBothSurfaces` (javascript_behavior_d_test.go), `TestBrowserBehaviorUserRequestProgressStripSurvivesEveryWidth` (user_request_progress_browser_probe_test.go).

### The figures ignore every filter
- **Rule:** The figures read the UR's complete membership across queue, working and archive. The text filter, the selects, the Recently done window and the Active/All scope never change a figure or its denominator. A member id the board has no record for stays in the denominator and counts as unmeasured and unknown.
- **Reason:** Progress is a fact about the whole request, not about what the reader is looking at.
- **Proof:** `TestJavaScriptBehaviorUserRequestProgressCountsWholeMembership` (javascript_behavior_d_test.go).

### Successful and Resolved
- **Rule:** Successful counts `completed` plus `completed-with-issues`. Resolved counts those plus `cancelled`. Each shows `count/total (percent%)`, with the percent rounded to the nearest whole number. A `failed` member counts toward neither. A UR with no members reads `unavailable`.
- **Reason:** A failed REQ still holds its UR open. Dividing by zero must not print a number.
- **Proof:** `TestJavaScriptBehaviorUserRequestProgressCountsWholeMembership` (javascript_behavior_d_test.go).

### Active time
- **Rule:** Active sums the wall-time spans Go accepted for finished members plus the live elapsed time of every member claimed now, and it ticks while the page is open. A span Go refused (a gap over 2h between two consecutive lifecycle stamps, or reversed stamps) is counted as `N excluded`. A member whose work ended with no usable span, including every cancellation and every failure, is counted as `N unmeasured`. A claim stamp ahead of the viewer's clock adds `⚠ clock skew`. With any qualifier the figure reads `at least …`, and with nothing to add it reads `not measured`. Finished spans use the same origin and exclusion verdict as Durations.
- **Reason:** Missing evidence is never counted as zero, and a known partial sum must not look complete.
- **Proof:** `TestJavaScriptBehaviorUserRequestProgressSumsAcceptedSpansAndLiveClaims` and `TestJavaScriptBehaviorSkewedClaimSummaryJoinsTheTickerAndRecovers` (javascript_behavior_d_test.go). `TestImplementationSpanAgreesWithTheDurationsAggregate`.

### Remaining time
- **Rule:** Remaining is a forecast marked with `~`. Each unresolved member adds its saved `estimate.p50_active_minutes`. Without one, it adds the Timeline's median for its effort class, but only while the Timeline calls that median confident. Otherwise the member is `N unknown`, and the figure reads `at least ~…`. A `failed` member is always unknown. A claimed member subtracts its elapsed time and stops at zero, and each member that stopped at zero is counted as `N over estimate`. A claimed member with a refused claim stamp is unknown. With no unresolved member the figure reads `none`, and with no known forecast it reads `unknown`.
- **Reason:** `~0 min` must never hide that every member has overrun its estimate. How much of an estimate is spent is exactly what a bad claim stamp hides.
- **Proof:** `TestJavaScriptBehaviorUserRequestProgressForecastsRemainingTime` (javascript_behavior_d_test.go), `TestGeneratedRequestCarriesTheNestedEstimateP50` (generate_test.go), `TestRequestTicketReadsNestedEstimateP50ActiveMinutes` (model_test.go).

### Live surfaces tick together
- **Rule:** One timer updates every live surface once per second with one shared instant: stopwatches, relative times, state timers and the UR figures of any UR with a live or clock-skewed claim. Stopwatches and relative times update first, so an error in the UR figures cannot freeze them.
- **Reason:** One tick must state one "now" everywhere. A frozen board looks like a queue full of fresh claims.
- **Proof:** `TestJavaScriptBehaviorTickRefreshesExistingSurfacesBeforeTheSummaryPass` and `TestJavaScriptBehaviorTickSurvivesAnIncompleteUserRequestPayload` (javascript_behavior_d_test.go), `TestGeneratedBoardTicksThroughTheSharedFanOut` (generate_test.go).

## The Triage reading

### Triage puts what waits on the user first
- **Rule:** Triage has three parts. Needs you holds every card of the Needs input · Blocked column. Active & up next holds Building now (the Claimed column), then Queued next with the Ready, Waiting and Earmarked groups of Pending. The last part is named after the chosen window, such as "Done in the last 24 hours", and holds the Recently done cards without their summary. The groups come from the same data as the four columns. A summary line shows the four counts, and a count reads `shown / total` when a filter hides cards.
- **Reason:** One open question can stop the work, so it must be the first thing the reader sees. Two readings of one board must never disagree about a card.
- **Proof:** `TestBrowserBehaviorTriageViewPutsWaitingWorkFirst` and `TestBrowserBehaviorTriageTextKeepsReadableContrast` (triage_view_test.go).

### A waiting card says what it waits for
- **Rule:** A `pending-answers` card shows its first open question, the recommended answer, how many questions are open, and `do-work clarify` with a Copy button. The board never writes an answer. Any other card in Needs you shows what blocks it or why it failed, and says so when the record gives no reason at all. In Needs you and in the queue alike, a card shows one line for each reason the record gives: what blocks it or why it failed, which requests it waits for, and for whom it is kept. A `claimed`, `completed`, `completed-with-issues` or `cancelled` card waits for nothing, so it shows no reason, also when its record still holds one from an earlier wait. On a `pending` card a left-over `blocked_by` is no reason, because the run takes the card. The question stands first on a `pending-answers` card. Split pane and UR tracks show the same lines. A question is an unticked checkbox under `## Open Questions`. A checkbox inside a code fence is not a question. The card summary is the first paragraph under `## What`, as plain text cut at a word end. A part the record lacks is left out.
- **Reason:** The reader can decide from the card, without opening the drawer. A card with two reasons stays where it is until both are solved, so one reason alone would mislead. An invented or half-read value would send the reader the wrong way.
- **Proof:** `TestRequestBriefSummaryIsTheFirstWhatParagraphAsPlainText`, `TestRequestBriefQuestionIsTheFirstOpenOne` and `TestRequestBriefLeavesMissingPartsOut` (request_brief_test.go), `TestBrowserBehaviorTriageViewPutsWaitingWorkFirst` (triage_view_test.go), `TestBrowserBehaviorOnlyWaitingCardsSayWhyTheyWait` (view_colours_test.go).

### A claimed card shows the step the work is in
- **Rule:** A claimed card shows four steps: Prepare, Build, Merge and Review. The recorded phase stamps decide which step is now, and a live timer counts from the stamp that opened it. An earlier step reads as done only when a stamp of its own says so, otherwise as not recorded. A card without any stamp shows no steps. There is no Test step, because no stamp records one.
- **Reason:** The reader wants to know where the work is, and a guessed step would look like a fact.
- **Proof:** `TestJavaScriptBehaviorTriageStepsComeFromTheRecord` (triage_view_test.go).

### The route filter belongs to Triage
- **Rule:** Triage offers All routes, A, B and C. The filter works together with the text, domain and status filters, changes no other reading, and Clear resets it. While it is set, a note counts the queued cards that have no route yet.
- **Reason:** A route is chosen when the work starts, so most queued cards have none. Without the note, an empty queue under a route filter looks like an error.
- **Proof:** `TestBrowserBehaviorTriageViewPutsWaitingWorkFirst` (triage_view_test.go).

### Triage marks the card that is open in the drawer
- **Rule:** While the drawer shows a REQ, its Triage card has a ring and is marked as the current one for a screen reader. Another record in the drawer moves the mark, and closing the drawer removes it. Columns, By UR and URs only have no such mark.
- **Reason:** The drawer stands beside the cards, so the reader needs to see which card it belongs to.
- **Proof:** `TestBrowserBehaviorTriageViewPutsWaitingWorkFirst` (triage_view_test.go).

## The Split pane reading

### Split pane shows a list and one card's details side by side
- **Rule:** Split pane has three parts: counts and two filter lists on the left, the list in the middle, the details on the right. The list has four groups: Needs input / Blocked, Building now, Queued next and Done in the chosen window. They come from the same data as the four columns. A line shows the id, title, UR, route as one to three bars, and time. A claimed card with an estimate shows the time as elapsed / estimate. A small tag names what the group does not say, such as `failed`, `waiting` or `earmarked`. Compact rows makes the lines lower. Each part scrolls by itself. On a narrow screen the parts stand one under the other, and nothing scrolls sideways.
- **Reason:** The reader can go through many cards quickly. Two readings of one board must never disagree about a card.
- **Proof:** `TestBrowserBehaviorSplitPaneKeepsListAndDetailsTogether` and `TestBrowserBehaviorSplitPaneTextKeepsReadableContrast` (split_pane_view_test.go).

### One card is always selected
- **Rule:** While the list has a line, one card is selected. A redraw, a filter or a change of the window keeps it for as long as it is visible. When it is hidden, the first visible card is selected. After a redraw the selected line is in view again, unless the reader had scrolled away from it with no record open. The list is one Tab stop: Up and Down move the selection, Home and End go to the first and last card, and Enter opens the full record. A redraw keeps the focus and the scroll place of the list.
- **Reason:** A filter, a change of the time window and a saved testing record all draw the list again. That must not move a reader who is working through it.
- **Proof:** `TestBrowserBehaviorSplitPaneKeepsListAndDetailsTogether` (split_pane_view_test.go).

### The drawer takes the place of the pane
- **Rule:** A click on a line fills the pane and does not open the drawer. Full record, or a link inside the pane, opens the drawer, and the pane is hidden while the drawer is open. Another selected line then changes the drawer and leaves the focus in the list. When the drawer shows a REQ that has a line, that line is the selected one, also when the record was opened in another lens, on another page or from a link. The selected line and lines around it stay in view beside the drawer, after a redraw, and after the record was changed or closed on another page. Where the drawer leaves 640px or less for the board, the counts and the two filter lists are hidden, and a line above the list says which status and UR it is narrowed to. Closing the drawer brings the pane back with the selected card. The status, UR, route, domain, dependencies, times and declared files in the pane come from the code that builds the drawer's rows.
- **Reason:** The same card never stands on the page twice, and the two places never say different things. The drawer takes 620px, so on a laptop the list needs all the room that is left.
- **Proof:** `TestBrowserBehaviorSplitPaneKeepsListAndDetailsTogether` and `TestBrowserBehaviorSplitPaneListStaysInStepWithTheDrawer` (split_pane_view_test.go).

### The pane shows only what the record has
- **Rule:** The pane shows the id, status, title, UR, summary, a command, the facts, the checklist and the declared files. A part without data is left out. A card that waits shows its question and each recorded reason, with the same lines as in Triage. The checklist holds the checkboxes of the record with their ticks as recorded, and how many are ticked. It leaves out Open Questions and the P-A-U section. The board cannot tick a box.
- **Reason:** An empty part looks like lost data. The P-A-U boxes are the builder's own notes, not progress on the request.
- **Proof:** `TestBrowserBehaviorSplitPaneKeepsListAndDetailsTogether` (split_pane_view_test.go).

### The command fits the state of the card
- **Rule:** The pane offers one command with a Copy button: `do-work clarify` for `pending-answers`, and for `blocked` without a recorded check; `do-work catch-up REQ-NNN` for `claimed`; `do-work run REQ-NNN` for a Ready card, and for an Earmarked card with the words "To take it over here". A Waiting card says what it waits for and offers no command. A blocked card with a recorded check, a failed card and a finished card offer none.
- **Reason:** `do-work run` with a REQ id does not wait for dependencies, so offering it on a Waiting card would start the work too early. A command that does not fit costs the reader a wrong run.
- **Proof:** `TestJavaScriptBehaviorSplitPaneCommandFitsTheCard` (split_pane_view_test.go).

### The status and UR lists narrow Split pane only
- **Rule:** A click on a status or a UR narrows the list, and both work together with the shared filters. The number beside an entry is the number of lines a click on it gives. The four tiles count the whole reading and read `shown / total` when a shared filter hides cards. Only URs with a card in one of the four groups are listed. All items brings everything back, Clear resets both lists too, and no other reading changes.
- **Reason:** The queue can have hundreds of URs, and only the ones with work now help the reader.
- **Proof:** `TestBrowserBehaviorSplitPaneKeepsListAndDetailsTogether` (split_pane_view_test.go).

## The UR tracks reading

### UR tracks shows one track for each active UR
- **Rule:** A UR has a track when it has a REQ that is not resolved, or a REQ that resolved inside the Recently done window. This is the Active scope of By UR. The header shows the id, the title, one line with the goal, how many cards wait on the user, a bar, and `done / total`. The goal is the first paragraph under `## Summary` of the UR's `input.md`, as plain text, and it is left out when the record has none. The figures are the Successful count and the total of By UR, a cancelled card is named beside them, and no filter changes them. A click on the header folds the track, and Details opens the UR in the drawer. A note counts the open cards that belong to no UR, because they have no track.
- **Reason:** The reader sees where a whole request stands and which part of it is stuck. Two readings of one board must never disagree about progress.
- **Proof:** `TestUserRequestGoalIsTheFirstSummaryParagraph` (request_brief_test.go), `TestBrowserBehaviorUserRequestTracksShowStagesAndLinks` and `TestJavaScriptBehaviorTrackWordsNameTheLinkAndTheCancelledCards` (ur_tracks_view_test.go).

### A track has four stages
- **Rule:** The stages are Queued, Building, Needs attention and Done. The first three hold the cards of Pending, Claimed and Needs input · Blocked, as the four columns do. Done holds every resolved card of the UR, not only the recent ones. A stage without a card shows a quiet dash. A stage stands at the same place in all tracks, and one with many cards puts them beside each other. The finished cards are folded behind their count and open in a row of their own under the stages. When a filter leaves only finished cards, they are open. On a narrow board the stages stand one under the other.
- **Reason:** A request can have twenty cards and more, and the finished ones must not push the open ones out of view.
- **Proof:** `TestBrowserBehaviorUserRequestTracksShowStagesAndLinks` and `TestBrowserBehaviorUserRequestTracksKeepReadableContrast` (ur_tracks_view_test.go).

### A track card names its links
- **Rule:** A card shows its id, route, title, a status the stage does not say, and each recorded reason that holds it. On a card that waits, `waits for` names the dependencies that are not met, and `depends on` names the ones that are. A `claimed`, `completed`, `completed-with-issues` or `cancelled` card waits for nothing, so `depends on` names them all. A dependency in another UR is named with that UR, also when its card is not on the page. Selecting a card marks the cards it depends on with `needed by REQ-NNN` and the cards that depend on it with `needs REQ-NNN`, in every track. A finished card with such a link shows while the others stay folded. Highlight dependencies makes all other cards paler, and asks for a card when none is selected.
- **Reason:** The links show what is worth finishing first. A colour alone does not say in which direction a link goes.
- **Proof:** `TestBrowserBehaviorUserRequestTracksShowStagesAndLinks` and `TestJavaScriptBehaviorTrackWordsNameTheLinkAndTheCancelledCards` (ur_tracks_view_test.go).

### A track card opens a detail line first
- **Rule:** A click on a card opens a detail line in its track, with the summary, the question or the reasons, the steps, the command and the links in both directions. It stays at the lower edge of the board while its track is on screen. Full record opens the drawer. A second click on the card, or Close detail, closes the line. One card is selected at a time. The card stays in view when the drawer opens or closes and after a redraw. A filter that hides the card hides the line, and both come back together.
- **Reason:** Most questions are answered without leaving the track, and the reader never loses the place.
- **Proof:** `TestBrowserBehaviorUserRequestTracksShowStagesAndLinks` (ur_tracks_view_test.go).

### With blockers only belongs to UR tracks
- **Rule:** With blockers only shows the URs that have a card in Needs attention. It works together with the shared filters, changes no other reading, and Clear resets it.
- **Reason:** It answers "which request is stuck" in one click.
- **Proof:** `TestBrowserBehaviorUserRequestTracksShowStagesAndLinks` (ur_tracks_view_test.go).

## The colours of Triage, Split pane and UR tracks

### The reader chooses the colours of these three lenses
- **Rule:** Triage, Split pane and UR tracks each show a Colours list with Like the board, Warm paper, Cool light and Dark blue. One choice counts for all three and changes them at once, without a reload. Like the board is the default and follows the light or dark setting of the computer. Each other set looks the same on every computer and paints its own ground, from under the strips to the edges of the board. The browser remembers the choice, and it is active when the lens first shows. An unknown stored value gives the default, and a browser that refuses storage loses only the memory. The board writes the choice to no project file. The list works on the live board and in a static snapshot.
- **Reason:** The three lenses come from three designs with their own colours, and the reader knows best what is easy on the eye. The default fits the rest of the board, day and night.
- **Proof:** `TestBrowserBehaviorViewColoursChangeOnlyTheNewViewsAndStay` and `TestJavaScriptBehaviorStoredViewColoursFallBackToTheDefault` (view_colours_test.go).

### A colour set changes nothing else
- **Rule:** The choice changes only these three lenses. Columns, By UR, URs only, the other pages, the top bar, the strips above the lens and the drawer keep the board's colours. In every set each group keeps its own colour, the words beside it stay, and text has a contrast of at least 4.5:1 on a light and on a dark computer.
- **Reason:** A status must not get another meaning with another set, and a reader who does not see colours needs the words.
- **Proof:** `TestBrowserBehaviorViewColoursChangeOnlyTheNewViewsAndStay` (view_colours_test.go). The contrast tests of the three lenses measure every set.

## Page and lens links

### Each page and lens has a link
- **Rule:** The links are `#board`, `#board/by-ur`, `#board/urs-only`, `#board/triage`, `#board/split-pane`, `#board/ur-tracks`, `#activity`, `#calendar`, `#timeline`, `#durations` and `#testing`. Opening the board with one of them shows that page. A click on a page or lens writes its fragment without adding a Back step. When the browser refuses that on a `file://` page, the board falls back to replacing the location. Editing the fragment by hand switches the page. An unknown fragment, such as `#board-main` or a heading id, is ignored. This works on a static snapshot too.
- **Reason:** The reader can share or bookmark the exact page, and Back still leaves the board.
- **Proof:** `TestJavaScriptBehaviorBoardFragmentOpensItsPageAtBoot`, `TestJavaScriptBehaviorUnknownBoardFragmentKeepsTheBoard`, `TestJavaScriptBehaviorBoardClickWritesItsFragment` and `TestJavaScriptBehaviorBoardHashChangeSwitchesKnownPagesOnly` (javascript_behavior_d_test.go), `TestBrowserBehaviorPageFragmentOpensAndFollowsThePage` (page_fragment_browser_probe_test.go).

### Project identity and page controls fit the viewport
- **Rule:** Project identity and generated time occupy one line, with the full timestamp available on hover. At narrow widths controls stack below identity. On wide screens a very long project name truncates to keep controls in view.
- **Reason:** The page controls stay usable across viewport widths and project names.
- **Proof:** `TestJavaScriptBehaviorTopBarIdentityIsOneLineWithAFullStampTooltip`, `TestBrowserBehaviorTopBarStaysInsideTheViewport`.

## The REQ drawer

### A docked panel, not a dialog
- **Rule:** Clicking a card, or a REQ or UR link, opens a panel docked beside the board. The board stays usable. Escape or the close button closes it, and focus returns to what opened it. The divider resizes the panel by drag or by arrow keys, a double-click resets it to the default width, and the browser remembers the width when storage allows.
- **Reason:** The reader moves between cards and the drawer often, so a modal would get in the way.
- **Proof:** none yet.

### Drawer rows
- **Rule:** The drawer shows the REQ's fields as labelled rows when present: Status (with the Fix row for an invalid status), Error and Error type, Domain, User request, Depends on (each with its status, met or unmet), Blocked by, Blocked since and Blocked check, Unblocks, Write set, Assigned to, Overlapping write sets, Route, Impact, Effort estimate, Sweep, Created, Claimed, Completed with its source, one row per observed pipeline phase, Largest gap between events, Completion anomaly with a Fix row, the testing rows, and Tree. Schema fields show the declared text and an `invalid` flag when needed. An absent `error_type` shows no row and never a made-up default. Phase rows follow pipeline order: claim, planning, dispatch, builder handback, integration, review, remediation, re-review, completion, release. Show only readable observed phases, with signed elapsed time since the preceding observed milestone. Claim and completion alone give no phase breakdown. Release can appear here even though it cannot open an implementation span.
- **Reason:** The drawer answers "why is this here?" without opening the file.
- **Proof:** `TestFailureDetailsRenderInTheDrawer` and `TestDomainAndRouteProvenanceRenderAtFieldLevel` (generate_test.go), `TestJavaScriptBehaviorDetailRendersOnlyObservedPhaseBreakdown` (javascript_behavior_a_test.go), `TestParseRequestTicketPreservesAbsentErrorType` (model_test.go). `TestPhaseBreakdownUsesObservedPipelineOrderAndKeepsCalibrationSpan`, `TestPhaseBreakdownOmitsSkippedMalformedAndHistoricalPhases`.

### Live timers in the drawer
- **Rule:** The Claimed row ticks as a stopwatch while the REQ is `claimed`. The Blocked since row ticks while the REQ is `blocked` or `blocked-*`. On any other status these rows show the plain instant.
- **Reason:** A leftover field from an old hold must not look like a running hold.
- **Proof:** none yet.

### Largest gap between events
- **Rule:** For a claimed or recently done REQ, the drawer shows the longest gap between two consecutive events (lifecycle stamps and credited commits) with the phase on each side, for example `1h 07m (dispatch → builder handback)`. Only events from `claimed_at` to the end of the work count. The open stretch from the last event to now does not count. The row has no threshold and no colour.
- **Reason:** A long wall span alone cannot say whether the REQ sat idle. The gap is evidence, not a guess.
- **Proof:** `TestJavaScriptBehaviorDetailStatesTheLargestIdleGap` (javascript_behavior_a_test.go), `TestRequestActivityLargestGapUnitesCommitsWithStamps` and `TestGeneratedPayloadCarriesTheLargestActivityGap` (activity_correlation_test.go).

### Ticket mentions in the body
- **Rule:** In the rendered body, ordinary REQ or UR mentions link to their drawers. An ID in an authored link label can supply the first prose title and a glossary entry while preserving the authored destination and creating no nested link. URL and mail autolinks supply no citations. The first prose mention of each id also shows its title, cut at about 60 characters on a word boundary, with the full title in the tooltip. A mention in a code span shows no title. A short `REQ-NNN` resolves to a compound card id only when exactly one card carries it. An id the board does not know is marked as not found, or as retired when `retired.md` has it, except inside a fenced block. A leading H1 that repeats the title is dropped. Under the body, a Referenced tickets list names every resolved id once, with its full title and its status.
- **Reason:** A body full of bare numbers is hard to read. A fenced block holds templates and examples, so an unknown id there is not a broken reference.
- **Proof:** `TestDrawerTicketMentionsCarryTitlesAndAGlossary` and `TestDrawerDropsOnlyAMatchingLeadingHeading` (generate_test.go), `TestBrowserBehaviorDrawerTicketTitlesAndGlossary` (browser_probe_test.go), `TestJavaScriptBehaviorTicketMentionTitlesAndGlossary` (javascript_behavior_c_test.go), `TestJavaScriptBehaviorDrawerHeadingDeduplication` (javascript_behavior_b_test.go), `TestJavaScriptBehaviorRetiredIDRendersWithoutMissingWarning` (retired_readers_test.go), `TestTicketMentionResolverNeverGuessesAnAmbiguousSegment` (citations_test.go). `TestBrowserBehaviorAuthoredTicketLinksPreserveDestinationsAndTwoPassDOM`.

### Links and file paths in the body
- **Rule:** Web links in the body open in a new tab. A repo file path inside a code span links to a read-only view when the live server runs and the file exists. It is marked missing when the file does not exist, and it stays plain text on a static snapshot. Checkbox questions render with Recommended and Also options on their own lines. Valid backtick and tilde fences preserve code. A backtick in a backtick opener’s info string leaves the line as prose, so the question options still render. Raw HTML is escaped.
- **Reason:** A body link must not navigate the board away. A static snapshot has no server to open a file.
- **Proof:** `TestRenderMarkdownQuestionOptionsKeepTheirOwnLines`, `TestRenderMarkdownInvalidBacktickInfoRemainsQuestionProse`, `TestRenderMarkdownLeavesValidCodeFencesVerbatim`, `TestRenderMarkdownEscapesRawHtml`.

## Copy

### Copy preserves the frontmatter fence and protected syntax
- **Rule:** Copy in the drawer puts the ticket file on the clipboard: its frontmatter fence exactly as on disk, then the body. The fence is never changed, so the paste saves back as a valid REQ or UR file. Copy preserves protected code and authored link syntax verbatim while applying the body annotations and appendix below.
- **Reason:** A user pastes the ticket into another tool or back into the repo, and it must still parse.
- **Proof:** `TestBuildGeneratedBoardMarkdownDataRoundTripsTheWholeFile`, `TestBuildGeneratedBoardMarkdownDataKeepsExactSources` and `TestGenerateSeparatesRawMarkdownForLazyCopy` (generate_test.go), `TestCollectDocumentTicketMentionsNeverTouchesTheFrontmatterFence` (citations_test.go), `TestParseRequestTicketCrlfFileRoundTripsByteExactly` (model_test.go). `TestJavaScriptBehaviorClipboardAnnotatesBodiesAndAppendsOneGlossary`.

### Copy adds titles and a Referenced requests list
- **Rule:** In the body only, the first prose mention of each resolved id gains ` (-> <short title>)`. Mentions inside fenced or indented code blocks, code spans and link text keep their exact bytes. One appendix headed `## Referenced requests (added by the board — not part of the file)` lists every cited id once with its title and status. It says `not found in this queue` for an unknown id, `retired…` for a retired one, and `added since this board was loaded — reload to see its title` when the page's snapshot lacks the title. Ids whose own files are already in the paste get no appendix line.
- **Reason:** A paste should not be a wall of bare numbers, but quoted text must stay as the author wrote it.
- **Proof:** `TestJavaScriptBehaviorClipboardAnnotatesBodiesAndAppendsOneGlossary` (javascript_behavior_a_test.go), `TestCollectDocumentTicketMentionsClassifiesEveryQuotedConstruct`, `TestCollectDocumentTicketMentionsLeavesLinkSyntaxAlone` and `TestJavaScriptBehaviorClipboardSurvivesATitleTheSnapshotDoesNotHaveYet` (citations_test.go), `TestJavaScriptBehaviorClipboardTitleSplicesPreserveMarkdownStructure` (javascript_behavior_c_test.go), `TestClipboardAnnotationWiresEveryCopyHandler` (generate_test.go).

### Copy falls back without inventing a fence
- **Rule:** When the board's source-text bundle is missing, Copy copies the drawer's rendered text under a `# <id>: <title>` heading. It never builds a frontmatter block from display state, and it adds no titles on this path.
- **Reason:** A rebuilt fence that looks original but holds guessed values is worse than a plain heading.
- **Proof:** `TestGenerateSeparatesRawMarkdownForLazyCopy` (generate_test.go).

### Copy feedback
- **Rule:** After a copy, the button shows `Copied ✓` or `Copy failed` for a short time. Opening another ticket resets the label.
- **Reason:** A stale `Copied ✓` would misreport what is on the clipboard.
- **Proof:** none yet.

## The UR drawer

### UR drawer content
- **Rule:** The UR drawer shows the five progress figures first, then a REQ ids row that lists every grouped REQ as a link with its title, then whether `input.md` is present, then the rendered `input.md` body. The REQ ids list starts open and is height-capped. Its label is a button that folds the list away. Folding hides only the ids and resets on the next open.
- **Reason:** A UR with dozens of members must not push the body out of the panel.
- **Proof:** `TestJavaScriptBehaviorUserRequestDrawerFoldsItsRequestIdList` and `TestJavaScriptBehaviorUserRequestSummaryAgreesOnBothSurfaces` (javascript_behavior_d_test.go).

### Copy all on a UR
- **Rule:** The UR drawer has a Copy all button, and only the UR drawer has it. It copies the UR's `input.md` file followed by every grouped REQ file, with fences and protected syntax preserved and body titles added, and one appendix that leaves out every id already in the paste. If any of those files cannot be found, the copy fails rather than copying part of the set.
- **Reason:** One click hands over the whole request. A partial set would look complete.
- **Proof:** `TestBrowserBehaviorUserRequestCopyAllIncludesGroupedRequests` (user_request_clipboard_browser_probe_test.go).

---

**Part 2. Activity, Calendar, Timeline and Durations**

## Shared by the history pages

### History pages say that retired requests are missing
- **Rule:** The Calendar, Durations and Timeline pages each state that retired requests are not shown, that the page covers only request files still in `do-work/`, and that `do-work/archive/retired.md` lists the retired ones.
- **Reason:** A reader must not take a missing old REQ as proof that it never existed.
- **Proof:** `TestTemplateStatesRetentionWindowInHistoryViews` (`retired_readers_test.go`).

### Filters apply to Activity, Calendar and Timeline, not to Durations
- **Rule:** The shared text, domain and status filters narrow the Activity, Calendar and Timeline pages. The Durations page always measures every sample.
- **Reason:** A timeline or a log filtered to one domain answers a plain question. A duration distribution filtered to one domain is a different statistic on the same axes.
- **Proof:** none yet.


### One tick per second moves every relative time
- **Rule:** One one-second ticker updates every relative time and stopwatch on the page, including the When column on the Activity page. It updates the existing time labels before the user-request summaries, so a failure in a summary cannot freeze the stopwatches.
- **Reason:** A page left open must keep showing true ages, and one ticker means every surface agrees on the same instant.
- **Proof:** `TestGeneratedBoardTicksThroughTheSharedFanOut` (`generate_test.go`), `TestJavaScriptBehaviorTickRefreshesExistingSurfacesBeforeTheSummaryPass` (`javascript_behavior_d_test.go`).


## Activity page

### One row per lifecycle stamp, newest first
- **Rule:** The Activity page lists one row per readable lifecycle stamp of every REQ, newest first. Each row names the REQ, its title, its current status, what happened in words, when, and the stamp field it came from. Status does not filter the list, so held, blocked, claimed, finished and failed REQs all appear. Long Activity lists scroll with the board on one vertical surface, with the table header kept in reach.
- **Reason:** It answers "what changed on the queue lately, and why", which no other page answers. Status-shaped pages hid a whole afternoon of claims and merges.
- **Proof:** `TestBuildActivityRowsEmitsOneRowPerLifecycleStamp`, `TestBuildActivityRowsOrdersByNewestStampAndNamesTheTransition` and `TestBuildActivityRowsOrdersOneTicketsStampsNewestFirst` (`activity_test.go`). `TestBrowserBehaviorActivityViewHasOneScrollSurface`.

### A row says only what its stamp proves
- **Rule:** A row's "what happened" text comes from the stamp field alone. `status_changed_at` reads "status changed", never "status changed to" the REQ's current status. A stamp that does not parse gives no row, and a REQ with no readable stamp gives no rows.
- **Reason:** A stamp records one past moment. The current status describes now, and joining them invents a transition. An invented date would read as real evidence.
- **Proof:** `TestActivityDoesNotLabelPendingRecoveryAsLaterCompletion` and `TestBuildActivityRowsSkipsTicketsWithNoParseableStamp` (`activity_test.go`).

### Rows at the same instant keep a fixed order
- **Rule:** Rows with the same instant sort by REQ id, higher id first, then by stamp field name.
- **Reason:** The order must not change when the tree walk returns files in a different order.
- **Proof:** `TestBuildActivityRowsBreaksStampTiesDeterministically` (`activity_test.go`).

### The window chips count back from the viewer's clock
- **Rule:** The Activity page has its own window chips, 6h, 24h (default), 48h and 7d, separate from the Board's Recently done window. The page ships every row and keeps those newer than the chip's span, measured back from the viewer's clock when the page draws, not from the generation time.
- **Reason:** "Recently done" and "recently touched" are different questions. A tab left open must keep meaning "the last N hours".
- **Proof:** `TestJavaScriptBehaviorActivityWindowChipsRenderInsideTheActivityView` (`javascript_behavior_c_test.go`), `TestBuildActivityRowsStraddlesTheWindowBoundary` (`activity_test.go`).

### The summary counts transitions and REQs, and says why it is empty
- **Rule:** The summary states the number of transitions, the number of distinct REQs, and the window. When filters hide rows, it adds the count before filters. An empty page says either that nothing moved in the window or that the filters hide every transition.
- **Reason:** One busy REQ can own many rows. "The queue is idle" and "a filter is on" must not look the same.
- **Proof:** `TestJavaScriptBehaviorActivitySummaryCountsTransitionsAndRequests` (`javascript_behavior_c_test.go`).

### Opening a REQ highlights all its rows
- **Rule:** The REQ cell is a button that opens the detail drawer. While a REQ drawer is open, every row of that REQ is highlighted, and closing or switching the drawer updates the highlight.
- **Reason:** The reader wants the whole sequence one REQ went through, and the open drawer is the only record of which REQ is selected.
- **Proof:** `TestJavaScriptBehaviorActivityRowClickSelectsEveryRowOfTheSameRequest` (`javascript_behavior_c_test.go`).

### Verify findings have their own compact strip
- **Rule:** Live and static boards show a compact verify strip independent of filters. Hide it on Activity or when both findings and skipped probes are empty. Suppress completion anomalies, duplicate IDs, stray REQ files and unrecognized statuses already shown elsewhere. Count findings and skipped probes separately. Default the outer disclosure to collapsed and remember its state locally. List each subject, grouping equal subjects, detail and remedy, and show “cleanup can fix” where applicable. Show each skipped reason as “not checked”.
- **Reason:** The page is a log of transitions, and the strip only pushes it down.
- **Proof:** `TestJavaScriptBehaviorActivityViewHidesTheVerifyFindingsStrip` (`javascript_behavior_c_test.go`). `TestGeneratedBoardDataCarriesVerifyFindingsWithoutTheOnesTheBoardAlreadyShows`, `TestJavaScriptBehaviorVerifyFindingsRenderAsTheSlimBand`, `TestJavaScriptBehaviorVerifyFindingsStripRemembersItsOpenState`, `TestJavaScriptBehaviorActivityViewHidesTheVerifyFindingsStrip`.

## Calendar page

### Every REQ has exactly one calendar entry
- **Rule:** Every parsed REQ appears once on the Calendar. Completed, completed-with-issues and cancelled REQs sit on the UTC day they resolved. A failed REQ sits on the day of its `completed_at`. A claimed REQ sits on the day of its `claimed_at`. Every other status, including an unrecognised one, sits in an "In the queue" band.
- **Reason:** The calendar is the whole queue, not only its finished half. A claim on an old day is a useful sign of stale work, and a new status must land somewhere visible.
- **Proof:** `TestLiveTreeCalendarCoversEveryRequest` (`board_live_test.go`), `TestSyntheticCountsAndCalendar` and `TestCalendarDatesClaimsAndFailuresFromTheirOwnStamps` (`board_synthetic_test.go`).

### A resolved REQ's day comes from its stamp, then git, never the file time
- **Rule:** A resolved REQ is dated by its `completed_at`. When that does not parse, the committer date of its recorded commit is used. File modification time is never used. A REQ that should have a day but has no usable instant goes to an "Undated" band, never to an invented date.
- **Reason:** A clone or checkout resets every file time to now, which would show old work as finished today.
- **Proof:** `TestResolveCompletionTimeFallbackChain` (`model_test.go`), `TestCalendarDatesClaimsAndFailuresFromTheirOwnStamps` (`board_synthetic_test.go`).

### The calendar reads newest first
- **Rule:** The calendar shows the "In the queue" band first, then dated days newest first, then the "Undated" band. Inside one day, claimed REQs come before finished ones, and each group runs newest first.
- **Reason:** "Not started yet" belongs above today, and open work reads before finished work.
- **Proof:** `TestSyntheticCountsAndCalendar` and `TestCalendarDayKeySentinelsMatchTheShippedClient` (`board_synthetic_test.go`).

### Day labels count by status, and the summary is the colour key
- **Rule:** Each day label counts its entries by status group (done, with issues, claimed, pending, needs answers, blocked, failed, cancelled, unrecognised), showing only groups that are not zero. The unfiltered summary uses the same coloured counts for the whole calendar and adds the number of distinct retired REQ work items from the displayed repository. Retired UR groups are excluded, and retired REQs have no daily cards. When there are no retired REQs or the retirement list is unreadable, the summary omits the retired count. An unreadable list still produces a board warning. Regenerating a static board or reloading a live board reads the updated count. A misspelt status counts as unrecognised, never as a real status.
- **Reason:** The summary accounts for retired work while the day labels describe the cards that are still present.
- **Proof:** `TestJavaScriptBehaviorCalendarDayBreakdownGroupsStatuses` (`javascript_behavior_c_test.go`), `TestJavaScriptBehaviorCalendarSummaryShowsRetiredRequestCount` and `TestJavaScriptBehaviorCalendarRetiredCountUpdatesAfterLiveBoardRefresh` (`retired_readers_test.go`).

### Filtered calendar shows a match count
- **Rule:** With a filter on, the summary reads "N of M REQs match the current filters", and a day whose entries are all filtered out disappears. Each chip opens the REQ drawer, its tooltip says "claimed" or "resolved" with the instant, and its accessible name speaks the status.
- **Reason:** The reader must know how much the filter hides, and colour alone carries no meaning for a screen reader.
- **Proof:** none yet.

## Timeline page

### One bar per REQ: the wait, then the work
- **Rule:** The Timeline has one row for each REQ with a readable `created_at`. The wait runs from `created_at` to `claimed_at`. The work runs from `claimed_at` to the end instant. A REQ never claimed has no work part. A REQ with no readable `created_at` has no row.
- **Reason:** The wait is measured nowhere else on the board, and on a queue with a backlog it is often the larger share of time.
- **Proof:** `TestTimelineAggregateProducesTheFourBarShapes` and `TestTimelineSkipsTicketsWithoutAParseableCreatedAt` (`timeline_test.go`).

### A span is open only while the REQ is still running
- **Rule:** A wait or work span runs to the now-line only when the REQ has not stopped. Completed, completed-with-issues, cancelled and failed count as stopped. A stopped REQ ends at its resolved completion instant, and a failed one at its `completed_at`. A missing stamp never makes a span open.
- **Reason:** Reading "open" from a missing stamp once drew 25 finished REQs as work in flight, one of them 24.8 days long.
- **Proof:** `TestTimelineOpenSpansMeanStillRunningNotAMissingStamp` and `TestTimelineRangeReachesNowWhileAnyBarIsOpen` (`timeline_test.go`).

### Broken bookkeeping draws a break, not a bar
- **Rule:** Spans are signed and never clamped. A reversed span, or a stopped REQ with no end instant, draws a break marker instead of a bar. The summary counts exactly the rows drawn as breaks, and a row's description names the broken stamps.
- **Reason:** Clamping to zero would hide the bookkeeping bug the reader needs to see, and the count must match what is drawn.
- **Proof:** `TestJavaScriptBehaviorTimelineSummaryCountsRowsDrawnAsBreaks` (`javascript_behavior_b_test.go`).

### Rows run newest first
- **Rule:** Rows are ordered by `created_at`, newest first. Rows created in the same second are ordered by REQ number, higher first, compared as numbers.
- **Reason:** The reader almost always asks about current work. A text compare would put REQ-999 above REQ-1000.
- **Proof:** `TestTimelineRowsAreNewestFirstWithAStableTiebreak` and `TestTimelineNewestFirstTiebreakIsNumeric` (`timeline_test.go`).

### Bar colour is status, shade is phase
- **Rule:** A bar's hue is the REQ's status, the same colours the cards use. Inside a bar, the wait, the work, the open part and the forecast part have different shades, and the forecast part is hatched. A row too narrow to split (under 7 pixels) draws one marker for the whole span. The key names every colour, shade and vertical rule. Standard cards and By UR cards use a neutral body, a 3px status rail and a tinted pill with the exact written status. Pending is amber, claimed blue, holds, failures and invalid statuses red, both successful states green, and cancelled gray with a struck title.
- **Reason:** A reader must tell measured time from forecast and status from phase, and two slivers in one pixel carry no information.
- **Proof:** `TestBrowserBehaviorTimelineBarsCarryTheirStatusColour` (`timeline_browser_probe_test.go`), `TestJavaScriptBehaviorTimelineNarrowRowsDrawOneMarker` (`javascript_behavior_a_test.go`). `TestGenerateInlinesSemanticStatusCardStyles`.

### Only rows drawn inside the window are listed
- **Rule:** The page lists only REQs that have something drawn inside the visible time window. The summary names the window, the open count, the instant open spans were measured against, the break count, and how many rows are outside the window. An empty window tells the reader to widen it, step, or press Fit all. Scroll Timeline with the board on one vertical surface, keeping the time axis in reach. While hidden it ignores board scrolling. On return or when the drawer opens or resizes, fit the bars and visible rows to the current measurable plot. Defer rendering in a zero-sized host.
- **Reason:** On a large archive, a one-day zoom otherwise showed hundreds of labels over empty space.
- **Proof:** `TestJavaScriptBehaviorTimelineRowsFollowTheWindow` (`javascript_behavior_c_test.go`), `TestBrowserBehaviorTimelineProseDescribesOnlyTheWindowOnScreen` (`timeline_browser_probe_test.go`). `TestBrowserBehaviorTimelineViewHasOneScrollSurface`, `TestBrowserBehaviorTimelineHiddenViewIgnoresBoardScroll`, `TestBrowserBehaviorTimelineHiddenViewRedrawsOnReturnAfterScrollClamp`, `TestBrowserBehaviorTimelineBarsSurviveTheDetailDrawerOpening`, `TestJavaScriptBehaviorTimelineRefusesToRenderAgainstAnUnmeasurableHost`.

### Listed rows are grouped by user request
- **Rule:** Listed rows are grouped under their user request in first-seen order, and "No UR recorded" comes last. A group header describes only its listed members. It shows elapsed time in the window (first overlapping claim to last overlapping completion, with an open claim ending at the board's now or the window end) and accepted work in the window (the in-window claim-to-completion overlap of samples the Durations rule keeps). It names exclusions and missing samples. Elapsed is "unavailable" with a reason when no member has a claim, no claim overlaps the window, or a stopped claimed member has no completion.
- **Reason:** A header must describe what is on screen, and a partial span that looks complete is worse than "unavailable".
- **Proof:** `TestJavaScriptBehaviorTimelineUserRequestGroupsUseOnlyListedMembers` (`javascript_behavior_a_test.go`), `TestBrowserBehaviorTimelineListsRowsBeneathUserRequestHeaders` (`timeline_browser_probe_test.go`).

### Period chips end at the latest recorded instant
- **Rule:** Last day, Last 7, 30 and 90 days end at now while now is inside the recorded range, otherwise at the latest recorded or forecast instant. All days shows the whole range. When the board is younger than the chip, the state reads "part of", and after a free zoom or drag it reads "custom span". The ‹ and › buttons step one screenful. Anchor trailing windows to meaningful instants before cosmetic padding. Disable partial steps at the bounds so enabled opposite steps undo each other. Gridlines and labels share UTC calendar-boundary ticks. Subday labels show the actual minute, date ticks fall at midnight, week and fortnight ticks land on Mondays, and labels stay distinct across years.
- **Reason:** On a drained queue, chips anchored on now would all land on the same empty window.
- **Proof:** `TestJavaScriptBehaviorTimelineTrailingWindowsEndAtNow` and `TestJavaScriptBehaviorTimelineWindowStepArrowsAreInversesAtTheBounds` (`javascript_behavior_b_test.go`), `TestJavaScriptBehaviorTimelineTrailingWindowsSurviveADrainedQueue` (`javascript_behavior_c_test.go`), `TestJavaScriptBehaviorTimelineTrailingWindowAnchorsBeforeDisplayPadding` (`javascript_behavior_a_test.go`). `TestJavaScriptBehaviorTimelineAxisLabelsNameTheirOwnInstant`, `TestJavaScriptBehaviorTimelineGridlinesShareTheAxisTicks`, `TestJavaScriptBehaviorTimelineWindowStepArrowsAreInversesAtTheBounds`.

### Typed dates set whole UTC days
- **Rule:** The From and to fields set the window to whole UTC days, both days included, and always show the window the chart is drawn at. Preserve in-progress input until commit. Clearing a field restores its plotted date, and a clamped edit displays the actual endpoint.
- **Reason:** Typing the same date in both fields must give that one day, not an empty window.
- **Proof:** `TestJavaScriptBehaviorTimelineTypedDatesMoveTheWindow` (`javascript_behavior_b_test.go`), `TestBrowserBehaviorTimelineRangeFieldsShowTheWindowTheChartIsDrawnAt` (`timeline_browser_probe_test.go`). `TestBrowserBehaviorTimelineRangeFieldsShowTheWindowTheChartIsDrawnAt`.

### Zoom, pan, Now and Fit all share one window
- **Rule:** Ctrl or ⌘ with the wheel zooms around the instant under the pointer. The + and − buttons and keys zoom around the window's centre. Zoom goes down to one hour. Drag and the arrow keys pan. A press becomes a pan only after the pointer moves 4 pixels, so a click still opens the row. Now shows the now-line and the forecast's queue-empty instant together. Fit all fits what the page draws, within the shared clamp: every row the filters match plus the forecast bars, with a small margin. All days shows the whole recorded range. Every control is clamped to the whole recorded range, never to the rows on screen. Now keeps useful context even on an empty or near-empty queue and moves the rebuilt row list to the first open work when present. Pointer release or cancellation ends a pan even outside the chart. Keyboard panning preserves focus.
- **Reason:** Pointer and keyboard must move the same window, and a narrowed row set must never trap the reader inside a zoom.
- **Proof:** `TestJavaScriptBehaviorTimelineZoomHoldsTheAnchorInstant` (`javascript_behavior_a_test.go`), `TestJavaScriptBehaviorTimelineKeyboardMovesTheSameWindowAsThePointer` and `TestJavaScriptBehaviorTimelineNowJumpLandsOnTheOpenWork` (`javascript_behavior_c_test.go`), `TestJavaScriptBehaviorTimelinePanThreshold` (`javascript_behavior_b_test.go`), `TestBrowserBehaviorTimelineNowAndFitAllLandSomewhereReadable` (`timeline_browser_probe_test.go`). `TestJavaScriptBehaviorTimelineNowJumpLandsOnTheOpenWork`, `TestBrowserBehaviorTimelineNowAndFitAllLandSomewhereReadable`, `TestBrowserBehaviorTimelinePointerAndKeyboardPathsStayAlive`.

### Rows are reachable from the keyboard and as a table
- **Rule:** The row list is one Tab stop. Up and Down move between REQs without stopping on group headers, and Enter or Space opens the REQ drawer. A collapsible table lists the same window's REQs with waited and worked times. Tab exits the row list.
- **Reason:** Every figure on the chart must be reachable without a pointer.
- **Proof:** `TestBrowserBehaviorTimelineRowListIsOneTabStop` (`timeline_browser_probe_test.go`), `TestJavaScriptBehaviorTimelineRowsActivateFromTheKeyboard` (`javascript_behavior_b_test.go`). `TestBrowserBehaviorTimelinePointerAndKeyboardPathsStayAlive`.

### No match turns the chart and its controls off
- **Rule:** When the filters match no row, the page says so, removes the forecast and disables every Timeline control. When no REQ has a readable `created_at`, it says there is nothing to place. If payload bounds cannot be used, derive bounds from the full matched extent including both ends and enforce the minimum span. With no readable extent, explain why and disable the controls.
- **Reason:** A control still wired to an old render would refill the page with REQs the filter excluded.
- **Proof:** `TestJavaScriptBehaviorTimelineNoMatchStateRetiresTheToolbar` (`javascript_behavior_a_test.go`), `TestJavaScriptBehaviorTimelineFallbackBoundsSpanTheWholeMatchedSet` (`javascript_behavior_c_test.go`). `TestJavaScriptBehaviorTimelineFallbackBoundsSpanTheWholeMatchedSet`.

### The Timeline measures against one frozen now
- **Rule:** Every open span, the now-line and the forecast use one instant: the board's generation time. The Timeline does not tick while the page is open. A reload of the live board gives a fresh instant, and a static snapshot stays at its generation time.
- **Reason:** One instant keeps the bars, the now-line and the forecast consistent with each other and with the "Generated … ago" header.
- **Proof:** `TestServeMtimeCacheRefreshesTimelineAgainstCurrentTime` (`serve_test.go`).

## Timeline forecast

### The forecast uses effort-class medians from recent kept work
- **Rule:** The forecast takes the most recent 60 completions that the Durations rule keeps and splits them by effort class (mechanical or substantive). A REQ with no effort class counts as substantive. Each pending REQ is forecast at its class median.
- **Reason:** The crudest honest model is the point. Recent pace beats a six-month-old pace.
- **Proof:** `TestTimelineProjectionChainsTheQueueSerially` (`timeline_test.go`).

### Thin history gives no forecast
- **Rule:** With fewer than 5 kept completions in the window, the page shows "No end estimate" and the reason, and schedules nothing. A class with fewer than 5 samples of its own uses the overall median, and the page says so.
- **Reason:** Below five samples a median is a coincidence.
- **Proof:** `TestTimelineProjectionDeclinesOnThinHistory` (`timeline_test.go`), `TestJavaScriptBehaviorTimelineForecastStatesItsAssumptions` (`javascript_behavior_a_test.go`).

### The forecast schedules pending work after in-flight claims
- **Rule:** Pending REQs run one at a time. The forecast uses the board’s unmet dependencies and treats every claimed REQ as placed. A readable retired dependency clears, while a missing or cancelled prerequisite remains unresolved. Dependents of an in-flight claim can be scheduled after it. Dependency-ready pending REQs are placed in REQ number order, compared as numbers. `priority` and `assigned_to` do not change the order or remove a REQ from the forecast. The chain starts at the latest projected in-flight finish: `claimed_at` plus the class median, or now plus the median when the claim stamp does not parse. The saved `estimate` p50 is not used.
- **Reason:** The queue-empty instant is the same under any order, because the REQs are added one after another. Number order is the simplest stable one. The owner chose it on 2026-12-07 over copying the work loop's selection, which ranks `priority` first and skips earmarked work.
- **Proof:** `TestTimelineProjectionStartsAfterWorkAlreadyInFlight`, `TestTimelineProjectionReservesTimeForUntimedClaimedWork`, `TestTimelineProjectionSchedulesDependentsOfClaimedWork` and `TestTimelineProjectionChainOrderIsNumericNotLexical` (`timeline_test.go`), `TestTimelineProjectionIgnoresTheSavedP50Estimate` (`generate_test.go`). `TestBuildBoardTreatsRetiredDependencyAsMetWithoutWarning`, `TestBuildBoardKeepsRetiredDependencyUnmetAndWarnsWhenRetiredFileUnreadable`, `TestTimelineProjectionSchedulesDependentsOfClaimedWork`, `TestTimelineProjectionReservesTimeForUntimedClaimedWork`.

### REQs the forecast cannot place are named with a reason
- **Rule:** The forecast lists every REQ it cannot schedule, with a plain reason: waiting on an answer, waiting on an external condition, id already archived, circular dependency chain, a status outside the schema, or a dependency that is itself unschedulable, missing or circular.
- **Reason:** Silently dropping these would make the queue-empty date describe only part of the queue.
- **Proof:** `TestTimelineProjectionExcludesREQsBlockedBehindAnUnschedulableOne` and `TestTimelineProjectionNamesARequestWhoseStatusIsOffVocabulary` (`timeline_test.go`).

### The forecast states its assumptions and its scope
- **Rule:** The forecast sentence gives the queue-empty instant, the count, the start, both medians with sample counts, and the assumptions: one REQ at a time, no parallel builders, a queue that stops growing, and idle-gap and reversed spans left out. When the rows on screen are a subset, it first says it covers the whole queue. On a subset, exclusion text avoids claiming every remaining REQ is listed. It mentions a visible now-line only when drawn.
- **Reason:** People screenshot and quote a forecast, so it must read correctly on its own.
- **Proof:** `TestJavaScriptBehaviorTimelineForecastStatesItsAssumptions` (`javascript_behavior_a_test.go`), `TestJavaScriptBehaviorTimelineForecastLabelsAFilteredView` (`javascript_behavior_c_test.go`). `TestJavaScriptBehaviorTimelineRowsFollowTheWindow`.

## Durations page

### A sample is one finished REQ's span from its first work stamp
- **Rule:** A completed or completed-with-issues REQ gives one sample when its `completed_at` parses and it has at least one readable work stamp. The span runs from the earliest work stamp to `completed_at`. `created_at`, `status_changed_at`, `blocked_at`, `testing_updated_at`, `release_at` and `completed_at` never open a span. The span is raw and signed. A REQ dated only by git has no span.
- **Reason:** Queue wait is not work, and a claim stamp rewritten after the work must not erase earlier phases. A git date measures when a commit landed, not how long the work took.
- **Proof:** `TestDurationAggregateAdmitsOnlyMeasurableCompletedRequests`, `TestImplementationSpanOpensAtTheEarliestLifecycleStamp`, `TestImplementationSpanOriginEligibilityCoversTheDeclaredSchema` and `TestImplementationSpanAgreesWithTheDurationsAggregate` (`durations_test.go`).

### A gap over two hours or a reversed span leaves the medians
- **Rule:** A sample is excluded from medians as "idle-gap" when the largest gap between consecutive stamps from `claimed_at` through `completed_at` (phase stamps included, `release_at` left out) is over 120 whole minutes, rounded down. It is excluded as "reversed" when the span is negative. A REQ with no phase stamps has one gap, its whole claim-to-completion span. The rule reads stamps only, so the drawer's commit-aware gap can be smaller.
- **Reason:** One idle stretch must not invent a five-hour day. The calibration log writes the same gap in whole minutes, and both readers must agree at the boundary.
- **Proof:** `TestImplementationSpanVerdictReadsTheLargestStampGap`, `TestDurationDayMedianAppliesTheReadTimeOutlierRule`, `TestDurationAggregateKeepsReversedSpansRawAndOutOfMedians` and `TestImplementationSpanMarksReversedStampsAndRefusesUnparseableOnes` (`durations_test.go`).

### Three panels share one real-time axis
- **Rule:** Panel A plots every sample raw, excluded ones included. Panel B plots each active day's median of kept samples and a trailing 7-active-day median. A day whose samples are all excluded has no median, not a zero. Panel C counts every measurable completion per day, including excluded samples. The x-axis is linear real time in UTC days, so idle days stay visible. Panel A places same-day marks deterministically within their UTC day. Its daily median and interquartile ribbon use only kept samples. Values above 60 minutes use the overflow lane. Negative values sit below zero in the critical colour regardless of the selected colour channel.
- **Reason:** A shows spread and outliers, B shows whether work is getting slower, C shows how often work runs. Squeezing out idle days would hide the cadence.
- **Proof:** `TestDurationDayWithOnlyExcludedSamplesHasNoMedian` and `TestDurationDaysAreChronologicalAndOnlyActiveDaysAppear` (`durations_test.go`), `TestJavaScriptBehaviorDurationsHeadlineRollingMedianAndCadenceTicks` (`javascript_behavior_a_test.go`), `TestBrowserBehaviorDurationsHeadlineAndRollingSeries` (`durations_browser_probe_test.go`). `TestJavaScriptBehaviorDurationsPanelASpreadAndDailyDistribution`, `TestDurationAggregateAdmitsOnlyMeasurableCompletedRequests`.

### The window ends at the midnight after the latest completion
- **Rule:** The window chips are Last 30 days (default), Last 90 days and All history. Each window ends at the UTC midnight after the latest completion, not at now, and the summary states it as end-exclusive. Changing the window redraws only the Durations page.
- **Reason:** All three panels must share one domain, and a quiet week must not empty the default view.
- **Proof:** `TestJavaScriptBehaviorDurationsWindowsProjectOneSharedRealTimeDomain` (`javascript_behavior_b_test.go`), `TestJavaScriptBehaviorDurationsWindowSelectionRefreshesOnlyDurations` (`javascript_behavior_a_test.go`), `TestGenerateOffersDurationsWindowControls` (`generate_test.go`).

### Headline figures describe the window, raw
- **Rule:** The headline shows the median and 90th percentile of the raw spans in the window, active days out of axis days, and REQs per active day. The summary states how many spans Panel B excludes and the rule's wording, which comes from the Go side.
- **Reason:** An excluded sample is still a measured fact. The rule has one definition, so the page never restates the threshold as a number.
- **Proof:** `TestJavaScriptBehaviorDurationsHeadlineRollingMedianAndCadenceTicks` (`javascript_behavior_a_test.go`), `TestGenerateDurationsHeadlineStatsUseASemanticDefinitionList` (`generate_test.go`).

### Panel A colours by route, user request or domain
- **Rule:** Panel A colours marks by Route (default), UR or Domain. Category colours are assigned in sorted order, and URs past the first twelve share "Other URs". A lane under Panel A brackets each user request's marks. A missing route, UR or domain uses an outlined mark when that channel is selected.
- **Reason:** The same payload must always give a category the same colour, and wrapping the palette would make two URs look like one.
- **Proof:** `TestJavaScriptBehaviorDurationsColourChannelsNameAndRecolourPanelA` (`javascript_behavior_c_test.go`), `TestJavaScriptBehaviorDurationsUserRequestLaneNamesEveryUserRequest` (`javascript_behavior_b_test.go`). `TestJavaScriptBehaviorDurationsColourChannelsNameAndRecolourPanelA`.

### Every long span is listed, and every value is reachable
- **Rule:** A list beside the chart names every span over 60 minutes in the window, longest first, with its UR, route and title. Panel A's marks are one Tab stop that the arrow keys move through, and a table lists every value. Activating a mark at its displayed position opens the correct REQ, including on dense days.
- **Reason:** Long spans are clipped in the chart, and nothing may need a pointer to read.
- **Proof:** `TestGenerateCarriesAdjacentCompleteDurationsLongestSpansList` (`generate_test.go`), `TestBrowserBehaviorDurationsMarksAreOneRovingTabStop` (`durations_browser_probe_test.go`). `TestBrowserBehaviorDurationsTrustedClickOpensJitteredMark`, `TestBrowserBehaviorDurationsDensePanelASpreadStaysBoundedAndInteractive`.

## Commit-to-REQ attribution

### A commit counts for a REQ by path or bracketed id only
- **Rule:** A commit is credited to a REQ when it touches that REQ's file in `do-work/queue/`, `do-work/working/` or `do-work/archive/`, or a run artifact named for it under `do-work/runs/`, or when its subject carries a bracketed `[REQ-NNN]`. Every bracketed token counts. An id without brackets is prose and counts for nothing. `request-commits` uses this same rule.
- **Reason:** Evidence must be commits the REQ's work owns, and two readers of one rule must never credit different commits.
- **Proof:** `TestRequestActivityAttributesACommitThatTouchesTheRequestFileWithoutAPrefix`, `TestRequestActivityAttributesEveryPrefixTokenInASubject` and `TestRequestPathPatternMatchesOnlyRequestFilesAndRunArtifacts` (`activity_correlation_test.go`), `TestRequestCommitsListsOnlyCommitsTheBoardCredits` (`request_commits_test.go`).

### A merge counts only by its own prefix
- **Rule:** A merge commit is credited only through its own `[REQ-NNN]` subject, because plain `--name-only` lists no paths for a merge. Commits inside a merged branch are not credited through the merge. The log is never narrowed with a path filter.
- **Reason:** The per-REQ branch contract requires the prefix, and the old merge-range walk once credited main's commits to a REQ. A `do-work/` path filter drops every merge.
- **Proof:** none yet. `TestRequestCommitsListsOnlyCommitsTheBoardCredits` pins only the `request-commits` query.

### A builder branch tip counts only when the branch owns it
- **Rule:** The tip of a live `worktree-agent-REQ-NNN-*` branch counts as that REQ's activity only when the tip is not reachable from the integration branch. When the integration branch cannot be resolved, no tip counts.
- **Reason:** A new builder branch points at the commit it was cut from, which is not evidence for its REQ.
- **Proof:** `TestRequestActivityCountsALiveWorktreeAgentBranchTip` and `TestServedActivityIgnoresABranchTipTheBranchDoesNotOwn` (`activity_correlation_test.go`).

### Activity unites stamps and commits inside the work window
- **Rule:** A REQ's activity is one time-sorted stream of its lifecycle stamps and credited commits. Only events from `claimed_at` to the later of `completed_at` and `release_at` count, or to now for a claimed REQ. Events more than two minutes after now are dropped. A stamp sorts before a commit at the same instant, and each event is labelled with the phase it falls in. When git cannot be read, the stamps alone are used.
- **Reason:** Queue wait before the claim is not idle work, a later sibling commit touching an archived file is not idle time inside this REQ, and only a broken clock produces future events.
- **Proof:** `TestRequestActivityLargestGapUnitesCommitsWithStamps` and `TestGeneratedPayloadCarriesTheLargestActivityGap` (`activity_correlation_test.go`).

### Only claimed and recently done REQs get activity
- **Rule:** Only claimed REQs and REQs inside the Recently done window get activity data. A claimed REQ gets its newest event, the event kind and its phase. Both get the largest gap between two consecutive events. Older archived REQs get neither.
- **Reason:** "Last activity" on a finished REQ answers nothing, and reading older history would mean walking git back to the oldest claim.
- **Proof:** `TestRequestActivityLargestGapUnitesCommitsWithStamps` and `TestGeneratedPayloadCarriesTheLargestActivityGap` (`activity_correlation_test.go`).
---

**Part 3. Live board, static board and the Testing view**

## Starting the live board

### Loopback is the default bind
- **Rule:** `serve` listens on `127.0.0.1:8090` when no port is given.
- **Reason:** The board data holds every rendered REQ and UR body. Nobody else on the network may read it unless the user asks for that.
- **Proof:** `TestResolveServeListenAddressBindsLoopbackByDefault`.

### How the listen address is chosen
- **Rule:** `--port` wins over the `QUEUE_KANBAN_PORT` variable, and the variable wins over the default. A bare port number from either source binds `127.0.0.1`. A value that contains a colon (`host:port` or `:port`) is used exactly as given.
- **Reason:** Exposure to the network is always an explicit choice. A plain port number can never open the board to the LAN by accident.
- **Proof:** `TestResolveServeListenAddressBindsLoopbackByDefault` and `TestResolveServeListenAddressEnvVarBarePortBindsLoopback`. The flag-over-variable order: none yet.

### Every non-loopback bind prints a warning
- **Rule:** When the bind can be reached from outside the machine (`:port`, `0.0.0.0`, `[::]`, a LAN address or any hostname other than `localhost`), `serve` prints a warning. The warning says REQ bodies are readable from the network and testing writes stay loopback-only. Loopback binds print no warning.
- **Reason:** The user must know that the board content is exposed.
- **Proof:** `TestDescribeListenExposureWarnsOnEveryNonLoopbackBind`.

### Bind first, then announce
- **Rule:** `serve` binds the port first. Only after a successful bind does it print the board URL. With `--open` it then opens the default browser at that URL. Without `--open` it never opens a browser. A failed bind prints no URL and opens nothing.
- **Reason:** A board URL printed for a server that never started is a false report.
- **Proof:** `TestBindServeListenerAndAnnounceSkipsOpenerOnBindFailure`, `TestBindServeListenerAndAnnounceOpensAfterSuccessWhenRequested` and `TestBindServeListenerAndAnnounceDefaultOffLeavesOpenerUntouched`.

### Ctrl-C stops the board and its previews
- **Rule:** On SIGINT or SIGTERM the board stops taking requests, then shuts down every HTML preview server it started. A closed board starts no new preview.
- **Reason:** A preview port that outlives the board would keep serving repository files with nobody watching it.
- **Proof:** `TestHtmlFolderPreviewShutdownClosesOrigins` (the preview half). The signal wiring: none yet.

### The run-kanban launcher replaces only its own board
- **Rule:** `just run-kanban` accepts a digits-only port. If an earlier `queue-kanban` process listens on that port, the launcher stops it and waits for the port to free. If any other program listens there, the launcher refuses and kills nothing. If a listener is still there after the wait, it refuses to start. Then it builds and runs `serve --open`.
- **Reason:** A second run must replace the first board instead of failing with "address already in use". It must never kill a program it does not own.
- **Proof:** `_dev/tests/contracts/queue-kanban.sh` (the run-kanban restart, foreign-listener and stuck-listener checks).

## What the live board answers

### A fixed set of routes
- **Rule:** The live board answers `/`, `/board-data.js`, `/board-markdown.js`, `/file`, `/api/testing/profile` and `/api/testing/status`. Every other path returns 404. The read routes accept only GET and HEAD.
- **Reason:** A small, known surface is easy to guard and to review.
- **Proof:** `TestServeHandlerRootReturnsBoardHtml` and `TestServeLazyMarkdownEndpointReturnsExactSources`. The 404 and method rules: none yet.

### The request Host must match the listener
- **Rule:** Before any route runs, the board checks the request's Host against the address it actually bound, including the real port. On a loopback bind it also accepts loopback names such as `localhost` and `[::1]`. On a wildcard bind it accepts only the numeric address the connection arrived on. A malformed Host gets 400, and any other Host gets 403. The check never does a DNS lookup.
- **Reason:** A hostile web page can point its own domain name at the local machine and reach the board through the browser. The Host check stops that before any read or write.
- **Proof:** `TestProductionLiveBoardRejectsUnacceptedHostBeforeEveryRoute`, `TestLiveBoardAuthorityPolicy` and `TestProductionServeFileEndpointUsesListenerAuthority`.

### Security headers on every response
- **Rule:** Every board response carries a Content-Security-Policy that blocks framing, `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY` and `Referrer-Policy: no-referrer`. Board pages and data are sent with `Cache-Control: no-cache`.
- **Reason:** Defence in depth for a page that renders repository text, and a reload must always fetch fresh data.
- **Proof:** none yet.

## Fresh data on every reload

### Reload to see new state
- **Rule:** Each request for `/board-data.js` reads the `do-work/` tree again. The board never pushes updates to an open tab. The user reloads the page to see new state.
- **Reason:** The Markdown files are the only source of truth, and a reload is a simple, predictable way to refresh.
- **Proof:** `TestServeMtimeCacheInvalidatesOnStatusChange`.

### The parse cache follows the tree's files
- **Rule:** The board reuses its last parse only while the same set of input files exists with the same modification times. The inputs are REQ files (stray ones included), UR `input.md` files, `do-work/notes.md`, `do-work/testers.md` and `do-work/archive/retired.md`. Adding, removing or changing any of them forces a full rebuild. An unreadable `retired.md` forces a rebuild every time. When a listed REQ or UR input disappears during reading, re-list and reparse the whole tree once and use that second result even if another file disappears. Other read errors skip that file without retry.
- **Reason:** Parsing is the expensive part. Any input that the board shows must also invalidate the cache, or the board shows stale content.
- **Proof:** `TestServeMtimeCacheInvalidatesOnStatusChange`, `TestServeFingerprintTracksStrayRequestFiles`, `TestServeFingerprintTracksNotesFile` and `TestGeneratedBoardDataCarriesRetiredNumbers` (its `live_cache` subtest). `TestBuildBoardRecoversRequestMovedDuringRead`, `TestBuildBoardRecoversUserRequestArchivedDuringRead`, `TestBuildBoardSkipsNonMissingReadErrorsWithoutRetry`, `TestBuildBoardStopsAfterOneMissingFileRetry`.

### Time-based fields are rebuilt on every response
- **Rule:** When the parse is reused, each response still rebuilds every field that depends on the current time or on git from one fresh instant: the generated-at time, the Timeline, Recently done membership, the future-stamp flags and warnings, the verify findings, the per-request activity and the disk-space reading. Only parsing and Markdown rendering are cached.
- **Reason:** A completion can leave the Recently done window, a claim can cross a threshold, or a commit can land while no `do-work/` file changes. A cache keyed on files cannot see that.
- **Proof:** `TestServeMtimeCacheRefreshesTimelineAgainstCurrentTime`, `TestServeCacheHitRebuildsRecentlyDoneAndFutureStampFlags`, `TestServeReadsRequestActivityOnEveryResponse` and `TestServedResponseListsWorktreesAndBranchesOnce`.
## One client for live and static

### Live and static run the same embedded client
- **Rule:** `serve` and `generate` build the page from the same `web/` files embedded in the binary. Both pages carry the same assembled client as one inline classic script, and both produce the same columns, requests and warnings for the same tree. Editing `web/` changes nothing until the tool is rebuilt.
- **Reason:** One client means the shared snapshot and the live board cannot drift apart.
- **Proof:** `TestStaticAndLivePagesUseIdenticalAssembledClient`, `TestStaticAndLivePriorityPayloadsAgree` and `TestStaticAndLiveCitationDataShareOneAnalysisAndRefreshTogether`.

### One manifest sets the script order
- **Rule:** The ordered fragment list in `generate.go` alone decides the order of the client's script fragments. Every authored `web/*.js` file is embedded. Assembly fails when the shell has other than one placeholder, when a fragment is listed twice, or when a fragment does not end with exactly one line feed.
- **Reason:** Later fragments call functions from earlier ones. A silent order change or a broken join would ship a broken page.
- **Proof:** `TestBoardJavaScriptAssemblyStructure`, `TestEmbeddedAuthoredJavaScriptInventory` and `TestBoardJavaScriptAssemblerRejectsInvalidStructure`.

### Only the live payload offers server features
- **Rule:** The live board marks its payload with `liveTestingApi` and `liveFileApi`. A static snapshot never carries either mark. The page enables Testing actions and repository file links only when the mark is present.
- **Reason:** A static snapshot has no server behind it. A button or link that needs one would only fail.
- **Proof:** `TestGenerateStaticBoardDataOmitsLiveTestingApi`, `TestCollectRepoFileMentionsClassifiesExistence`, `TestTestingApiProfileAndStatusHappyPath` and `TestServeFileEndpointServesRepoFileReadOnly`.

## Static output

### Three files in the output folder
- **Rule:** `generate --out DIR` writes exactly `index.html`, `board-data.js` and `board-markdown.js`. `index.html` loads `board-data.js` at start. `board-markdown.js` holds the raw REQ and UR Markdown and loads only on the first Copy. Without `--out` the command exits with code 2.
- **Reason:** Keeping the data out of `index.html` keeps the page small, and the raw Markdown is needed only for Copy.
- **Proof:** `TestGenerateFirstPublicationAndSuccessfulReplacement` and `TestGenerateSeparatesRawMarkdownForLazyCopy`. The exit code: none yet.

### The snapshot works from disk with no network
- **Rule:** The static board opens from `file://` and renders with zero network requests. The page has no external script, style or link reference. `index.html` stays under 1 MiB.
- **Reason:** A manager must be able to open a shared snapshot anywhere, offline.
- **Proof:** `TestGenerateWritesSelfContainedIndex`, `TestGenerateIndexHtmlUnderSizeBudget` and `TestBrowserBehaviorPageFragmentOpensAndFollowsThePage`.

### Replacing a snapshot is safe
- **Rule:** Before it changes anything, `generate` refuses when any of its three target names exists as something other than a regular file. It stages the new files privately, then swaps them in. If a swap fails, it puts every target back to its old bytes. Other files in the folder stay untouched, and no staging leftovers remain.
- **Reason:** A failed run must not leave a half-new, half-old board, and must never write through a symlink.
- **Proof:** `TestGenerateRefusesNonRegularOutputTargetsWithoutMutation`, `TestGeneratePublicationFailureRestoresThePreviousBundle` and `TestGenerateFirstPublicationAndSuccessfulReplacement`.

### A snapshot hides this machine's paths
- **Rule:** Text that the page shows from verify findings, skipped probes and the disk-space line uses repo-relative paths. Any other absolute path is replaced. Relative paths stay unchanged.
- **Reason:** A snapshot is shareable, and an absolute path tells others about this machine's layout.
- **Proof:** `TestGeneratedVerifyPayloadCarriesNoAbsolutePaths`, `TestGeneratedVerifyPayloadReducesTheDiskSpaceSkipReason` and `TestReduceAbsolutePathsLeavesRelativePathsIntact`.


## Repository file view

### `/file` shows one repository file, read-only
- **Rule:** `GET /file?path=<repo-relative path>` returns that file's bytes. It answers loopback peers only (403 otherwise). An empty path, an absolute path, a `..` escape or a symlink that leads outside the repository gets 400. A missing file or a non-file gets 404. A file over 2 MiB gets 413.
- **Reason:** Drawer path mentions become real links. A LAN-exposed board must not become a reader for the whole repository.
- **Proof:** `TestServeFileEndpointServesRepoFileReadOnly`, `TestServeFileEndpointRejectsEscapesAndMissing` and `TestServeFileEndpointIsLoopbackOnly`. The 2 MiB cap: none yet.

### Only real PNGs render, the rest is plain text
- **Rule:** `/file` serves a file as `image/png` only when its bytes are a PNG. Every other file, including SVG and files with a misleading extension, is served as `text/plain`.
- **Reason:** Repository content must stay inert on the board's own origin, where the Testing write API lives.
- **Proof:** `TestServeFileEndpointRendersPng`.

### HTML files open on their own origin
- **Rule:** For a `.html` or `.htm` file, `/file` answers with a 307 redirect to a preview server. It never serves the HTML on the board origin.
- **Reason:** Active HTML running on the board origin could call the Testing write API. Treating HTML as another content-type exception was rejected for that reason.
- **Proof:** `TestServeFileEndpointRedirectsHtmlToFolderPreview`.

### A static snapshot links no repository files
- **Rule:** In a static snapshot, a path mention that exists stays plain text, and a missing path is still marked as missing.
- **Reason:** There is no server to open the file from a snapshot.
- **Proof:** `TestCollectRepoFileMentionsClassifiesExistence` (the payload side). The rendering: none yet.

## HTML folder previews

### One preview origin per folder
- **Rule:** The board starts one loopback preview server for each real folder that holds a linked HTML file, on a random port, the first time it is needed. HTML files in the same folder share that origin. Different folders get different origins, and none shares the board's origin. Preview URLs are not stable between runs.
- **Reason:** A folder origin lets the page's own relative and root-relative assets, scripts, fetches and storage work. One server per file was rejected because it breaks shared storage and wastes ports.
- **Proof:** `TestHtmlFolderPreviewServesAuthoredFolder` and `TestServeFileEndpointRedirectsHtmlToFolderPreview`.

### The folder is the whole web root
- **Rule:** The preview serves the folder's files with their normal content types. It blocks framing, sets `Cross-Origin-Opener-Policy: same-origin` and grants no CORS. It sets no policy that blocks the page's scripts or outside resources.
- **Reason:** The page must work as its author wrote it, while it stays cut off from the board.
- **Proof:** `TestHtmlFolderPreviewServesAuthoredFolder`.

### Previews are read-only and stay inside the folder
- **Rule:** A preview accepts only GET and HEAD, from loopback peers only. A folder path opens only its `index.html` and never lists files. A `..` escape or a symlink leading outside the folder gets 400. Each preview server also applies the same Host check as the board.
- **Reason:** The preview must expose that one folder and nothing above it.
- **Proof:** `TestHtmlFolderPreviewGuards`. The Host check on the preview server: none yet.

## Testing view: what it shows

### Which REQs appear and where
- **Rule:** The Testing view has four columns: Ready to test, In testing, Returned with feedback, Tested. A REQ appears when its status is `completed` or `completed-with-issues`, or when it carries any testing record, even an unrecognized one. Placement follows `testing_status`. No value, or an unrecognized value, means Ready to test.
- **Reason:** Only finished work is testable. A testing record must never disappear, for example when returned work goes back to the queue for a fix.
- **Proof:** none yet.

### Newest first
- **Rule:** Each Testing column sorts by the last testing update, or by the completion time when there is no testing update. Cards with neither sink to the bottom. Equal times sort by REQ number, highest first.
- **Reason:** With hundreds of finished REQs, the tester looks for the ones just done.
- **Proof:** none yet.

### A date filter for the Testing view only
- **Rule:** The Testing view has its own date filter: any date, last 24 hours, last 7 days, last 30 days, or older than 30 days. It measures the same instant the sort uses, against the browser's clock. Cards with no known instant show only under any date. The filter is hidden on other views and never affects them. A Testing column emptied by filters says "No matches".
- **Reason:** A Testing-only filter must not blank the Board's columns, and an empty column must say whether a filter caused it.
- **Proof:** `TestJavaScriptBehaviorTestingDoneWindowIsViewSpecific`.

### What a Testing card shows
- **Rule:** A Testing card wraps the normal REQ card, which still opens the drawer. Below it the card shows the tester, the last testing update and, for an unrecognized `testing_status`, an "invalid testing_status" chip. A returned card also shows the feedback text.
- **Reason:** The tester sees who did what, and when, without opening the file.
- **Proof:** none yet.

### Off-vocabulary testing_status
- **Rule:** The board maps known spellings to the canonical values: `in_testing`, `in testing`, `testing` and `selected for testing` become `in-testing`, and `returned with feedback` variants become `returned`. Case and outer spaces are ignored. Any other value shows as not tested with an invalid flag, and the board adds a data warning that names the REQ and the value.
- **Reason:** A bad value must never be dropped silently or guessed into another state.
- **Proof:** `TestNormalizeTestingStatusAliases`, `TestUnrecognizedTestingStatusFlagsAndWarns` and `TestParseRequestTicketReadsTestingPlaceholders`.

### The disk-space line
- **Rule:** The Testing toolbar always shows the repo root's free space, for example `disk: 61.3 GiB free of 177.5 GiB`. It is neutral at 10 GiB free or more, warning below 10 GiB and critical below 3 GiB. A static snapshot adds `(at generation)`. When the platform cannot measure, the line shows the reason at the neutral level. With no reading at all it says `disk: not measured`. The live figure is from the last page load.
- **Reason:** Long runs can fill a disk in hours, and the Testing page is where the operator already looks. Unmeasured must never read as healthy, and it is not an alarm either.
- **Proof:** `TestJavaScriptBehaviorTestingDiskSpaceLineReadsEveryCase`, `TestDiskSpaceLevelMatchesTheFindingThresholds`, `TestDiskSpaceProbeThresholdBoundariesAreStrict`, `TestDiskSpaceProbeKeepsTheHealthyRepoRootReading`, `TestDiskSpaceProbeKeepsTheRepoRootSkipReason` and `TestDiskSpaceProbeUnsupportedPlatformIsSkippedNotClean`.

### The static Testing view is read-only
- **Rule:** In a static snapshot the Testing view shows no action buttons, disables "add tester", and shows a note that actions need the live board.
- **Reason:** There is no server to receive the writes.
- **Proof:** `TestGenerateStaticBoardDataOmitsLiveTestingApi` (the payload signal). The rendering: none yet.

## Testing view: actions

### Tester profiles
- **Rule:** The tester picks a profile in the toolbar, and the browser remembers the choice. Adding a profile appends one `- Name` line to `do-work/testers.md`. The board creates that file, with a short header, on first use. A name that already exists, in any letter case, is not added again. Names are trimmed, must not be empty, must be at most 80 characters long (letters, not bytes) and must hold no control characters. The board reads `-`, `*` and `+` bullets in file order.
- **Reason:** Profiles are plain, hand-editable Markdown, and duplicates would split one tester's history.
- **Proof:** `TestTestingProfilesStoreRoundTrip`, `TestTestingApiProfileAndStatusHappyPath` and `TestTestingApiCountsLimitsInCharacters`.

### Card actions per column
- **Rule:** Ready to test offers Start testing. In testing offers Mark tested, Return with feedback and Clear. Returned offers Restart testing and Clear. Tested offers Re-test and Clear. Every action except Clear needs a selected tester, and the server refuses a non-clear change without one.
- **Reason:** Each record names who tested. Clear only removes, so it needs no name.
- **Proof:** `TestTestingApiValidation` (the server refuses a missing tester). The buttons: none yet.

### What each transition writes
- **Rule:** `in-testing`, `tested` and `returned` set `testing_status`, `tested_by` and `testing_updated_at` (the server's UTC time). `returned` needs non-empty feedback of at most 10000 characters and writes it as `testing_feedback`. The other two remove any old feedback. `clear` removes all four fields. The tester name and the feedback are written as one-line escaped double-quoted strings, with newlines kept as `\n`.
- **Reason:** Feedback belongs only to a returned record, and user text must never break the frontmatter.
- **Proof:** `TestTestingApiProfileAndStatusHappyPath`, `TestTestingApiValidation`, `TestTestingApiCountsLimitsInCharacters` and `TestUpsertFrontmatterFieldsSurgicalEdit`.

### Only finished work enters testing
- **Rule:** A non-clear change is refused with 409 unless the REQ is `completed` or `completed-with-issues`, or already carries a testing record. `clear` is allowed on any REQ.
- **Reason:** A stale tab or a direct API call must not stamp testing state on work that is not built yet. A returned REQ that was requeued may restart testing.
- **Proof:** `TestTestingApiRejectsUnfinishedReq`.

### The REQ is found from a fresh parse
- **Rule:** The server finds the REQ file by id in a fresh parse of the tree. The browser never sends a file path. An unknown id gets 404 with a hint to reload.
- **Reason:** A stale tab or a mistyped id must never write to an unexpected file.
- **Proof:** `TestTestingApiValidation`.

### The page updates without a reload
- **Rule:** After the server confirms a change, the page applies it to its own data and redraws the Testing view, the Board's testing badge and the open reading of the Board. The page does not reload, so the view and filters stay. On failure the page shows the error for a few seconds and keeps the feedback the tester typed.
- **Reason:** A tester works through many cards, and a failed request must not lose typed feedback.
- **Proof:** `TestJavaScriptBehaviorTestingStatusUpdateInvalidatesUserRequestLens`. The error and draft handling: none yet.

## Testing write limits

### The write guards
- **Rule:** Both `/api/testing/*` routes accept only POST, only from loopback peers, and only with a JSON content type. When the browser sends an Origin, it must be `http` with the same normalized host and port as the request's Host. The body is limited to 64 KiB. A refused request writes nothing.
- **Reason:** A LAN-exposed board stays read-only. A hostile web page cannot send JSON across origins without a CORS preflight, and this server never grants one. There is no login, so the peer address is the guard.
- **Proof:** `TestTestingApiWritesAreLoopbackOnly`, `TestTestingApiValidation` and `TestTestingApiOriginUsesNormalizedHttpAuthority`.

### Writes touch only the testing fields
- **Rule:** A testing write changes only `testing_status`, `tested_by`, `testing_updated_at` and `testing_feedback`. Every other line of the REQ file stays byte for byte. If a key appears more than once, every copy is replaced by one. A file without a complete frontmatter block is refused. `clear` after a set restores the original file exactly.
- **Reason:** The REQ file is the database. A write that disturbed other fields would corrupt pipeline state.
- **Proof:** `TestUpsertFrontmatterFieldsSurgicalEdit`, `TestUpsertFrontmatterFieldsConsumesDuplicateKeys` and `TestUpsertFrontmatterFieldsRejectsFencelessFile`.

### Writes never escape the do-work tree
- **Rule:** The board refuses a testing write when the REQ file is a symlink, when its folder resolves outside `do-work/`, when `do-work/` resolves outside the repository, or when `testers.md` is not a regular file.
- **Reason:** A checked-out repository is untrusted content. A planted symlink must not redirect a write.
- **Proof:** `TestTestingApiRejectsSymlinkedReqFile` and `TestTestingProfileApiRejectsSymlinkedDoWorkRoot`.

### A REQ write is atomic and keeps the file mode
- **Rule:** The board writes a REQ through a private file and an atomic replace. The file keeps its full permission mode.
- **Reason:** A crash in the middle of a plain rewrite could leave an empty REQ that git cannot restore.
- **Proof:** `TestTestingWritePreservesFileMode` and `TestWriteFileAtomicallyPreservesCompleteMode`.

### Git is the history of testing
- **Rule:** Testing writes land in the working tree and are never committed by the board. One board process makes its testing writes one at a time. Nothing guards against another program that edits the same file at the same moment.
- **Reason:** The user reviews and commits the changes, and `git log` on the REQ file answers who tested it and when.
- **Proof:** none yet.


---

**Part 4. Terminal commands, verify and the launcher**

## Running the tool

### A bare call prints the summary, and an unknown subcommand is refused
- **Rule:** With no subcommand, or with a flag as the first argument, the tool runs `summary`. An unknown subcommand prints the list of known subcommands to stderr and exits 2.
- **Reason:** A quick bare call answers the most common question, and a typo must never run a different command.
- **Proof:** none yet.

### Extra arguments and unknown flags are refused, never ignored
- **Rule:** Every subcommand exits 2 with a message that names the extra token when an argument is left over or a flag is unknown. A usage error always exits 2, and a failure while running exits 1.
- **Reason:** An ignored `--repo-root` once made `next-version` bump the wrong repo and still exit 0.
- **Proof:** `TestRejectLeftoverArgumentsIsTheSharedRule`, `TestParseNextVersionArgumentsRejectsRatherThanIgnores`, `TestRunFrontmatterCommandRejectsUsageErrors` and `TestRequestCommitsRefusesAnArgumentThatIsNotARequestId`.

## Finding the project

### An explicit repo root wins
- **Rule:** When `--repo-root DIR` is given, the tool uses that folder exactly as written, and a relative path works. Without it, the tool walks up from the working folder to the first folder that holds a `do-work/` folder.
- **Reason:** The board action passes the root on purpose, so the binary's own location under `.claude/skills/` can never pick the wrong queue.
- **Proof:** `TestVerifyFlagsArchivedUserRequestLiveMemberUnderARelativeRepoRoot`.

### The walk-up skips skill installs
- **Rule:** During the walk-up, a `do-work/` folder that has a `SKILL.md` at its top is a skill install, not a queue, and the walk continues upward. When no queue folder exists up to the filesystem root, the command fails with exit 1.
- **Reason:** A vendored skill folder named `do-work` would otherwise produce an empty board while the real queue sits higher up.
- **Proof:** `TestResolveRepoRootSkipsSkillInstall` and `TestResolveRepoRootErrorsWhenOnlySkillInstallExists`.

## What the tool writes

### The tool writes project files in exactly three places
- **Rule:** The tool writes into project files in only three places: the Testing view's testing fields plus `do-work/testers.md`, the one version line that `next-version` rewrites, and the one marker that `next-req` creates under `do-work/.req-reservations/`. `generate --out` writes the static board the user asked for into its output folder, and the build writes the gitignored binary. Those two are build output, not project writes. Every other subcommand is read-only. Adding a fourth place changes this rule in the same commit.
- **Reason:** A small, counted write surface keeps the board a viewer of the pipeline, never a second writer of it.
- **Proof:** `TestVerifyWritesNothing`, `TestNextRequestNumberLeavesTheQueueUntouched` and `TestAllocateNextVersionWritesNothingElse` pin parts of it. No test pins the count itself.
### The tool never writes status or the changelog
- **Rule:** No subcommand, `serve` and `generate` included, writes `status`, any other pipeline field, or `CHANGELOG.md`.
- **Reason:** The pipeline owns its state, and the changelog is an owner-only, human-written file. Unique version numbers do not make a shared prepend safe.
- **Proof:** `TestAllocateNextVersionWritesNothingElse`, and `TestUpsertFrontmatterFieldsSurgicalEdit` (a testing clear restores the whole file, `status` included).

## summary

### summary prints the board's counts and its problems
- **Rule:** `summary` prints the total REQs, the user requests, Pending split into ready, waiting and earmarked, Claimed, Needs input or Blocked, Recently done, completion anomalies with each REQ id and reason, calendar entries, dependency edges, and every parse warning in full.
- **Reason:** It is the one mode without a browser, so it must show anomalies and warnings on its own.
- **Proof:** `TestCompletionAnomaliesInSummaryOutput`.

### Only summary takes a recently-done window
- **Rule:** `summary` accepts `--recent-window DUR`, and its default is 7 days. No other subcommand accepts the flag.
- **Reason:** The HTML board picks its window in the browser, and `open-work` shows no finished work, so the flag would do nothing there.
- **Proof:** none yet.

## open-work

### The digest lists open work and nothing finished
- **Rule:** `open-work` prints a headline with the open total and its split (pending with ready, waiting and earmarked, then claimed, then needs input or blocked). Open means every REQ that is not terminally resolved, counted once. No finished REQ appears.
- **Reason:** It answers "what is in flight now?" in two seconds, and recently done work is history, not open work.
- **Proof:** `TestOpenWorkCountsEveryNonTerminalTicketExactlyOnce` and `TestOpenWorkDigestHeadlineCarriesTotalAndBreakdown`.

### Each open REQ shows enough to act on
- **Rule:** The claimed section lists each REQ id with its title. The needs-input section adds the status, prints an unknown status as `invalid:<value>`, and adds `(waiting on: …)` when `blocked_by` names a condition. A REQ without a title prints `(untitled)`, and an empty section prints `(none)`.
- **Reason:** The reader can tell a question from an outside block without opening a file, and an empty section is shown, not hidden.
- **Proof:** `TestOpenWorkDigestListsClaimedRequestsWithTitles`, `TestOpenWorkDigestShowsNeedsInputStatusAndBlockedCondition`, `TestOpenWorkDigestFlagsUnrecognizedStatusVerbatim` and `TestOpenWorkDigestPrintsEmptySectionsExplicitly`.

### Parse warnings appear as a count
- **Rule:** When the parse raised warnings, the digest ends with their count and a pointer to `queue-kanban summary`.
- **Reason:** The digest must not hide problems, and it must not grow into a second summary.
- **Proof:** `TestOpenWorkDigestPointsAtSummaryForWarnings`.

### JSON output gives machine facts for run-status
- **Rule:** `open-work --format json` prints `generated_at`, `stale_claim_threshold_minutes` and a `requests` list (an empty list, never null). Each request has its id, title, status, column (`pending-ready`, `pending-waiting`, `pending-earmarked`, `claimed` or `needs-input-or-blocked`), placement reason, unmet dependencies, `assigned_to`, and its last activity when known. Any `--format` other than `text` or `json` exits 2.
- **Reason:** `do-work-cli run-status` cannot import this module, so it reads the board's own column and activity decisions instead of making its own.
- **Proof:** `TestOpenWorkJSONPlacesWaitingAndEarmarkedTicketsWithTheirReasons`.

## frontmatter get

### One field, value only on stdout
- **Rule:** `frontmatter get FILE FIELD` prints one field's value to stdout and every diagnostic to stderr. It exits 0 with a value, 1 when the field is absent or an empty scalar (stdout empty), and 2 on a usage error, an unreadable file, or a file with no frontmatter block.
- **Reason:** A caller can capture stdout as one clean value, and "this REQ does not set the field" must differ from "this is not a REQ".
- **Proof:** `TestRunFrontmatterCommandGetPrintsValue`, `TestRunFrontmatterCommandAbsentFieldExitsNonZeroWithEmptyStdout`, `TestReadFrontmatterFieldReportsAbsentField` and `TestReadFrontmatterFieldErrorsOnFileWithoutFrontmatter`.

### Lists print one item per line, and broken YAML is still read
- **Rule:** A list field prints one item per line. An empty list prints nothing and exits 0. When strict YAML parsing fails, the command still reads the flat top-level fields with the lenient reader.
- **Reason:** A caller must never receive Go's `[]` text as a value, and one bad line must not hide every other field.
- **Proof:** `TestReadFrontmatterFieldRendersSequenceOneItemPerLine`, `TestRunFrontmatterCommandGetPrintsListsWithoutGoFormatting` and `TestReadFrontmatterFieldRecoversDuplicateKey`.

### --normalize applies the Schema Read Contract
- **Rule:** With `--normalize`, a field the Schema Read Contract governs is normalized, and the contract's default is printed when it has one. An unknown value prints a warning to stderr, `status` and `testing_status` included. A field outside the contract prints exactly what a plain `get` prints, with no warning.
- **Reason:** One shared reader stops each caller from writing its own alias map, and a typo in `status` must never pass silently.
- **Proof:** `TestRunFrontmatterCommandNormalizeSeparatesValueFromWarning`, `TestRunFrontmatterCommandNormalizeWarnsOnUnrecognizedValue`, `TestRunFrontmatterCommandWarnsOnUnrecognizedStatus`, `TestRunFrontmatterCommandNormalizeIsSilentOnFieldOutsideTheContract` and `TestRunFrontmatterCommandNormalizeMatchesPlainGetOutsideTheContract`.

### --in-set tests status membership by exit code
- **Rule:** `--in-set terminal-success` or `--in-set terminal-resolved` works only on the `status` field. It normalizes the value first, prints nothing to stdout, and exits 0 for a member and 1 otherwise. Another field or an unknown set name exits 2.
- **Reason:** Callers kept filtering on the literal `completed` and dropping `completed-with-issues`, and the set check uses the same predicates the board uses.
- **Proof:** `TestRunFrontmatterCommandInSetExitCodes`, `TestRunFrontmatterCommandInSetRejectsEveryNonStatusField` and `TestRunFrontmatterCommandInSetWarnsOnUnrecognizedStatus`.

### frontmatter and now are compatibility spellings
- **Rule:** `frontmatter get` has no write verb. The canonical owner of field reads and of the timestamp is the core `do-work-cli`, and the board keeps its own `frontmatter` and `now` only for existing board callers.
- **Reason:** Shipped guidance must not need a prebuilt board binary just to read one field or the clock.
- **Proof:** none yet.

## next-req

### next-req reserves and prints one number
- **Rule:** `next-req` reserves the next free REQ number and prints only that number and a newline. Each call reserves a number above the surviving maximum. Lower holes stay empty. A top abandoned reservation can be issued again after the 48-hour cleanup removes its last record.
- **Reason:** A caller can write `REQ-$(queue-kanban next-req)`, and handing out an abandoned number again is less safe than a gap.
- **Proof:** `TestNextRequestNumberReservesNumberForTheNextCall` and `TestNextRequestNumber` (case "a gap in the sequence is tolerated, never filled"). `TestNextRequestNumber`, `TestReservationCleanupRemovesOldAndPreservesFresh`.

### The next number is one past every number in use
- **Rule:** The number is one more than the highest REQ number found in `do-work/queue/`, `do-work/working/`, the whole `do-work/archive/` tree, `do-work/archive/retired.md`, and existing reservation markers. A file counts both its filename number and a different frontmatter `id:`. Zero padding does not matter, and the `deliverables/`, `runs/` and `assets/` folders do not count. An empty tree starts at 1.
- **Reason:** A number any record still claims must never be issued twice.
- **Proof:** `TestNextRequestNumber`, `TestNextRequestNumberHonorsFrontmatterIdAboveFilename` and `TestNextRequestNumberSkipsRetiredIDs`.

### Reservation uses one exclusive marker per number
- **Rule:** Each reservation creates `do-work/.req-reservations/REQ-NNN` with exclusive create, written with at least three digits. When two callers race for one number, exactly one wins and the other moves to the next number. Readers accept any all-digit width, such as `REQ-000088`, as the same number, and ignore names with extra text after the digits.
- **Reason:** Concurrent captures get distinct numbers without a global lock, and old six-digit markers keep counting until they drain.
- **Proof:** `TestNextRequestNumberConcurrentProcessesReserveDistinctNumbers`, `TestRequestReservationFileNameUsesStoredRequestIDSpelling`, `TestNextRequestNumberAdvancesPastExistingReservation` and `TestNextRequestNumberIgnoresReservationLikeSuffixJunk`.

### next-req refuses unsafe paths
- **Rule:** `next-req` fails with exit 1 and reserves nothing when the reservation path is a symlink or not a folder, when `do-work/` resolves outside the repo, or when `do-work/archive/retired.md` exists but is not a regular file.
- **Reason:** A swapped link must never turn the marker write into a write somewhere else, and an unreadable retired list could hide numbers already used.
- **Proof:** `TestNextRequestNumberRejectsSymlinkedReservationDirectory`, `TestNextRequestNumberRejectsDoWorkRootOutsideRepository` and `TestNextRequestNumberRefusesUnreadableRetiredFile`.

### next-req never removes markers
- **Rule:** `next-req` only adds markers and never edits a REQ file. Core's SessionStart cleanup removes a marker once its REQ file is committed, or after 48 hours for an abandoned capture.
- **Reason:** The marker is queue coordination data, and removing it is a separate owner's job.
- **Proof:** `TestNextRequestNumberLeavesTheQueueUntouched`, plus `skills/do-work/tools/do-work-cli/internal/corehelpers` `TestReservationCleanupReapsCanonicalAndLegacyAliasesForCommittedRequest` and `TestReservationCleanupRemovesOldAndPreservesFresh`. The two primes name this owner differently (see Pending questions).

## next-version

### The bump size is always named
- **Rule:** `next-version` needs `patch`, `minor` or `major` as an argument. A missing or unknown size exits 2. Flags may come before or after the size. On success it prints only the new version.
- **Reason:** The bump size is a human judgment about what changed for consumers, and a wrong but plausible default would ship.
- **Proof:** `TestBumpSemanticVersion`, `TestBumpSemanticVersionRejectsAnUnnamedBumpSize` and `TestParseNextVersionArgumentsAcceptsFlagsOnEitherSideOfTheBumpSize`.

### The version file is the one named or the root default
- **Rule:** `next-version` writes `--version-file PATH` when given, otherwise `<repo-root>/actions/version.md`. It never falls back to the suite path `skills/do-work/actions/version.md`.
- **Reason:** A consumer install has no root version file, so the caller must fall back to its own version rule instead of the tool guessing a file to rewrite.
- **Proof:** `TestNextVersionResolutionIsUnchangedBySuiteFallback`.

### Exactly one version line changes, and the write is confirmed
- **Rule:** The file must hold exactly one `**Current version**: X.Y.Z` line with a plain three-number version. Otherwise the command exits 1 and writes nothing. It rewrites only that line, keeps its indentation and the file mode, replaces the file atomically, refuses a symlink, and reads the file back to confirm the new value.
- **Reason:** A version the caller puts in a changelog heading must be the one on disk, and any other edit to the file would silently change an agent prompt.
- **Proof:** `TestReadCurrentVersionAnchorsOnTheCurrentVersionPrefix`, `TestReadCurrentVersionErrorsWhenNoVersionLineExists`, `TestAllocateNextVersionWritesBackAndConfirms`, `TestAllocateNextVersionAtomicallyReplacesAndPreservesMode`, `TestAllocateNextVersionRejectsSymlinkWithoutWriting` and `TestAllocateNextVersionWritesNothingElse`. The refusal of two or more version lines has no test yet.

## now

### now prints one UTC stamp
- **Rule:** `now` prints the current instant as `YYYY-MM-DDTHH:MM:SSZ` in UTC, cut to whole seconds, followed by one newline and nothing else. It accepts no flags, including `--repo-root`, and needs no project.
- **Reason:** This is the Timestamp rule's shape on every platform, and a local time labelled `Z` would create future stamps east of UTC.
- **Proof:** `TestFormatCanonicalTimestampMatchesSchemaShape`, `TestFormatCanonicalTimestampConvertsNonUTCZones`, `TestFormatCanonicalTimestampTruncatesSubSecondPrecision`, `TestWriteCanonicalTimestampEmitsOnlyTheStampAndOneNewline` and `TestFormatCanonicalTimestampRoundTripsThroughBoardParser`.

## request-commits

### request-commits lists the commits the board credits to a REQ
- **Rule:** `request-commits REQ-NNN…` prints a tab-separated header, then one row per requested id and credited commit, newest first: id, hash, commit time, the count of touched paths outside `do-work/`, and subject. It reads the full history with no time window and no path filter. A commit is credited when it touches that REQ's file in queue, working or archive, or a run artifact named for it, or when its subject has a bracketed `[REQ-NNN]` token.
- **Reason:** `do-work trace` reads this evidence, so trace and the board's activity lines must credit the same commits by one rule.
- **Proof:** `TestRequestCommitsListsOnlyCommitsTheBoardCredits`.

### request-commits needs real request ids
- **Rule:** It needs at least one argument, and each must match `REQ-<digits>`, or it exits 2. A failed `git log` or repo-root lookup exits 1. No match prints only the header and exits 0.
- **Reason:** A stray flag or typo must fail loudly instead of returning an empty list that looks like "no commits".
- **Proof:** `TestRequestCommitsRefusesAnArgumentThatIsNotARequestId`.

## verify: the report

### verify only reads
- **Rule:** `verify` writes nothing anywhere and repairs nothing. Its `git status` reads run with `git --no-optional-locks`, placed before `-C`, so git does not refresh a worktree index.
- **Reason:** Repairs belong to `do-work cleanup`, which asks first. A plain `git status` would leave a changed index file behind on every run.
- **Proof:** `TestVerifyWritesNothing`. The `--no-optional-locks` placement has no test that would fail without it.

### Exit 1 means findings, and a probe that did not run is never silent
- **Rule:** `verify` exits 1 when it has findings and 0 when it has none. A probe that could not run is listed as `skipped` with its reason. A probe that does not apply to this repo is listed as `not applicable`. Neither changes the exit code. The board action and forensics Check 14 relay exit 1 as findings, not as a tool failure.
- **Reason:** Silence reads as "checked and clean", and a missing git binary is not a repo defect.
- **Proof:** `TestVerifyPassesOnACleanTree`, `TestGenuineReleaseProbeSkipsStaySkipped`, `TestVerifySkipsCalibrationProbeWhenTheLogIsAbsent` and `TestDiskSpaceProbeUnsupportedPlatformIsSkippedNotClean`.

### Each finding names its subject, category and remedy
- **Rule:** A clean run prints `OK: no findings`. Each finding prints its category, a `[fixable]` mark when it has one, its subject, its detail and its remedy. A list inside a detail names at most five items and then says how many more. The last line is `N fixable: run do-work cleanup` when any finding is fixable.
- **Reason:** One cheap run tells the user what is wrong, about what, and which command to run next.
- **Proof:** `TestVerifyReportRoutesFixableFindingsToCleanup`, `TestVerifyNamesTheSubjectEachFindingIsAbout`, `TestVerifyFindingDetailsDoNotRepeatTheirSubject`, `TestVerifyCapsThePathListForUncommittedQueueState` and `TestVerifyLeavesAShortListUncapped`.

### Fixable means cleanup can fix it without asking
- **Rule:** A finding is fixable only when `do-work cleanup` resolves it mechanically. Today that is a finished REQ stranded in queue or working, and a finished merged builder worktree. Every other finding is a human decision.
- **Reason:** An inflated fixable count sends the user to a command that will not help.
- **Proof:** `TestVerifyReportRoutesFixableFindingsToCleanup` and `TestVerifyStillAdvertisesCleanFinishedMergedResidueAsFixable`.

## verify: release probes

### Release probes run only in a suite checkout
- **Rule:** The release probes run when `actions/version.md` or `skills/do-work/actions/version.md` exists under the repo root. Otherwise they are reported as not applicable. When the version is unreadable, `CHANGELOG.md` is missing, or the changelog has no `## X.Y.Z — Title (YYYY-MM-DD)` headings, they are reported as skipped.
- **Reason:** A consumer's changelog is not the suite's release ritual, while a real gap in the suite's own checkout must still be visible.
- **Proof:** `TestReleaseProbesRunInASuiteCheckoutAndAreNotApplicableElsewhere`, `TestGenuineReleaseProbeSkipsStaySkipped` and `TestVerifySkipsReleaseProbesOnAForeignChangelogFormat`.

### The version and the newest changelog entry agree
- **Rule:** The version line must equal the newest changelog entry's version. Ahead means a bump without its entry, and behind means an entry whose version never reached the version file. Both are findings, and neither is fixable.
- **Reason:** After a release lands the two are equal, so a "strictly greater" check would fire on every clean repo.
- **Proof:** `TestVerifyFlagsVersionAheadOfNewestChangelogEntry` and `TestVerifyFlagsVersionBehindNewestChangelogEntry`.

### The newest entry is unique in number and title
- **Rule:** The newest changelog entry's version must be greater than every earlier entry, compared as numbers. Its title must not match an earlier title, ignoring case.
- **Reason:** Duplicate versions break every reader that orders by version, and a reused title makes headings impossible to tell apart.
- **Proof:** `TestVerifyFlagsDuplicateChangelogVersion` and `TestVerifyFlagsReusedChangelogTitle`.

## verify: queue records

### Records the pipeline cannot route are findings
- **Rule:** `verify` reports two REQ files with one id, a REQ whose `status` is empty or unknown, and a REQ file under `do-work/` but outside queue, working and archive.
- **Reason:** Each of these is either invisible on the board or parked where no run will ever claim it.
- **Proof:** `TestVerifyFlagsDuplicateRequestIds`, `TestVerifyFlagsEachStructuralDamageShape`, `TestStructuralProbesUseStructuredEvidenceNotWarningProse` and `TestVerifyFlagsStrayRequestFiles`.

### Damaged frontmatter is a finding
- **Rule:** `verify` reports a REQ with no opening fence or no closing fence once, not once per emptied field. It also reports an empty `id:`, and a missing `user_request:` unless the REQ is a stakeholder, code-review, scoped review-generated, or `context_ref` REQ. The damaged REQ still parses and still shows on the board.
- **Reason:** The lenient parser turns damage into empty fields, so without this probe a broken queue passed as clean.
- **Proof:** `TestVerifyFlagsEachStructuralDamageShape`, `TestVerifyReportsABrokenFenceOnceNotOncePerEmptiedField`, `TestVerifyDistinguishesMissingClosingFrontmatterFence`, `TestVerifyStaysSilentOnEveryDocumentedUserRequestlessSchema`, `TestVerifyUserRequestExemptionsRequireTheirSchemaDiscriminator` and `TestStructuralDamageStillParsesAndStillReachesTheBoard`.

### Broken completion records are findings
- **Rule:** Every completion anomaly the board shows is a `verify` finding. The one exception is a record with only a commit hash while git or the repository is unavailable, which is reported as skipped.
- **Reason:** A summary that shows an anomaly must not sit beside a verify that says clean. Without git, a bad hash and a valid but undatable hash look the same.
- **Proof:** `TestVerifyLiftsCompletionAnomaliesIntoFindings` and `TestHashOnlyAnomalySkippedWhenGitUnavailable`.

### Stamps must follow created, claimed, completed order
- **Rule:** `verify` reports `claimed_at` before `created_at`, and `completed_at` before `claimed_at`, each pair as its own finding, in queue, working and archive. It checks `created_at` against `completed_at` only when `claimed_at` is absent or unparseable. Equal stamps are legal, and absent or unparseable stamps are left to other checks. The remedy names the core repair command, which differs for the archive.
- **Reason:** A fabricated stamp passed every earlier check, and the archive is never repaired automatically.
- **Proof:** `TestVerifyFlagsCreatedAfterClaimed`, `TestVerifyReportsEachViolatedTimestampPairSeparately`, `TestVerifyAcceptsEqualAbsentAndUnparseableTimestamps`, `TestVerifyFlagsCreatedAfterCompletedWhenClaimedIsAbsent`, `TestVerifyDoesNotDoubleReportTheOuterPair` and `TestVerifyRoutesQueueOrderingRemedyToTheSessionStartRepairer`.

### The calibration log must match the frontmatter
- **Rule:** Each `do-work/calibration-log.tsv` row's `wall_minutes` must match `completed_at` minus `claimed_at` within one minute. A row that cannot be checked (too few columns, a non-number, an unknown REQ, or unusable stamps) is a separate finding. Retired ids are skipped, and an absent log is a skipped probe. Neither record is declared the right one.
- **Reason:** The estimator fits its scoring table from these rows, and either record may be the wrong one.
- **Proof:** `TestVerifyFlagsCalibrationRowDisagreeingWithFrontmatter`, `TestVerifyReportsUnreconcilableCalibrationRowsSeparately`, `TestVerifySkipsCalibrationProbeWhenTheLogIsAbsent` and `TestVerifyStaysSilentForRetiredCheckpointAndCalibrationIDs`.

### The checkpoint must not name missing REQs
- **Rule:** `verify` reports each REQ id named in `do-work/CHECKPOINT.md` that exists in no tree section and is not retired. A shell glob such as `REQ-0[0-9]` is not an id. No checkpoint file is normal.
- **Reason:** Crash recovery reads the checkpoint, so a dangling id is a false premise for the next session.
- **Proof:** `TestVerifyFlagsCheckpointNamingAMissingRequest`, `TestCheckpointMentionedRequestIdsSkipsGlobPatterns` and `TestVerifyStaysSilentForRetiredCheckpointAndCalibrationIDs`.

### A finished REQ outside the archive is fixable
- **Rule:** A REQ with a terminal status in `do-work/queue/` or `do-work/working/` is a fixable finding, and cleanup moves it to the archive. Other probes about the same REQ stay silent.
- **Reason:** This state has one mechanical fix, and a second finding would give advice for work that is already done.
- **Proof:** `TestVerifyFlagsStrandedFinishedRequests`, `TestVerifyStrandedFinishedAssignedRequestFiresOnlyTheStrandedProbe` and `TestVerifyStrandedFinishedMemberOfAnArchivedUserRequestFiresOnlyTheStrandedProbe`.

### Claims and UR membership must match folders
- **Rule:** `verify` reports an unfinished REQ in `do-work/working/` that still has `assigned_to`. It also reports an archived UR whose member REQ, read from each REQ's `user_request:`, is still unfinished in queue or working, unless that member is `review_generated: true`. Neither finding is fixable.
- **Reason:** A stale earmark tells other checkouts to skip work being built here, and a live member of a closed UR is cut off from the input that explains it.
- **Proof:** `TestVerifyFlagsAssignedRequestClaimedHere`, `TestVerifyIgnoresAnAssignedRequestStillInTheQueue`, `TestVerifyFlagsArchivedUserRequestWithALiveMember`, `TestVerifyLiveMemberProbeScansUserRequestFrontmatterNotTheUrArray` and `TestVerifyAllowsReviewGeneratedMemberUnderClosedUserRequest`.

## verify: claims

### Old or unreadable claims are reported, never judged dead
- **Rule:** `verify` reports a claimed REQ with no `claimed_at`, an unparseable one, one dated in the future, or one older than 8 hours. It only reports, and the remedy points to Crash Recovery.
- **Reason:** A long build can be legitimate, and a claim age that cannot be read must push toward a human look, not toward silence.
- **Proof:** `TestVerifyFlagsStaleAndMalformedClaims` and `TestCollectVerifyFindingsSeesAClaimGoStaleWithoutAnyFileChanging`.

### A run with claims but no recent finish is reported once
- **Rule:** When REQs are claimed and none has completed for 2 hours, `verify` reports one run-level finding. The clock starts at the later of the newest completion and the oldest usable claim. Cancelled REQs and future-dated completions do not reset it.
- **Reason:** "The run stopped finishing" is the useful signal, and one line per old claim was noise on a slow day.
- **Proof:** `TestVerifyFinishGapReportsOnceWhenClaimsWaitAndNothingFinishes`, `TestVerifyFinishGapSilentWithoutClaims`, `TestVerifyFinishGapSilentForTheFirstClaimAfterAQuietNight`, `TestVerifyFinishGapAndClaimSilentOnAHealthyDay` and `TestVerifyFinishGapIgnoresAFutureDatedCompletion`.

## verify: builder worktrees

### Only worktree-agent names are in scope
- **Rule:** The worktree probes look only at worktrees and branches named `worktree-agent-*`, including a branch whose worktree is gone. Merged state is checked against the repo-root checkout's HEAD. When git is missing or `git worktree list` fails, the probes are skipped.
- **Reason:** A developer's own worktrees are never touched or reported, and merged state asked from another checkout gives the wrong answer.
- **Proof:** `TestVerifyClassifiesWorktreeLeftoversByMergeState`.

### A merged branch alone never makes a worktree removable
- **Rule:** A builder worktree is fixable only when its branch is merged, the worktree has no uncommitted work, and its REQ has left `do-work/working/`. An unmerged branch, an undetermined merge state, uncommitted work, an in-flight REQ, a name with no REQ id, a REQ the board never saw, or an unreadable `git status` or index flag each get their own non-fixable finding. Every unanswered question also adds a skipped line.
- **Reason:** Merged proves only that the commits are safe. Cleanup's non-forced removal refuses a dirty worktree, and an unknown state must never read as clean.
- **Proof:** `TestVerifyDoesNotAdvertiseAnUnmergedWorktreeAsFixable`, `TestVerifyReportsAnUndeterminedMergeStateSeparately`, `TestVerifyDoesNotAdvertiseADirtyMergedWorktreeAsFixable`, `TestVerifyDoesNotAdvertiseAMergedWorktreeOfAnInFlightRequestAsFixable`, `TestVerifyDoesNotAdvertiseAMergedWorktreeWithoutARequestIdAsFixable`, `TestVerifyDoesNotAdvertiseAMergedWorktreeOfARequestTheBoardNeverSawAsFixable`, `TestVerifyDoesNotAdvertiseAMergedWorktreeWithAnUnreadableStatusAsFixable`, `TestVerifyReportsUnreadableWorktreeIndexFlags` and `TestVerifyMatchesHiddenFlagFixture`.

### A builder must not write queue state
- **Rule:** `verify` reports a builder branch that changed files under `do-work/` since it left the integration branch, and a builder worktree with uncommitted changes under `do-work/`. An old committed snapshot of `do-work/` is not a finding. The committed check is skipped when the merge state is undetermined.
- **Reason:** The orchestrator alone owns claims, status changes and archive moves, and a stale snapshot is normal where a project commits `do-work/`.
- **Proof:** `TestVerifyFlagsQueueStateCommittedOnABuilderBranch`, `TestVerifyStillFlagsUncommittedQueueStateInAWorktree`, `TestVerifyIgnoresAStaleQueueSnapshotAndTheHandBackFile` and `TestVerifyDoesNotProbeCommittedQueueStateForAnUndeterminedWorktree`.

## verify: disk space

### Low disk space at the repo root is reported, never cleaned
- **Rule:** `verify` measures free space that the user can write on the filesystem holding the repo root, and no other path. Below 10 GiB is a warning finding, and below 3 GiB is critical. Exactly 10 GiB or 3 GiB is not below. The finding is not fixable, and nothing is deleted. An unsupported platform or a failed measurement is a skipped probe.
- **Reason:** Long runs with browser QA have filled a disk inside the repo in hours, and builders and git fail in confusing ways at zero bytes.
- **Proof:** `TestDiskSpaceProbeReportsLowFreeSpaceAtEachThreshold`, `TestDiskSpaceProbeThresholdBoundariesAreStrict`, `TestDiskSpaceProbeMeasuresOnlyTheRepoRoot`, `TestDiskSpaceProbeUnsupportedPlatformIsSkippedNotClean` and `TestDiskSpaceProbeReachesTheVerifyReport`.

## The board action's launcher

### The binary is always rebuilt before it runs
- **Rule:** The board action and the board recipes run `go build -o queue-kanban .` inside the tool folder before every run.
- **Reason:** A suite update replaces the source but can leave an old binary, which would render old logic.
- **Proof:** none yet.

### Missing Go stops the command and nothing else
- **Rule:** When `go` is not on `PATH`, the board action reports the missing toolchain with the install link and stops. It never installs Go, never rewrites the board in another language, and never blocks unrelated do-work work. Forensics Check 14 reports the invariants as unverified in this case.
- **Reason:** The tool is the tested renderer, and a one-off copy would drift from the schema.
- **Proof:** none yet.

### The action passes the project root explicitly
- **Rule:** The action resolves the root with `git rev-parse --show-toplevel`, falling back to the current folder, and passes it as `--repo-root`. When that root has no `do-work/`, it reports an empty or missing queue and stops.
- **Reason:** The tool's own walk-up is the last resort, because the binary sits deep under `.claude/skills/`.
- **Proof:** none yet.

### The default static snapshot stays out of git status
- **Rule:** After a static board is generated to the default `build/queue-kanban-board/`, the launcher adds `/build/queue-kanban-board/` to the local `.git/info/exclude` once, and announces the write only the first time. A failed build writes no exclude line. A user-chosen `--out` is not excluded. Neither the binary nor the snapshot is ever committed.
- **Reason:** The snapshot is throwaway output, and the local exclude keeps tracked project files untouched.
- **Proof:** shell cases 4 ("kanban-static writes the snapshot and exactly one local exclude line across two runs") and 5 ("A failed build stops kanban-static before the exclude write").

## Pending questions

No open question.

Answered by the owner on 2026-12-07:

- [x] **Filtered Fit all.** Should it show the full recorded range as the prior baseline said, or fit the filter-matched rows plus the projection as REQ-329 and `TestBrowserBehaviorTimelineNowAndFitAllLandSomewhereReadable` specify? All days and global pan/zoom bounds use the full range under both readings. → Fit the filter-matched rows plus the forecast. The code and the test are right. All days stays the way to see the whole range.
- [x] **Forecast order and eligibility.** Should the forecast mirror default core selection, which ranks selection classes and authored priority and skips earmarked work, or keep the current numeric order among dependency-ready pending IDs regardless of priority or assignment? The prior heading promised the work loop’s order, while its rule and `TestTimelineProjectionChainOrderIsNumericNotLexical` describe numeric selection. `TestRequestPriorityOrdersOrdinaryReadyWorkBeforeFanOut` and `TestNextCommandMixedFixture` show where core differs. → Keep number order among dependency-ready pending REQs, whatever their priority or assignment. The code and `TestTimelineProjectionChainOrderIsNumericNotLexical` are right. The forecast does not copy the work loop's selection, and the rule's reason was corrected.

Answered by the owner on 2026-12-05:

- [x] Done-card span, `last activity` merge credit, retired `depends_on` ids, the reservation-marker reaper, the write-surface test claim, which commands need no project, blocked drawer rows on other statuses, Testing write locking, the Durations sample text, and whether `generate` output is a write surface (ten items where the docs disagreed with the code). → The code is right. The guide, `board.md`, both primes, `main.go` and the Durations page text were corrected in the same change.
- [x] A live-cache hit keeps Recently done and future-stamp flags from the last full build, while the maintainer prime says every time-based field is rebuilt. → The prime is right. The rule states it, and REQ-806 fixes the code.
- [x] The tester-name and feedback limits: characters or bytes? → Characters. REQ-807 fixes the server.
- [x] Copy and blockquotes: the guide said a blockquoted verbatim block is left alone, the code protects only code, code spans and link text. → The code is right. The guide was corrected.
- [x] An old lesson (`lessons-do-kanban.md`, 0.129.0 entry) says a blocked card returns to Needs input · Blocked when its dependencies reach terminal success. → No question for the owner: the later 0.294.2 lesson, `board.md` and the code agree on source-ready, and a dated lesson stays as history.
