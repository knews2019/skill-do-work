---
id: UR-255
title: 'Slop audit of 2026-12-25: the cuts that needed a yes'
created_at: 2026-12-25T18:17:31Z
requests: [REQ-906, REQ-907, REQ-908, REQ-909, REQ-910]
word_count: 304
---
## Summary
UR-254 captured the findings of a code audit and held some back for the user. The user agreed to four of them on 2026-12-25. The launchers became two requests, because the second half needs a new output option first.

| Finding | Where it went |
| --- | --- |
| C8 | REQ-906 (Remove the portfolio and video tool) |
| T11 | REQ-907 (Replace `cleanup --metadata-repairs` with a short rule for repairs by hand) |
| T2 | REQ-908 (Remove the shell launchers that nobody starts and the `fetch-archive` command) |
| T2 | REQ-909 (Call `do-work-cli` directly instead of the last ten launchers) |
| T6 | REQ-910 (Raise the minimum Go version of the CLI from 1.24 to 1.25) |

## Kept Without a Request
These held findings change nothing now. The gain is small, or they protect something.

- `stray-check` stays a command of its own (T10). It found real leftovers.
- The 43 `just` recipes stay (T3). They are the documented way to run a command without an agent, and use on other computers is unknown.
- The restore of old files after a failed board export stays (T8). `kanban-board.md` promises it.
- The checks after an install stay (T6). One of them finds a broken Justfile that nothing else finds.
- The eight personas of the knowledge base stay (T7). One wiki in daily use reads its `agents/` folder.
- The removal code for the old `pipeline-guard` hook stays (T1). An update from a version before 2026-08-08 may still need it.

## Batch Constraints
- One release per REQ, so each cut can be refused or reverted alone.
- These requests come after the ones of UR-254, because several change the same files.

## Full Verbatim Input
> ```
> Answers of the user on 2026-12-25 to three questions about the findings that UR-254 held back.
> 
> Question 1: Two more features have hardly been used, but you once asked for them or used them, so I did not write a ticket for them. Which of the two may get a removal ticket? Git history keeps the code in any case.
> Answer: Portfolio and video tool (Recommended), Repair of old records (Recommended)
> - Portfolio and video tool: The commands present-work and present-video. Value: 539 lines less in every project. Risk: no other command writes a portfolio of all finished work or makes such videos.
> - Repair of old records: The option cleanup --metadata-repairs. Value: 395 lines less. Risk: an agent then makes such repairs by hand, with fewer automatic checks.
> 
> Question 2: The do-work suite ships about 26 small shell scripts, for example do-work-update.sh. They only start the main do-work program under an older name. An earlier decision of yours keeps them so that old calls still work. May they go?
> Answer: Remove them (Recommended)
> - I write a ticket that first changes every text that names a script, then deletes the scripts and an unused download command. Value: about 750 lines less. "do-work update" and "just do-work-update" still work. Risk: a script of your own on another computer that calls one of them would fail.
> 
> Question 3: The do-work program carries extra code so that it can also be built with Go 1.24. The do-work board already needs Go 1.26. May the support for Go 1.24 end?
> Answer: End the support (Recommended)
> - I write a ticket that raises the minimum to Go 1.25. Value: 243 lines less. A computer with older Go downloads the ready-made program from GitHub instead. Risk: an old computer without internet access could not run a new do-work version.
> ```
