# Upstream suggestion for `knews2019/skill-do-work` — one answer must not release a request that still has open questions

**How to use this file:** paste everything below the horizontal rule into a Claude Code session opened in a
clone of `knews2019/skill-do-work`. It is written to be actionable cold, with no reference back to the
consumer repo it was authored in. Observed against **v0.355.3**; all line numbers are from that tag. Still
present in v0.359.0.

---

## Request

`answer` in `clarify` mode sets a request to `pending` when no open question is left, and keeps it at
`pending-answers` otherwise. It looks for the section with a plain text search for `## Open Questions`. When a
sentence earlier in the request mentions that heading, the search stops there, finds no open question and
releases the request. An agent can then build it without the user's other answers.

Please read the section with the parser the suite already has:

1. **`questionSectionBytes`** (`tools/do-work-cli/internal/publication/answer.go:856`): use
   `requestmodel.VisibleSections` instead of `bytes.Index`.

Nothing here changes the manifest, the answer format or the rules for the resulting status.

## What happened (reproducible)

Found by reading the code during an audit. No case in real use is known. Reproduced with v0.355.3 and v0.359.0
in an empty repo that holds one request file, do-work/queue/REQ-NNN-colour.md, with an id in place of NNN:

```markdown
---
id: REQ-NNN
title: Pick the colour
status: pending-answers
---
## What

The user still has to decide, see ## Open Questions.

## Requirements

- Use the chosen colour.

## Open Questions

- [ ] Which colour?
- [ ] Which size?
```

The manifest answers only the first question:

```json
{"operation":"answer","answer":{"request_path":"do-work/queue/REQ-NNN-colour.md",
 "expected_status":"pending-answers","mode":"clarify",
 "answers":[{"expected_line":"- [ ] Which colour?","outcome":"answered","summary":"blue"}]}}
```

| Probe | Result |
| --- | --- |
| Request as above | Exit 0, `status: pending`, `- [ ] Which size?` is still open |
| Same request without the words "see ## Open Questions" | Exit 0, `status: pending-answers` (correct) |

## Where the behaviour lives today

- `tools/do-work-cli/internal/publication/answer.go:856` (`questionSectionBytes`):
  `start := bytes.Index(body, heading)`. The first mention wins, also inside a sentence, a code fence or a quote.
- `tools/do-work-cli/internal/publication/answer.go:247`: `questionsAfterEdits := questionSectionBytes(document.BodyBytes())`.
  The new status depends only on this text.
- `actions/clarify.md` states the rule that breaks: "**Any remaining `- [ ]` wins.** If even one question is
  still open, the REQ stays `pending-answers`".
- `tools/do-work-cli/internal/requestmodel/visible_sections.go:47` (`VisibleSections`): already finds real
  headings, and skips fences, comments and indented headings.

## Proposed direction

Use the patch below. It also needs one test row in
`TestBuildAnswerPlanDerivesClarifyDispositionFromWholeRecord` (`answer_test.go:222`): two open questions, one
answered, in a body whose first section contains the sentence "Still to decide, see ## Open Questions." The
expected status is `pending-answers`. The row fails on the old code.

## Acceptance check

- The request above keeps `status: pending-answers` after the first answer, and gets `pending` after the second.
- The new test row passes, and fails when the patch is removed.
- Unchanged: a request without an Open Questions section behaves as before, because the function still returns the
  whole body then.

## Out of scope

- Other text searches in the package.

## Patch (tested locally)

Paths are relative to the package root. Apply from the repo root with `git apply --directory=skills/do-work`.
Tested on a clone of v0.359.0 together with the new test row: `go test ./internal/publication/
./internal/requestmodel/` passes. The full gate was not run.

```diff
diff --git a/tools/do-work-cli/internal/publication/answer.go b/tools/do-work-cli/internal/publication/answer.go
index 5761a2f..7ee447c 100644
--- a/tools/do-work-cli/internal/publication/answer.go
+++ b/tools/do-work-cli/internal/publication/answer.go
@@ -854,16 +854,12 @@ func nonTerminalDispositionEvidence(status string, questionSection []byte) strin
 }
 
 func questionSectionBytes(body []byte) []byte {
-	heading := []byte("## Open Questions")
-	start := bytes.Index(body, heading)
-	if start < 0 {
-		return body
-	}
-	section := body[start+len(heading):]
-	if next := bytes.Index(section, []byte("\n## ")); next >= 0 {
-		section = section[:next]
+	for _, section := range requestmodel.VisibleSections(body) {
+		if section.Name == "Open Questions" && section.HeadingIndent == 0 {
+			return body[section.Start:section.End]
+		}
 	}
-	return section
+	return body
 }
 
 func appendAnswerNotes(document *requestmodel.RequestDocument, notes []byte, lineEnding string) error {
```
