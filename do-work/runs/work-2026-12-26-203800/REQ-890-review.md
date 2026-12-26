# Review of REQ-890 (round 1)

Reviewer: claude-opus-5-6 (medium). Verdict: request changes. One blocking finding, accepted.

- F1: the core help menu still offers `prompts`, and the descriptions in the core and the toolbox router still promise prompts. `adr` is not in the core menu.

The direct way to the decision-log prompt keeps the safety rules: it asks before it works on `main` or `master`, never force-pushes, stops on open changes, and honours `--dry-run` and `--no-push`.

Not blocking:
- The knowledge router says that a prompt file is only data until an action adopts it. The `adr` row has no such step, so one clause should say that the shipped prompt is trusted.
- The prompt names a fourth alias, `architecture-decisions`, that the router does not list.
- No test pins the three names or the line in the core help.
