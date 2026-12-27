# Changelog Archive — 0.366.1 through 0.369.1 (2026-12-26 – 2026-12-26)

Do-work release notes for this range, verbatim. This file is tracked in git but excluded from the distribution tarball, so a tarball install browses it on [GitHub](https://github.com/knews2019/skill-do-work/blob/main/docs/changelog/CHANGELOG-2026-12-27-up-to-v0.369.1.md).

- **Older:** [`CHANGELOG-2026-12-26-up-to-v0.366.0.md`](./CHANGELOG-2026-12-26-up-to-v0.366.0.md) — 0.347.0 through 0.366.0
- **Current:** [`CHANGELOG.md`](../../CHANGELOG.md)

---

## 0.369.1 — Suite Test Files Stay Out of Your Project (2026-12-26)

Installs and updates no longer copy the 236 Go test files and test data files of the suite into `.claude/skills/`. An update also removes the ones that an older version installed.

- If a check or recipe in your project runs `go test` inside `.claude/skills/`, remove that step. It would print "no test files", pass, and check nothing.
- Version 0.365.0 still ships the test files.

## 0.369.0 — The Board Program Loses Four Duplicate Commands (2026-12-26)

`next-req`, `next-version`, `now` and `frontmatter` are gone from the board program. No action or recipe used them.

- For the time and for request fields, use `do-work-cli now` and `do-work-cli frontmatter get`.
- `capture` gives out request numbers, and `do-work-cli release` writes versions.
- Version 0.365.0 still has the four commands.

## 0.368.0 — The Interview Tool Is Gone (2026-12-26)

The knowledge package no longer has the `interview` request, its template, its interviewer persona and the six `interview-*` commands and Just recipes. No project had ever started an interview.

- Files you already have under `do-work/interview/` stay as they are.
- Version 0.365.0 still has the tool.

## 0.367.0 — Narrate a Commit or a Question About the Repository (2026-12-26)

Ask for a narration of "the last commit", a commit hash or "Which files changed in the last commit?". The agent reads the Git history first and speaks a checked summary.

- Nothing in Git or in your files changes.
- Start with `text:` to have the exact words read aloud.

## 0.366.1 — Player Advice Stays Out of the Recording (2026-12-26)

A narration still speaks the next steps from its source. The advice about playback speed now appears once in the reply and is no longer spoken.
