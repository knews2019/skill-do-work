# Prime: AGY usage

AGY is the Antigravity CLI (`agy`). Read this before invoking it from any agent; project orchestration and quality gates remain owned by the consuming project.

## Read first

- `agy --help`, `agy models`, `agy changelog` — installed flags, current model catalog, version-specific behavior. Resolve the executable from PATH; do not copy another machine's binary path.
- [Headless guide](https://antigravity.google/docs/cli/headless/) — process I/O, output envelopes, schema output and conversation transport.
- [Boost](https://antigravity.google/docs/boost/), [subagents](https://antigravity.google/docs/subagents/) and [CLI background work](https://antigravity.google/docs/cli/subagents) — escalation, model tiers, context isolation and monitoring.

## Model and permissions

Moved to [AGY usage requirements](https://github.com/knews2019/skill-do-work/blob/main/docs/product-requirements/agy-usage.md#model-and-permissions).

Inspect the effective selection with `agy --model <model-slug> --output-format json -p '/model'`. The dated observations below show the fields to inspect.

## Submit and verify work

Moved to [AGY usage requirements](https://github.com/knews2019/skill-do-work/blob/main/docs/product-requirements/agy-usage.md#check-the-process-and-its-work).

```sh
agy --model '<model-slug>' --print-timeout 15m --output-format stream-json \
  -p '<concrete task with absolute repository and input paths, constraints, outputs and acceptance checks>' </dev/null
```

## Background work and continuation

Moved to [AGY usage requirements](https://github.com/knews2019/skill-do-work/blob/main/docs/product-requirements/agy-usage.md#resume-only-outstanding-work).

Example continuation: `agy --model <model-slug> --conversation <conversation-id> --print-timeout 15m -p '<remaining task>'`. The [headless guide](https://antigravity.google/docs/cli/headless/) documents stream input and output.

## Escalation and additional capabilities

Moved to [AGY usage requirements](https://github.com/knews2019/skill-do-work/blob/main/docs/product-requirements/agy-usage.md#match-the-escalation-to-the-problem).

See the [Teamwork guide](https://antigravity.google/docs/teamwork/) for interactive scoping and the [CLI reference](https://antigravity.google/docs/cli/reference/) for installed controls.

### Delegation boundaries

Moved to [AGY usage requirements](https://github.com/knews2019/skill-do-work/blob/main/docs/product-requirements/agy-usage.md#verify-each-workers-context).

## Traps

- **Runtime names are not interchangeable.** Do not assume Claude Code's injected `Workflow` runtime or Gemini CLI syntax exists in AGY. Inspect available tools; a workflow file requiring injected globals is not automatically a standalone executable.
- **Conversation and pipeline IDs identify different state.** Preserve both when integrating with a project runner, and let the project's existing owner advance its gates.
- **Status-line arguments are shell commands.** Prose saved as a command caused `sh: include: command not found` in the source investigation. `/statusline reset` restores the built-in display; `/statusline off` disables it. See the [command reference](https://antigravity.google/docs/cli/commands/statusline).

## Verification boundary

On 2026-09-15, `agy --help`, the live model catalog and `agy changelog` (entries through 1.2.3) were checked. Read-only `/model` probes with each Gemini 3.8 Flash Low/Medium/High slug returned the matching `command.data.id` and `command.data.effort`, `SUCCESS`, exit 0 and zero model turns/tokens. Google's headless, Boost, subagent, Teamwork and CLI reference docs were rechecked. The default and escalation choices above are this guide's policy; these checks did not execute a model task, Boost or Teamwork, or verify worker routing.

Adapted from the operator-supplied WSD AGY usage prime dated 2026-09-07. That investigation reported CLI 1.1.27 help/catalog/config checks, explicit Gemini 3.8 Flash High selection, a scoped file read, streaming `SUCCESS` and exit 0. Headless, Boost and subagent docs were rechecked when packaging this reference on 2026-09-07; that packaging check launched no AGY model task.

On 2026-09-09, a repository-scoped headless REQ-624 run used `gemini-3.8-flash-high` with separate event/error logs and explicit conversation continuation. The coordinator intentionally interrupted the first run after finalization had already committed. The continuation returned `SUCCESS` and exit 0, but its cleanup command reported findings that independent verification corrected. Evidence preservation and stale references also needed correction. See the [execution evidence](https://github.com/knews2019/skill-do-work/blob/main/ai-reports/2026-09_18-reports/2026-09-09_1224_REQ-624-verification-review/evidence/agy-execution-summary.json) and [independent verification](https://github.com/knews2019/skill-do-work/blob/main/ai-reports/2026-09_18-reports/2026-09-09_1224_REQ-624-verification-review/evidence/parent-verification.json). These observations motivate the guidance above; they do not establish a speed or cost improvement or verify a consumer installation. Boost execution, worker model routing, dirty-state transfer, schema output and persistent transport remain untested here.
