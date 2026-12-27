# Changelog Archive — 0.369.2 (2026-12-26)

This archive preserves the original release note. You can also read it on [GitHub](https://github.com/knews2019/skill-do-work/blob/main/docs/changelog/CHANGELOG-2026-12-27-up-to-v0.369.2.md).

- [Older releases from 0.366.1 through 0.369.1](./CHANGELOG-2026-12-27-up-to-v0.369.1.md)
- [Current changelog](../../CHANGELOG.md)

---

## 0.369.2 — One Direct Check for the List of Suite Packages (2026-12-26)

The installer compares `suite/modules.tsv` with the four rows it may contain, in any order. A missing, extra, repeated or changed row is still refused before any file is written. Version 0.365.0 still has the 13 separate error messages.
