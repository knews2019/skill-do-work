# Suggest Next Steps

## Catch-up

End the briefing with **one** recommendation. Say “No further work” when the goal is settled and nothing remains. Otherwise give the smallest useful next step, with a copyable command using the actual target when applicable. Never execute it.

- Respect active claims and unfinished finalization. Suggest checking progress or resolving the outstanding issue before starting work.
- Suggest `do-work run REQ-NNN` only for ready, unclaimed work whose approach still fits, `do-work clarify` only for open decisions, and `do-work abandon REQ-NNN` only for obsolete work eligible for cancellation.
- For a changed plan, suggest a scoped addendum or replacement via `do-work capture-request: <specific change>`. If evidence is missing, recommend checking it first.

## Other Actions

End the reply with the **one** step you recommend. Judge it from what the action really did and from the queue as it is now: an empty queue gets no `run`, a clean tree gets no `commit`, and only a `ui-design` change earns a `ui-review`. Never execute it.

- Say in one plain sentence what the step gives the user. Then put the command alone in a code block, with the actual target filled in. Nothing comes after the block.
- When the next step is something only the user can do (a login, a deploy, a look at the page), name that act instead of a command. When nothing is left to do, say so and give no command.
- Real follow-ups that remain come before the recommended step, each in one line with its command. A command that only shows or explains something is not a follow-up.
- Take core commands from `SKILL.md`'s Routing table and extension commands from the owning sibling router. A capture suggestion is written `do-work capture-request: <text>`; extension commands use `do-work-board`, `do-work-knowledge`, or `do-work-toolbox` directly.

## Non-Obvious Cases

Most actions have a next step inferable from what just ran (after `code-review`, suggest `run` only when critical findings were auto-queued, or `do-work capture "<complete finding line>"` when the maintainer chooses to promote a report-only finding; after `commit`, suggest `inspect` or `review-work`). The rows below are the ones where the *same* action leaves the queue in genuinely different states, and the right suggestion depends on which — getting it wrong here isn't a missed nicety, it actively misleads (e.g. suggesting `commit` before anything ran):

| After... | State | Suggest |
| --- | --- | --- |
| `capture-requests` | Every new REQ is `effort_estimate: effort-mechanical` | `do-work run-simple-reqs` — the batch is cheap enough to hand a smaller model, and it lists and estimates before running |
| `capture-requests` | Any other new REQ | `do-work run UR-NNN` — it builds exactly what was just written down. Say before it that nothing is built yet |
| `clarify` | Questions still pending | `do-work clarify` again, not `do-work run` — unanswered REQs won't be picked up |
| `clarify` | All answered | `do-work run` to process them |
| `run` | Questions were routed to a stakeholder REQ | Share the printed report path with that person — there is no do-work command for the human step; `do-work stakeholder-answers` once their reply is in hand |
| `run` | One unfinished finalization stopped on `FINALIZATION-AMBIGUOUS-SHARED-STATE` or `FINALIZATION-DISCOVERY-AMBIGUOUS`, and the user knows this checkout is the only writer | `do-work run-with-recovery` — make that ownership assertion explicitly and resume the run |
| `stakeholder-answers` | Overrides minted change REQs | `do-work run` to build the changes |
| `stakeholder-answers` | Questions still open | Nothing — waiting on a person isn't actionable here; the REQ stays blocked with its regenerated report |
