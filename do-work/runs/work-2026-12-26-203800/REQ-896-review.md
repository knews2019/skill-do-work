# Review of REQ-896 (round 1)

Reviewer: gpt-6.3-astra (high). Verdict: request changes. Two blocking findings, both accepted.

- F1: a product rule still promises a normalized value and evidence for every field of a request. The typed record holds only the fields that a program reads now. The test that the rule names no longer compares with the full list.
- F2: the deleted screenshot test proved that after a race the file holds exactly the bytes of the winner. No test proves that for `capture-files`, although the request asks to move such a proof.

Not blocking, given to the builder with the repair: the comment at the recipe names a command that does not exist in a normal shell.

All eight cuts are right. The reviewer ran the tests of all 17 touched packages with the heavy part, completed a request in a scratch project, followed the guide to add a commit hash, and updated a scratch project from 0.365.0.
