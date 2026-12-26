# Review of REQ-897 (round 1)

Reviewer: gpt-6.3-astra (high). Verdict: request changes. Three blocking findings, all accepted.

- F1: a wrong global option (`do-work-cli --bad bkb-init --kb kb2 --dry-run`) now suggests the bare recipe `just bkb-init`. The target and `--dry-run` are lost, so a person who pastes it could change something.
- F2: `QUALIFY-CLAIMED-PATH-MISSING` has no next step any more. The two old commands (`git diff --name-status` and `git status --short` for the path) showed the deleted file.
- F3: the product rule still promises the same result in text and JSON for every command, but `audit-metrics` refuses JSON now. Two maintainer texts still describe its typed data.

Not blocking: no test compares the 22 recipe names with the template; the reflection helper changes nested lists of the caller, which hurts nobody today; normalizing 25,000 findings takes 3.5 ms instead of 1.7 ms.

The reviewer compared 33 cases in text and JSON between the old and the new program. Every result keeps `rollback`, no list is null, and the audit tables are byte-identical. The refusal of JSON for `audit-metrics` is right, because nothing reads it.
