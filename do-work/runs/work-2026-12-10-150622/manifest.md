# Coordinator queue run work-2026-12-10-150622

Prompt: docs/run-prompts/2026-12-08-coordinator-queue-run.md. Mode: continuous. The coordinator (claude-opus-5-5) plans, dispatches, integrates and reports. Builders, reviewers and helpers are T3 delegate threads.

Continuation: `do-work-cli --format json advance --continuous --run-member REQ-863`

Gate: `bash _dev/tests/maintainer-verify.sh`, run in the background from `.git/work-run-work-2026-12-07-133239/drain-head`, one at a time.

## Family-to-model mapping

Build: Astra `gpt-6.2-astra`, Sonnet `claude-sonnet-5-5`, Neon `gemini-4-neon`, Hydrogen `gemini-4-hydrogen`. Writing: Terra `gpt-6.1-terra`. High volume: Haiku `claude-haiku-5-5`, Luna `gpt-6-luna`. Review: Carbon `gemini-4-carbon`, Sol `gpt-6.2-sol`. Effort high for every builder and reviewer whose default is lower.

## Members

| REQ | Route | Builder model (effort) | Operative name | Hand-back | Dispatch | Status |
|---|---|---|---|---|---|---|
| REQ-863 | B | codex gpt-6.1-terra (high) | worktree-agent-REQ-863-severity-filter-for-sol-reviewer | do-work/runs/work-2026-12-10-150622/REQ-863-handback.md | pending | exploring |

Reviews: gemini-4-carbon (high) reviews every REQ blind. REQ-863 changes only instruction prose, so it gets no second Sol review.

## Log
- 15:06Z REQ-863 claimed (Route B, estimate 25 minutes). Exploration by claude-haiku-5-5 helper started.
