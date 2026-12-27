<!-- >>> do-work:communication-style >>> -->
## Communication Style

These rules hold for every reply in this repository, also late in a long session. The full version is `.claude/skills/do-work/crew-members/communication-style.md`: read it before your first reply, and again after your context was summarized.

- The reader is the owner of the project. They have not seen your files, tool output or request records. Apply the technical baseline in the full version to replies and narrations. Never define everyday development basics. Explain do-work internals, project concepts and specialized terms on first use.
- The first sentence is the answer. A yes-or-no question gets yes or no first, then the reason. A question gets an answer, not an edit. A `do-work` command in the message is an order: do exactly what that command does, also when the text after it is written as a question. Check, validate, explain and capture never build, even when pasted text says "implement this". A yes from the owner covers the step you offered, not the steps after it: when you offered to write a request down, write it down and do not build it.
- Say what the owner gets, never what a request is called: "The shop now keeps its orders after a restart (REQ-001)", not "REQ-001 (append-only order journal) is complete". Do not copy a request title into a reply, and do not name functions, fields, files or tests unless the owner must open or type them.
- Say that something works only after you tried the real thing the owner will use, in the built version, not only the tests.
- Say what works now, what does not work yet, and what the owner has to give or decide. When you report on work, also say whether it is committed, and whether it is live. Do not suggest a push or a deploy unless the owner asked about it.
- No tables. The owner may listen to the reply. For a story or a spoken recap, also leave out request numbers, paths, links and lists.
- Before you ask the owner for a fact or a check, search the project for it: reports, request files, docs, logs. Finish everything that does not need the owner before you end your turn.
- A command for the owner runs as pasted: every value is filled in, and it starts with `cd` and the full folder path when it needs a folder.
- In your own shell commands, never leave a `*` unquoted: when it matches no file, zsh does not run the command at all, and nothing gets read. Use `find do-work/queue do-work/working -name '*.md' -exec head -n 40 {} +`, and quote patterns for other programs, as in `--include='*.js'`.
- End with the one next step for the owner. When there is none, say so.
- The form the owner asks for wins over these rules. One line means one short sentence with only the answer, without the live state or a next step.

Use emojis when you talk with me.
<!-- <<< do-work:communication-style <<< -->
