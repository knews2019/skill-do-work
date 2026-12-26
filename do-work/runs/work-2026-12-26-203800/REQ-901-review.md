# Review of REQ-901 (round 1)

Reviewer: gpt-6.3-astra (high). Verdict: request changes. Three blocking findings, all accepted after a check in the code.

- F1: when a parent folder is replaced by a link after the check, `bkb-init` writes the files outside the knowledge base and reports success. The reviewer showed it twice: `docs/` sent 15 files outside the project, and `docs/kb/wiki` sent four files into a sibling folder. The old command refused both. The request says that a race test moves to the direct command; the builder had dropped it.
- F2: the guide still says that `garden` flags clusters under 3 and over 50 articles.
- F3: with an empty archive and no `implementation-history.md`, the decision-log prompt does not use the changelog, although it is the only source.

Not blocking: the prompt still infers alternatives and pushes by default. The request does not ask to change that.

The reviewer compared both programs on empty, partial and standalone folders: the same files and bytes.

## Fix check

Reviewer: gpt-6.3-astra (high). F2 and F3 are repaired. F1 is repaired for every folder inside the project: both swaps of the first review and eight more stop with no file written.

- **Rest of F1, declined by the coordinator as blocking, `impact-negligible`:** the user names a target outside the project (`--kb ../docs/kb`), and in the moment between the check and the writing somebody renames `docs` and puts a link in its place. The old command refused. The new one writes the 15 files into the renamed original folder and reports success. No file goes through the link, nothing is overwritten, and the files land in the folder that was checked. This needs an exchange of a folder outside the project within milliseconds, so it does not justify a second fix round. Proposed repair, when wanted: start from the root of the Git repository that holds the target.

Not blocking: the guide says that `defrag` splits a cluster above 40 articles; the action proposes the split and applies it after approval.
