# Suggest Next Steps

## Catch-up

End the briefing with **one** recommendation. Skip the usual footer and help line. Say “No further work” when the goal is settled and nothing remains. Otherwise give the smallest useful next step, with a copyable command using the actual target when applicable. Never execute it.

- Respect active claims and unfinished finalization. Suggest checking progress or resolving the outstanding issue before starting work.
- Suggest `do-work run REQ-NNN` only for ready, unclaimed work whose approach still fits, `do-work clarify` only for open decisions, and `do-work abandon REQ-NNN` only for obsolete work eligible for cancellation.
- For a changed plan, suggest a scoped addendum or replacement via `do-work capture-request: <specific change>`. If evidence is missing, recommend checking it first.

## Other Actions

**Intent:** After any do-work action completes, infer 2-3 next actions from what the action actually did and the current queue state, then suggest them as copy-pasteable `do-work <verb>` commands. Judge from the real outcome — an empty queue doesn't get a `run` suggestion, a clean tree doesn't get a `commit` suggestion, a domain of `ui-design` earns a `ui-review` suggestion where another domain wouldn't — rather than pattern-matching a fixed action-to-suggestion table.

## Format Constraints

- Render as a fenced block starting with `Next steps:`, one command per line, command left-aligned, a short gloss on the right, columns aligned.
- Suggest core commands from `SKILL.md`'s Routing table and extension commands from the owning sibling router. A capture suggestion is written `do-work capture-request: <text>`; extension commands use `do-work-board`, `do-work-knowledge`, or `do-work-toolbox` directly.
- Cap at 2-3 suggestions, ranked by relevance to what just happened and what's outstanding.
- Always close with: `do-work help` — full command reference.

**Example** (anchors the format only — not a template to reuse verbatim):

```
Next steps:
  do-work run                 Start processing the queue
  do-work clarify             Answer pending questions
  do-work roadmap             Survey what's left in the queue
```

## Non-Obvious Cases

Most actions have a next step inferable from what just ran (after `code-review`, suggest `run` only when critical findings were auto-queued, or `do-work capture "<complete finding line>"` when the maintainer chooses to promote a report-only finding; after `commit`, suggest `inspect` or `review-work`). The rows below are the ones where the *same* action leaves the queue in genuinely different states, and the right suggestion depends on which — getting it wrong here isn't a missed nicety, it actively misleads (e.g. suggesting `commit` before anything ran):

| After... | State | Suggest |
| --- | --- | --- |
| `capture-requests` | Every new REQ is `effort_estimate: effort-mechanical` | `do-work run-simple-reqs` — the batch is cheap enough to hand a smaller model, and it lists and estimates before running |
| `clarify` | Questions still pending | `do-work clarify` again, not `do-work run` — unanswered REQs won't be picked up |
| `clarify` | All answered | `do-work run` to process them |
| `run` | Questions were routed to a stakeholder REQ | Share the printed report path with that person — there is no do-work command for the human step; `do-work stakeholder-answers` once their reply is in hand |
| `run` | One unfinished finalization stopped on `FINALIZATION-AMBIGUOUS-SHARED-STATE` or `FINALIZATION-DISCOVERY-AMBIGUOUS`, and the user knows this checkout is the only writer | `do-work run-with-recovery` — make that ownership assertion explicitly and resume the run |
| `stakeholder-answers` | Overrides minted change REQs | `do-work run` to build the changes |
| `stakeholder-answers` | Questions still open | Nothing — waiting on a person isn't actionable here; the REQ stays blocked with its regenerated report |
