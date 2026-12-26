# Knowledge

The [knowledge package](../../skills/do-work-knowledge/SKILL.md) owns the compiled wiki, reusable prompts and product baselines. Its commands work on local files.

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

### Measure whether the wiki is used

- **Rule:** The usage audit is read-only. Weigh retrievals, citations, git history and the wiki's own log. A missing ledger is not evidence of disuse, because a wiki can be older than its ledger. Report active, idle, stale or absent against the documented windows.
- **Reason:** The owner wants to know whether a wiki earns its keep before deciding anything about it.
- **Proof:** `TestBKBUsageAuditUsesExactFourteenAndThirtyDayBoundaries` and `TestBKBUsageAuditCoversDiscoveryHistoryInboundLedgerAndReadOnlyParity`.

### Preview destructive consolidation

- **Rule:** Dream runs manually against an existing wiki or memory directory. Hold its lock, scan read-only, show the proposed changes, then accept all, selected clusters, dry run or none. Honor the selection before editing. Repair links when merging, use the newest verified fact, protect source material, log removals, refresh indexes and release the lock.
- **Reason:** A scan can find two similar-looking pages which the owner wants to keep distinct.
- **Proof:** `TestDreamScanProducesExactlySevenDeterministicFindingClasses`. Decline the preview on a disposable wiki with duplicate pages. Both pages must survive and the lock must be released.

## Prompts and requirements

### Separate viewing a prompt from running it

- **Rule:** List or show shipped prompts without executing them. Run only a resolved name, alias or unique prefix. Ask on ambiguity and require express consent for a project-local prompt. Preserve arguments, keep prompt files intact during execution, and require confirmation for any prompt-directed push to the default branch.
- **Reason:** Viewing a prompt or opening a repository must never silently adopt its instructions.
- **Proof:** Try show, an ambiguous prefix and a project-local prompt in a scratch checkout. Expect literal text, a choice, and a consent prompt respectively.

### Maintain one rule home per product area

- **Rule:** Build the map from the CLI's actual inventory. Map every cited guide or give an explicit request assignment. A baseline uses current code, tests, prime guidance and recorded decisions. Give each rule a reason and a repeatable proof or mark proof missing. Preserve routing and historical lessons. Resolve disagreements with the owner before marking the whole area covered.
- **Reason:** Readers rely on the coverage state to know whether the area's requirements describe the complete behavior.
- **Proof:** `TestBaselineAreasTalliesPrimeNamesDomainsAndUnprimedRequests`. Leave an open question on an area and check the map still says `not covered`.
