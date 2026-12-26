# Review of REQ-901 (round 1)

Reviewer: gpt-6.3-astra (high). Verdict: request changes. Three blocking findings, all accepted after a check in the code.

- F1: when a parent folder is replaced by a link after the check, `bkb-init` writes the files outside the knowledge base and reports success. The reviewer showed it twice: `docs/` sent 15 files outside the project, and `docs/kb/wiki` sent four files into a sibling folder. The old command refused both. The request says that a race test moves to the direct command; the builder had dropped it.
- F2: the guide still says that `garden` flags clusters under 3 and over 50 articles.
- F3: with an empty archive and no `implementation-history.md`, the decision-log prompt does not use the changelog, although it is the only source.

Not blocking: the prompt still infers alternatives and pushes by default. The request does not ask to change that.

The reviewer compared both programs on empty, partial and standalone folders: the same files and bytes.
