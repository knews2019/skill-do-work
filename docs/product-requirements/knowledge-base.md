# Knowledge and memory

The [knowledge package](../../skills/do-work-knowledge/SKILL.md) owns the compiled wiki, lightweight memory, interviews, reusable prompts and product baselines. Its commands work on local files. Automatic transcript capture is opt-in.

## Compiled knowledge

### Find or initialize one store

- **Rule:** Honor an explicit KB path. Otherwise prefer the valid wiki under `docs/kb/`, then supported legacy stores, then the documented parent search. Report duplicates or a legacy location. Initialize the scaffold only on request, preserving existing contents. Any requested commit is limited to newly owned scaffold files.
- **Reason:** An update must find a project's accumulated knowledge without replacing it or creating a second empty wiki.
- **Proof:** `TestBKBScanDefaultLocationOrder`, `TestBKBInitWithoutTargetKeepsLegacyRootKnowledgeBase`, `TestBKBInitCreatesExactScaffoldAndNeverOverwrites` and `TestBKBInitCommitStagesOnlyExactScaffoldFiles`.

### Compile and attribute sources

- **Rule:** Triage incoming sources into a tracked processing queue. Ingest into the wiki using its schema, preserving raw evidence, manifest, source references, confidence and typed relationships. Assign high confidence to primary evidence or independent corroboration, medium to a single secondary source and low to inference or a live contradiction. Attribute transcript statements, decisions and open questions to their speakers. Keep custom crew additions distinguishable from built-in roles.
- **Reason:** A compiled answer needs a trail back to what the sources actually said.
- **Proof:** Ingest a two-speaker transcript with conflicting claims in a scratch wiki. Inspect the source summary, attributed claims, confidence, reciprocal relationships, indexes and processed manifest.

### Keep navigation and retrieval grounded

- **Rule:** Put each article in one topic index and each topic index in the master index. Keep the master under 80 lines and topic indexes under 60 lines. Split a topic when it exceeds 40 articles during ingest or monthly rollup (owner decision, 2026-12-07). Answer queries from cited wiki pages and record useful retrievals.
- **Reason:** A compact index is usable at query time and the same topic should be split under the same conditions throughout the month.
- **Proof:** With 40 articles neither workflow requires a count-based split. Add a 41st and run each workflow separately on copies. Expect a split and updated navigation in both.

### Maintain history and resolve contradictions

- **Rule:** Status and structural scans report what they observe. Lint reports concrete problems. Resolve presents conflicting sources, obtains the owner's decision and records each original conflict independently. Close updates the daily record and overview. Rollup summarizes the month and archives old completed queue entries. Defrag repairs structure and garden reviews stale or weak knowledge. Preserve source evidence and log changes.
- **Reason:** Resolving a cluster must leave a durable explanation for each claim that changed.
- **Proof:** `TestBKBStatusAndLintAreReadOnlyAndActionable` and `TestBKBLintReportsMalformedQuotedScalarAndMissingReciprocal`. Resolve a cluster of two contradictions and verify that both have resolution markers.

### Preview destructive consolidation

- **Rule:** Dream runs manually against an existing memory directory. Hold its lock, scan read-only, show the proposed changes, then accept all, selected clusters, dry run or none. Honor the selection before editing. Repair links when merging, use the newest verified fact, protect source material, log removals, refresh indexes and release the lock.
- **Reason:** A scan can find two similar-looking pages which the owner wants to keep distinct.
- **Proof:** `TestDreamScanProducesExactlySevenDeterministicFindingClasses`. Decline the preview on a disposable wiki with duplicate pages. Both pages must survive and the lock must be released.

## Lightweight memory

### Separate curated and private data

- **Rule:** Setup is explicit and preserves existing memory. Only curated working memory is committable. Raw logs, the local usage ledger and the one-time bootstrap marker stay machine-local. Offer hooks separately, merge only missing entries, preserve unrelated settings, and restore exact prior settings on failure. Bootstrap separately requires consent before reading transcripts and consumes the approved manifest once.
- **Reason:** Installing the suite or enabling curated memory gives no permission to collect a person's past conversations.
- **Proof:** `TestMemoryBootstrapConsumesApprovedManifestOnceAndRefusesCommit`. Decline hooks in a scratch project with existing settings and compare the file byte for byte.

### Keep the standing file within 2,500 UTF-8 bytes

- **Rule:** Read the whole working file, merge duplicates, replace superseded facts, or demote material to today's log before an oversized remember write. Count the entire encoded file, including headings and newlines (owner decision, 2026-12-07). Do not store credentials. The injected snapshot refreshes at the next session. Optional stop capture redacts before truncation, deduplicates entries and appends complete records.
- **Reason:** A predictable byte budget bounds the context injected into every session, including for non-ASCII text.
- **Proof:** Plan otherwise identical remember operations with whole-file sizes of 2,500 and 2,501 bytes using multibyte text. Only the latter should require consolidation. `TestMemoryStopCaptureSelectsRealTextRedactsAndDeduplicates`.

### Recall with attribution and forget by confirmation

- **Rule:** Use the confined store reader for recall, status and audit. Refuse linked, special, changed, oversized or escaping inputs. Broad recall returns curated material. A search cites the file, date and heading. Optional semantic results may supplement lexical ones. Forget previews content-bound matches, removes only confirmed bullets and redacts confirmed log lines in place while preserving quoting. Git history can retain old committed text.
- **Reason:** Private data must stay inside the selected store, and a stale match must never authorize removal of somebody else's words.
- **Proof:** `TestConfiguredMemoryReadersRefuseLinkedObjectsWithoutDisclosingTargetBytes`, `TestMemoryRecallScoringStatusAndBroadRecall` and `TestMemoryForgetRequiresContentBoundConfirmationAndPreservesCaptureQuote`.

### Compare actual use of both engines

- **Rule:** Keep memory and wiki ledgers best-effort. Compare retrievals, citations, ledger age and human activity. Account for pre-ledger wiki history and the local scope of memory counts. Report active, idle, stale or absent against the documented windows. Automatic inject or capture volume alone cannot establish value.
- **Reason:** A newly cloned project and a genuinely unused store can both have an empty local ledger.
- **Proof:** `TestMemoryAuditUsesExactFourteenDayBoundary`, `TestMemoryAuditReportsRequiredProbesAndOldCitationDoesNotMakeActive` and `TestBKBAuditEngineCoversDiscoveryHistoryInboundLedgerAndReadOnlyParity`.

## Interviews, prompts and requirements

### Keep approved interviews resumable

- **Rule:** Keep one tracked session per template and project. The template governs layer order, required fields and exports. Save draft checkpoints separately. Only confirmed entries enter session state. Resume interrupted layers, preserve immutable versions, confirm resets, and clear review approval when approved answers change. Export requires all layers approved and a completed review. Ingest only completed exports into an existing knowledge base.
- **Reason:** Readers need to tell what the interviewee approved and which version produced an export.
- **Proof:** `TestInterviewResetRequiresConfirmationWithoutWriting`, `TestInterviewResetArchivesCompleteStateAndSeedsVersionBacklink` and `TestInterviewExportRendersDeclaredTemplateAndStampsAfterPublication`.

### Separate viewing a prompt from running it

- **Rule:** List or show shipped prompts without executing them. Run only a resolved name, alias or unique prefix. Ask on ambiguity and require express consent for a project-local prompt. Preserve arguments, keep prompt files intact during execution, and require confirmation for any prompt-directed push to the default branch.
- **Reason:** Viewing a prompt or opening a repository must never silently adopt its instructions.
- **Proof:** Try show, an ambiguous prefix and a project-local prompt in a scratch checkout. Expect literal text, a choice, and a consent prompt respectively.

### Maintain one rule home per product area

- **Rule:** Build the map from the CLI's actual inventory. Map every cited guide or give an explicit request assignment. A baseline uses current code, tests, prime guidance and recorded decisions. Give each rule a reason and a repeatable proof or mark proof missing. Preserve routing and historical lessons. Resolve disagreements with the owner before marking the whole area covered. Retirement uses the map under the [work pipeline rules](work-pipeline.md#keep-inspection-cleanup-and-retirement-distinct).
- **Reason:** Misstating coverage can make an archive eligible while it still contains the only record of a product rule.
- **Proof:** `TestBaselineAreasTalliesPrimeNamesDomainsAndUnprimedRequests`. Leave an open question on an area and check the map still says not covered and retirement holds the affected request.
