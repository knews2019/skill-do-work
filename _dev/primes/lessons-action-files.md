# Lessons: action-files

Accumulated lessons for [`prime-action-files.md`](prime-action-files.md). Read this before changing what that prime's **Read first** or **Traps** sections name.

The work pipeline appends here on archive (`../../skills/do-work/actions/work.md` Step 8 substep 4); the prime itself never accumulates.
<!-- A version-keyed entry shipped as a direct review fix with no REQ to link; the
     REQ-linked entries are the norm. -->

- [family: alternate-writer-contract-drift] [REQ-877: when a question becomes a printed follow-up, the answer leaves the question tool and enters the command router. "Say go" was safe as an answer, but as a message of its own it starts a queue run, so check the printed words against the trigger table in `SKILL.md`. A printed undo command must stay true when a later step edits the same file: `git checkout -- <file>` also removed the user's recorded answer. A check that pins one exact old wording passes on five near variants, so test it on a few before you trust it](../../do-work/archive/UR-251/REQ-877-ask-only-what-only-the-user-can-answer.md#lessons-learned)

- [family: alternate-writer-contract-drift] [REQ-863: moving the decision about which review findings block from the reviewer to the parent left the ordinary orchestrated reviewer still writing `## Review` itself, so the parent's filtered record would conflict with it; when a rule changes who decides, move every write the old decider made in the same change](../../do-work/archive/UR-238/REQ-863-severity-filter-for-sol-reviewer.md#lessons-learned)

- [family: already-merged-read-as-empty] 0.342.6 ([REQ-857](https://github.com/knews2019/skill-do-work/blob/main/do-work/archive/UR-236/REQ-857-restart-never-mistakes-earlier-merge-for-empty-handback.md#lessons-learned), 2026-12-08): **`Already up to date.` proves only that nothing new is on the branch, not that the builder produced nothing.** A failed review returned to Step 6 with the first hand-back still on disk, so Late discovery skipped the fix build and merged the old branch again; a crash after the merge commit did the same on restart. Both stopped on a false empty hand-back. Before a rule treats a no-op merge as empty, ask whether this REQ's merge already landed (the newest merge's second parent equals the branch tip) and whether the hand-back on disk belongs to the current attempt.

- 0.310.1: an action the user types to stop must say what it does not wait for. `phandoff` kept a session waiting on a still-running subagent, because the action opened with "finishes the current REQ to a restartable point", told the reader to finish a merge first, and defined restartable as "merged and verified green". Every one of those sentences is a reason to wait, and none said stop. The fix put a Step 0 in front (stop every agent this session started, without waiting), redefined restartable as "committed and named", and moved uncommitted builder edits into WIP commits so a stopped agent loses nothing. When an action exists to end work quickly, grep it for every sentence that makes the reader finish something first.
- 0.295.1: when a schema field becomes append-only, re-read every prose site that WRITES it and every step that PASSES IT ON. `actions/work.md` told the orchestrator to stamp `dispatch_at: <now>` and, two sentences later, to hand that same field to `record-timing-event --started-at`. Once recovery stopped deleting the stamp, a retried builder's five-minute wait was recorded as 86,700 seconds, because `dispatch_at` still belonged to the previous attempt. All four phase-stamp instructions in that file said `<now>` with no absent-condition at all, contradicting the schema paragraph they were meant to implement. A rule stated once in the reference does not reach the prose that acts on it: grep the field name and fix the writers and the passers-on in one pass.
- [family: canonical-authoring-vs-tolerant-reading] [REQ-508: exercise actual minimal examples through the public writer, and require exclusive field-shape evidence when that writer reuses a tolerant legacy parser](../../do-work/archive/retired.md#req-508)

- 0.266.6: a deterministic refusal is a fact, not an instruction. `do-work run` stopped a whole queue on a Finder `.DS_Store` under `do-work/` because the prose read every `recover-finalization` refusal as "stop and hand back", and the "no free-form fallback" sentences beside it were taken as forbidding thought rather than forbidding hand-made mutations. The command was right to refuse: it cannot know what the bytes are. Knowing what the bytes are is the orchestrator's job, and the prose never said so. When an action wires a canonical command into a step, state both halves: the command owns the mutation and the exact verdict, the orchestrator owns judging and clearing whatever the command refused on. The fix landed twice for that reason — once at the inventory chokepoint so the specific stray never reaches a gate, and once as the general rule in `skills/do-work/actions/work-reference.md` → **Stuck Runs Hand Off to Judgment (any step)**, strongest under `run-with-recovery` where ownership is already asserted.
- 0.235.0: when a pipeline rule cannot use the pipeline's own convention, that is the signal to move the rule out of the pipeline, not to invent a second convention. The standing prose-reconciliation sweep was a REQ that never reached a terminal status, so it could not use `commit:` for provenance — and two branches independently invented the same workaround, a hand-written hash on a body `## Drains` line, the one write in the pipeline bypassing the `record-commit-hash` guard. The workaround was cheap each time; what was expensive was that every new selector, filter, and terminal-set reader had to be taught the exception, so the cost arrived in installments and never looked like a decision. Count the carve-outs before hardening the newest one: a mechanism that needed one in every selector, filter, terminal-set reader and provenance rule it touched, across two skills, is not worth guarding — it is worth deleting.
- 0.221.0: a contract stated where it is introduced does not reach the readers it invalidates. The Fold-First Rule landed in `capture.md` and left four downstream contracts wrong at once — `verify-requests.md` still selected REQs from the `requests` array a fold deliberately skips (so a folded request graded as a *dropped* requirement), capture's own checklist still counted REQ files a fold does not create, the composed exit summary had no headline for the permanent queue state a standing sweep creates, and the Commit Phase named only "the archived REQ" for a REQ that is never archived (the standing sweep itself was retired in 0.235.0; the lesson is about the readers, not that mechanism). When a rule changes what a field means or what a status can be, grep for every **reader** of that field and that status before calling the rule shipped: the readers are where a contract takes effect, and a rule that only its author's file knows about is half-landed. Two of the four were found and fixed independently on another branch within a day, which is the corollary: when a contract lands half-way, the same holes get found repeatedly by whoever reads the next file down.
- [REQ-290: a REQ that adds a condition to a list must sweep every *gloss* of that list — three restatements survived inside the two files it was already editing, one thirteen lines from the condition it contradicted](../../do-work/archive/retired.md#req-290)
- [REQ-289: a file arguing against a problem is not evidence it avoided it — the third consumer of the retired vocabulary stated this REQ's thesis in its own words while carrying the conflation](../../do-work/archive/retired.md#req-289)
- [REQ-253: close a site class by its condition, not the REQ's line list — the listed line was a read site and the real write sites were elsewhere](../../do-work/archive/retired.md#req-253)
- [REQ-249: make the sweep's condition BE the checker's condition — and expect the class to be wider than the marked spans; the retired reading survived as bare prose the sweep was structurally blind to](../../do-work/archive/retired.md#req-249)
- [REQ-312: derive same-package citation grammar from the manifest's live content directories, and make consumer ownership explicit instead of exempting missing targets](../../do-work/archive/retired.md#req-312)
- [REQ-193: key closed-state authority to the archived-fallback condition and return review-generated completions in place](../../do-work/archive/retired.md#req-193)
- [REQ-194: retain canonical structured detector evidence and test the source seam directly](../../do-work/archive/retired.md#req-194)
- [REQ-189: shared instruction contracts must inherit upstream token grammars and align prescribed shell publication timing](../../do-work/archive/retired.md#req-189)
- [REQ-190: delete obsolete action modes before rebuilding dispatch, and publish immutable outputs before mutable canonical files](../../do-work/archive/retired.md#req-190)
- [REQ-191: recover useful source contracts from history without restoring unsafe wrappers, and keep shared mechanics canonical](../../do-work/archive/retired.md#req-191)
- [REQ-192: keep presentation aliases exact, make guardrail callers condition-based, and test live command ownership at canonical seams](../../do-work/archive/retired.md#req-192)
- [REQ-197: test canonical-contract inheritance with active ordered directives and adversarial negations, not duplicated examples](../../do-work/archive/retired.md#req-197)
- [REQ-198: keep optional image batches private until status-backed success and replay the prescribed artifact shape](../../do-work/archive/retired.md#req-198)
- [REQ-199: promote portfolio publication into one executable owner and publish immutable output before mutable canonical state](../../do-work/archive/retired.md#req-199)
- [REQ-201: test active canonical delegation at execution boundaries and reject semantic restatements, not only copied keywords](../../do-work/archive/retired.md#req-201)
- [REQ-204: state both runtime boundaries in the prose beside the block so contract and code cannot drift](../../do-work/archive/retired.md#req-204)
- [REQ-206: `require(file, token)` tests vocabulary, not behavior — anchor an active directive to its step](../../do-work/archive/retired.md#req-206)
- [REQ-203: a substring match on a verb is not an assertion about meaning — police active directives with a replayed mutation matrix](../../do-work/archive/retired.md#req-203)
- [REQ-259: sweeping for the primitive beats sweeping for the token — but a sweep that finds a site and then dismisses it by its punctuation has still drawn the class at the marker](../../do-work/archive/retired.md#req-259)
- [REQ-270: a fix in an action file is silently defeated by an always-loaded crew-member file that still says the opposite — crew rules load before the route-specific instructions, and `general.md` was mirrored byte-for-byte into do-work-toolbox (until REQ-893, which left one copy in core)](../../do-work/archive/retired.md#req-270)
- [REQ-262: state a rule's out-of-scope class as a condition at the rule's home; a count in that sentence is clutter a prior REQ already removed from this paragraph](../../do-work/archive/retired.md#req-262)
- [REQ-269: a class bounded by a marker reopens under the next spelling — retire the marker from the checker's condition AND from its identifiers, and measure the widening before you trust it (635 hits naive, 17 after one narrowed ambiguity)](../../do-work/archive/retired.md#req-269)
- [REQ-288: a rule that requires every future author to reproduce a magic string is a defense with a per-use failure probability — move the decision to a marker the emitter sets once; and check whether the marker already exists before adding one, because this one did](../../do-work/archive/retired.md#req-288)
- [REQ-299: a rule scoped to a step cannot be inherited by readers at other steps — and a check that needs a list of sections can be turned into a check that every section mention states who writes it](../../do-work/archive/retired.md#req-299)
- [REQ-308: two rules that should be the same rule are pinned by comparing them, not by quoting either — and symmetry alone is satisfiable by weakening both sides, so it needs a floor beside it](../../do-work/archive/retired.md#req-308)
- [REQ-314: semantic checks over generated instructions must isolate the directive itself — nearby prose and fenced templates can otherwise satisfy a weakened property](../../do-work/archive/retired.md#req-314)
- [REQ-309: focused tests establish attribution, while a project-declared repository gate establishes whether the final tree is hand-backable — use both, and sweep downstream readers of the changed rule](../../do-work/archive/retired.md#req-309)
- [REQ-310: a template citation has a producer location and an emitted destination — judge the emitted path, and let existing gates expose source-relative assumptions in their own tests](../../do-work/archive/retired.md#req-310)
- [REQ-317: a preservation exception is incomplete until downstream catch-all handlers exclude it, and each reader needs its own isolated semantic assertions](../../do-work/archive/retired.md#req-317)
- [REQ-316: stamp creation and derived-record source selection are different contracts — a cross-file projection must re-read the record that actually landed on disk](../../do-work/archive/retired.md#req-316)
- [REQ-459: release staging follows the canonical completion result's reported targets, never a remembered lifecycle substep or filesystem inference](../../do-work/archive/retired.md#req-459)
- [REQ-417: deterministic action delegation needs one rooted read contract across mutating and read-only store paths, and every named TDD engine needs committed coverage](../../do-work/archive/retired.md#req-417)
- [REQ-409: a cleanup move can be locally safe and globally invalid — derived mutations need explicit successful-operation prerequisites, not just deterministic group order](../../do-work/archive/retired.md#req-409)
- [REQ-410: a canonical-tool migration is half-landed until every downstream report field, remedy, and reference can be satisfied from the new authority](../../do-work/archive/retired.md#req-410)
- [REQ-435: a delegated report source needs both evidence ownership and an explicit projection into the consumer's classification and totals; skipped coverage is not a finding](../../do-work/archive/retired.md#req-435)
- [REQ-411: a read-only decision command must preserve every identity-to-outcome association the mutation-owning action needs; aggregate counts are display evidence, not transition authority](../../do-work/archive/retired.md#req-411)
- [REQ-412: a lifecycle transaction's action, release staging, rollback metadata, and consumer prose must agree on one target set and ownership boundary](../../do-work/archive/retired.md#req-412)
- [family: alternate-writer-contract-drift] [REQ-477: an output-format rule is incomplete until every writer is swept; the standalone review writer would otherwise have kept emitting un-slugged, unindexed lessons](../../do-work/archive/retired.md#req-477)
- [family: budgeted-context-routing] [REQ-478: a bounded context pointer needs one shared limit and a mechanical cost for every entry form; targeted reads are not safely “cheaper” until their cost is reproducible](../../do-work/archive/retired.md#req-478)
- [family: budgeted-context-routing] [REQ-479: capture-only context routing is stale for old and serial-batch REQs; re-project the same bounded lesson set at claim for every route](../../do-work/archive/retired.md#req-479)
- [family: cross-action-exception-closure] [REQ-492: a lifecycle exception must be executable through every downstream action, not merely recognized by its owning command; prove TDD, qualification, review, release, commit validation, and result projection from the same evidence](../../do-work/archive/retired.md#req-492)
- [family: alternate-writer-contract-drift] [REQ-498: replacing the canonical archive/release/commit tail did not close the contract while operative overview and checklist prose still assigned those mutations to the orchestrator; sweep semantic restatements by ownership condition, not only the originally cited lines](../../do-work/archive/retired.md#req-498)
- [family: alternate-writer-contract-drift] [REQ-513: changing claim timing only in the canonical action leaves hand-back and user-guide readers acting on the old delayed-commit contract; test the owning command's exact transaction, then sweep every prose consumer of when that transaction lands](../../do-work/archive/retired.md#req-513)
- [family: alternate-writer-contract-drift] [REQ-461: an exact primary release-ownership contract still fails if legacy recovery keeps an independent admission rule; sweep alternate readers and test ownership-shaped inputs](../../do-work/archive/retired.md#req-461)
- [family: alternate-writer-contract-drift] [REQ-531: a routing headline can still override narrower captured exceptions and leave action-bearing readers stale; sweep writers and readers against the recorded scope](../../do-work/archive/retired.md#req-531)
- [family: alternate-writer-contract-drift] [REQ-566: retiring the heavy-lane permission gate needed a sweep past the three action files that stated it, to a board timeline label and three prime sentences that enumerated importers; review still found three more restatements in roadmap, handoff, and board actions the sweep missed](../../do-work/archive/retired.md#req-566)
- [family: restated-mechanism-unchecked] [REQ-639: a REQ's "Verified Facts" are claims, not evidence; two of five were wrong (`advance --checkpoint` drops no claims, `recover --take-over` resets one claim, not every sibling), and the builder checked only one, so a false Step 10 reason shipped through the merge until review read checkpoint_commands.go. Before shipped prose restates what a command does, read the command](../../do-work/archive/retired.md#req-639)
- [family: restated-mechanism-unchecked] [REQ-688: a test that "accepts the published capture examples" skipped the one check the UR example existed for (it passed no RawInput), so a four-backtick `text` fence that `capture-files` refuses under raw-input containment shipped green; when a doc example is pinned by a test, feed the test the same inputs the real command gets](../../do-work/archive/retired.md#req-688)
- [family: restated-mechanism-unchecked] [REQ-689: a brief's section citation is a claim too; `→ **Release and Queue Invariants (board-owned)**` fails the citation check because the heading carries its number, `14. `, so cite the heading's full text and let `shipped-package-reference-contract.sh` prove it](../../do-work/archive/retired.md#req-689)
- [family: restated-mechanism-unchecked] [REQ-787: a one-line restatement of a rule in another file ("a blocking question becomes a `pending-answers` follow-up, never a wait") dropped what happens to the original REQ, so a coordinator held two claims for about 10 hours waiting on the maintainer; replace a restatement with a pointer to the rule's one home, and widen the home when the pointer's case is not covered there](../../do-work/archive/UR-206/REQ-787-blocking-question-rule-points-to-step-3-5.md#lessons-learned)
- [family: alternate-writer-contract-drift] [REQ-640: adding a requirement source (`## Addendum (mid-run)`) is a reader-side contract change; the REQ named review Step 5 only, but review Step 2 and Route C plan validation restate the same source list, and a one-writer clause repeated on three sibling branches was missing from the fourth. Grep the restated phrase, not only the cited line, and read every sibling branch for the shared clause](../../do-work/archive/retired.md#req-640)
- [family: alternate-writer-contract-drift] [REQ-641: widening a trigger also stales the bold label that names the check, and a rule that tells an agent to read a state must name who writes it (the first build read "finalized or set aside" from run-manifest rows nothing writes); sweep the check's own label and skip rule, check the cited home describes the case in hand, and record per-REQ facts a later reviewer inherits as a fixed line in the durable review block, with the orchestrator deciding when to read them](../../do-work/archive/retired.md#req-641)
- [family: alternate-writer-contract-drift] [REQ-642: routing a new kind of entry into an existing output block is a writer-side change to that block; the builder read the HANDLED bullet as descriptive, but its omit rule ("omit when the sections held no DECIDE & STATE entry") would have dropped the late set-aside note in exactly the run where it was the only entry. Read the destination's own content rule and its omit or empty condition, and widen both](../../do-work/archive/retired.md#req-642)
- [family: alternate-writer-contract-drift] [REQ-644: a disambiguation added to a capture assessment also stales any closed count in the sibling assessment that lists its look-alikes ("the three look-alikes") and the user-guide example phrase that seeded the ambiguity ("leave this one for me"); key the list on its condition, fix the example wording at its source, and copy any UI label the new prose names from the UI source, not from the REQ text (the REQ's "Needs Input · Blocked" did not match the board's "Needs input · Blocked")](../../do-work/archive/retired.md#req-644)
- [family: alternate-writer-contract-drift] [REQ-648: a rule stated only in the action that normally writes a field does not reach a session that writes it from elsewhere; put the "not for this" sentence on the field's own schema line, which is what an off-path writer reads first, and check that every pointer you add or keep lands on a heading that exists (the old "Step 8 → Mid-run blocked flip" pointed at nothing)](../../do-work/archive/retired.md#req-648)
- [family: alternate-writer-contract-drift] [REQ-647: a transaction that clears part of a REQ's state can leave a sibling field that still steers the scheduler; `unblock` removed `blocked_by`/`blocked_at` but kept `assigned_to`, so clarify's "re-enters the queue" was false and the default run skipped the REQ silently. When an action reports a state change, check every field the next reader filters on, not only the fields the transaction wrote](../../do-work/archive/retired.md#req-647)
- [family: alternate-writer-contract-drift] [REQ-652: a new prose path that sets a terminal status outside the finalization transaction (clarify's "Done — I did it myself") must stamp `completed_at` itself, because the board resolves Done only from `completed_at` or a commit hash; the REQ text named `status_changed_at`, which left the card under Completion anomalies until review caught it. Also read a cited exception's own condition before building on it (capture's empty-UR rule is fold-only), and decide the uncovered case in one clause rather than widening the exception](../../do-work/archive/retired.md#req-652)
- [family: alternate-writer-contract-drift] [REQ-675: a rule about what a review writes ("name the stages you covered in the result's one-line summary") reached the human report but not the persisted `**Acceptance:**` line, which a reviewer fills from a template placeholder far below the rule; review found three candidate lines. When a rule shapes text that is also persisted, name the persisted line in the rule, and keep the template itself unchanged when the REQ forbids touching it](../../do-work/archive/retired.md#req-675)
- [family: alternate-writer-contract-drift] [REQ-692: an action's read-only rule was restated on six lines (description, intro, Rules, a rationalization row, Red Flags, checklist), not the four the REQ named; adding an opt-in write mode needs a per-line sweep of every restatement, and a per-line probe ("each match must name the flag on the same line") caught the two extra. Review found the same gap one level out: the new caller was admitted at capture's entry sentence but not where the Fold-First Rule names who may promote a finding to a REQ](../../do-work/archive/retired.md#req-692)

- [family: condition-preserving-prose-extraction] [REQ-509](https://github.com/knews2019/skill-do-work/blob/main/do-work/archive/REQ-509-merge-common-rationalizations-into-one-crew-member.md#lessons-learned): moving judgment into a shared loader must retain its source condition; a local Scope reminder becomes an unintended Route A requirement if transplanted unconditionally. Prove both active readers load the shared owner and independently review each moved condition.
- [family: condition-preserving-prose-extraction] [REQ-653: a word-count ceiling on a source file is met by the moved passages only if their pointers are tiny; the remaining margin came from deleting restatements that the move exposed (the same rule stated in Architecture, Input and Rules), so search for duplicates of each moved rule before compressing anything else, and compare each compressed paragraph with its original for dropped reason clauses (review caught "an unmerged one can pass" missing from Cleanup)](../../do-work/archive/retired.md#req-653)
- [family: status-as-phase-marker] [REQ-570: a phase must not become a status — the `pending-heavy-testing` hold returned verified work to `pending`, where dependents could no longer build on it; deleting the status and reading the hold from the section plus commit the record already carries removed eight readers and one round trip](../../do-work/archive/retired.md#req-570)
- [family: one-sided-similarity-ratchet] [REQ-554: a cross-file similarity count cannot catch a one-sided return, which is usually the return you get — and a ceiling set to today's measurement has no headroom by construction](../../do-work/archive/retired.md#req-554)
- [family: ratchet-without-headroom] [REQ-556: deleting prose is only safe once each sentence's successor is named; a ratchet with no headroom fails on formatting, `grep -c` counts lines, and a one-sided ratchet guards half the property](../../do-work/archive/retired.md#req-556)
- [family: example-path-read-as-citation] [REQ-676: a usage example's user path that starts with a shipped package directory name (the first draft's example path began with the docs directory name and a slash) is read by the staged-skills runtime-reference scan as a package citation and fails as unresolved; pick example paths whose first segment is not a package content directory such as `actions`, `docs`, `tools`, `hooks`, `crew-members` or `specs` (illustrative, not exhaustive)](../../do-work/archive/retired.md#req-676)
- [family: example-path-read-as-citation] [REQ-775: a consumer path under `docs/` reads as a citation of the package's own `docs/`; prose takes the `<project-root>/docs/...` prefix, but a cell of an exact repo-relative table format cannot, so that folder needs a line in the consumer-docs prefixes of `staged-skills-contract.sh`, and only `--heavy-lane staged-skills` proves it (the builder's contract-regressions and shipped-reference runs passed while that lane went red). A new untracked file also escapes `shipped-package-reference-contract.sh` until it is in the index (`git add -N`)](../../do-work/archive/UR-202/REQ-775-baseline-action-writes-one-area-product-rules.md#lessons-learned)
- [family: read-only-action-tool-side-effects] [REQ-677: a read-only action that drives an external tool must say where the tool runs and what its cleanup may touch; playwright-cli wrote session files into its current directory, and the first cleanup rule ("remove anything the browser tool wrote") would have let an agent revert a tracked file or delete a file the user made. Run the tool from the evidence directory, record git status with every untracked file listed before and after, and remove only new untracked paths the tool demonstrably wrote](../../do-work/archive/retired.md#req-677)
- [family: added-value-skips-partition-rule] [REQ-678: the builder added a fourth stage result ("not applicable") but left the verdict rule that partitions on stage results at three cases, so a target whose live acceptance did not apply had no verdict; review caught it and the fix was two lines. When you add a value to a set that a decision rule partitions on, re-read every rule over that set and give the new value a case](../../do-work/archive/retired.md#req-678)
- [family: read-only-action-tool-side-effects] [REQ-867](../../do-work/archive/UR-243/REQ-867-local-read-only-catch-up.md#lessons-learned) Compare refs, index bytes and queue records after a read-only briefing. A lifecycle helper can commit changes and leave status clean.
- [family: checkout-credit-vs-delivery] [REQ-868](../../do-work/archive/UR-243/REQ-868-catch-up-upstream-checks.md#lessons-learned) A request credit on HEAD says nothing about a different integration tip. Inspect the intended base and current code to catch branch-only fixes and later reverts.

## Template

Action files follow a consistent structure. When adding or modifying actions, use this template:

```markdown
# [Action Name] Action

> **Part of the do-work skill.** [1 sentence: what it does and when it's invoked.]

[Optional: read-only flag, philosophy, or key principles — 1-2 paragraphs max]

## When to Use

**Use when:** [2-4 bullets — positive triggers]
**Do NOT use when:** [2-3 bullets — explicit exclusions, with redirect to correct action]

## Input

[What parameters drive behavior: $ARGUMENTS, target REQ/UR, modes]

## Steps

### Step 1: [First action]

### Step 2: [...]

### Step N: [Final action]

## Output Format

[What gets produced — report structure, file changes, or user-facing output]

## Rules

[Include only if earned — see below. Constraints specific to this action, not restated engineering hygiene.]

## Common Rationalizations

[Include only if earned — see below.]

| If you're thinking...              | STOP. Instead...     | Because...               |
| ---------------------------------- | -------------------- | ------------------------ |
| [Shortcut the agent might attempt] | [What to do instead] | [Why the shortcut fails] |

## Red Flags

[Include only if earned — see below.]

- [Observable symptom that something went wrong — helps reviewers detect problems after the fact]

## Verification Checklist

[Include only if earned — see below.]

- [ ] [Concrete exit criterion with evidence requirement]
```

**Required:** Description blockquote, Steps (numbered). **Common:** Input, Output Format, When to Use.

**Earned, not mandatory: Rules, Common Rationalizations, Red Flags, Verification Checklist.** Add one only when the file has something a capable model would otherwise get wrong — do-work machinery (a queue/pipeline mechanic, a frontmatter or schema contract) or a hard-won failure mode with a traceable origin (a real REQ or incident this stops from recurring). "This is generic engineering advice a capable model already follows" is an explicit *non*-reason — true or not, it doesn't earn a section.

**The test, not a vibe:** before adding a Common Rationalizations row, ask *can I name the specific failure this row prevents, and where it happened?* No → don't add the row. If every row in a table fails that test, omit the whole section — a generic table is worse than no table: it teaches the reader the section is decorative, so they stop reading the ones that aren't. Apply the same test to Rules and Red Flags — specific to this action, not restated hygiene ("write tests," "don't skip validation"). When a file has nothing that passes, omit the section entirely; don't ship it empty or generic to satisfy the template.

**State intent, not a directive rule, when a capable model can infer the rest.** "Report drift, don't fix it inline" gives the model this action's boundary in one line — a five-line Rules section re-deriving why inline fixes are bad adds nothing a capable model didn't already know.

`_dev/tests/contract-regressions.sh` locks in the Common Rationalizations rule: a new action file's table must contain at least one do-work-specific noun (illustrative, not exhaustive, per Closed Enumerations Go Stale in `prime-shell-commands.md` — e.g. REQ, UR, queue, frontmatter, pipeline, archive) or the suite fails, naming the file and the fix.

**Section order when present:** Philosophy → When to Use → Input → Steps → Output → Rules → Common Rationalizations → Red Flags → Verification Checklist.

## Agent Compatibility

Action files must work with **any** agentic coding tool:

- Use generalized language ("spawn a subagent", "use your environment's ask-user prompt") — no tool-specific APIs in action files.
- Each action file should work as a standalone prompt pasted into a basic chat interface.
- Design for the floor: the simplest agent that can read/write files and run shell commands must be able to follow the instructions. Subagents and parallel execution are nice-to-haves.
- [family: absolute-step-outranks-project-rules] [REQ-699: an absolute "do not" step in a shipped action outranks the consumer project's own instructions in an agent's reading. `ai-report revise` step 7 said "Do not commit", so in a project whose instructions ask for committed increments the agent handed back an uncommitted bundle, the user deployed, and the live site showed the stale report. The step had been written from the originating report's scope line "committing stays the user's or the run's decision, as today", which was a default, not a prohibition. Key such steps on the project's rules ("commit as the project's rules say"), state the rule once where every form of the action reaches it, and keep the run's ownership and "never push" as the only absolutes. The same change found the prose counting judge findings as "that one link" where the code emits one finding per href: when prose restates a count the code computes, read the loop, not the typical case](../../do-work/archive/retired.md#req-699)

## Accepted Variants

- **Sub-command dispatchers** (`prime.md`, `bkb.md`) — Use a Sub-Commands table instead of flat steps. Each sub-command has its own workflow section.
- **Multi-mode actions** (`review-work.md`, `tutorial.md`) — Use a Modes table, then separate workflow sections per mode. A single `Step 1: Mode Selection` dispatcher at the top is acceptable.
- **State-based actions** (`version.md`, `pipeline.md`) — Response sections keyed by input type instead of sequential steps.
- **Checklist-based diagnostics** (`forensics.md`) — Use a `## Checks` section with independently-runnable items instead of ordered `## Steps`. Each check is a diagnostic probe, not a sequential step.
- [family: alternate-writer-contract-drift] [REQ-744: changing the closing band reached the shared writer, reference, skeleton and guide. The old one-layout count survived in a copied CSS comment. Sweep comments in template assets as well as writer routes and guides](../../do-work/archive/UR-183/REQ-744-report-writer-ranks-gallery-samples.md#lessons-learned)
