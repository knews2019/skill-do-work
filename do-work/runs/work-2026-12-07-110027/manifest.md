# Archive maintenance run

Scope: UR-228, intelligent archive maintenance across installed repositories.

All implementation and review work is complete. The request records and their canonical finalization results carry completion status and commit provenance.

- REQ-834: supported missing metadata and misplaced member repair; release 0.339.0, finalization 5d3b4fe6.
- REQ-835: standalone retirement with existing safeguards; release 0.340.0, finalization 10ad0dfc.
- REQ-837: preserved legacy parser fixture bytes outside documentation scans; release 0.338.1, finalization f3cfbe2a.
- REQ-839: independent historical browser fixtures and precise live-command scanner scope; release 0.340.1, finalization 62527151. Full original bytes and browser assertions preserved.
- REQ-836: installed-consumer verification, including sufficient/conflicting/missing evidence, archive preservation, exact deletion, ID continuity, show and Git revert. No maintainer-test version bump.

Final project gate passed in 216.68s. All six heavy lanes executed and passed without skips at 352a30a4a5570da2c08b82e4ab18bf98fbef6bb3: JavaScript 7s, browser 51s, CLI integrations 173s, staged skills 29s, updater 70s, installer 42s. Independent reviews accepted implementation and the scanner remediation without open findings.

The initial final drain identified a historical fixture falsely included in the live-command scan. Exact retry reproduced it; the small collector correction and its positive/negative controls passed review and all required checks. Detailed evidence remains in this run directory and the completed request records.

Foreign UR-229 / REQ-838 and inbox work were excluded and preserved. No push or real request retirement was performed. Installation testing used disposable consumer repositories.
