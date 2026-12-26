---
id: REQ-901
title: 'Make the setup of a knowledge base simpler'
status: claimed
created_at: 2026-12-25T18:13:17Z
user_request: UR-254
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-action-files.md]
tdd: false
maintenance: false
impact: impact-user-visible
effort_estimate: effort-substantive
suggested_spec: refactor
batch: slop-audit-2026-12-25
depends_on: [REQ-892]
claimed_at: 2026-12-26T19:22:06Z
route: A
estimate:
  p50_active_minutes: 40
  confidence: medium
  calculated_at: 2026-12-26T19:22:14Z
  basis:
    - Route A
    - 25-file write set
    - 5 acceptance criteria
    - cross-route regression gates
dispatch_at: 2026-12-26T19:22:14Z
---
# Make the setup of a knowledge base simpler
## What
An audit found 4 small leftovers of one kind: knowledge package. Cut each one as listed below.

## Why
Together about 983 lines without tests, partly estimated. The program works without them, but every project carries them, and a rule or helper that exists twice must be changed twice.

## Detailed Requirements
- Rollback engine behind `bkb-init` (about 479 lines). Embed the 15 templates. Never overwrite a file, refuse links. A template named `CLAUDE.md` needs another file name. Notes: `cli-knowledge-4`.
- `bkb-reference.md`, a copy of those templates (about 404 lines). Reword `bkb.md:77`. Notes: `toolbox-docs-5`.
- Checklists in the decision-log prompt (about 64 lines). Look in `do-work/archive` first. Notes: `knowledge-package-10`.
- Lint rules told again in `bkb.md` (about 36 lines). State one cluster limit. Notes: `knowledge-package-11`.

## Red-Green Proof
**RED prompt/case:** `wc -l skills/do-work/tools/do-work-cli/internal/knowledgecommands/bkb_init.go`

**Why RED now:** It prints about 1,000 lines for writing 15 small files.

**GREEN when:** `bkb-init` in an empty scratch project writes the same files byte for byte as before, refuses to overwrite an existing file, refuses a link, and `--fill-gaps` completes a partial setup.

**Validation:** Inferred during capture from the acceptance check in the request

## Constraints
- `garden` stays a command of its own. The user still types it.
- The eight personas of the wiki stay until the user decides about them.
- A row that needs more than its text says is left out and recorded in `## Decisions`. It does not make this REQ bigger.
- Batch: one release per REQ, so each cut can be refused or reverted alone. The changelog entry says what is gone and which version still has it.
- Batch: change the matching rule in `docs/product-requirements/` in the same commit when a cut removes what it promises.
- Batch: move a test that proves a race, a link refusal or byte-exact writing to the direct command. Do not drop it.
- Batch: when this REQ is done, `go build ./...` passes in both modules, the full gate of this repository is green, and an update from the previous release works in a scratch project, where `just do-work-cleanup` still runs. What `capture`, `run`, `clarify`, `commit`, `cleanup`, `bkb`, `ai-report`, `narrate` and the board views do for the user does not change, unless a requirement above says so.
- Batch: pushing and publishing stay with the user.

## Dependencies
- REQ-892 (Remove the memory engine and close its trial) first: the request asks for this order, because both change the same files.

## Builder Guidance
Firm on the list. The line counts are only for orientation. File and line numbers come from v0.355.3 unless the text says otherwise, so search by name.

## Required Lessons — Dropped for Budget
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (10,000 tokens): its area matches, but the satellite is only partly slugged and alone exceeds the 2,000 token budget. Search it by keyword.

## Finding Provenance
- **Finding:** T7, source: `do-work/inbox/2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`, no severity given
- **Verbatim claim:** "T7, Knowledge package"
- **Verdict:** Accept
- **Evidence:** Checked by name on v0.360.0 (`6e3c5c62b`): the main parts are still there.
- **Surface-cost:** N/A, a direct repair or deletion
- **Queue check:** REQ-880 to REQ-885 were queued at capture. None of them shares this root cause.

## Assets
- `do-work/user-requests/UR-254/assets/REQ-901-audit-notes.md`: where each part is, what breaks, and what the two reviewers corrected. Read the matching section before each cut.

## Full Context
See `do-work/user-requests/UR-254/input.md` for the complete input.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: "turn the five suite requests into tickets", finding T7 in `2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`*
