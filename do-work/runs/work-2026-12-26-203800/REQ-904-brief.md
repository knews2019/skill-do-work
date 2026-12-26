# Builder brief for REQ-904

Read the common rules first and follow them: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/common-brief.md`

- Act as a pragmatic senior developer. Use judgement, not pedantry.
- Build only what the REQ asks. No extra options, layers or refactors.
- If a question comes up, use the REQ's recommended answer or a sensible default, record it and continue. Report BLOCKED only when no sensible default exists. Never ask and wait.

- Branch name for `git branch -m`: `worktree-agent-REQ-904-shorten-the-toolbox-instructions`
- Hand-back file: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/REQ-904-handback.md`
- Subject prefix of every commit: `[REQ-904] `
- Extra crew files to read: `maintenance.md`, `go-style.md`
- Guidance, not override: `skills/do-work/specs/refactor.md`
- Audit notes, read the matching section before each cut: `/Users/t2/2code/skill-do-work2/do-work/user-requests/UR-254/assets/REQ-904-audit-notes.md`
- The full input of the user, for context only: `/Users/t2/2code/skill-do-work2/do-work/user-requests/UR-254/input.md`

## Notes from the coordinator
Your base has REQ-893 merged: crew files exist only in the core package and are cited as `../../do-work/crew-members/<name>.md`. `present-work` and `present-video` (REQ-906), `interview` and the memory actions are gone.
REQ-903 runs at the same time and shortens the core package. You own everything under `skills/do-work-toolbox/`, and in the CLI only `internal/toolboxcommands`. Do not touch `skills/do-work/actions/`, `skills/do-work/crew-members/` or `_dev/primes/lessons-action-files.md`. REQ-896 and later requests work in other CLI packages.
One commit per row, so one row can be reverted alone. Before you delete a closing row, search for its rule in the same file and in the file that the step loads. When the rule stands nowhere else, move it into the step that it protects. Put a list in the hand-back: each moved row, from where to where. The number of deleted rows is not a goal.
Never lose: that `inspect` changes nothing, a rule about consent, deletion, secrets or publishing, and the opt-in variable for images with its warning.
One small repair on the way: `actions/completed-work-presentation-reference.md:3` says that `stakeholder-report` uses the same archive evidence as `ai-report`. It inherits only two sections, Safety Load Order and Collision-Safe Publication. Say that.
Row "Dry run and own commit in `architecture.go`": remove the options from `command_usage.go` too (`cmd/do-work-cli/command_usage_test.go` compares both), and from every text and recipe that offers them. Keep the exclusive folder claim and its race test.
Row "`ideation-adhd` in `install`": read the note, then check `install.md`, both help menus and the router for the name.
Checks at the end, run them at the same time: `bash _dev/tests/audit-lockins.sh`, `bash _dev/tests/shipped-package-reference-contract.sh`, `bash _dev/tests/prescribed-shell-canonicalization.sh`, `bash _dev/tests/defensive-surface-audit.sh`, and in the CLI module `go vet ./...` and `go test -p 2 ./internal/toolboxcommands/ ./cmd/do-work-cli/`. End every command that runs in the background with `< /dev/null`, or a test that reads the terminal gets paused for ever.

---

# The request (copy of the working file)

---
id: REQ-904
title: '[impact-rule-change] Shorten toolbox instructions that repeat themselves'
status: claimed
created_at: 2026-12-25T18:13:17Z
user_request: UR-254
domain: general
prime_files: [_dev/primes/prime-action-files.md]
tdd: false
maintenance: true
impact: impact-rule-change
effort_estimate: effort-substantive
suggested_spec: refactor
batch: slop-audit-2026-12-25
claimed_at: 2026-12-26T19:31:45Z
route: A
estimate:
  p50_active_minutes: 40
  confidence: medium
  calculated_at: 2026-12-26T19:31:46Z
  basis:
    - Route A
    - 20-file write set
    - 9 acceptance criteria
    - cross-route regression gates
---
# Shorten toolbox instructions that repeat themselves
## What
An audit found 9 small leftovers of one kind: toolbox. Cut each one as listed below.

## Why
Together about 467 lines without tests, partly estimated. The program works without them, but every project carries them, and a rule or helper that exists twice must be changed twice.

## Detailed Requirements
- `inspect.md` and its guide (about 200 lines). Shorten in place. It must stay read-only, so do not fold it into `commit`. Notes: `cross-overlap-14`.
- Design rules copied into `ui-review.md` (about 100 lines). Load `ui-design.md`. Keep Step 2 item 4. Notes: `toolbox-actions-10`.
- Dry run and own commit in `architecture.go` (about 86 lines). Keep the exclusive folder claim. Notes: `cli-toolbox-rest-4`.
- Closing tables in six actions (about 68 lines). Move about 7 unique rows first. Notes: `toolbox-actions-9`.
- `ideation-adhd` in `install` (about 4 lines). Also in both help menus. Notes: `toolbox-actions-13`.
- Lab diary in `narration-voices.md` (about 3 lines). Keep three sentences on the choice. Notes: `toolbox-docs-10`.
- Image command text in `ai-report-reference.md` (about 3 lines). Keep the opt-in variable and its warning. Notes: `toolbox-actions-12`.
- Internal rules in `ai-report-guide.md` (about 2 lines). Keep the headings others link to. Notes: `toolbox-docs-8`.
- Unused field `unavailable` in `audit_churn.go` (about 1 line). Leave the copy detection as it is. Notes: `cli-toolbox-rest-8`.

## Red-Green Proof
**RED prompt/case:** `wc -l skills/do-work-toolbox/actions/inspect.md skills/do-work-toolbox/actions/ui-review.md`

**Why RED now:** It prints 424 and 306.

**GREEN when:** Both are clearly shorter. `inspect` still changes nothing, `ui-review` still loads the design rules, and `_dev/tests/shipped-package-reference-contract.sh` finds no dead link.

**Validation:** Inferred during capture from the acceptance check in the request

## Constraints
- The audit of 2026-08-11 marked many closing rows as KEEP because of a real incident. Move such a row into the step that it protects.
- The oversized gallery pictures are left out on purpose: new pictures would add more to the git history than they save.
- `stray-check` stays until the user decides about it.
- A row that needs more than its text says is left out and recorded in `## Decisions`. It does not make this REQ bigger.
- Batch: one release per REQ, so each cut can be refused or reverted alone. The changelog entry says what is gone and which version still has it.
- Batch: change the matching rule in `docs/product-requirements/` in the same commit when a cut removes what it promises.
- Batch: move a test that proves a race, a link refusal or byte-exact writing to the direct command. Do not drop it.
- Batch: when this REQ is done, `go build ./...` passes in both modules, the full gate of this repository is green, and an update from the previous release works in a scratch project, where `just do-work-cleanup` still runs. What `capture`, `run`, `clarify`, `commit`, `cleanup`, `bkb`, `ai-report`, `narrate` and the board views do for the user does not change, unless a requirement above says so.
- Batch: pushing and publishing stay with the user.

## Dependencies
None.

## Builder Guidance
Firm on the list. The line counts are only for orientation. File and line numbers come from v0.355.3 unless the text says otherwise, so search by name.

## Required Lessons — Dropped for Budget
- `_dev/primes/lessons-action-files.md` (10,000 tokens): its area matches, but the satellite is only partly slugged and alone exceeds the 2,000 token budget. Search it by keyword.

## Finding Provenance
- **Finding:** T10, source: `do-work/inbox/2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`, no severity given
- **Verbatim claim:** "T10, Toolbox"
- **Verdict:** Accept
- **Evidence:** Checked by name on v0.360.0 (`6e3c5c62b`): the main parts are still there.
- **Surface-cost:** N/A, a direct repair or deletion
- **Queue check:** REQ-880 to REQ-885 were queued at capture. None of them shares this root cause.

## Assets
- `do-work/user-requests/UR-254/assets/REQ-904-audit-notes.md`: where each part is, what breaks, and what the two reviewers corrected. Read the matching section before each cut.

## Full Context
See `do-work/user-requests/UR-254/input.md` for the complete input.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: "turn the five suite requests into tickets", finding T10 in `2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`*
