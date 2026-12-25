# Maintainability audits

The [audit action](../../skills/do-work-toolbox/actions/maintainability-audit.md) and its [reference](../../skills/do-work-toolbox/actions/maintainability-audit-reference.md) give the commands, default bands and report template.

## Scope and measurement

### Start from the last audit

- **Rule:** Read the latest dated audit and the owner's waivers. On the first run, record the absence of a baseline. On a repeat, show what changed, reuse the agreed calibration without asking, and say how to recalibrate. An explicit recalibration or a different scope starts the full proposal.
- **Reason:** A delta is meaningful only when the reader knows its starting point and scope.
- **Proof:** Repeat an audit with a prior report and a waiver. Expect the previous configuration to be reused and named, and the waived class to stay out of the findings.

### Agree on the measurements

- **Rule:** Ground the audit in tracked files, Git history, project decisions, primes, requests and lessons. Before applying bands or reading hotspots for judgment, present measured distributions, proposed scope, exclusions, tools and exact user-local install commands together. The owner can edit or decline them. Use the greater of the absolute floor and the repository's 95th percentile for FLAG.
- **Reason:** A generic threshold can hide an expensive hotspot or flag the normal shape of this project.
- **Proof:** On a fresh audit, stop at calibration. Expect unbanded measurements and an editable proposal. Check that no tool was installed.

### Use the core measurement command

- **Rule:** Use the core CLI for inventory, direct files per folder, rename- and copy-aware churn, and hotspots ranked by churn times current lines. Pass the agreed prefix exclusions, history window and limits. Exclude generated material, audit output and release-ceremony paths as appropriate. Thresholds come from explicit flags and are crossed only by values strictly above them.
- **Reason:** One measurement source lets two runs reproduce each other's results.
- **Proof:** `TestAuditAggregatesAndFolders`, `TestAuditRenameAndCopyResolution` and `TestAuditPercentilesAndBands`.

### Expose missing evidence

- **Rule:** Stop on missing, failed or malformed canonical output. Identify unavailable tracked paths, partial rankings and shallow-history undercounts. Mark a declined or unavailable external measurement NOT-MEASURED. Record command values, versions, commit and dirty state.
- **Reason:** A missing observation can otherwise look like a healthy result.
- **Proof:** In a disposable checkout, remove a tracked hotspot from disk and run the hotspots command. Expect the unavailable path alongside the surviving measured rows.

## Findings and follow-up

### Rank root causes

- **Rule:** Inspect hotspots, entry points, public interfaces, tests and owner-named areas. Examine naming, abstraction, consistency, test quality and discoverability. For test-quality findings, identify the defect a remaining test would still catch before proposing removal. Apply no deletion quota. Use reference counts and archived scope as evidence, with the legacy coverage caveat. WATCH alone goes in the appendix. Group evidence by root cause up to the agreed limit. Rank by impact descending, then mechanical before substantive effort. Impact 4–5 is P1, 3 is P2 and 1–2 is P3.
- **Reason:** A repeated cause needs one decision, even when it appears in many files.
- **Proof:** Take two instances of the same issue and a WATCH-only file through consolidation. Expect one class with two greppable instances, and the WATCH-only file in the appendix.

### Make each finding reproducible

- **Rule:** Give a refutable claim, VERIFIED or INFERRED label, reproduction, paths and patterns, churn, complexity and blast radius, impact token, effort and separate remedy. Show the cost of any added guard. A proposed enforcement limit starts at the observed worst and includes its failing case. Discoverability findings carry no enforcement limit. Waived classes stay waived. Documented choices are listed as pre-empted or explicitly challenged as rule changes.
- **Reason:** The owner needs to distinguish an observation from a proposed change and see what retaining a new check would cost.
- **Proof:** Compare a missing-prime finding and a complexity finding with the reference's finding-class template. Only the latter can propose a numeric lock-in limit.

### Publish the audit and hand off

- **Rule:** Write the dated report under `do-work/audits/` with the agreed config, deltas, findings, appendix, pre-empted and unmeasured items. Report the top classes and hand the findings to the owner for validation, capture and a later re-audit. The audit's repository writes stay under the audits folder.
- **Reason:** An audit can be reviewed and reproduced before its recommendations change code or CI.
- **Proof:** Run a first audit in a disposable project. Inspect the diff and report footer. Expect a dated report, a first-run note and the validate-feedback handoff.
