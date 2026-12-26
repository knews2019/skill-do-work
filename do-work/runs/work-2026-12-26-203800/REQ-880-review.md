# Review of REQ-880 (round 1)

Reviewer: claude-opus-5-6 (medium). Verdict: request changes. Three blocking findings, all accepted by the coordinator after reading the stored replies.

- F1: the empty-queue answer of `roadmap` still prints the old header (scan date, scope) in some Gemini replies.
- F2: `verify-requests --against` still reports words and token cost in all 12 replies, and a scan summary in some.
- F3: `abandon` gives a bare `UR-011` as a result in 5 of 12 Gemini replies.

The checks passed because they allow 8 unexplained terms and do not look for these things. The builder tightens the checks first and then replaces the templates.

Not blocking: the old and the new round ran the same text, so they are a repeat and not a comparison. The guard of the abandon case does not read the files. The roadmap stories have no finished or stale work.

## Fix check

Reviewer: claude-opus-5-6 (medium). F1, F2 and F3 are repaired, judged by all 36 new replies. One new blocking finding.

- **F4, left open, `impact-negligible`:** the check `request_number_without_description` in the three new eval cases is too strict. It fails all six Gemini `abandon` replies, although a reader can follow them. It rejects the second mention of a number that is already described, and "the parent request (`UR-011`)". The coordinator had asked for a check this strict. Proposed statement: "Read the whole reply. Every REQ or UR number in it is put into words at least once, anywhere in the reply. For a REQ, the words say what the work is. For a UR, the words say what it is about, or that it is the parent, overall or larger request the work belongs to. A status alone, such as 'UR-011 stays open' or 'UR-011 is not finished yet', does not count as words for that number. Later repeats of a number already put into words are fine. Numbers that appear only inside a command, file name or path are exempt."

Not blocking:
- `roadmap.md` no longer names the remedy for a dependency cycle (edit `depends_on`, then set the status back to `pending`).
- `verify-requests.md` no longer asks the agent to say when a conflict is only possible.
- `roadmap.md` Step 0 and Output Format disagree on whether notes or the whole picture come first, and two removed section names are still in the text.
- The helper `format_checks` is copied into three `check.py` files and belongs in `eval_checks.py`.
