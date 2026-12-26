# Review of REQ-898 (round 1)

Reviewer: gpt-6.3-astra (high). Verdict: request changes. Four blocking findings raised, three accepted.

- F1 (declined): a hand-written release manifest can now name a file inside an installed copy. The audit note `cli-publication-state-6` asks to remove this check, because it compared the manifest only with itself. The check for forgotten mirrors stays, and `work-reference.md` still tells the agent not to do it.
- F2 (accepted, smaller): old manifests with `stakeholder_report` or `stakeholder_terminal` are refused. They are now accepted and ignored for one release, and the result says so. `override_creates` and `override_folds` stay refused, as before.
- F3 (accepted): `contracts/core-checks.sh` asks for a phrase that the change removed from `work-reference.md`.
- F4 (accepted): a stakeholder note that contains a heading name puts the no-change line into the wrong section.

Not blocking, and older than this change: when a tracked file is deleted, another program creates it again and the commit hook then fails, the rollback in `git_transaction.go` removes that new file. No caller does this today.

## Fix check

Reviewer: gpt-6.3-astra (high). Verdict: approve. F2, F3 and F4 are repaired. 120 trial placements of a line in a section passed.

Not blocking, and older than this change: when a section is missing and the document ends inside a code block that was never closed, the new section lands inside that block.
