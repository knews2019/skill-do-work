# Product Requirements: Area Map

One row per feature area of the do-work suite. `covered` means the area's requirements file holds every rule of the area and has no open pending question. Written by `do-work-knowledge baseline` (`skills/do-work-knowledge/actions/baseline.md`). The suite-update area was the pilot, and kanban-board the second area. core-cli covers only the shared core of `do-work-cli` (owner ruling of 2026-12-05): its run loop, knowledge and toolbox commands belong to the work-pipeline, knowledge-base, ai-reports and maintainability-audit rows.

Two primes serve many areas: `_dev/primes/prime-action-files.md` and `_dev/primes/prime-shell-commands.md`. The owner decided on 2026-12-07 to list both in the work-pipeline row, because most REQs that name them changed the core actions. About one in four of those REQs changed another area. The owner accepted that their URs retire on the work-pipeline rules, because retired files stay in Git history. A REQ that names no prime is unmapped until the request table below assigns it an area, and `retire` holds its UR until then.

| Area | Requirements | Prime | Archived prime names | State |
| --- | --- | --- | --- | --- |
| suite-update | `docs/product-requirements/suite-update.md` | `skills/do-work/tools/prime-do-work-update.md` | `skills/do-work/tools/prime-do-work-update.md`, `tools/prime-do-work-update.md` | covered |
| core-cli | `docs/product-requirements/core-cli.md` | `skills/do-work/tools/do-work-cli/prime-do-work-cli.md` | `skills/do-work/tools/do-work-cli/prime-do-work-cli.md` | covered |
| kanban-board | `docs/product-requirements/kanban-board.md` | `skills/do-work-board/tools/queue-kanban/prime-do-kanban.md` | `skills/do-work-board/tools/queue-kanban/prime-do-kanban.md`, `tools/queue-kanban/prime-do-kanban.md`, `_dev/primes/prime-kanban-board.md` | covered |
| suite-releases | `docs/product-requirements/suite-releases.md` | `_dev/primes/prime-releases.md` | `_dev/primes/prime-releases.md` | covered |
| agy-usage | none | `skills/do-work-toolbox/docs/prime-agy-usage.md` | `skills/do-work-toolbox/docs/prime-agy-usage.md` | not covered |
| maintainability-audit | none | none | `skills/do-work-toolbox/tools/audit-metrics/prime-audit-metrics.md` | not covered |
| ai-reports | none | none | none | not covered |
| work-pipeline | `docs/product-requirements/work-pipeline.md` | none | `_dev/primes/prime-action-files.md`, `_dev/primes/prime-shell-commands.md` | covered |
| knowledge-base | none | none | none | not covered |

Areas with no prime: `maintainability-audit` (the toolbox audit actions), `ai-reports` (the `ai-report` actions and the report gallery), `work-pipeline` (the core actions that capture, run, review and close REQs), and `knowledge-base` (the `do-work-knowledge` actions).

| Request | Area |
| --- | --- |
