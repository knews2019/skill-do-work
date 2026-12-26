# Roadmap Action

> **Part of the do-work skill.** Invoked when the user wants a survey of the queue: what's done, what's in progress, what's pending, and a feasibility read on what's actionable next. Read-only — never modifies REQs, frontmatter, or files.

Use `forensics` for broken state. Survey existing work only.

## Input

Optional argument may scope the report (id tokens — `REQ-NNN` and `UR-NNN` — follow the **Target ID Resolution** contract in `actions/work-reference.md`):

- *(no argument)* — full survey across queue, working, and archive
- `pending` — only `do-work/queue/` REQs (what's actionable now)
- `in-progress` — only `do-work/working/` REQs
- `done` — only archived REQs
- `UR-NNN` — scope to a single user request and its REQs
- `REQ-NNN` — status, feasibility, dependencies in both directions and siblings under its UR. Leave deeper inspection to `../../do-work-toolbox/actions/inspect.md`.
- `since <date>` — filter archive entries to those completed on/after the date

Combine multiple IDs. Note an unknown argument and fall back to the full survey.

## Steps

### Step 0: Surface Notes

Strip HTML comments (including parked bullets) from the text read from `do-work/notes.md`. After the overall picture, show only the bullet lines verbatim in a `## Notes` block, in order, including duplicates, even with an empty queue. Omit the block silently if the file or active bullets are absent. Never edit the file.

### Step 1: Inventory

Walk the do-work tree and collect:

- `do-work/queue/REQ-*.md` — pending and `pending-answers`
- `do-work/working/REQ-*.md` — actively claimed
- `do-work/archive/**/REQ-*.md` — terminal status (completed, completed-with-issues, failed, cancelled)
- `do-work/user-requests/UR-*/` — open URs and their referenced REQs

For each REQ, capture: id, title, status, route (if set), `user_request`, `created_at`, `claimed_at`, `completed_at`, `domain`, `addendum_to`, `kb_status`, `tdd` (frontmatter, default false if absent), and which `##` sections exist (note especially the presence/absence of `## Red-Green Proof`).

Read files directly, including without Go. Apply the **Schema Read Contract** in `actions/work-reference.md` before classification. Report counts of unknown values by field and use the specified fallbacks.

### Step 2: Classify Pending Work by Feasibility

For each REQ in `do-work/queue/`, assign a feasibility bucket using only what's visible in the file:

- **Ready** — pending with a clear `## What`, no unresolved addendum chain and all dependencies completed or completed-with-issues. Leave untriaged work for the work loop.
- **Needs clarification** — `status: pending-answers`, OR the request body contains explicit open questions, OR scope is too vague to triage (one-line title with no `## What` body).
- **Blocked** — cite the outstanding addendum or dependency, external condition in prose or `blocked_by` for `status: blocked`. For `blocked-dependency-cycle`, tell the user to edit `depends_on` in one request in the cycle, then set its status back to `pending`.
- **Stale** — `created_at` more than 30 days old AND not yet claimed. Flag for re-confirmation; the user may no longer want it.

Cite evidence for each classification. If every request lands in one group, check the rubric again. Surface overlaps for the user to decide. Never change status or consolidate work.

### Step 2.5: Assess TDD Posture for Pending Work

For each REQ in `do-work/queue/`, classify TDD posture using only frontmatter and section evidence:

- **TDD on** — `tdd: true` in frontmatter. Note whether `## Red-Green Proof` exists (mandatory for TDD-on per the capture contract; flag as a gap if missing).
- **TDD eligible** — `tdd: false` or absent, but the REQ describes testable behavior the heuristic would flag (pure logic, data transformations, API handlers, utility functions, behavior-changing bug fixes). Strong signals: a `## Red-Green Proof` section, an explicit input/output example in `## What`, or `domain: backend | testing`. Surface as "could turn TDD on."
- **TDD not applicable** — `tdd: false` or absent, and the REQ is UI layout, copy/content, config tweak, glue code, or pure refactor. Don't surface a recommendation; just record the posture.

Cite the specific evidence that drove the classification (e.g., "tdd: true + Red-Green Proof present", "tdd: false but Red-Green Proof present → eligible", "domain: ui-design, copy change → not applicable"). Never reclassify the frontmatter — this is a read.

### Step 3: Roll Up Completed Work

For each REQ in `do-work/archive/`:

- Group by `user_request` (UR-NNN) and by completion week.
- Note any UR with all REQs completed (candidate for UR archival — surface, don't act).
- For `kb_status: pending`, suggest `do-work review-work REQ-NNN` with "drop now REQ-NNN", after `do-work-knowledge bkb init` if needed.
- `promoted` records a past inbox drop. Never change it based on current location. If the knowledge base is absent, group those REQs and note the missing root once. Otherwise search recursively under `<kb>/raw/` for the exact `kb_entry` filename or its six-digit `HHMMSS-` collision copy. Report only the winning location, in this order:
  1. `processed/YYYY-MM-DD/` (latest date) is complete.
  2. `capture/<type>/` needs `do-work-knowledge bkb ingest`.
  3. `inbox/` needs `do-work-knowledge bkb triage` then ingest.
  4. No match means inconsistent data. Flag the missing file.
  Break ties in capture or inbox by latest file mtime, which may change after a clone or restore.
- Record test-first posture and flag missing proof for completed `tdd: true` work.

### Step 4: Highlight In-Progress Work

For each REQ in `do-work/working/`:

- Collect id, title, route, current phase (most recent `##` section), how long claimed, and `tdd` posture (on/off) as evidence.
- Do **not** flag stuck work here — that's forensics' job. Just report state.

## Output Format

The collected facts are evidence for you. Tell the user what they mean under `crew-members/communication-style.md`. Start with the overall picture and what can be done next. Describe each piece of work in plain words before its identifier; explain blockers and the action needed. Include relevant stale work, test-first recommendations and lesson handoffs with their next steps. Surface notes verbatim as Step 0 requires. Omit empty sections. If nothing is ready, say so without inventing work. If the queue is empty, say so and briefly describe recent completions when present. Do not print scan-date or scope headers, field names, or a mechanical table of facts. Give identifiers only with the work they identify.

## Rules

- **Cap each section at 20 entries** by default; if more exist, list the top 20 and note "(N more — narrow scope with an argument)".
- **Don't editorialize on REQ quality** — actions/verify-requests.md handles that. Roadmap reports state, not content health.
- **Don't recommend code changes.** Suggested next steps must be do-work commands or human decisions, not implementation work.
