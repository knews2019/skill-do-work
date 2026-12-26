# Prime: do-work update shortcut

`tools/do-work-cli.sh … update-suite` is the update implementation; the install transaction owns module/configuration reconciliation, and `actions/version.md` owns the agent's judgment and rendering contract. The product rules this code must keep (scope, version choice, confirmation, managed writes, verification and recovery) live in the [suite-update requirements](https://github.com/knews2019/skill-do-work/blob/main/docs/product-requirements/suite-update.md).

**Updating requires Go 1.24.0 or newer, or a host the prebuilt binary covers**; the `do-work-cli.sh` launcher builds with the toolchain when one is usable and otherwise fetches the checksum-verified prebuilt binary for the installed version before it runs anything.

## Read first

- `tools/do-work-cli.sh` — the canonical launcher: repository-root argv, toolchain validation, and dispatch to `update-suite`.
- `tools/do-work-cli/internal/suiteinstall/update_transaction.go` — the update transaction: shared-install refusal, fetch, extract, manifest validation, version comparison, in-process install delegation, post-update verification.
- `tools/do-work-cli/internal/suiteinstall/install_transaction.go` — trusted installed module, managed-configuration (Just section, agent-instructions section, hook composition), verification, and exact recovery transaction. The install transaction is authoritative for the current surface set; any list here is illustrative and must not be read as closed.
- `tools/do-work-cli/internal/managedsection/managed_section.go` — byte-preserving managed-section replacement for whichever marker pair the caller names, plus the no-Just reserved-recipe collision scanner in `just_definitions.go`.
- `tools/do-work-cli/internal/settingshooks/settings_hooks.go` — order-preserving settings composition; a consumer's key order is part of the contract.
- `actions/version.md` — canonical safeguards the update path must keep aligned with.

## Do not edit

Moved to [suite-update requirements](https://github.com/knews2019/skill-do-work/blob/main/docs/product-requirements/suite-update.md#exactly-the-managed-paths).

## Traps

- **The running binary sits inside a directory the install removes.** In the update flow the command lives at `.claude/skills/do-work/tools/do-work-cli/do-work-cli`, and the install replaces that whole module. Anything resolved relative to `os.Executable` must be read before the write phase, not after.
- **The board `justfile.template` must stay exactly one marked section.** The install passes the file itself as the new section, and the installed engine reads the template of the newer archive. So a line outside the markers blocks every update to that version.
- **The launcher's staleness check is mtime-based.** It rebuilds whenever any `*.go`, `go.mod` or `go.sum` is newer than the binary, and `cp -R` copies in readdir order. A fixture that needs no rebuild must set mtimes explicitly rather than rely on copy order.
- **The built binary is not suite content.** Go embeds the build directory, so two projects that build it under different paths hold different bytes for identical sources. Never compare it as installed bytes; filter it out of a diff's output by path, never with `diff -x do-work-cli`, which would also match the module directory of the same name.

## Stakes

- `do-work-cli/internal/suiteinstall/update_transaction.go` + `do-work-cli/internal/suiteinstall/install_transaction.go` — project-local update boundary
  Req: [updates only a project-local install](https://github.com/knews2019/skill-do-work/blob/main/docs/product-requirements/suite-update.md#updates-only-a-project-local-install), [choosing the version](https://github.com/knews2019/skill-do-work/blob/main/docs/product-requirements/suite-update.md#choosing-the-version), [one confirmation, after every guard](https://github.com/knews2019/skill-do-work/blob/main/docs/product-requirements/suite-update.md#one-confirmation-after-every-guard).
  Value: callers can update the suite while retaining consumer configuration outside owned spans; declining confirmation is a successful no-change result.
  Risk: accepting the diff discards dirty managed-module content; a gap in recovery leaves a half-installed suite. Rules: [a failed install restores everything](https://github.com/knews2019/skill-do-work/blob/main/docs/product-requirements/suite-update.md#a-failed-install-restores-everything).

## Lessons

See [`lessons-do-work-update.md`](lessons-do-work-update.md) — read it before changing what **Read first** or **Traps** name above.
