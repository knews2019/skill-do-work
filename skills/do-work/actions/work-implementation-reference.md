# Work phase: implementation

> Companion to [work.md](./work.md); core queue procedures. Read when its phase routing selects this file. Existing step numbers remain stable.

### Step 6: Implementation

When the REQ's Assets pin a Tinka prototype, give the builder that exact project-relative HTML file as the visual specification. The item link can show a newer version. If the file is missing, flag the gap instead of substituting the current tile.

**Agent rules loading:** Before dispatch, apply the Schema Read Contract in `actions/work-reference.md`. Skip missing crew files without blocking.

1. **Always load** `crew-members/general.md`, `crew-members/coding-guardrails.md` and `crew-members/communication-style.md`. Use Outgoing drafts when writing for others.
2. **Always load** `crew-members/shared-principles.md` for implementation and review.
3. **Conditionally load** `crew-members/[domain].md` for the normalized domain. Warn and use general for unknown values.
4. **Conditionally load** `crew-members/testing.md` for `tdd: true`, testing work or the second and later attempts to fix failing tests. Load `crew-members/debugging.md` for those retries and remediation.
4a. **Conditionally load** `crew-members/security.md` for the security domain or security-sensitive work, including authentication, authorization, sessions, cryptography, secrets, input handling and other OWASP risks. Load when unsure.
4b. **Conditionally load** `crew-members/supply-chain.md` for new services, apps, packages or deployables, dependency changes and install, build, image or CI install configuration. Load when unsure.
4c. **Conditionally load** `crew-members/go-style.md` for Go work, including `.go`, `go.mod` or a new Go service.
5. **Conditionally load** `crew-members/maintenance.md` alongside coding guardrails only for normalized `maintenance: true`. Never infer it from the description.

Before the relevant task, load `crew-members/background-agents.md` for detached or parallel agents, `crew-members/clear-questions.md` for interactive questions, `crew-members/anti-slop.md` for human-facing artifacts and `crew-members/prompt-injection.md` before reading untrusted content.

**Overlapping parallel writers:** If implementation is manually split among concurrent agents whose declared file lists or globs overlap, give each overlapping writer its own worktree and branch before any write, then hand every branch back for serial reconciliation and merged-state verification (`crew-members/background-agents.md` → **Worktree isolation is a separate axis**; `actions/worktree-isolation-reference.md` → **Worktree Dispatch Mode (Step 1)**). Read-only and declared-disjoint parallel work stays unisolated; `do-work run` uses one worktree per builder regardless of overlap.

For a selected AI-Evaluation-Loop, first reconcile the active fix attempt and any integration receipt per `actions/ai-evaluation-loop-reference.md` Step 4. A consumed attempt proceeds to qualification/testing; a new accepted fix gets its own active handback path before the rule below is applied.

**Late discovery of a hand-back.** When the hand-back file at the exact path in this REQ’s run-manifest row already exists, stamp `builder_handback_at` with the current UTC instant if absent and skip dispatch, even if the row still says `working`. Skip the builder timing event and say so: the recorder samples end time when invoked, so replay would charge the gap between sessions as builder work. Then list this REQ's merges with `git log --first-parent --format=%h --grep='^\[REQ-NNN\] merge builder branch'` (newest first). If any exist, set `<pre>` to the first parent of the oldest merge. If the newest one's second parent is the tip of `<operative_name>` (`git rev-parse <newest>^2 <operative_name>` prints one hash twice), the merge landed before a crash: go to Step 6.25 with `<merge_hash>` = that newest merge. Otherwise go to **Hand-back merge**.

Spawn a **general-purpose agent** with the loaded rules, any files listed in the `prime_files` array, and context appropriate to the route:

- **Route A**: Request content only — "triaged as simple, aim for a focused minimal change"
- **Route B**: Request + exploration output — "follow existing patterns identified above"
- **Route C**: Request + plan + exploration output — "implement according to the plan"

**Live dispatch and return.** When the builder accepts dispatch, hold the current UTC instant and write it into this REQ’s run-manifest row when present. Stamp `dispatch_at` with it only if absent, using `frontmatter set` under **Stamps are append-only** (`actions/work-reference.md`). A dispatch rejected before acceptance adds no stamp. On a fresh return, stamp `builder_handback_at` with the current UTC instant if absent, then append exactly one `record-timing-event --category builder-work --operation "builder worktree build" --started-at <accepted dispatch instant>` for this REQ and run before **Hand-back merge**. Use this attempt’s held instant. The durable `dispatch_at` records the first accepted dispatch and may belong to a prior attempt.

All routes include these instructions to the agent (pointers — the underlying rules live in the loaded crew-members files and in the REQ frontmatter the orchestrator already wrote):

**Required-lesson regime — three additive layers, never substitutes.** Before implementation, the builder reads every current `required_lessons` entry unconditionally (captured stamps plus Step 5 claim-time matches), using whole-satellite or matching-family-bullets semantics. Independently, the touch-conditional Lessons Discipline rule still applies to every REQ, stamped or not, so a relevant satellite excluded by the budget can still be required by the touched prime. If any required path is missing, proceed without it and name the missing entry in the hand-back; never turn missing lesson context into a build blocker.

- **Crew rules govern behavior:** `crew-members/general.md` (always loaded) carries the Prime Files philosophy, Lessons-discipline, test-writing posture, cross-REQ test-break rules, and Discovered-Tasks contract. `crew-members/coding-guardrails.md` (always loaded) carries the implementation-time guardrails — that file is authoritative for which ones, and is deliberately not re-enumerated here. Domain/testing crews layer on top per Step 6's loading order. The builder reads these — do not re-state their contents inline.
- **Prime files come first:** Read every path in `prime_files` before touching code. If the primary utility you are modifying has no prime, investigate and create one (`prime-[name].md`), then update REQ frontmatter. Each prime's `lessons-[name].md` satellite encodes prior mistakes in that area — the unconditional `required_lessons` reads above are additive to reading it whenever the change touches code the prime's Read-first or Traps entries name (`crew-members/general.md` → Lessons Discipline).
- **P-A-U phasing is mandatory:** Edit the REQ's "AI Execution State (P-A-U Loop)" checkboxes in real time. [PLAN] writes a brief technical approach. [APPLY] stays in declared scope. [UNIFY] runs `git diff --stat`, runs native linters, and lists each file checked (the orchestrator audits this during Qualification and Testing Judgment). Route A ticks the boxes and adds no text.
- **TDD mode when `tdd: true`:** Follow RED → GREEN → REFACTOR. Anchor RED on the REQ's `## Red-Green Proof` section if present — it arrived with the REQ and is not yours to write. Report the red-green evidence (test name, failure-before, pass-after) — Qualification and Testing Judgment verifies it.
- **Captured proof first:** If `## Red-Green Proof` is present, its RED prompt/case and GREEN outcome are the primary behavior tests must prove. Only adapt with documented reason.
- **Log Decisions as D-XX:** Significant implementation choices not dictated by plan/requirements become numbered entries in a `## Decisions` section. Continue numbering from the `<!-- D-XX counter: ... -->` comment Step 3.5 left behind; if none, start at D-01. Each decision needs reasoning — without it, the intent trail breaks. Sort each by the decide-vs-escalate gate (`crew-members/coding-guardrails.md` § Think Before Coding): a reversible, low-reach choice is **DECIDE & STATE** (reasoning only — it surfaces later as a *handled* item); a choice that's irreversible/expensive, taste-dependent, or genuinely contestable is **ESCALATE** — add `Value:` and `Risk:` lines so the hand-back can surface them. An ESCALATE entry whose real answerer is a named outside stakeholder additionally carries `Answerer: <name>` (and `Irreversible: yes — [why undoing is expensive]` when that holds) — the same clauses as Step 3.5, and Step 8 routes it to that person's stakeholder REQ instead of a `pending-answers` follow-up.
- **Write only inside the declared scope:** the REQ's `## Scope` "Files I will touch" list (mirrored to `write_set` at Step 5.5) is the builder's write boundary — read it; it is not yours to write. Needing a file outside it has two paths. When the REQ's own requirements or completion proof already require that file class, the declaration contradicts the REQ: flag it before editing, proceed with the required class, and report the contradiction plus the actual files. Otherwise it is a scope expansion: **stop and report to the orchestrator; never silently write it.** The orchestrator records the request and its resolution in the REQ trail as a `## Decisions` D-XX entry (it is a scope judgment) and extends both the Scope list and `write_set` before a serial builder continues, or from an unattended/worktree builder's handback before integration. An **absent or empty `write_set` is not a write prohibition** — but it is not a stated boundary either, so it is not licence: it means this REQ never ran Step 5.5 (a Route A REQ, or one whose `## Scope` was stripped by crash recovery), so derive the boundary from the REQ's own text and keep the change inside it — do not read the empty field as full-scope freedom.
- **Write only on your own branch, never the orchestrator's state:** commit on this REQ's branch and hand back the manifest; the orchestrator is the sole integrator and merges. On the worktree rung, never write the main tree; on the branch rung, every commit stays on this REQ's branch and every `do-work/` path stays the orchestrator's (`actions/worktree-isolation-reference.md` → **Isolation ladder**). **In worktree dispatch mode, `## Decisions` and `## Discovered Tasks` go in your hand-back** under the same headings, because the REQ file is a main-tree path. A shared file that needs one line of wiring is an **integration seam**: hand back the exact line and where it goes rather than editing the shared file yourself.
- **Out-of-scope finds go to `## Discovered Tasks`** (a separate section, not nested inside Implementation Summary) — do not fix inline. Step 8 classifies and queues them.
- **Report back the file manifest:** list every source file created/modified/deleted with the action verb, plus tests touched. The orchestrator writes the formal `## Implementation Summary` from your report — that section is not yours to write.
- **Report lesson evidence:** list each `required_lessons` entry read, whether it was whole-satellite or family-targeted, and every missing entry that was skipped. This evidence belongs in the hand-back even when the implementation file manifest is otherwise short.
- **Standard freedoms and obligations:** Full file/shell access. Escalate to explore or plan if the work proves harder than triaged. Document blockers explicitly. Identify and run related existing tests; honor any test-command map in the prime file (takes precedence over generic detection).

**Hand-back merge (the orchestrator's job, not the builder's).** At builder hand-back, before Step 6.25, read and execute the full sequence in `actions/worktree-isolation-reference.md` → **When to merge, and the range every evidence step reads**. Run it on the integration branch and retain `<operative_name>`, `<pre>`, and `<merge_hash>` for the downstream evidence steps, following [State across command blocks](../docs/prescribed-shell-primitives.md#state-across-command-blocks).

After the hand-back is successfully merged, stamp `integration_at: <now>` using the Timestamp rule, only if the field is absent (`frontmatter set` enforces this; **Stamps are append-only**, `actions/work-reference.md`). A failed or empty hand-back does not create an integration observation.

### Step 6.25: Implementation Summary

After implementation completes, write a manifest of what changed to the request file. This is the primary auditability artifact — without it, there's no way to verify the REQ was implemented without digging through git history.

**If a `## Implementation Summary` section already exists** (e.g., from a re-qualification or remediation loop), **replace it entirely** with the new content. Do not append a second copy. The most recent implementation is the one that matters.

Append (or replace) in the request file:

(write the manifest per the **Implementation Summary Template (Step 6.25)** in `actions/work-reference.md`)

**Rules:**
- **Mandatory for all routes.** Route A gets a short list. Route C gets a detailed list.
- List all project files that changed — source code, config (`package.json`, `Dockerfile`, CI YAML), documentation, etc. Exclude only `do-work/` metadata files.
- Mark files as `(new)`, `(modified)`, or `(deleted)`.
- The "What was done" summary should be factual, not aspirational — describe what you built, not what the REQ asked for.
- This section is the primary auditability artifact. If `Files changed` only lists `do-work/` paths or is empty, the REQ was not implemented.
- **Already-green repository-gate repair exception:** only the exact durable no-op evidence in `actions/work-reference.md` → **Already-green repair no-op completion** permits `**Files changed:** None — verified repository-gate repair no-op.` The exception proves that implementation was unnecessary; it never blesses an empty ordinary REQ.
- **Design-artifact exception:** For `domain: ui-design` requests that produce design deliverables rather than code (wireframes, IA specs, visual specs, interaction specs), the artifact files themselves count as project files. Place them in the project's design docs directory (e.g., `<project-root>/docs/design/`) — not inside `do-work/`. The Implementation Summary lists these files normally.
