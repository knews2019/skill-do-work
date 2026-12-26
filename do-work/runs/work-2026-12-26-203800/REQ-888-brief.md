# Builder brief for REQ-888

Read the common rules first and follow them: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/common-brief.md`

- Act as a pragmatic senior developer. Use judgement, not pedantry.
- Build only what the REQ asks. No extra options, layers or refactors.
- If a question comes up, use the REQ's recommended answer or a sensible default, record it and continue. Report BLOCKED only when no sensible default exists. Never ask and wait.

- Branch name for `git branch -m`: `worktree-agent-REQ-888-test-files-stay-out-of-installs`
- Hand-back file: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/REQ-888-handback.md`
- Subject prefix of every commit: `[REQ-888] `
- Extra crew files to read: `go-style.md`
- Guidance, not override: `skills/do-work/specs/refactor.md`
- The full input of the user, for context only: `/Users/t2/2code/skill-do-work2/do-work/user-requests/UR-254/input.md`

## Notes from the coordinator
REQ-905 will add `export-ignore` lines for four maintainer notes later. Do not do that here. Another builder removes four commands from the board at the same time: in `queue-kanban/` touch only `citations_test.go` and only if the request needs it.
Prove the update case with a real old install: install the suite from the tag or commit of 0.365.0 into a scratch project, then update it to your version, and show that the old test files are gone.

---

# The request (copy of the working file)

---
id: REQ-888
title: 'The suite stops installing its own test files into every project'
status: claimed
created_at: 2026-12-25T18:13:17Z
user_request: UR-254
domain: general
prime_files: [_dev/primes/prime-releases.md, skills/do-work/tools/prime-do-work-update.md]
tdd: false
maintenance: false
impact: impact-user-visible
effort_estimate: effort-substantive
suggested_spec: refactor
batch: slop-audit-2026-12-25
required_lessons: [_dev/primes/lessons-releases.md, skills/do-work/tools/lessons-do-work-update.md]
claimed_at: 2026-12-26T18:38:16Z
route: A
estimate:
  p50_active_minutes: 20
  confidence: medium
  calculated_at: 2026-12-26T18:38:17Z
  basis:
    - Route A
    - 6-file write set
    - 4 acceptance criteria
    - cross-route regression gates
---
# The suite stops installing its own test files into every project
## What
Every install copies the Go tests of the suite and their test data into the project. Keep them in this repository and out of the package.

## Why
v0.360.0 ships 231 such files with 96,231 lines. They test the suite, not the project, and nobody may edit an installed copy. In one consumer repository they were about 43 percent of all lines that updates changed in four months.

## Detailed Requirements
- In `.gitattributes`, replace the rule for `heavy_maintainer_tree_test.go` and its comment with the comment and the two lines from the request: `/skills/**/*_test.go export-ignore` and `/skills/**/testdata/** export-ignore`.
- Change shipped text that sends a reader to a test file: `actions/work-reference.md` ("Pinned by ... `frontmatter_test.go`"), the lesson on self-contained shipped tests in `lessons-do-work-cli.md`, and `prime-do-work-cli.md`.
- Check `TestConsumerCheckoutRunsCitationFenceAndShippedPayloadInvariants` (`queue-kanban/citations_test.go`). It pins that a consumer checkout can run the tests, which is no longer a goal.
- The changelog entry tells consumers to remove any gate or recipe that runs `go test` inside `.claude/skills/`. Without test files that command prints "no test files" and exits 0, so the gate stays green and checks nothing.

## Red-Green Proof
**RED prompt/case:** `git archive HEAD skills | tar -t | grep -v '/$' | grep -c -e '_test.go$' -e '/testdata/'`

**Why RED now:** It prints 231 on v0.360.0.

**GREEN when:** It prints 0, `go build ./...` passes in both modules of an extracted package, and an update removes the test files that an older version installed. The deletion surface is exactly these 231 files in the archive. No test is deleted in this repository.

**Validation:** Inferred during capture from the acceptance check in the request

## Constraints
- The gate of this repository runs every test that it runs today.
- Two consumer projects run the installed tests in their own gate or recipe. Changing those projects is a step for the user, not part of this REQ.
- Batch: one release per REQ, so each cut can be refused or reverted alone. The changelog entry says what is gone and which version still has it.
- Batch: change the matching rule in `docs/product-requirements/` in the same commit when a cut removes what it promises.
- Batch: move a test that proves a race, a link refusal or byte-exact writing to the direct command. Do not drop it.
- Batch: pushing and publishing stay with the user.

## Dependencies
None.

## Builder Guidance
Firm. Tried on a clone of v0.359.0: only tests and test data left the archive, and both programs still built. One empty folder entry stays, so the check ignores folder entries. File and line numbers come from v0.355.3 unless the text says otherwise, so search by name.

## Finding Provenance
- **Finding:** R3, source: `do-work/inbox/2026-12-25_do-work-upstream-suggestion-keep-tests-out-of-installs.md`, no severity given
- **Verbatim claim:** "Every install copies the suite's own Go tests into the project: 222 test files and 6 test data files, 95,366 of 221,136 lines."
- **Verdict:** Accept
- **Evidence:** Counted again on v0.360.0 (`6e3c5c62b`): 734 files in the archive, 231 of them tests or test data.
- **Surface-cost:** N/A, a direct repair or deletion
- **Queue check:** REQ-880 to REQ-885 were queued at capture. None of them shares this root cause.

## Full Context
See `do-work/user-requests/UR-254/input.md` for the complete input.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: "turn the five suite requests into tickets", finding R3 in `2026-12-25_do-work-upstream-suggestion-keep-tests-out-of-installs.md`*
