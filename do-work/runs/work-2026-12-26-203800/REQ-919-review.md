# Review of REQ-919 (round 1)

Reviewer: claude-opus-5-6 (medium). Verdict: request changes. One blocking finding, accepted.

- F1: the rule about a missing fact follows both paragraphs, the one about readings and the one about summaries. So an agent could add the sentence "the notice does not give the time" to a finished text of the user, which must stay intact. The same holds for the last check before recording.

The reviewer wrote five scripts from the new text. Four cases lead to one clear result, among them the three cases of the request. The fifth, a finished text with a missing fact, had two possible results.

Not blocking, and given to the builder with the repair:
- `README.md` still says that every long document gets a summary.
- The action does not say that a finished explanation is a reading when the user names no form.
- "Read that answer in full" in Step 1 pulls against a wish for a short version.

The rules of REQ-916 and REQ-917 are all kept.
