# Review of REQ-892 (round 1)

Reviewer: gpt-6.3-astra (high). Verdict: request changes. Four blocking findings, one accepted (F3).

- F3 (accepted): when `SessionStart` holds only the old memory hook, or is an empty list, the install deletes the key and adds it again at the end. The rule "Settings composition keeps the project's settings" promises to keep the order. The rule text also does not name the two old memory hooks.
- F1 (declined): the first update from 0.365.0 leaves the two old hook entries, because the old program runs that update. True, and the builder reported it (D-04). The request says to delete the `hooks/` folder, the trial never started, and no project has these hooks. A missing script shows an error line and does not stop a session. The release note names the two entries to delete by hand.
- F2 (declined): a user hook such as `backups/.claude/skills/do-work-knowledge/hooks/memory-stop-capture.sh.local` would be removed too. The same way of matching has served the older pipeline guard for months, and nobody runs a hook from such a path.
- F4 (declined): the events `inject` and `capture` count differently now. Only the removed memory engine wrote them. The ledger of a knowledge base holds `query`, `ingest` and `hit_cited`. On this repository's wiki the reviewer got the same evidence as with 0.365.0.

The reviewer also proved: both modules build, the audit works under its new name, cleanup runs after an update, and broken settings are refused without a change.

## Fix check

Same reviewer: approved. Eight real installations in scratch projects covered the four cases. `SessionStart` keeps its place, `Stop` behaves as before, and a second installation changes nothing. The reviewer named no fact against the three declined findings.
