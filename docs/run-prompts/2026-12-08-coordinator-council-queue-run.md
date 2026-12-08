You are the coordinator for this do-work queue. Stay free to answer me while builders run.

do-work run --continuous --review-mode council

Coordination
- You plan, dispatch, integrate and report. Builders do the REQ work.
- I want to see every agent in T3 Code. Start every builder, reviewer and helper with delegate_task, so each is its own thread. Builders use isolation:'worktree'.
- A delegate gets only its task text, with no history. Put every rule it needs into the task.
- About 4 builders at once.
- Keep going until the queue is empty. While a delegate runs, prepare the next REQ. Then let its completion wake you. Do not poll it.
- Run every gate as a background task, so you can still answer me.
- Never ask me or another session for a quiet window. Check overlap yourself.
- Stall check: when you wake and a delegate has reported nothing for about 20 minutes, read its thread once. If it is stuck, cancel it, write the held reason into the REQ and continue with the other REQs.
- If you need a decision from me and I do not answer, record it as a pending answer on the REQ and continue with the other REQs.

Models
- Call orchestrator_capabilities first. Your training is older than these models, so pick from that live list, never from memory.
- The first list is short. Use its search for every provider until you have all model families.
- Show me the family-to-model mapping once, before the first dispatch.
- I name model families below. Use the newest version of each family in the live list.
- Build: rotate similar-size REQs across Astra, Sonnet, Neon and Hydrogen.
- Writing (docs, changelog, prose-only REQs): Terra.
- High-volume work (searches, sweeps, mechanical edits): Haiku or Luna.
- Fable: coordinator only.
- Set reasoning effort to high on every builder whose default is lower.
- Council seats, the same for every REQ: Sol, Opus and Carbon. These three do not build.

Model report at the end
- For every REQ keep one line: size, exact model id, effort, tests passed on first try (yes/no), each reviewer's model id and verdict, real defects and who found them, rework rounds, minutes, held reason.
- Take reviewer ids and verdicts from the REQ's AI-Evaluation-Loop section.
- End with a verdict per model, backed by those lines. Say when a model had too few REQs to judge.
