# Review of REQ-902 (round 1)

Reviewer: gpt-6.3-astra (high). Verdict: request changes. Three blocking findings, all accepted after a check in the code.

- F1: a request whose status holds only blanks is parked by the board, but neither `doctor` nor `queue-kanban verify` reports it. The old board check did.
- F2: the warnings go into the page data with absolute paths, for example for two files with the same request number. The leak is older than this request, but the request asks that no private path gets into the page, and the new test did not see it.
- F3: the work guide still sends the user to `do-work verify` for two captures with the same number. The forensics action and one product rule still say that the board check covers release checks.

Not blocking:
- An undatable commit still appears as written in the reason for a completion anomaly. An existing test pins that.
- Two comments carry an old count of check categories. `TimeSource` in the calendar has no reader any more. Both went to the builder as optional.

All other requirements are met: release check, 18 unread fields, graph, shared helpers, test-only guards, status colours, dead functions, timer. The reviewer ran 88 JavaScript tests, the doctor tests and both builds.

## Fix check

Reviewer: gpt-6.3-astra (high). F1, F2 and F3 are repaired, each repeated with a fixture. One new blocking finding, which the coordinator confirmed in the code.

- **F4, left open, `impact-negligible`:** the repair of F2 sends every warning through the filter for absolute paths. That filter also takes a lone `/` for a path. The page now shows "Needs input <path outside this repository> Blocked" instead of "Needs input / Blocked" in the warning for a request with an unknown status. The command line shows the right text. Proposed repair, one line in `generate.go`: `remainingAbsolutePath` asks for at least one character after the slash, with a test that keeps `Needs input / Blocked`.

The rule of this run is one fix round per request, so REQ-902 closes as `completed-with-issues`.
