# Product Requirements: Area Map

One row per feature area of the do-work suite. `covered` means the area's requirements file holds every rule of the area and has no open pending question. Written by `do-work-knowledge baseline` (`skills/do-work-knowledge/actions/baseline.md`). The suite-update area was the pilot, and kanban-board the second area. core-cli covers only the shared core of `do-work-cli` (owner ruling of 2026-12-05): its run loop, knowledge and toolbox commands belong to the work-pipeline, knowledge-base, ai-reports and maintainability-audit rows.

Two primes serve many areas: `_dev/primes/prime-action-files.md` and `_dev/primes/prime-shell-commands.md`. The owner decided on 2026-12-07 to list both in the work-pipeline row, because most REQs that name them changed the core actions. About one in four of those REQs changed another area. The owner accepted that their URs retire on the work-pipeline rules, because retired files stay in Git history. A REQ that names no prime is unmapped until the request table below assigns it an area, and `retire` holds its UR until then.

| Area | Requirements | Prime | Archived prime names | State |
| --- | --- | --- | --- | --- |
| suite-update | `docs/product-requirements/suite-update.md` | `skills/do-work/tools/prime-do-work-update.md` | `skills/do-work/tools/prime-do-work-update.md`, `tools/prime-do-work-update.md` | covered |
| core-cli | `docs/product-requirements/core-cli.md` | `skills/do-work/tools/do-work-cli/prime-do-work-cli.md` | `skills/do-work/tools/do-work-cli/prime-do-work-cli.md` | covered |
| kanban-board | `docs/product-requirements/kanban-board.md` | `skills/do-work-board/tools/queue-kanban/prime-do-kanban.md` | `skills/do-work-board/tools/queue-kanban/prime-do-kanban.md`, `tools/queue-kanban/prime-do-kanban.md`, `_dev/primes/prime-kanban-board.md` | covered |
| suite-releases | `docs/product-requirements/suite-releases.md` | `_dev/primes/prime-releases.md` | `_dev/primes/prime-releases.md` | covered |
| agy-usage | `docs/product-requirements/agy-usage.md` | `skills/do-work-toolbox/docs/prime-agy-usage.md` | `skills/do-work-toolbox/docs/prime-agy-usage.md` | covered |
| maintainability-audit | `docs/product-requirements/maintainability-audit.md` | none | `skills/do-work-toolbox/tools/audit-metrics/prime-audit-metrics.md` | covered |
| ai-reports | `docs/product-requirements/ai-reports.md` | none | none | covered |
| work-pipeline | `docs/product-requirements/work-pipeline.md` | none | `_dev/primes/prime-action-files.md`, `_dev/primes/prime-shell-commands.md` | covered |
| knowledge-base | `docs/product-requirements/knowledge-base.md` | none | none | covered |
| feedback-triage | `docs/product-requirements/feedback-triage.md` | none | none | covered |
| planning-notes | `docs/product-requirements/planning-notes.md` | none | none | covered |
| instruction-maintenance | `docs/product-requirements/instruction-maintenance.md` | none | none | covered |
| folder-structure | `docs/product-requirements/folder-structure.md` | none | none | covered |

Previously mapped areas with no prime: `maintainability-audit` (the toolbox audit actions), `ai-reports` (the `ai-report` actions and the report gallery), `work-pipeline` (the core actions that capture, run, review and close REQs), and `knowledge-base` (the `do-work-knowledge` actions).

On 2026-12-07 the owner chose to hold requests until their feature rules have a documented home. The four additional areas cover feedback triage, notes and ideas, instruction maintenance and folder checks. Their action files and tests supply routing, so these rows have no separate prime. Deep exploration (REQ-007) and cross-action guide coverage including slop-check (REQ-011) still need coverage before assignment.

| Request | Area |
| --- | --- |
| REQ-001 | work-pipeline |
| REQ-002 | work-pipeline |
| REQ-003 | ai-reports |
| REQ-004 | work-pipeline |
| REQ-005 | work-pipeline |
| REQ-006 | work-pipeline |
| REQ-008 | knowledge-base |
| REQ-009 | work-pipeline |
| REQ-010 | work-pipeline |
| REQ-012 | planning-notes |
| REQ-013 | work-pipeline |
| REQ-014 | work-pipeline |
| REQ-018 | work-pipeline |
| REQ-019 | knowledge-base |
| REQ-020 | work-pipeline |
| REQ-021 | work-pipeline |
| REQ-022 | suite-releases |
| REQ-023 | instruction-maintenance |
| REQ-024 | work-pipeline |
| REQ-025 | work-pipeline |
| REQ-026 | work-pipeline |
| REQ-027 | work-pipeline |
| REQ-028 | work-pipeline |
| REQ-029 | ai-reports |
| REQ-030 | work-pipeline |
| REQ-031 | work-pipeline |
| REQ-032 | work-pipeline |
| REQ-033 | work-pipeline |
| REQ-034 | work-pipeline |
| REQ-035 | work-pipeline |
| REQ-036 | work-pipeline |
| REQ-037 | work-pipeline |
| REQ-038 | work-pipeline |
| REQ-039 | work-pipeline |
| REQ-040 | kanban-board |
| REQ-041 | kanban-board |
| REQ-042 | work-pipeline |
| REQ-043 | work-pipeline |
| REQ-044 | work-pipeline |
| REQ-045 | work-pipeline |
| REQ-046 | work-pipeline |
| REQ-047 | work-pipeline |
| REQ-048 | work-pipeline |
| REQ-049 | work-pipeline |
| REQ-050 | kanban-board |
| REQ-051 | kanban-board |
| REQ-052 | kanban-board |
| REQ-053 | work-pipeline |
| REQ-054 | kanban-board |
| REQ-055 | work-pipeline |
| REQ-056 | work-pipeline |
| REQ-057 | work-pipeline |
| REQ-058 | work-pipeline |
| REQ-059 | work-pipeline |
| REQ-060 | work-pipeline |
| REQ-062 | work-pipeline |
| REQ-063 | work-pipeline |
| REQ-064 | work-pipeline |
| REQ-065 | work-pipeline |
| REQ-066 | work-pipeline |
| REQ-067 | work-pipeline |
| REQ-068 | work-pipeline |
| REQ-069 | work-pipeline |
| REQ-070 | work-pipeline |
| REQ-071 | work-pipeline |
| REQ-073 | work-pipeline |
| REQ-074 | work-pipeline |
| REQ-077 | work-pipeline |
| REQ-078 | work-pipeline |
| REQ-079 | work-pipeline |
| REQ-080 | work-pipeline |
| REQ-082 | work-pipeline |
| REQ-085 | work-pipeline |
| REQ-086 | work-pipeline |
| REQ-088 | knowledge-base |
| REQ-090 | suite-update |
| REQ-091 | work-pipeline |
| REQ-092 | work-pipeline |
| REQ-093 | suite-releases |
| REQ-094 | work-pipeline |
| REQ-095 | work-pipeline |
| REQ-096 | work-pipeline |
| REQ-097 | work-pipeline |
| REQ-098 | kanban-board |
| REQ-099 | work-pipeline |
| REQ-100 | work-pipeline |
| REQ-101 | work-pipeline |
| REQ-102 | work-pipeline |
| REQ-103 | work-pipeline |
| REQ-104 | work-pipeline |
| REQ-105 | work-pipeline |
| REQ-106 | work-pipeline |
| REQ-107 | kanban-board |
| REQ-108 | work-pipeline |
| REQ-109 | work-pipeline |
| REQ-110 | instruction-maintenance |
| REQ-113 | core-cli |
| REQ-114 | work-pipeline |
| REQ-121 | work-pipeline |
| REQ-125 | work-pipeline |
| REQ-126 | work-pipeline |
| REQ-127 | work-pipeline |
| REQ-128 | work-pipeline |
| REQ-129 | work-pipeline |
| REQ-130 | work-pipeline |
| REQ-131 | work-pipeline |
| REQ-135 | kanban-board |
| REQ-141 | knowledge-base |
| REQ-142 | suite-update |
| REQ-145 | work-pipeline |
| REQ-148 | work-pipeline |
| REQ-149 | suite-update |
| REQ-150 | suite-releases |
| REQ-151 | suite-update |
| REQ-152 | suite-update |
| REQ-153 | suite-update |
| REQ-154 | suite-releases |
| REQ-155 | suite-update |
| REQ-156 | suite-update |
| REQ-157 | suite-update |
| REQ-158 | suite-releases |
| REQ-159 | suite-update |
| REQ-160 | suite-update |
| REQ-161 | suite-releases |
| REQ-162 | suite-update |
| REQ-163 | suite-releases |
| REQ-165 | instruction-maintenance |
| REQ-166 | work-pipeline |
| REQ-167 | work-pipeline |
| REQ-168 | instruction-maintenance |
| REQ-169 | feedback-triage |
| REQ-170 | feedback-triage |
| REQ-171 | work-pipeline |
| REQ-181 | suite-update |
| REQ-188 | maintainability-audit |
| REQ-201 | ai-reports |
| REQ-302 | work-pipeline |
| REQ-311 | work-pipeline |
| REQ-377 | work-pipeline |
| REQ-427 | suite-update |
| REQ-533 | kanban-board |
| REQ-548 | suite-update |
| REQ-550 | core-cli |
| REQ-552 | core-cli |
| REQ-557 | core-cli |
| REQ-558 | core-cli |
| REQ-567 | suite-releases |
| REQ-574 | work-pipeline |
| REQ-584 | work-pipeline |
| REQ-631 | work-pipeline |
| REQ-709 | work-pipeline |
| REQ-713 | folder-structure |
| REQ-718 | work-pipeline |
| REQ-720 | work-pipeline |
| REQ-725 | knowledge-base |
| REQ-726 | ai-reports |
| REQ-732 | suite-releases |
| REQ-733 | ai-reports |
| REQ-734 | ai-reports |
| REQ-749 | ai-reports |
| REQ-750 | ai-reports |
| REQ-751 | ai-reports |
| REQ-752 | ai-reports |
| REQ-757 | ai-reports |
| REQ-764 | ai-reports |
| REQ-783 | core-cli |
| REQ-829 | work-pipeline |
| REQ-832 | work-pipeline |
