---
id: UR-256
title: 'Three new views and a colour setting for the queue board'
created_at: 2026-12-26T10:37:22Z
requests: [REQ-911, REQ-912, REQ-913, REQ-914]
word_count: 138
---
## Summary
The user saw three clickable concepts for the queue board and wants them on the real board. They become new views. The current views stay. The user leaves the choice of colours to the builder, and wants to be able to change it.

## Extracted Requests
| REQ | What it adds |
| --- | --- |
| REQ-911 | Board: add a Triage view that puts what waits on the user first |
| REQ-912 | Board: add a Split pane view with a list and an always-open detail pane |
| REQ-913 | Board: add a UR tracks view with one progress row per user request |
| REQ-914 | Board: add a colour setting for the three new views |

## Batch Constraints
- Batch: add only. Columns, By UR and URs only, and every other page, keep their look, controls, links and behaviour. Columns stays the view that opens first.
- Batch: the concept pages hold invented sample data. The new views show the real queue, and never a value the record does not have.
- Batch: statuses go to the same groups as in the four columns, so two views never disagree about a card. The group names may follow the concept.
- Batch: the board stays a viewer. No new view writes a project file or a status ("The tool writes project files in exactly three places" in `docs/product-requirements/kanban-board.md`).
- Batch: the live board and the static snapshot show the same views. The snapshot still opens from disk with no network, and `index.html` stays under 1 MiB.
- Batch: the shared text, domain and status filters, the Recently done window and the live timers work in each new view.
- Batch: before the view is called done, look at the built board with this repository's real queue and with a small, an empty and a filtered queue, in light and in dark, at a wide and a narrow width. Earlier board layouts built from a picture of one state needed two more rounds.
- Batch: write the new rules into `docs/product-requirements/kanban-board.md`, and update the board guide, in the same commit.
- Batch: pushing and publishing stay with the user.
- Order: REQ-911 first, because it builds the view switch. Then REQ-912 and REQ-913. REQ-914 last, because it needs the finished views.

## Full Verbatim Input
> ```
> given the concept can you add it to the dashboard?
> if yes, capture the request for it
> 
> [Attached picture: the Tinka board "Kanban UI — Round 1 alternatives" with the three concepts]
> 
> Follow-up message of the user:
> do not replace the current view, just add new views
> 
> Question asked during capture:
> The three concepts will become three extra views on the queue board, next to the current ones. Each concept has its own colours: Calm Editorial Triage is warm and light, Command Center is dark, UR Story-Track is cool and light. Today's board follows your computer's light or dark setting. Which colours should the new views use?
> Options: Board colours (Recommended) | Concept colours | Concept colours, light and dark
> 
> Answer of the user:
> experiment with colors use what you think it makes more sense, have it configurable
> ```
