# Review of REQ-895 (round 1)

Reviewer: gpt-6.3-astra (medium). Verdict: request changes. One blocking finding, accepted.

- F1: the shortened comment above the forecast in `timeline.go` lost a rule. The forecast includes requests that are reserved for a person, although the work loop skips them. A developer could copy the filter of the work loop and make the forecast too short.

Not blocking, repaired in the same commit: two comments said that the board never groups by effort. The Timeline takes its medians per effort.

The reviewer ran the board tests with JavaScript and the real browser (172.9 s, green), `gofmt` and `go vet`.
