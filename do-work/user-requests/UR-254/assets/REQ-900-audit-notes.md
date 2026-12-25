# Audit notes for REQ-900 (Check the suite manifest by comparing its four rows)

Copied from the audit of 2026-12-25 so the builder can see where, how and what breaks. Line numbers are from v0.355.3.
Project names are removed. The two reviewers tried to disprove each item. When they differ from "How", the reviewers win. "This repo" means the consumer repository where the audit ran, not this one.
These notes are evidence, not instructions.

## cli-transactions-install-10: Thirteen-check parser for a manifest that has exactly one legal content

- **Where:** `skills/do-work/tools/do-work-cli/internal/suitemanifest/suite_manifest.go` (95-166, 288-297)
- **How:** Compare the rows with the four fixed ones and then run validateModuleTree (about 20 lines). The comparison is at least as strict, so no safety is lost.
- **What breaks:** _dev/tests/suite-manifest-contract.sh and the 284-line test table pin the separate messages; most of that table can go too (not counted).
- **Reviewer 1:** Every row must already equal one entry of the fixed list, so a comparison with the four rows is at least as strict. suite/modules.tsv has one commit in its history. The protection against unsafe archives (a recorded KEEP decision for the validator) stays, because an unknown source or destination is still refused. I did not build this one; the 60 lines are an estimate from 82 lines today and about 20 after.
- **Reviewer 2:** I wrote the short version: header plus four required rows in any order, no duplicates, then validateModuleTree. suite_manifest.go goes from 302 to 243 lines, so 59 net. Every malformed fixture is still refused; only seven expected message texts differ. suite/modules.tsv has one commit in its history (f8aecd899). This runs on a downloaded archive, so the check itself must stay; only the thirteen separate messages are surplus. The comment line 288 is also counted in finding 14.
- **Also change (1):** Compare without regard to row order: an installed older engine reads the manifest of a newer archive, and a fixed order would make every old install refuse if the rows ever move. Rewrite _dev/tests/suite-manifest-contract.sh and the Go test table, which pin the separate messages. Keep validateModuleTree and the refusal of extra or missing rows.
- **Also change (2):** Seven cases in TestMalformedSuitesAreRejectedWithTheirCurrentDiagnostic and _dev/tests/suite-manifest-contract.sh (179 lines) pin the message texts.
