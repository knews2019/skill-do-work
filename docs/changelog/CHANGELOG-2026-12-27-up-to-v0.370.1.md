# Changelog Archive — 0.370.1 (2026-12-26)

This archive preserves the original release note. You can also read it on [GitHub](https://github.com/knews2019/skill-do-work/blob/main/docs/changelog/CHANGELOG-2026-12-27-up-to-v0.370.1.md).

- [Older release 0.370.0](./CHANGELOG-2026-12-27-up-to-v0.370.0.md)
- [Current changelog](../../CHANGELOG.md)

---

## 0.370.1 — Recovery Leaves Your Own Edits Alone (2026-12-26)

`recover` could put a private edit into a commit of an old request when the summary of that request named the same file. It now finishes only work that left its own record of an interrupted close.

- `doctor` names a finished request without a commit hash and shows the Git command to look for it. If an old record has no hash to find, commit an empty `commit:` line in it to stop the message.
- `recover-finalization` no longer has `--discover` and `--assume-sole-releaser`. Version 0.365.0 still has them.
