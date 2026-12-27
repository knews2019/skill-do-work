# Run Manifest — UR-258

Owner: req918-do-work | 2026-12-27T00:17:35Z
Status: consumed

The unscoped run found one request. The queue is empty.

## [REQ-918](../../archive/UR-258/REQ-918-capture-chosen-tinka-prototype-version.md)

Dispatched 2026-12-27T00:19:54Z. Closed 2026-12-27T00:42:34Z with `cleanup_complete`.

- `t3/build-the-tinka-capture-regression` at `1396ac54041f19992a924e4b95b4a7b2f3207339` merged as `f252918060b46315db0bc38eadbb9d7f1050f8ae`.
- `worktree-agent-REQ-918-prototype-choice` at `3fca35a40935497945acf995ffda7542c6a4b6a3` merged as `a6df7908fbf16649f177a144bcc7378c8ea580f1`.
- `worktree-agent-REQ-918-fixture-cli` at `4a7e8061f009c3cb45bfb967870f2251d8197755` merged as `9209ba8244e5e970eac8330922568f635258e2c6`.
- `worktree-agent-REQ-918-placement-pins` at `0aba40200306b889f9924eb5ac072df6368ffd6c` merged as `33caeec0ffa8aec60e4131f7a1760a490fb26842`.
- `worktree-agent-REQ-918-question-source` at `a5e1e0b5ee281a4885664ab62acd3f4245ac75dd` merged as `1f46c29ff56ea275a445a8e01664dcb825e8e0eb`.
- Release 0.387.0 committed as `27d393bf4b25a785cce9188720926205e7d3d85a`.

## Verification

The original suite passed 7 of 10 checks. The new suite passed all 10 in each of two capture scenarios, including after the question source check was tightened. Real Tinka tests covered design, revision, three input forms, ambiguity and placement-only pins. Both unmarked project checks skipped Tinka.

The maintainer suite and all six extended test groups passed. The independent review confirmed the missing placement pin was fixed. No decisions or follow-ups remain.
