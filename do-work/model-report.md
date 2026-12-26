# Model report

One row for each request that a run closed. The coordinator writes it when the request closes.

- **Tests first try:** "yes" when the first merge of the builder broke nothing in the coordinator's own test run.
- **Blocking:** accepted / raised. Accepted means that the coordinator checked the finding and it was right.
- **Minutes:** from dispatch to the merge of the first result, plus the minutes of the fix round. The wait for the shared test runs is not in it. The times are rounded and depend on the load of the machine.

| Request | Builder | Effort | Reviewer | Effort | Tests first try | Blocking | Fix rounds | Minutes | Remark |
|---|---|---|---|---|---|---|---|---|---|
| REQ-880 | Terra | high | Opus | medium | no | 3 / 3 | 1 | 17 + 12 | one finding of the fix check stays open |
| REQ-881 | Opus | high | Astra | medium | yes | 1 / 2 | 1 | 23 + 2 |  |
| REQ-882 | Astra | high | Opus | high | yes | 1 / 1 | 1 | 33 + 4 |  |
| REQ-883 | Astra | high | Opus | medium | yes | 2 / 2 | 1 | 9 + 8 | one of the two findings is from the coordinator |
| REQ-884 | Terra | medium | Opus | medium | yes | 0 / 0 | 0 | 1 |  |
| REQ-886 | Astra | high | Opus | high | yes | 0 / 0 | 0 | 14 |  |
| REQ-887 | Gemini Neon | medium | Astra | medium | yes | 0 / 0 | 0 | 2 |  |
| REQ-888 | Gemini Neon | high | Astra | high | yes | 1 / 1 | 1 | 8 + 2 |  |
| REQ-889 | Haiku | medium | Astra | medium | no | 1 / 1 | 1 | 2 + 1 | the finding is from the coordinator |
| REQ-890 | Luna | medium | Opus | medium | yes | 1 / 1 | 1 | 8 + 3 | left the repair uncommitted, the coordinator committed it |
| REQ-891 | Sonnet | high | Astra | high | no | 0 / 0 | 0 | 6 |  |
| REQ-892 | Sonnet | high | Astra | high | yes | 1 / 4 | 1 | 35 + 5 |  |
| REQ-894 | Opus | high | Astra | high | yes | 1 / 1 | 1 | 6 + 4 |  |
| REQ-898 | Opus | high | Astra | high | no | 3 / 4 | 1 | 25 + 6 |  |
| REQ-900 | Gemini Neon | high | Astra | medium | yes | 0 / 0 | 0 | 7 |  |
| REQ-905 | Gemini Neon | medium | Astra | medium | no | 3 / 3 | 1 | 6 + 4 |  |
| REQ-906 | Gemini Neon | high | Astra | high | no | 0 / 0 | 0 | 33 |  |
| REQ-907 | Sonnet | high | Astra | high | yes | 0 / 0 | 0 | 8 |  |
| REQ-908 | Astra | high | Opus | high | yes | 0 / 0 | 0 | 16 |  |
| REQ-915 | Terra | medium | Opus | medium | yes | 0 / 0 | 0 | 3 |  |
| REQ-916 | Terra | medium | Opus | medium | yes | 0 / 0 | 0 | 2 |  |
| REQ-917 | Terra | medium | Opus | medium | yes | 0 / 0 | 0 | 5 |  |
| REQ-893 | Opus | high | Astra | high | yes | 1 / 1 | 1 | 8 + 3 | the coordinator made the one-line repair |
| REQ-901 | Sonnet | high | Astra | high | yes | 3 / 4 | 1 | 9 + 9 | the fix check raised one more, declined |
| REQ-902 | Sonnet | high | Astra | high | yes | 3 / 4 | 1 | 40 + 6 | one finding of the fix check stays open |
| REQ-895 | Terra, then Opus | medium | Astra | medium | yes | 1 / 1 | 1 | 19 + 1 | Terra stopped early, Opus finished it; the coordinator made the repair |
| REQ-896 | Sonnet | high | Astra | high | yes | 2 / 2 | 1 | 18 + 3 |  |
| REQ-897 | Gemini Neon | high | Astra | high | yes | 3 / 3 | 1 | 20 + 5 |  |
| REQ-903 | Terra, then Astra | high | Opus | high | yes | 0 / 0 | 0 | 28 | Terra stopped early, Astra finished it |
| REQ-904 | Terra | high | Opus | high | yes | 2 / 2 | 1 | 14 + 4 | the repair changed one wrong sentence by mistake and put it back |
| REQ-909 | Astra | high | Opus | high | yes | 0 / 0 | 0 | 13 |  |
| REQ-910 | Astra | high | Opus | high | yes | 0 / 0 | 0 | 13 |  |
| REQ-919 | Terra | medium | Opus | medium | yes | 1 / 1 | 1 | 2 + 2 |  |
| REQ-920 | Opus | high | Astra | high | yes | 9 / 11 | 1 | 15 + 12 | three findings of the fix check stay open |
