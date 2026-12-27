# Changelog Archive — 0.371.0 (2026-12-26)

This archive preserves the original release note. You can also read it on [GitHub](https://github.com/knews2019/skill-do-work/blob/main/docs/changelog/CHANGELOG-2026-12-27-up-to-v0.371.0.md).

- [Older release 0.370.2](./CHANGELOG-2026-12-27-up-to-v0.370.2.md)
- [Current changelog](../../CHANGELOG.md)

---

## 0.371.0 — Sixteen Shell Launchers Make Room for the Commands Behind Them (2026-12-26)

Sixteen scripts only started `do-work-cli` under an older name. They are gone, together with the unused command `fetch-archive`. `do-work update` and both `just` update recipes work as before. Version 0.365.0 still has all of them.

Run `tools/do-work-cli.sh --repo-root <project-root>` with the command on the right:

- `scripts/capture-screenshot.sh`: `capture-screenshot --staged --source <file> --destination <path>`, or `--keep-source`
- `scripts/cleanup-req-reservations.sh`: `cleanup-req-reservations`
- `scripts/run-blocked-check.sh`: `run-blocked-check --probe-file <file>`
- `tools/checks/archive-collision.sh`: `archive-collision REQ-NNN`
- `tools/checks/associate-files.sh`: `associate-files --paths-file <file>`
- `tools/checks/blanked-req-scan.sh`: `doctor`
- `tools/checks/preflight.sh`: `preflight`
- `tools/checks/record-commit-hash.sh`: `record-commit-hash --request-path <file> --implementation-hash <hash>`
- `tools/checks/scope-drift.sh`: `scope-drift --request-path <file>`. A request without a Scope section is now a usage error.
- `tools/checks/uncommitted-inventory.sh`: `uncommitted-inventory`
- `tools/do-work-update.sh`: `update-suite`
- `tools/fetch-upstream-archive.sh`: `install-suite` or `update-suite`, which fetch the archive themselves
- `tools/replace-text-section.sh`: `replace-section --target <file> --section-file <file>`
- `tools/select-simple-reqs.sh`: `next --simple`
- `tools/validate-suite-manifest.sh`: `validate-manifest --root <archive-root>`
- `tools/do-work-cli-preamble.sh`: nothing, call `tools/do-work-cli.sh --format text`
