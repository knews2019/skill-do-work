# Run With Recovery Action

> **Part of the do-work skill.** Recovers this queue under the user's explicit sole-writer assertion, then completes `actions/work.md` with the original arguments. It belongs in core because it resolves core finalization and claim ownership before handing control back to core's work pipeline.

## When to Use

**Use when:**

- A previous `do-work run` was interrupted and the user asserts that this checkout is now the queue's only writer and releaser.
- Ordinary `run` left stale claims for a human ownership decision.

**Do NOT use when:**

- Another checkout may still be capturing, claiming, building, or releasing against this queue — use `do-work run`, which preserves foreign and unattributed claims.
- The archive itself needs diagnosis or repair — use `do-work cleanup`.

## Input

Accept exactly the targeting tokens and selection flags documented by `actions/work-selection-reference.md` → **Input**. Validate that grammar before recovery and reject any unrecognized residue with that section's usage error. After validation, preserve `$ARGUMENTS` verbatim for Step 1; this action does not reinterpret, add, or remove a work-pipeline argument.

Choosing this verb is the user's deliberate assertion that this checkout has sole queue authority for this invocation. It is not persisted and never changes plain `do-work run`.

## Steps

### Step 1: Recover under the user authority assertion

Invoke one constant command from the project root:

```bash
<skill-root>/tools/do-work-cli.sh --repo-root <project-root> --format json recover --assume-sole-authority
```

Continue only on typed `success`, then read the returned `finalizations` one record at a time: a record carrying `FINALIZATION-SET-ASIDE` in its `reason_codes` is one REQ this run will not select — recovery keeps that REQ's existing claim instead of releasing it, so this verb's claim reset cannot hand the same REQ back to selection — and every other REQ still runs (`actions/work-reference.md` → **Commit & Metadata-Commit Procedure (Step 9)**). Report each set-aside with its reason codes and the verb that resolves it before handing off. The command resumes only journaled finalizations. Sole authority applies to claims. It never assigns uncommitted edits to an archived request. The command then atomically resets every recoverable working claim it did not set aside and removes all same-request checkpoint entries from structural evidence. It reports hostile, multiple, and unlabelled writer records as data; no observed writer text enters shell source. Clear a refusal through judgment and re-run its exact `verification_argv`; never reproduce the mutation by hand. A stray file such as `.DS_Store` can cause a refusal, so inspect the cause rather than ending the run automatically.

Check that the result accounts for every working claim and its checkpoint entries, including those attributed to other writers.

### Step 2: Hand off to the work pipeline

Hand off the validated original arguments unchanged: `do-work run $ARGUMENTS`. Follow `actions/work.md`; do not reimplement selection, claiming, building, testing, review, or finalization here.

## Output Format

Report recovered finalization records and working-REQ takeovers first, then use `actions/work.md`'s ordinary progress and final hand-back formats.
