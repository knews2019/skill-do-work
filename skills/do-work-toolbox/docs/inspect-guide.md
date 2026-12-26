# Inspect

Read-only examination of uncommitted changes. Explains what changed, why, traces to REQs, and assesses commit readiness. Safe to run anytime — never modifies files or stages changes.

## Three modes

| Mode | Command | What it inspects |
|------|---------|-----------------|
| All changes | `do-work-toolbox inspect` | Everything uncommitted in the working tree |
| REQ scope | `do-work-toolbox inspect REQ-005` | Files from that REQ's Implementation Summary |
| UR scope | `do-work-toolbox inspect UR-003` | Files from all REQs under that UR |

The report explains what changed, why, and readiness. It reports completeness, test coverage, traceability, coherence, safety and improvement hints. Scoped reports include committed files. See the [action](../actions/inspect.md) for verdicts and details.

## Usage

```
do-work-toolbox inspect
do-work-toolbox inspect REQ-005
do-work-toolbox inspect UR-003
do-work-toolbox explain changes
do-work-toolbox what changed
```
