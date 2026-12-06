---
id: UR-226
title: 'Simplify the retire preview''s next-step summary'
created_at: 2026-12-06T21:06:13Z
requests: [REQ-831]
word_count: 102
---

## Summary

REQ-830 (the retire preview ends with a computed what-to-do-next summary) shipped in version 0.336.0 on 2026-12-06. The maintainer asked for a code review of it. The review found that the summary works on the real project and has four problems in its details: an open-question count that can give wrong advice, one assignment count that is too low, id lists too long to use, and action text that lost a useful route. The session recommended fixing them by deletion, and the maintainer sent the request below.

## Extracted Requests

- REQ-831 (simplify the retire preview's next-step summary): the whole request.

## Full Verbatim Input
> ```
> do-work capture-request: simplify the retire preview's next-step summary. Remove the open-question count: a baseline step says "create" when the area map names no rules file or the named file does not exist, and "finish" otherwise, and it carries the file path. Remove the id lists from next-step findings. For an assignment step, count a request as waiting only for assignment whenever missing areas are its only hold, even when its work items cite several guides. In the retire action, say that a shared guide can be fixed by listing it in one area row, and say where the member status entries live.
> ```
