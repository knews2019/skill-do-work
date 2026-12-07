# Planning notes and ideas

The [note action](../../skills/do-work-toolbox/actions/note.md) records informal next steps. The [scan-ideas action](../../skills/do-work-toolbox/actions/scan-ideas.md) proposes future work. Task capture follows the [work pipeline](work-pipeline.md#capture-and-verification).

## Notes

### Append the normalized note

- **Rule:** Strip surrounding whitespace, one leading add prefix and surrounding quotes through the canonical do-work-note command. Append a dated bullet to do-work/notes.md, creating its parent if necessary. Preserve existing bytes and duplicates. Empty normalized text returns usage without writing. Command failures are reported through the typed result.
- **Reason:** The notes file belongs to the user and a quick jot must not reorganize earlier thoughts.
- **Proof:** TestNormalizeNote and TestNoteDryRunAndAppendPreserveExistingBytes in the CLI toolboxcommands package.

### Keep notes lightweight

- **Rule:** The note action appends and confirms the line. It creates no request, starts no build and makes no commit. The user can later commit or edit the plain text file. The CLI's separately explicit dry-run and commit options retain their transaction semantics.
- **Reason:** Writing a reminder does not express a decision to implement it.
- **Proof:** Run the note action against a clean scratch repository. Expect one dated bullet, unchanged HEAD and no new UR or REQ. TestNoteDirtyGuardAndExactCommit checks the direct CLI's explicit commit boundary.

### Show active bullets

- **Rule:** Roadmap and the board display notes after stripping HTML comments and retaining bullet lines. A heading or commented-out bullet stays out of the displayed notes.
- **Reason:** Readers need the active reminders without the user's file organization or parked entries.
- **Proof:** Put a heading, prose, a visible bullet and a commented bullet into notes.md. Generate the board and run roadmap. Expect only the visible bullet in their notes.

## Ideas

### Ground the scan in current work

- **Rule:** Read project guidance, the recent five to ten completed requests, pending work and relevant code signals. Honor a topic, directory or around-topic focus. Skip ideas already covered by queued or recent work. Each remaining idea cites a concrete opportunity.
- **Reason:** Ideas are useful when they reflect this project's current needs.
- **Proof:** Scan a focused folder with one queued improvement and one uncovered stub. Expect the uncovered opportunity with its path and no duplicate queue suggestion.

### Present a ranked set for capture

- **Rule:** Give each idea a title, category, concrete reason, size and confidence. Use the action's S, M and L size bands and high, medium or low confidence. Rank by confidence and impact, include only relevant categories and aim for eight to fifteen ideas with fewer when evidence is sparse. Print capture suggestions and let the user choose.
- **Reason:** A short, comparable set helps the owner decide what deserves actual work.
- **Proof:** Run scan-ideas on a small fixture with two genuine opportunities. Expect a short evidenced report and byte-identical project files.

