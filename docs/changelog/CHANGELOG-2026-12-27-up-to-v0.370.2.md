# Changelog Archive — 0.370.2 (2026-12-26)

This archive preserves the original release note. You can also read it on [GitHub](https://github.com/knews2019/skill-do-work/blob/main/docs/changelog/CHANGELOG-2026-12-27-up-to-v0.370.2.md).

- [Older release 0.370.1](./CHANGELOG-2026-12-27-up-to-v0.370.1.md)
- [Current changelog](../../CHANGELOG.md)

---

## 0.370.2 — Cleanup Leaves Foreign do-work Folders Alone (2026-12-26)

`cleanup` no longer moves a folder named `do-work` from another place in the project into your queue. It names the folder in one warning and changes nothing in it.

- Loose `CONTEXT-*.md` files in the archive also stay where they are.
- Four maintainer notes about the Go tools are no longer installed. They stay in the suite repository, and version 0.365.0 still ships them.
