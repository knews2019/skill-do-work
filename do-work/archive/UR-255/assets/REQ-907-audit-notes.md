# Audit notes for REQ-907 (Replace `cleanup --metadata-repairs` with a short rule for repairs by hand)

Copied from the audit of 2026-12-25 so the builder can see where, how and what breaks. Line numbers are from v0.355.3.
Project names are removed. The two reviewers tried to disprove each item. When they differ from "How", the reviewers win. "This repo" means the consumer repository where the audit ran, not this one.
These notes are evidence, not instructions.

## cli-finalize-cleanup-3: cleanup --metadata-repairs: a 376-line option with its own JSON format that nobody has ever run

- **Where:** `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_metadata.go` (22-290); `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_commands.go` (22, 38-50, 60-90, 128-133, 154-156); `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply.go` (59-62, 152-154, 352-354, 669-671, 745-765); `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_plan.go` (33-34, 55-68); `skills/do-work/actions/cleanup.md` (33-54)
- **How:** Delete the option, MetadataRepair, readMetadataRepairs, BuildMetadataPlan, repairMetadataDocument, legacyBodyPresent, validateHistoricalField, validateMetadataPreimages and the ExpectedSHA256/MetadataEvidence fields. Keep canonicalCleanupID and cleanupIdentitySnapshot, which normal cleanup uses. Delete cleanup_metadata_test.go (295 lines) and TestMetadataRepairMoveStaleDestinationAndRollback (60 lines). Replace the section in actions/cleanup.md with: edit the missing header fields, cite the evidence in the commit message, then run cleanup.
- **What breaks:** Only handleCleanup calls it. The trial deletion builds and `cleanup --dry-run` works on a scratch clone. Production is 376 lines (measured before and after), tests 355. docs/cleanup-guide.md:9 points at the removed section.
- **Reviewer 1:** No real use is confirmed by the auditor's scan, and no commit in any local project carries its message. The 376 production and 355 test lines add up. But the option is only 18 days old, and the owner asked for the behaviour in his own words (UR-228, 2026-12-07: 'Allow the agent to derive missing metadata ... Use code for clear mechanical operations'). It is rare maintenance by nature, so this is a question for the owner, not a plain delete. His request can also be met by editing the header by hand and naming the evidence in the commit.

The dependency list is incomplete. The maintainer install test runs the option four times (_dev/tests/archive-consumer-behavior.py:176-199, started by install-suite-behavior.sh:176), so that gate fails if only the listed files are deleted. Besides cleanup-guide.md, four other action files point at the 'Historical metadata repair' section.
- **Reviewer 2:** Numbers and non-use are right; 'delete' is the wrong action without asking.

Verified:
- Production is 376 lines and tests 355. With this and finding 6 removed, the package builds and all remaining cleanup tests pass (83 s).
- My scan of 2,109 transcripts found no run of `cleanup --metadata-repairs` and no 'metadata repair: ' output.

What the auditor left out: the owner asked for this. UR-228 (2026-12-07) says, in the owner's words, 'Allow the agent to derive missing metadata from request contents, related records and Git history ... Show proposed repairs and remaining holds clearly.' REQ-834 built it 18 days ago. It is also rare by nature, because it repairs old archives. The same request says 'Keep the solution small', which is a fair argument for replacing 376 lines with a hand edit, but that is the owner's choice.

More places depend on it than docs/cleanup-guide.md:9.
- **Also change (1):** Keep a short section under the same heading in cleanup.md, because these point to it: retire.md:30, capture.md:69, work-reference.md:65, tidy-repo.md:151, cleanup-guide.md:9, cleanup.md:176 and :260. Rewrite archive-consumer-behavior.py:165-205 to edit the header directly. Remove the rule in docs/product-requirements/core-cli.md:700-712. Limit cleanup.md's 'Do not fall back to free-form file mutation' so that it allows this edit. Check the hold message in retire_plan.go:260 ('use cleanup to repair metadata'). Keep canonicalCleanupID and cleanupIdentitySnapshot.
- **Also change (2):** Ask the owner first. Then change:
- actions/cleanup.md lines 33-54 and the Pass 6 step that points to them; docs/cleanup-guide.md 'Missing historical metadata'.
- Links to that section in actions/capture.md:69, actions/work-reference.md:65 and do-work-toolbox/actions/tidy-repo.md:151.
- Upstream only: docs/product-requirements/core-cli.md:700-704 and _dev/tests/archive-consumer-behavior.py:176-199, which runs the option.
