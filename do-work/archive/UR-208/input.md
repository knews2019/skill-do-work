---
id: UR-208
title: 'Earlier-merge hashes are checked before the auto-manifest dry run'
created_at: 2026-12-04T10:36:00Z
requests: [REQ-790]
word_count: 149
---
## Full Verbatim Input
> ```
> Question "F3 is a small, safe fix. Part one moves the earlier-merge check in front of the dry run inside `finalize --auto-manifest`, through one shared `validateProvenance` function. Part two adds 3 tests: an unresolved hash, an earlier merge that changes only release metadata, and a bad hash sent through auto-manifest. Should I capture it as a REQ and run it with F1 and F2?" (asked after run work-2026-12-04-091316): Capture and run it (Recommended)
> 
> Quoted report-only finding lines (REQ-784 review):
> - M1 (finalization_auto_manifest.go:193-202): handleAutoManifest runs dry-run prepareManifestJournal (and releaseShippedChangeError) before validateManifest, so an invalid --earlier-merge-hash with --release-manifest in a guarded repo fails closed with RELEASE-SHIPPED-CHANGE-UNVERIFIABLE or RELEASE-WITHOUT-SHIPPED-CHANGE instead of FINALIZATION-AUTO-INPUT naming earlier_merge_hashes — impact-user-visible -> report only
> - M2 (finalization_auto_manifest_test.go:169-190, finalization_release_guard_test.go:359-378): auto-manifest test passes one --earlier-merge-hash without suite/modules.tsv or finalize --manifest round-trip, and validation test omits an unresolved-hex subtest and an earlier-merge package.json metadata-only subtest — impact-negligible -> report only
> ```
