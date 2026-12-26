# Builder brief for REQ-899

Read the common rules first and follow them: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/common-brief.md`

- Act as a pragmatic senior developer. Use judgement, not pedantry.
- Build only what the REQ asks. No extra options, layers or refactors.
- If a question comes up, use the REQ's recommended answer or a sensible default, record it and continue. Report BLOCKED only when no sensible default exists. Never ask and wait.

- Branch name for `git branch -m`: `worktree-agent-REQ-899-one-copy-of-each-helper`
- Hand-back file: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/REQ-899-handback.md`
- Subject prefix of every commit: `[REQ-899] `
- Extra crew files to read: `backend.md`, `go-style.md`
- Guidance, not override: `skills/do-work/specs/refactor.md`
- Audit notes, read the matching section before each cut: `/Users/t2/2code/skill-do-work2/do-work/user-requests/UR-254/assets/REQ-899-audit-notes.md`
- The full input of the user, for context only: `/Users/t2/2code/skill-do-work2/do-work/user-requests/UR-254/input.md`

## Notes from the coordinator
Your base already has REQ-884, REQ-886, REQ-890, REQ-892, REQ-896, REQ-897, REQ-898, REQ-900, REQ-901 and REQ-905 to REQ-908 merged. Several duplicates from the notes are already gone, for example in `archivefetch`, `knowledgecommands`, `requeststate` and `resultmodel`. Search by name first. A row that is already done gets one line in the hand-back.
REQ-910 is merged too: the package `rootedfs` is gone, and each call uses the method of `os.Root`.
REQ-909 runs at the same time. It gives `protected-inventory` and `qualify` a new output option, changes their callers and deletes ten launcher scripts and `DO_WORK_COMPATIBILITY_SHIM`. When you change the option parsing of these two commands, keep the change small and in its own commit; the coordinator joins both branches. Do not touch the shim variable or the scripts.
Work in this order and commit each row alone, so one row can be reverted without the others: `cli-toolbox-reports-9`, `cli-toolbox-rest-5`, `cli-transactions-install-7`, `cli-finalize-cleanup-7`, `cli-publication-state-10`, `cli-publication-state-12`, `cli-pipeline-10`.
The aim is one definition per helper. Where two copies give different results today, first write a test for the behavior that must stay, then merge. The decisions are made:
- Parent folders: the stricter version (refuses a link and a non-folder) wins, with a test for a linked parent folder.
- Sections and answer notes: Windows line ends and a trailing blank line stay as they are today, with a test.
- Options: an empty value is refused everywhere (`--diff-range=`, `--diff-range ""`, `--at-revision ""`), leftover positional arguments are refused, exit codes and finding codes stay. `install-suite` and `update-suite` may get an option twice (the `justfile` recipe puts `--skill-root` in front of the arguments of the user), and today the last value wins. Keep that for them.
- Ids: `retire` accepts exactly what it accepts today. One strict parser for REQ and UR, UR ids in number order, the lenient prefix match separate.
- The deferred removal of the payload folder in `finalization_prepare.go` is registered only after the early return for an existing journal. Otherwise an unfinished journal loses the files it needs.
- `atomicfile` keeps its three platform files, because the product rule about Windows needs them. `publishCandidate` stays as it is.
- `blocked_probe_unix.go` stays as it is.
- Report files: the shared function that blanks spans takes the pattern as an argument. The banner check must still see marker comments.
A helper with one caller is not a duplicate. Do not create a new package when an existing one (`sharedprimitives`, `requestmodel`, `schemanormalization`, `atomicfile`) fits.
Checks at the end, at the same time: `go vet ./...` and `go build ./...` in both modules, `go test -p 2` for each changed package and its callers, `bash _dev/tests/audit-lockins.sh`, `bash _dev/tests/shipped-package-reference-contract.sh`, `bash _dev/tests/contract-regressions.sh`. The full gate, the slow tests and the scratch update are the coordinator's. End every background command with `< /dev/null`, or a test that reads the terminal gets paused for ever.

---

# The request (copy of the working file)

---
id: REQ-899
title: '[impact-negligible] Keep one copy of each small helper in the CLI'
status: claimed
created_at: 2026-12-25T18:13:17Z
user_request: UR-254
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
tdd: false
maintenance: false
impact: impact-negligible
effort_estimate: effort-substantive
suggested_spec: refactor
batch: slop-audit-2026-12-25
claimed_at: 2026-12-26T20:04:29Z
route: A
estimate:
  p50_active_minutes: 45
  confidence: medium
  calculated_at: 2026-12-26T20:04:30Z
  basis:
    - Route A
    - 30-file write set
    - 7 acceptance criteria
    - cross-route regression gates
---
# Keep one copy of each small helper in the CLI
## What
An audit found 7 small leftovers of one kind: helpers written more than once. Cut each one as listed below.

## Why
Together about 311 lines without tests, partly estimated. The program works without them, but every project carries them, and a rule or helper that exists twice must be changed twice.

## Detailed Requirements
- Six small helpers with a second version (about 75 lines). Keep the stricter parent-folder version, and test Windows line ends. Notes: `cli-publication-state-10`.
- Option parsing by hand in eight handlers (about 70 lines). Refuse empty values, with a test for an empty `--diff-range`. Notes: `cli-publication-state-12`.
- The same in four gate functions (about 49 lines). Use the parser of `suiteinstall`. Notes: `cli-pipeline-10`.
- Several versions of "write a file whole" (about 46 lines). Leave `publishCandidate` as it is. Notes: `cli-transactions-install-7`.
- Safe publish, twice in `mutation.go` (about 35 lines). Run the whole package once. Notes: `cli-toolbox-rest-5`.
- Three id parsers, two snapshots, one call repeated 8 times (about 30 lines). Do not loosen what `retire` accepts. Notes: `cli-finalize-cleanup-7`.
- Report path rules in three files (about 6 lines). Keep the extra conditions of each caller. Notes: `cli-toolbox-reports-9`.

## Red-Green Proof
**RED prompt/case:** Two copies of the same helper, for example the safe publish in `mutation.go`

**Why RED now:** A fix must be made in each copy, and some copies already give different results.

**GREEN when:** Each helper has one definition, found by `git grep "^func <name>"`, and the tests of all calling packages pass.

**Validation:** Inferred during capture from the acceptance check in the request

## Constraints
- The blocked-check runner in `blocked_probe_unix.go` is left out on purpose. Its separate version is a written decision, and v0.360.0 has just repaired it.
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
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (10,000 tokens): its area matches, but the satellite is only partly slugged and alone exceeds the 2,000 token budget. Search it by keyword.

## Finding Provenance
- **Finding:** T5, source: `do-work/inbox/2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`, no severity given
- **Verbatim claim:** "T5, Helpers written more than once"
- **Verdict:** Accept
- **Evidence:** Checked by name on v0.360.0 (`6e3c5c62b`): the main parts are still there.
- **Surface-cost:** N/A, a direct repair or deletion
- **Queue check:** REQ-880 to REQ-885 were queued at capture. None of them shares this root cause.

## Assets
- `do-work/user-requests/UR-254/assets/REQ-899-audit-notes.md`: where each part is, what breaks, and what the two reviewers corrected. Read the matching section before each cut.

## Full Context
See `do-work/user-requests/UR-254/input.md` for the complete input.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: "turn the five suite requests into tickets", finding T5 in `2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`*
