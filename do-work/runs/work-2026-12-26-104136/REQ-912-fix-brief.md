# Fix brief for REQ-912 (the one repair round)

The first build is merged locally as `1c635a9f2`. The review asks for changes because of F1. Continue on the same branch and worktree, under the same two briefs. The branch head is `5894c1770`: the orchestrator put the Clear rule into `web/board-filters.js`, which is now in scope. Your first hand-back is `REQ-912-handback-1.md` in this folder.

Repair these. Test first for F1, F2 and F3.

1. **F1, the reason for this round.** On windows up to 1280 px wide, Full record pushes the list off the screen: the 620 px drawer leaves the board 650 px or less, the phone layout starts, and the left part takes the full width and about 600 px of height. Wanted: with the drawer open, the selected line and several lines around it are visible at 1024, 1100, 1280 and 1366 px width and 800 px height, also when the drawer was made wider by hand. Prefer a small rule that gives the list the room over a third layout. When a status or a UR is chosen, the reader must still see that the list is narrowed. Pin it in the browser test at 1280 px.
2. **F2.** The highlighted line and the open drawer can be two different cards. Case 1: open the full record of one card, type a filter without a match, clear it. Case 2: open a record in Columns, then switch to Split pane. Wanted: when the drawer shows a REQ that is a visible line, that line is the selected one.
3. **F3.** A `blocked` card that also waits for another request shows only "Waits for". A card that waits and is kept for another session loses "Kept for". Show each reason that the record has. The cause is the either/or in `appendTriageHoldReason`, so Triage gets the same repair.
4. **F4.** The checklist count says "0 of 6 done" on finished cards. Use "ticked", because that is what the record says.
5. **F5.** `docs/product-requirements/kanban-board.md:255` says "The live board redraws by itself". Line 656 says the opposite, and line 656 is right. Give the true reasons for a redraw: a filter, the time window, a saved testing record.
6. **F6.** The tooltip on a line's time does not tick with the line. Make it tick or leave it out, whichever is less code.

The review's screenshot of F1: `/private/tmp/claude-501/-Users-t2-2code-skill-do-work2/6c2cc0b8-65b5-47a3-9559-af96dda6bbc9/scratchpad/review-912/shots/1280-drawer.png`

Look at real screenshots of the drawer at 1024, 1280 and 1440 px, in light and dark, before you hand back. Run the same checks as before, the independent ones at the same time. Write the new hand-back to `REQ-912-handback.md` in this folder. Carry the `##` sections of the first one forward and bring them up to date, so that it stands alone (its Decisions D-01 to D-11 keep their numbers).
