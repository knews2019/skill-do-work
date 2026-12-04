# Product Requirements: Area Map

One row per feature area of the do-work suite. `covered` means the area's requirements file holds every rule of the area and has no open pending question. Written by `do-work-knowledge baseline` (`skills/do-work-knowledge/actions/baseline.md`). The suite-update area is the pilot.

`kanban-board` holds every rule of its area, but stays `not covered` until REQ-806 (live board cache rebuilds time-based fields) and REQ-807 (Testing API counts limits in characters) close its two Known gaps. Each of those REQs sets the row to `covered` when it closes the last gap.

Two primes stay out of every row because they serve many areas: `_dev/primes/prime-action-files.md` (named by 218 archived REQs) and `_dev/primes/prime-shell-commands.md` (named by 153). A REQ that names one of them is unmapped until the request table below assigns it an area, and `retire` holds its UR until then.

| Area | Requirements | Prime | Archived prime names | State |
| --- | --- | --- | --- | --- |
| suite-update | `docs/product-requirements/suite-update.md` | `skills/do-work/tools/prime-do-work-update.md` | `skills/do-work/tools/prime-do-work-update.md`, `tools/prime-do-work-update.md` | covered |
| core-cli | none | `skills/do-work/tools/do-work-cli/prime-do-work-cli.md` | `skills/do-work/tools/do-work-cli/prime-do-work-cli.md` | not covered |
| kanban-board | `docs/product-requirements/kanban-board.md` | `skills/do-work-board/tools/queue-kanban/prime-do-kanban.md` | `skills/do-work-board/tools/queue-kanban/prime-do-kanban.md`, `tools/queue-kanban/prime-do-kanban.md`, `_dev/primes/prime-kanban-board.md` | not covered |
| suite-releases | none | `_dev/primes/prime-releases.md` | `_dev/primes/prime-releases.md` | not covered |
| agy-usage | none | `skills/do-work-toolbox/docs/prime-agy-usage.md` | `skills/do-work-toolbox/docs/prime-agy-usage.md` | not covered |
| maintainability-audit | none | none | `skills/do-work-toolbox/tools/audit-metrics/prime-audit-metrics.md` | not covered |
| ai-reports | none | none | none | not covered |
| work-pipeline | none | none | none | not covered |
| knowledge-base | none | none | none | not covered |

Areas with no prime: `maintainability-audit` (the toolbox audit actions), `ai-reports` (the `ai-report` actions and the report gallery), `work-pipeline` (the core actions that capture, run, review and close REQs), and `knowledge-base` (the `do-work-knowledge` actions).

| Request | Area |
| --- | --- |
