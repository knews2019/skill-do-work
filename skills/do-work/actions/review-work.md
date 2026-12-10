# Review Work Action

> **Part of the do-work skill.** Invoked automatically after work completes or manually when the user requests a review. Evaluates whether the work actually delivers what was requested — through requirements checking, code review, acceptance testing, and additional testing recommendations. User-facing walkthrough: [`docs/review-work-guide.md`](../docs/review-work-guide.md).

A post-work quality gate with three jobs: (1) confirm the implementation matches the requirements, (2) verify the code is solid, and (3) actually test that the thing works. It records every finding and auto-queues only `impact-critical` fixes.

## Philosophy

- **Did we build what was asked?** Requirements check comes first. Everything else is secondary if the wrong thing got built.
- **Does it actually work?** Reading diffs catches logic errors. Running the code catches everything else. Do both.
- **Traceability makes this powerful.** You have the original input (UR), the structured requirements (REQ), the triage/plan/exploration history, and the actual diff — use all of it.
- **Actionable output.** Record every problem precisely. Critical fixes enter the queue; other findings stay in the report until a maintainer explicitly captures one.
- **Proportional effort.** A Route A config change gets a quick scan. A Route C multi-file feature gets a thorough review.
- **Suggest what's next.** After checking what you can, tell the user what else should be tested — manual checks, edge cases, integration scenarios, things only a human can verify.

## When to Use

**Use when:**
- Reviewing completed work against its REQ requirements (post-build quality gate)
- User says "review", "review-work", "review code", or "audit code"
- Automatically after actions/work.md completes each REQ

**Do NOT use when:**
- See `SKILL.md` routing table for sibling action selection.

## Two Modes

| Mode | Trigger | REQ location |
|------|---------|-------------|
| **Orchestrated** | Auto-triggered by actions/work.md after testing passes | `do-work/working/` |
| **Standalone** | User invokes manually: `do-work review`, `do-work review-work`, `do-work review REQ-005` | `do-work/archive/` or `do-work/archive/UR-NNN/` |

Both modes follow the same workflow. Step 4 owns their diff-acquisition procedure.

**Caller-owned evidence-only review:** When the orchestrator requests this form for an AI-Evaluation-Loop, return evidence without writes. Use the caller's frozen candidate manifest and bytes (including staged, unstaged and untracked implementation), not a convenient HEAD-only diff. Return that candidate ID, findings, actual checks and limitations, and your explicit approve/request-changes verdict. Do not edit source, append REQ sections, create follow-ups, update lessons or commit. Steps 9, 9.5 and 10 and **Append to REQ File** produce proposed content/routing for the parent to validate and write. Return self-validation findings before your final verdict. Score bands below are observations only in this form: give your verdict with required acceptance evidence and findings; the parent applies the Blocking bar below. The parent applies `actions/ai-evaluation-loop-reference.md`; an individual verdict is not the loop outcome. In this form, Steps 1–4 use the supplied REQ/UR extracts and candidate snapshot; do not read the parent's private control notes or role assignments. Load the shared-principles crew as usual. Standalone reviews keep their existing write behavior.

## Blocking bar

The orchestrating parent applies this bar to every reviewer's findings, including the first review, every reviewer seat, the ordinary single review, self-validation, and every fix check. A finding blocks approval only when evidence shows wrong behavior, an unmet requirement, data loss or damage, or a broken entry path. The parent records findings below the bar as report only, keeping the reviewer's own rating. A request-changes verdict based only on those findings does not block approval. A finding that meets the bar blocks approval. The parent applies the bar without re-scoring the finding; scores and verdict mappings are observations, not triggers for a fix round.

Review findings never mark a REQ `failed`. If blocking findings remain after the allowed fix round, end the REQ `completed-with-issues`, keep the findings in its `## Review`, and route them by impact under Step 10. A coordinated run's prompt cannot override this rule.

## Steps

### Step 1: Find the Target

**Orchestrated mode:** the work action hands you the REQ file path (in `do-work/working/`). Skip to Step 2.

**Standalone mode:**
1. **If user specifies a REQ** (e.g., "review REQ-005"): Find it in `do-work/archive/` or `do-work/archive/UR-NNN/`
2. **If user specifies a UR** (e.g., "review UR-003"): Find all REQs whose status normalizes to the Terminal-success status set under that UR and review each
3. **If no target specified**: Find the most recently completed REQ — check both `do-work/archive/` (root) and all `do-work/archive/UR-NNN/` subdirectories for the highest REQ number whose status normalizes to the Terminal-success status set in `actions/work-reference.md`

Before the ordinary no implementation changes exit, check the already-green repository-gate repair exception. In orchestrated mode, reuse the `<now>` captured under the Timestamp rule for finalization and invoke `<skill-root>/tools/do-work-cli.sh --repo-root <project-root> --format json validate-already-green-repair --request-path <exact working REQ path> --writer <exact finalization writer> --at <now>`. The validator is the sole decision authority; do not separately parse the marker, intake, no-op sections, recorded gate evidence, project diff, release state, or staged paths. Proceed with the no-diff review only on typed success with `already_green_repair.review_allowed: true`, and record its fingerprint, gate-evidence match, canonical completion paths, staged paths, and decision in `## Review`. A missing, failed, malformed, or false result refuses the exception and reports its typed reason codes and offending paths. An ordinary or non-empty implementation follows the existing rule: if the target REQ has no `commit` field (standalone mode) or no implementation changes (orchestrated mode), report that there's nothing to review and exit.

For the ordinary no-change check, obtain the mode-specific diff through Step 4, using the REQ's `commit` frontmatter field in standalone mode. A clean post-merge working tree is normal and does not mean the REQ has no changes.

### Step 2: Read the REQ

Read `crew-members/shared-principles.md` before interpreting the REQ, in both review modes.

Read the full REQ file. Extract:
- **What was requested** — the What/Detailed Requirements sections and any `## Addendum` section
- **Builder Guidance** — certainty level (Firm vs Exploratory), scope cues, implementation hints. Use this to calibrate expectations: Exploratory requests get more latitude on interpretation; Firm requirements must match exactly.
- **Triage decision** — the route and reasoning
- **Plan** — what was planned (if Route C)
- **Implementation Summary** — what the builder says it did
- **Testing results** — what tests exist and pass

### Step 3: Read the Original Input

Find the UR via the REQ's `user_request` frontmatter field. Read `do-work/user-requests/UR-NNN/input.md`. If not found there (UR already archived), check `do-work/archive/UR-NNN/input.md`. This is the source of truth for what the user actually wanted.

**Archived fallback is context-only.** Whenever this archived fallback is used, reading the archived input grants no authority to move, reopen, or re-consolidate the closed UR folder; it stays closed and in place. Any critical follow-up keeps the same `user_request`, carries `review_generated: true`, and goes into `do-work/queue/`. Ordinary orchestrated review reads the active UR while it is still open; an orchestrated review of a `review_generated: true` follow-up whose UR is already archived inherits the same context-only, stays-closed boundary. The existing narrow exception for appending post-work Review metadata to the archived REQ remains unchanged.

If the REQ is a legacy file without `user_request`, use whatever context is available (the REQ content itself, any `context_ref` file).

### Step 4: Get the Diff

**Orchestrated mode:** Run `git diff` to see uncommitted changes, or read the files the Implementation Summary lists as created/modified. If the working tree is clean (implementation agent already staged), use `git diff --staged`. **In worktree dispatch mode** the builder's work is already committed and merged, so the working tree is clean by design — read the diff from the merge range the orchestrator passes: `git diff <pre>..<merge_hash>` (`actions/worktree-isolation-reference.md` → **Worktree Dispatch Mode (Step 1)**).

**Standalone mode:** Read the commit with `<skill-root>/scripts/show-commit-diff.sh <commit>` under the canonical [Merge-aware commit diff](../docs/prescribed-shell-primitives.md#merge-aware-commit-diff) contract. Work integrated by worktree dispatch mode's `--no-ff` merge is the normal merge case (`actions/worktree-isolation-reference.md` → **Worktree Dispatch Mode (Step 1)**).

Read the diff carefully. For large diffs, focus on:
- New files created (read them fully)
- Modified files (understand what changed and why)
- Deleted files (was deletion justified?)

### Step 5: Requirements Check

Walk through every requirement in the REQ and the original UR input. For each one, determine: **was it built?**

This is not a code quality check — it's a checklist. Go requirement by requirement:

1. **Extract all requirements** from the REQ's What/Detailed Requirements sections, any `## Addendum` section (including `## Addendum (mid-run)`, the user's words added while the run was in progress), AND from the UR's original input. Include explicit requirements, implicit UX expectations, constraints, and edge cases the user mentioned.
2. **For each requirement**, check the diff and implementation:
   - **Delivered**: The requirement is implemented and visible in the diff
   - **Partially delivered**: Some aspects implemented, others missing
   - **Not delivered**: No evidence of implementation in the diff
   - **N/A**: Requirement doesn't apply (e.g., deferred by Open Questions)
3. **Compare against Implementation Summary claims.** If the builder says it did something, verify it actually appears in the diff.

Score: **Requirements Compliance (0-100%)** — percentage of requirements that are fully delivered.

### Step 6: Code Review

Evaluate the implementation quality by reading the diff:

**Code Quality (0-100%)**
- Does it follow existing project patterns and conventions?
- Naming clarity, readability, maintainability
- Appropriate error handling for the context
- No obvious bugs or logic errors in the diff
- Diff hygiene — no debug artifacts — console.log/print lines no contract reads (a check's own reporting is contract output), or temporary files left behind. **Protect lessons learned** — comments that document *why* something was done, what was tried and didn't work, or architectural reasoning are valuable and should stay. Strip noise, keep knowledge.

**Test Adequacy (0-100%)**
- Are there tests for the new/changed behavior?
- Do tests cover the important paths (not just the happy path)?
- Are test assertions meaningful (not just "doesn't throw")?
- **Were the right tests run?** Check the prime file for a testing section that maps code areas to test commands. If the prime says "changes to `lib/foo.js` → run `npm run test:foo`" and the builder only ran `node -c`, flag it. The prime's test map is the project-specific source of truth for which tests validate which code.
- **Do the tests prove the request is implemented?** For bug fixes and new features, look for red-green validation — tests that failed before implementation and pass after. If the Testing section has no red-green evidence for a behavioral change, the tests may not actually validate it. For non-behavioral changes (refactors, config, docs, cleanup), red-green may not apply — targeted regression tests, lint/build validation, or non-regression evidence is appropriate proof instead.
- **Were behavior changes to other requests documented?** If existing tests were updated, verify each update is traced to the originating REQ and the behavior change is intentional. This is how we track which request altered which other request's behavior. Missing traceability here is an Important finding.
- If no tests exist and the project has no test infrastructure, score N/A — this dimension is excluded from the overall average (don't count it as 0%)

**Scope Discipline (0-100%)**
- Did the implementation stay focused on the request?
- Any unnecessary refactoring, feature additions, or style changes?
- Files touched that didn't need touching?
- **If a `## Scope` section exists in the REQ** (Routes B/C): compare the Implementation Summary file list against the Scope declaration. Files touched that were not declared = scope drift. Declared files not touched = incomplete scope. Flag significant drift as an Important finding.
- **Find the `## Decisions` section before judging it.** The builder writes that section, so under worktree dispatch it lives in the hand-back rather than the REQ — locate it per `actions/work-reference.md` → **Reading a Builder-Authored Section (any step)**. Where it exists, verify that significant implementation choices visible in the diff are documented. Undocumented decisions that changed behavior (e.g., choosing a different API shape than the pattern suggests, adding an unexpected dependency) are an Important finding — they break traceability. Where it is in neither place, say which absence you found: an empty hand-back is a real "no decisions recorded" and scores clean; a hand-back that could not be read is an unknown and must be reported as one, never scored as clean traceability.

**Risk Assessment (Critical / Low / None)**
- Security concerns (injection, auth bypass, data exposure)
- Performance risks (N+1 queries, unbounded loops, memory leaks)
- Data integrity risks (race conditions, missing validation at boundaries)
- Regression risk — identify callers/dependents of changed code, flag interfaces whose contract changed, note shared utilities that other features rely on

**Restatement Sweep (when the diff redefines something other text restates)**

Risk Assessment above covers the *code* consumers of a changed interface. This is its documented-consumer twin, and it is the check that catches the most common way a high-scoring REQ still ships broken: the meaning of something changes in its canonical home while a restatement or consumer elsewhere keeps the old meaning.

1. **Trigger — ask the question, don't consult a list.** For each element the diff touches: *does this change the meaning of something that is stated in more than one place?* A contract token, a schema field's semantics, a gate's wording, what a stored value actually holds, the shape a prescribed command's output is consumed as — anything whose definition lives in one home while other files restate, gloss, parse, or act on it. Those are illustrative examples, not the set to check against; a hand-maintained token list goes stale the moment the contract grows, so ask the question of whatever *this* diff redefines.
2. **Sweep each redefined element.** Grep the repo for every other statement or consumer of it — the token itself, the phrasings that gloss it, and the tests, tooling, and templates that parse or restate it — and verify each still agrees with the new meaning. This generalizes the rule already required for prescribed shell commands (when a fix changes a command primitive, grep that primitive across every action before calling it fixed — these get copy-pasted, so the fix is rarely local) from commands to contracts.
3. **Every stale restatement is a finding, and its fix deletes it to a pointer.** Severity is your judgment: **Important** when the stale text would lead a reader or an agent to act on the old contract, **Minor** when it's cosmetic. A file the REQ never declared still counts, and is not the builder's scope drift. The pointer names the rule's one home, widening the home when the pointer's case is not covered there; never reword the copy. A lesson bullet is history: annotate it instead. It routes like any other finding (Step 10).
4. **Skip it when the trigger set is empty**. A typo fix, a new case inside one function, or text nothing else restates gets no sweep. The trigger is redefinition, not diff size — this is not a blanket "grep everything" pass on every change.

Origin: the REQ-035–040 batch reviewed at 86–98%, yet every top defect a later independent pass found was this one class — a token changed in its canonical home with a restatement elsewhere left on the old semantics, and no review step forcing the sweep.

**Directive Alignment Check (if an approach directive was assigned)**

If the REQ's Implementation Summary notes an assigned approach directive (e.g., "Directive: Simplicity-First"):

1. **Was the directive applied?** Check whether the implementation reflects the assigned lens. A Simplicity-First directive should produce minimal, readable code. A Correctness-First directive should show thorough edge case handling.
2. **Did the lens create blind spots?** Each lens has natural trade-offs. Simplicity-First may skip important error handling. Performance-First may sacrifice readability. Note any blind spots that need follow-up.
3. **Report in findings:** If the directive was effectively applied, note it as a positive finding. If the directive was ignored or created significant blind spots, flag it as a Minor finding.

The directive check is informational — it does not affect the overall score. Its purpose is to track whether approach diversity produces better outcomes over time.

**Coding-Guardrails Principle Check (informational)**

Read `crew-members/coding-guardrails.md` and spot-check the diff against its current principles. Most issues are already caught by Scope Discipline, Code Quality, and Test Adequacy. Note anything those dimensions missed as a **Minor** finding; this check is informational, and the same issue must not be penalized twice across dimensions.

**Domain-Specific Review (if domain rules provided)**

If `crew-members/[domain].md` was provided alongside this review, apply any review criteria defined in that file in addition to the standard rubric above. Report domain-specific findings in a separate `### Domain Review` subsection within the `## Review` output. Domain-specific scores are advisory — they inform the overall assessment but don't replace the standard dimensions.

### Step 7: Acceptance Testing

Actually verify the implementation works. Reading diffs catches logic errors; running code catches everything else.

**What to do:**

1. **Run the test suite** — if tests weren't already run by the work action (orchestrated mode should have run them in Step 6.5), run them now. Check the prime file for a testing section — if it maps changed code areas to specific test commands, run those. Otherwise, target tests related to changed code first, then broader tests if fast enough.
2. **Try the feature** — if the change produces observable behavior (UI, CLI output, API response, file output), verify it works end-to-end:
   - Run the app/server/tool if applicable
   - Exercise the specific feature that was built
   - Try the happy path first, then obvious edge cases
   - For CLI tools: run the command with expected inputs
   - For APIs: make a test request
   - For UI: describe what you'd check (the reviewer may not have a browser, but should note what to verify)
3. **Verify the fix** — for bug fixes, confirm the original bug no longer reproduces
4. **Check for regressions** — based on the risks identified in code review:
   - Run tests for adjacent/dependent features, not just the changed code
   - If the change modifies a shared utility, API, or interface, exercise the other consumers
   - For bug fixes, verify the fix doesn't break the feature's other behaviors
   - Try the most obvious related flow — if you changed checkout, make sure the cart still works
5. **Verify cross-REQ test updates** — if the Testing section lists "Existing tests updated (cross-REQ impact)", verify: (a) the behavior change is genuinely intentional, (b) the updated tests still meaningfully validate their original REQ's requirements, and (c) the original REQ is referenced so the change is traceable. Flag undocumented test modifications as an Important finding.
6. **Enforce finding closure** — for any review- or triage-finding-origin REQ, apply `actions/work-reference.md` → **Finding-Closure Ratchet (Step 6.5)**: verify that the named regression test/check matches the captured GREEN and fails before/passes after, or that the exact named finding surface was deleted. A miss is an **Important** finding and forces **Acceptance: Fail**.

**What NOT to do:**
- Don't build an exhaustive test harness — this is a quick smoke test, not QA
- Don't test things unrelated to the change
- Don't skip this step just because unit tests pass — unit tests and acceptance testing catch different things

**Delivery stages.** A change can be checked at four stages. Which ones apply is a judgment, and many REQs have no deployment stage at all.
- **Implementation**: the diff does what the REQ asks.
- **Integration**: the change works in the merged tree with the rest of the system, for example the test suite and adjacent flows.
- **Deployment**: the built or packaged result reached its serving environment or consumer install.
- **Live acceptance**: the consumer-visible behavior is right in the real environment.

**If you can't run the code** (e.g., requires external services, credentials, or hardware you don't have), note what you couldn't test and include it in the "Suggested Additional Testing" section.

Score: **Acceptance (Pass / Partial / Fail / Untested)**
- **Pass**: Feature works end-to-end as specified
- **Partial**: Core functionality works but edge cases or secondary behaviors don't
- **Fail**: Feature doesn't work as specified
- **Untested**: Couldn't run the code (note why)

The result scores only the stages this review exercised, so a Pass from local runs says nothing about deployment or live acceptance. Name the stages you covered in the result's one-line summary, both in the report and on the `**Acceptance:**` line of the Append to REQ File block, because that line is the durable record. Step 8 lists every applicable stage you did not exercise.

### Step 8: Suggest Additional Testing

After completing your review and acceptance testing, recommend what else should be checked. This is where you flag things only a human can verify, things that need specific environments, or edge cases worth exploring.

**Categories to consider:**

- **Unassessed delivery stages**: each applicable Step 7 stage this review did not exercise, by stage name, marked unassessed, with the check that would cover it (for example "Live acceptance: unassessed. Open the served page and confirm the new rules show."). Required whenever such a stage exists.
- **Manual verification needed** — UI appearance, UX flow, accessibility, things that need eyes on a screen
- **Environment-specific testing** — different browsers, mobile, OS-specific behavior, production-like data
- **Integration testing** — third-party services, APIs, database migrations, auth flows
- **Edge cases worth exploring** — unusual inputs, boundary conditions, concurrent usage, error recovery
- **Performance testing** — if the change could affect performance (large datasets, frequent operations, network calls)
- **Security review** — if the change handles user input, auth, or sensitive data
- **Regression scenarios** — adjacent flows that could break: shared utilities, upstream/downstream consumers, features that depend on the same data or state

Only include categories that are relevant to this specific change. A copy change doesn't need security review suggestions. A new auth flow does.

### Scoring Guidelines

Scores are observations; the parent applies the Blocking bar above.

**Computing the overall score:** Average the percentage dimensions — Requirements, Code Quality, Test Adequacy (skip if N/A), and Scope Discipline. Then apply qualitative modifiers: Risk = Critical caps the overall at 60% max; Acceptance = Fail caps at 50% max; Acceptance = Partial applies a 10-point penalty.

**90-100%**: Ship-ready. Clean implementation, good tests, on-spec, acceptance passes.
**75-89%**: Minor issues. Style nits, a missing edge case test, small scope drift. Not worth blocking.
**50-74%**: Needs attention. Missed requirements, inadequate tests, acceptance issues, or code quality concerns.
**Below 50%**: Significant problems. Major requirements missed, no tests for new behavior, acceptance fails, or risky code.

Nit findings carry zero weight on the overall score — they're stylistic suggestions only and never block a recommendation of Approve.

### Step 9: Report

Load `crew-members/anti-slop.md` before composing the report — the review output is a human-facing artifact and falls under those principles, especially **§ 8: lead with the decision/verdict in words, demote the self-grade**. Shape the report as the **Decision Brief** (`actions/work-reference.md` → **Decision Brief (hand-back format)**): the worded verdict and what's-built first; the score table on the record, below. **This restructures only the human-facing report** — the persisted `## Review` block (see **Append to REQ File**) keeps `Overall: [X]%` first as the stable review record. Presentation actions consume archive evidence under their own contracts; this review format does not delegate artifact ownership to them.

**Orchestrated mode:** Report to actions/work.md orchestrator (which reports to the user).
**Standalone mode:** Report directly to the user.

Format:

```
## Review: REQ-NNN

**[Approve | Approve with follow-ups | Request changes]** — [one-line verdict in words]
Route [A/B/C] | [commit hash or "uncommitted"]

### What's built
- [1-3 lines at feature altitude — what now works, what's still missing]

### Decisions / risks for you
- [Anything the user must weigh, each with its value + risk; "None" if clean]

### Findings

**Important:**
- [Specific finding with file:line reference] — [impact-critical → auto-queued as REQ-NNN | impact-user-visible → report only | impact-rule-change → report only | impact-negligible → report only]

**Minor:**
- [Style nit or suggestion] — [impact token] → report only

**Nit:**
- [Optional stylistic suggestion — no score impact] — [impact token] → report only

### Requirements Checklist

- [x] Dark mode toggle in settings — delivered
- [x] Persists preference in localStorage — delivered
- [ ] Applies to sidebar — not delivered (only main content area)
- [x] Respects OS preference on first visit — delivered

### Acceptance Testing

**Result: [Pass/Partial/Fail/Untested]**
- [What was tested and outcome]
- [Any issues found during hands-on testing]

### Suggested Additional Testing

- [Manual verification: check dark mode renders correctly across all page layouts]
- [Browser testing: verify localStorage persistence in Safari private mode]
- [Edge case: toggle rapidly between modes to check for flicker/race conditions]

### Scores (on the record — not the headline)

**Overall: [X]%**

| Dimension | Score | Notes |
|-----------|-------|-------|
| Requirements | 95% | All requirements implemented |
| Code Quality | 85% | Clean, follows patterns |
| Test Adequacy | 70% | Missing edge case coverage |
| Scope | 100% | Focused, no drift |
| Risk | None | — |
| Acceptance | Pass | Feature works end-to-end |

### Follow-ups created
- [critical REQ entries only, or `None (N findings report only)` when every finding is noncritical]
```

**Ordinary verdict mapping** (an observation; the parent applies the Blocking bar above): **Approve** = Acceptance Pass *and* Overall ≥ 75%. **Approve with follow-ups** = Acceptance Partial *or* Overall 50–74% (only critical findings auto-queue; the label also covers report-only findings). **Request changes** = Acceptance Fail *or* Overall < 50%. The percentage still appears (under **Scores**) for the review record and commit-message format.

### Step 9.5: Self-Validation & Lessons Learned

After presenting the review report, perform a self-validation pass — no human prompt needed.

1. **Re-examine your own review.** Look for blind spots: did you test the happy path but skip error cases? Did you verify the feature works but not check for regressions? Did you assume something works because the code looks right without actually running it?
2. **If self-validation reveals new issues:** Treat them as **Important** findings and pass them to the parent for the Blocking bar and to Step 10. Route findings under Step 10.
3. **Capture lessons learned (Standalone mode only).** Append a `## Lessons Learned` section to the REQ file (create it if it doesn't exist) with:
   - **What worked:** Approaches, patterns, or tools that paid off during this review
   - **What didn't:** Dead ends, false assumptions, things the review missed initially
   - **Worth knowing:** Gotchas, edge cases, or non-obvious dependencies discovered during review

   In **orchestrated mode**, skip lesson capture — actions/work.md's Lessons-Capture Phase handles it after the review returns.

4. **Update prime lesson satellites (Standalone mode only).** Follow **Prime Discovery** in `crew-members/general.md` → PRIME Files Philosophy. For each discovered prime file where the lesson is relevant, write to the prime's satellite `lessons-<name>.md` (beside `prime-<name>.md`; create it with an `# Lessons: <name>` heading and a one-line pointer back to the prime if absent). **Never append to the prime itself** — a prime is read in full every time its area is touched (`crew-members/general.md` → PRIME Files Philosophy).

   - Choose one short kebab-case failure-family slug, scan the satellite for its literal marker and any clearly same-family pre-slug bullets, then append one bullet:

     ```markdown
     - [family: <family-slug>] [REQ-NNN: 1-line summary](<relative-path-or-canonical-url>#lessons-learned)
     ```

     **Path must be relative to the satellite's location**, not the repo root. Compute it from the satellite's directory to the archived REQ file — if the satellite is at `src/utils/lessons-auth.md` and the REQ is at `do-work/archive/UR-005/REQ-042-auth-fix.md`, the link is `../../do-work/archive/UR-005/REQ-042-auth-fix.md#lessons-learned`. When that path does not resolve because the satellite ships in a package whose consumers never receive `do-work/archive/`, write the canonical repository URL instead (`https://github.com/<owner>/<repo>/blob/main/<repo-root-relative-path>#lessons-learned`). Never write an unresolvable link — leave the bullet unlinked and report it.

   - In the same edit, create or refresh this satellite's one-line entry in `do-work/lessons-index.md`: repository-relative path; a when-it-applies hook; the exact family-slug set present; `tokens: N`, the nearest power of ten of `wc -c` bytes divided by four (for example `1,000` or `10,000`), written when the row is created and changed only when the prime audit flags `LESSONS-INDEX-ESTIMATE-DRIFT`; and `slugged: full|partial`, where `full` means every lesson bullet carries a family marker.
   - If the append creates the second or later same-family occurrence, add or amend one generalized `## Traps` line in the prime, citing `[family: <family-slug>]`, and note the promotion in the hand-back. This is mandatory. On the first occurrence, promote immediately only when the lesson constrains any change to the utility. A covered family is amended, never duplicated.

   Only record lessons relevant to that prime file's scope. In **orchestrated mode**, actions/work.md's Lessons-Capture Phase handles these updates.

5. **Offer knowledge-base handoff (Standalone mode only).** If the REQ now has a non-empty `## Lessons Learned` section, follow `actions/kb-lessons-handoff.md` to offer dropping a structured source document into the knowledge base's `raw/inbox/` (under `<project-root>/docs/kb/` by default) so the next `bkb triage` + `bkb ingest` cycle compiles the lessons into the wiki. Update the REQ's `kb_status` and (if promoted) `kb_entry` frontmatter based on the outcome. The handoff asks before writing, degrades to `pending` if no knowledge base exists, and never blocks archival. In **orchestrated mode**, actions/work.md's Lessons-Capture Phase runs the handoff instead.

Self-validation runs in **both modes**. Lesson capture, prime file updates, and the knowledge-base handoff are **standalone-only** to avoid duplication with actions/work.md.

### Step 10: Create Follow-up REQs

In orchestrated review, return proposed routing to the parent; do not create follow-ups before the parent applies the Blocking bar. The parent performs routing after that decision. Standalone review performs its own routing.

**The impact judgment runs first — every finding gets a recorded impact token before any routing decision.** Ask two questions of the current state:

- **(a)** Would any user or developer actually notice this issue in real use?
- **(b)** Does fixing it establish or change a rule that applies in several places (a genuine maintainability rule, not a one-spot patch)?

Record the answer on the finding's line — in the report and in the appended `## Review` section — as the bare token `impact-user-visible` (yes to a), `impact-rule-change` (yes to b; a wins when both are yes), or `impact-negligible` (no to both). A critical-grade finding — security vulnerability, data-loss risk, broken functionality in a production path — is `impact-critical` regardless of the two answers. The token is mandatory and auditable. A finding line without one is a skipped judgment.

**The impact judgment routes; it never re-scores.** Severity (Important/Minor/Nit) is judged exactly as before. Do not downgrade a real issue to keep it out of the queue. The parent applies the Blocking bar above without re-scoring. Findings below it stay report only, even when rated critical. Of the remaining findings, only `impact-critical` findings auto-queue. Every report-only finding remains in this report and the appended `## Review`; its line must end with the literal suffix `→ report only`. Do not create, append to, convert, or otherwise mutate a REQ, sweep, `pending-answers` item, or prose backlog for it.

When you offer report-only findings to the maintainer as a choice, the recommended option is "fix none". When they come from one small rule that has already spread into a third caller, also offer "remove the rule that causes it". If the maintainer still decides a report-only finding deserves queue work, tell them to invoke `do-work capture`, quoting the complete finding line as the capture source. That explicit capture is new user intent; the review never pre-creates a placeholder for it.

For each finding that routes to its own REQ — which means a blocking `impact-critical` finding in orchestrated review — run the Fold-First Rule (`actions/capture-reference.md`). An existing eligible root-cause home may receive the critical instance; otherwise create one follow-up REQ. Carry `impact: impact-critical` verbatim and mirror the title as `[<impact token>] Review fix: ...` per `actions/capture-reference.md` → **REQ Title Convention**. `effort_estimate` is a different axis and is never derived from that token. Judge the fix's size and emit either `effort-mechanical` or `effort-substantive`; when the size is genuinely unclear, put that judgment to the user. Omit the field only when neither judging nor asking was possible, and never copy a default in either direction. Its `created_at` is the current UTC instant (Timestamp rule, `actions/work-reference.md`):

```markdown
---
id: REQ-NNN
title: '[<impact token>] Review fix: [brief description]'   # impact-critical here; single-quoted per Frontmatter Quoting (actions/work-reference.md), apostrophes doubled
status: pending
domain: [same domain as the reviewed REQ]
created_at: <timestamp>
user_request: [same UR as the reviewed REQ]
addendum_to: [reviewed REQ id]
review_generated: true
impact: impact-critical
effort_estimate: [the separately judged effort-mechanical or effort-substantive token; omit only when neither judging nor asking was possible]
---

# Review Fix: [Brief Description]

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

## What
[Describe the issue found and the fix needed]

## Context
Found during review of [REQ-id]. [1 sentence on what the review found.]

## Requirements
- [Specific fix needed]

## Red-Green Proof
**RED prompt/case:** [Named regression test/check that fails before the fix, or the exact finding surface to delete]
**Why RED now:** [Failure the named check demonstrates, or evidence that the named deletion surface exists]
**GREEN when:** [The same named test/check passes after the fix, or the exact named finding surface is absent]
**Validation:** Review finding; apply `actions/work-reference.md` → **Finding-Closure Ratchet (Step 6.5)**.
```

**When the root cause is ambiguous requirements**, preserve that context in the critical follow-up's `## Context`; ambiguity does not turn a critical safety fix into a consent-gated item. A noncritical ambiguity remains report-only like every other noncritical finding. Failure-path, builder-decided, and stakeholder-requested follow-ups are separate contracts and are unchanged by this review-finding rule.

Critical follow-up REQs go in `do-work/queue/` and are reported prominently as `⚠ CRITICAL review finding auto-queued as REQ-NNN`. In `### Follow-ups created`, list only these critical destinations. If all N findings are noncritical, write exactly `None (N findings report only)`.

### Append to REQ File

After generating the report, prepare the Review section below (Route A: `actions/work.md` → **Request Files as Living Logs**). In orchestrated mode, including caller-owned evidence-only review, return it to the parent without writing it; the parent applies the Blocking bar before appending it. In standalone mode, append it to the REQ file. Its `<timestamp>` is the current UTC instant (Timestamp rule, `actions/work-reference.md`):

```markdown
## Review

**Overall: [X]%** | <timestamp>

| Dimension | Score |
|-----------|-------|
| Requirements | X% |
| Code Quality | X% |
| Test Adequacy | X% |
| Scope | X% |
| Risk | [level] |
| Acceptance | [result] |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
- [finding, one line] — [impact-critical → REQ-NNN created/appended | impact-user-visible → report only | impact-rule-change → report only | impact-negligible → report only]
[or "None"]

**Minor findings:** [each finding carries its impact token and ends `→ report only`, or "None"]
**Acceptance:** [Pass/Partial/Fail/Untested] — [1-line summary]
**Restatement sweep:** redefined [elements this diff redefined] | nothing redefined
**Suggested testing:** [count] items
**Follow-ups created:** [critical REQ destinations only] or `None (N findings report only)` when every finding is noncritical

*Reviewed by review-work action*
```

For a selected AI-Evaluation-Loop, the parent adds the explicit loop result, candidate identity, counters, required verdicts and remaining concerns from `actions/ai-evaluation-loop-reference.md` alongside this block. Per-review scores never override that result.

In standalone mode, this is an exception to the archive immutability rule — review annotations are post-work metadata, not content changes.

### Commit (Standalone mode, git repos only)

In **standalone mode**, after appending the Review section and creating any critical follow-up REQs, commit the changes. In **orchestrated mode**, skip this — actions/work.md's Commit Phase handles the commit.

Check for git with `git rev-parse --git-dir 2>/dev/null`. If not a git repo, skip.

```bash
# Stage the modified archived REQ (with appended Review section)
git add do-work/archive/UR-NNN/REQ-NNN-slug.md

# Stage any critical follow-up REQs created
git add do-work/queue/REQ-NNN-slug.md

# Stage an EXISTING sweep only when this review appended an impact-critical
# instance to it.
git add do-work/queue/REQ-NNN-existing-sweep.md

git commit -m "$(cat <<'EOF'
[REQ-NNN] review: {score}% (Route {route})

Reviewed: do-work/archive/UR-NNN/REQ-NNN-slug.md
Critical follow-ups: {REQ-NNN, REQ-NNN} or "None"

EOF
)"
```

**Format:** `[REQ-NNN] review: {score}% (Route {route})` — where `{score}` is the overall review percentage and `{route}` is the original triage route. List the reviewed file path and any critical follow-up REQs created.

Stage only the modified archived REQ and critical follow-up destinations — never `git add -A`/`.` or bypass a hook (see `actions/commit.md` § Rules for the full guard).

## Calibrating Review Depth

Match effort to complexity:

| Route | Review depth |
|-------|-------------|
| **A** (Simple) | Quick scan. Requirements check is a glance, code review focuses on correctness, acceptance is a quick smoke test. Skip dimensions that don't apply (e.g., Test Adequacy for a copy change). Suggested testing is usually empty or 1 item. |
| **B** (Medium) | Standard review. Full requirements checklist. Code review checks all dimensions. Acceptance tests the feature end-to-end. Suggested testing covers obvious gaps. |
| **C** (Complex) | Thorough review. Requirements checklist cross-referenced against plan and UR. Code review checks architectural decisions. Acceptance tests multiple paths. Suggested testing is comprehensive — integration, edge cases, performance. |

## What NOT to Do

- Don't re-implement — you're reviewing, not building
- Don't review a critical follow-up more strictly than the original work merely because it came from review; apply the same rubric and leave every new noncritical result in the report
- Apply the Blocking bar above to findings in every review path; keep reviewer ratings intact
- Don't invent requirements — review against what the REQ says, not what you think it should say
- Don't penalize the absence of things the project doesn't have (no test infrastructure = don't fail on test adequacy)
- Don't turn acceptance testing into a full QA cycle — it's a smoke test, not an exhaustive regression suite
- Don't suggest testing for things that are clearly irrelevant to the change

## Common Rationalizations

Shared conditions live in [shared-principles.md](../crew-members/shared-principles.md); these rows govern review scoring and findings:

| If you're thinking... | STOP. Instead... | Because... |
|---|---|---|
| "The score is borderline, I'll round up" | Apply the scoring guidelines mechanically | Rounding up defeats the quality gate |
| "This finding is minor, so I can omit it" | Judge severity honestly, record its impact token, and end the line `→ report only` | Report-only means durable evidence, not silence |
| "That stale restatement is in a file this REQ never declared — out of scope" | Report it with its impact token; auto-queue it only if it is `impact-critical` | The diff changed the meaning, but a noncritical review finding does not authorize new queue work |

## Red Flags

If any of these are true, escalate review depth regardless of route:

- Implementation Summary lists files but `git diff` shows no changes in those files
- New files exist but nothing imports them (dead code)
- Tests pass but test file has trivial assertions (`expect(true).toBe(true)` style)
- Scope section declares 3 files but Implementation Summary lists 8
- No red-green evidence on a behavioral change with `tdd: true`
- "Most recent work" silently skips a `completed-with-issues` REQ — Step 1 is filtering on the literal `completed` instead of the terminal-success set (`completed` or `completed-with-issues`; see `actions/work-reference.md`)

## Verification Checklist

Before presenting the review report:

- [ ] Every requirement from the REQ walked against the diff (not skimmed)
- [ ] Restatement Sweep applied — every element in the trigger set was grepped and verified, and its result is on the **Restatement sweep:** line of the Append to REQ File template
- [ ] All applicable scoring dimensions have a numeric score (no blanks)
- [ ] Overall score computed using the documented formula
- [ ] P-A-U checkboxes checked — if the REQ has an "AI Execution State (P-A-U Loop)" section, verify all three boxes (`[PLAN]`, `[APPLY]`, `[UNIFY]`) are marked `[x]`. Unchecked boxes suggest the builder skipped a phase — flag as a Minor finding.
- [ ] Acceptance testing was attempted (or scored Untested with specific reason)
- [ ] Every finding carries a recorded impact token; every noncritical line ends `→ report only`; only critical follow-up destinations are listed
- [ ] Suggested Additional Testing includes only items relevant to this change
- [ ] Self-validation pass completed
