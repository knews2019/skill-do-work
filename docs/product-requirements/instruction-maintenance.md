# Instruction maintenance

This area covers deliberate maintenance of operating instructions, the evidence used to audit them and the maintainer's shell-block lint. The [maintenance crew](../../skills/do-work/crew-members/maintenance.md) gives the procedure. Shared action and shell guides retain their work-pipeline mapping. Their general authoring conventions apply beyond this area.

## Maintenance decisions

### Correct the cause of drift

- **Rule:** During a deliberate instruction-maintenance task, first investigate stale sources, misleading examples, overly broad tools and vague scope. Remove or narrow the cause when that solves the problem. Keep behavior the product still needs and record the judgment. Load the maintenance crew for maintenance-marked work alongside the other applicable crew guidance.
- **Reason:** Adding instructions can preserve the original source of confusion while making every later task harder.
- **Proof:** Review a maintenance proposal prompted by an outdated example. Expect the example and its consumers to be examined before a new warning is proposed.

### Retain earned behavior

- **Rule:** Remove duplicate or generic defensive prose only after identifying the surviving contract. Judge an executable defense by the incident it prevents and its behavioral coverage. For additions use the [earned-defense rule](feedback-triage.md#price-added-defenses) and a replay that fails without the change and passes with it.
- **Reason:** A shorter file is useful only when its required behavior stays available to callers.
- **Proof:** Run _dev/tests/defensive-surface-audit.sh. For a proposed prose deletion, trace each removed condition to its surviving operating instruction.

### State what an audit inspected

- **Rule:** Record the audited scope, observed evidence and limits. Distinguish files read in full from files searched for patterns. A search with no hits establishes only what that search could detect. Keep dispositions and coverage evidence in a durable audit record.
- **Reason:** A later maintainer can otherwise mistake a partial search for a complete examination.
- **Proof:** Check the coverage section of the shell-logic census and the defensive-surface audit against their inventories. Each completeness claim must identify its method and scope.

## Shell instructions

### Lint the shell that ships

- **Rule:** The maintainer probe extracts bash and sh fences under skills and checks shipped shell scripts. Preserve originating paths and line numbers. Neutralize supported placeholders narrowly. Run bash syntax checks and ShellCheck when available, reporting degraded coverage when it is absent. Aggregate attributed failures and fail if extraction finds no blocks.
- **Reason:** Instructions containing shell are executable behavior even when agents are the callers.
- **Proof:** Run bash _dev/tests/action-shell-blocks.sh --self-test, then bash _dev/tests/action-shell-blocks.sh. The self-test must detect and attribute its deliberately broken cases and the repository scan must pass.

### Keep deletion evidence reachable

- **Rule:** Preserve historical audit decisions and their limits so later maintenance can explain retained defenses and deliberate removals. The shell census and defensive-surface audit remain evidence for their recorded revisions. Current tests determine whether their retained assertions still hold.
- **Reason:** An old inventory is historical evidence whose coverage must be stated when it is reused.
- **Proof:** Run _dev/tests/defensive-surface-audit.sh and inspect docs/decisions/audits/2026-08-11-defensive-surface.md and docs/decisions/audits/2026-08-05-shell-logic-in-prose-census.md for the cited dispositions and coverage limits.

