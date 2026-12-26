# Prime: Kanban Board Tool

> Read this before touching `skills/do-work-board/tools/queue-kanban/`. Prime files are
> low noise, high value: they point at the code that is the source of truth, and new
> lessons in this domain get added here so future sessions find them. This file is
> maintainer-side (`_dev/` is export-ignored) — nothing shipped may cite it.

`skills/do-work-board/tools/queue-kanban/` is a standalone Go module (its own `go.mod`, embedded `web/` frontend) that renders the `do-work/` queue as a Kanban board. It ships in the board module and is invoked by `do-work-board board` (`skills/do-work-board/actions/board.md`).

## Conventions

Before changing rendering or clipboard behavior, read [rendering and clipboard conventions](lessons-kanban-board.md#rendering-and-clipboard-conventions).

- **Versioning is folded into the skill.** The tool has no independent changelog — its changes get entries in the root `CHANGELOG.md` and a normal skill version bump, exactly like any action. (It was independently versioned through 1.1.0 before being vendored in; that history lives in `docs/decisions/records/adr-016-*`.)
- **Keep the parser in lock-step with the schema.** The board buckets tickets by the `status` vocabulary in `skills/do-work/actions/work-reference.md`; its parsed display fields must stay aligned with `skills/do-work-board/tools/queue-kanban/model.go`, and the Testing placeholders with `skills/do-work-board/tools/queue-kanban/testing.go`.
- **Write surfaces:** Moved to [kanban-board requirements](../../docs/product-requirements/kanban-board.md#only-the-testing-view-writes-project-files). Stale reservation markers are reaped by core's Go SessionStart hook (`do-work-cli session-start`); `skills/do-work/scripts/cleanup-req-reservations.sh` only forwards to it.
- **`verify` checks queue invariants only.** `_dev/tests/release-version-contract.sh` checks that a release agrees with itself. `verify` is wired into `skills/do-work/actions/forensics.md`; it reports and routes, while repairs belong to `skills/do-work/actions/cleanup.md`.
- **Board rendering has its own module, but deterministic scalar commands do not depend on it.** Timestamps, frontmatter reads, REQ numbers and version bumps belong to the build-on-demand core CLI; queue-kanban has no commands for them.
- **Live cache:** Moved to [kanban-board requirements](../../docs/product-requirements/kanban-board.md#time-based-fields-are-rebuilt-on-every-response).
- **Never commit build outputs.** The compiled `queue-kanban` binary is gitignored by `skills/do-work-board/tools/queue-kanban/.gitignore`; the `do-work-board static` artifact lands in `build/` at the repo root.
- **Repository HTML previews:** Moved to [kanban-board requirements](../../docs/product-requirements/kanban-board.md#html-files-open-on-their-own-origin).

- **Browser support:** the strict browser lane targets current stable Chromium. Chrome 141 is deprecated and is not a compatibility target, as confirmed in REQ-375 (Restore the strict browser lane on current Chromium). Record the exact build with browser evidence; a failed trial does not establish behavior across other browser releases.

## Traps

- [family: exact-basename-authority] A filesystem basename is authority before it is presentation: never trim or normalize it before deciding whether it reserves an ID. Canonical writers format the stored minimum-three-digit ID; compatibility readers accept only whole positive-numeric aliases, and documentation or fixtures that construct marker paths count as writers.

## Stakes

Owned by the shipped prime for the same tool: `skills/do-work-board/tools/queue-kanban/prime-do-kanban.md` § Stakes (status-driven column bucketing; the embedded client shared by `generate` and `serve`). Read that file's **Read first** and **Traps** with this one — it is the routing index, this file is the maintainer conventions. Not restated here; a second copy would drift.

## Lessons

See [`lessons-kanban-board.md`](lessons-kanban-board.md) — read it before changing what **Read first** or **Traps** name above.
