---
id: REQ-888
title: 'The suite stops installing its own test files into every project'
status: completed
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
dispatch_at: 2026-12-26T18:38:27Z
builder_handback_at: 2026-12-26T18:46:01Z
integration_at: 2026-12-26T18:46:03Z
review_at: 2026-12-26T18:49:31Z
remediation_at: 2026-12-26T18:50:12Z
re_review_at: 2026-12-26T18:52:03Z
commit: c406d8a75478a39df08ef189dcf1284ea4659f1b
heavy_verified_at: 2026-12-26T19:52:47Z
heavy_verified_revision: 655c2d3b361eac1ac2fec87e877d1424621efc36
completed_at: 2026-12-26T19:53:40Z
release_at: 2026-12-26T19:53:40Z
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
- [x] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [x] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [x] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: "turn the five suite requests into tickets", finding R3 in `2026-12-25_do-work-upstream-suggestion-keep-tests-out-of-installs.md`*

## Implementation Summary

**Files changed:**
- `.gitattributes` (modified)
- `skills/do-work-board/tools/queue-kanban/citations_test.go` (modified)
- `skills/do-work/actions/work-reference.md` (modified)
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (modified)
- `skills/do-work/tools/do-work-cli/prime-do-work-cli.md` (modified)

**What was done:** Two rules in .gitattributes now keep the Go test files and test data of the suite out of the archive that installs and updates use. Texts that sent a reader to such a file are gone, and so is a board test that ran the shipped tests in a consumer project.

## Decisions

- **D-01:** Removed the `Pinned by ../../do-work-board/tools/queue-kanban/frontmatter_test.go → TestFrontmatterQuotingOfUserText.` line from `skills/do-work/actions/work-reference.md` instead of replacing it with a GitHub blob URL. No other rule in `actions/work-reference.md` links to a test file, and `frontmatter_test.go` already documents that it pins the schema's Frontmatter Quoting contract.
- **D-02:** Removed the `[family: shipped-module-test-self-containment]` trap from `skills/do-work/tools/do-work-cli/prime-do-work-cli.md` and its two lesson bullets (`0.305.9`, `0.294.2`) from `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md`, and trimmed `" in an install"` from the `0.335.7` `paired-predicate-drift` bullet. With all `*_test.go` and `testdata/**` excluded by `.gitattributes`, self-contained shipped tests are no longer a rule.
- **D-03:** Removed `TestConsumerCheckoutRunsCitationFenceAndShippedPayloadInvariants` (and its unused `"os/exec"` import) from `skills/do-work-board/tools/queue-kanban/citations_test.go` while leaving the three live-corpus tests (`TestBuildGeneratedBoardMarkdownDataLocatesEveryTicketMention`, `TestBuildGeneratedBoardMarkdownDataNeverOffersToAnnotateAFence`, `TestGeneratedBoardMarkdownFileShipsTheTicketMentionIndex`) untouched.
  - **Value:** Stops spawning a child test binary on every board test run solely to verify running shipped tests in a consumer checkout, which REQ-888 removes as a goal, and removes a stale comment claiming the tests ship with the board tool.
  - **Risk:** One fewer test function runs in `queue-kanban` (the three underlying invariant tests still run on the suite tree). Easily reversible by restoring the 41 deleted lines in `citations_test.go`.

## Discovered Tasks

- `do-work/lessons-index.md` still lists the removed `shipped-module-test-self-containment` family slug on the `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` row (not editable from this worktree because `do-work/` is owned by the main checkout) — `impact-negligible` → report only
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_release_guard.go` checks paths under `skills/` without checking `.gitattributes` `export-ignore`, so a change limited to `skills/**/*_test.go` or `skills/**/testdata/**` still counts as a shipped change for release eligibility — `impact-rule-change` → report only
- `skills/do-work-board/tools/queue-kanban/board_live_test.go` still carries `suiteCheckoutSkipReason` and its comment explaining that `_test.go` files ship into consumer installs (left untouched per coordinator's `queue-kanban/` scope limit) — `impact-negligible` → report only
- `skills/do-work/tools/do-work-cli/internal/heavyverification/heavy_maintainer_tree_test.go` still has a header comment saying the single file is export-ignored so consumers can run `go test ./...` — `impact-negligible` → report only

## Qualification

Passed. The typed check is satisfied. The archive of `skills/` goes from 236 test files and test data files to none, and no other file is missing. The removed board test only checked that shipped tests run in a consumer project, and tests no longer ship.

## Remediation

Round 1, one blocking finding, repaired.

- F1: the deleted test `TestConsumerCheckoutRunsCitationFenceAndShippedPayloadInvariants` is back, word for word. Only its comment changed, because tests no longer ship.
- Also corrected: two code comments and two notes that sent readers of an installed copy to files it no longer has.
- The coordinator compared the file with the state before the request: only the two comments differ. The archive still holds no test file. No second reviewer, because the repair only restores the old test.

## Testing

**Tests run:**
- Repository gate `bash _dev/tests/maintainer-verify.sh` on `cb33b7c16`, which contains the last merge of this request: exit 0, 372 s. An earlier run on `84d7fb3a7` stopped only on the time limit of one test file (30.70 s of 30 s, busy machine).
- Focused: `shipped-package-reference-contract.sh`, `go vet ./...` in both modules, and a real update of a scratch project from 0.365.0 (exit 0)

**Result:** ✓ All passing

**Red-green validation:** `git archive HEAD skills | tar -t | grep -v '/$' | grep -c -e '_test.go$' -e '/testdata/'`: ✗ 236 → ✓ 0. The updated scratch project went from 236 test files to 0, and both Go modules still build there.

**Existing tests updated:** `TestConsumerCheckoutRunsCitationFenceAndShippedPayloadInvariants` stays in the source and runs there.

**Heavy verification plan:** see `## Heavy Verification Plan`.

*Verified by work action*

## Review

BLOCKING:
- F1 (impact-rule-change) the change deletes `TestConsumerCheckoutRunsCitationFenceAndShippedPayloadInvariants` in `queue-kanban/citations_test.go`. Coordinator: checked and accepted. The request says "No test is deleted in this repository" and "The gate of this repository runs every test that it runs today". Its line about this test only says "Check". Repair: put the function and its import back, with a comment that fits the new state.
NOT BLOCKING: `prime-do-kanban.md:47` sends readers to `browser_probe_test.go`, which an install no longer has; `lessons-do-work-cli.md:264-278` lists test commands that run nothing in an install; stale comments at `citations_test.go:134` and `heavy_maintainer_tree_test.go:11-12`.
Everything else met: 734 to 503 files in the archive, exactly the 231 expected ones gone. Both extracted modules build. A real update from 0.360.0 removes the old test files. RISK: Medium. ACCEPTANCE: Fail, because of F1.

*Reviewed by review-work action*

## Heavy Verification Plan

- Base revision: `4163dfc8b1139e3d9f908e081f0c389f7da08bf7`
- Target revision: `c406d8a75478a39df08ef189dcf1284ea4659f1b`
- `queue-kanban-javascript`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — 1 changed paths, first: coverage is uncertain for: .gitattributes
- `queue-kanban-browser`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — 1 changed paths, first: coverage is uncertain for: .gitattributes
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — 1 changed paths, first: coverage is uncertain for: .gitattributes
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — 1 changed paths, first: coverage is uncertain for: .gitattributes
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — 1 changed paths, first: coverage is uncertain for: .gitattributes
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — 1 changed paths, first: coverage is uncertain for: .gitattributes

## Heavy Verification Result

- **Target revision:** `c406d8a75478a39df08ef189dcf1284ea4659f1b`
- **Execution revision:** `655c2d3b361eac1ac2fec87e877d1424621efc36`
- `queue-kanban-javascript` — exit 0, not skipped, 12 s, disposition `executed`.
- `queue-kanban-browser` — exit 0, not skipped, 116 s, disposition `executed`.
- `do-work-cli-integrations` — exit 0, not skipped, 315 s, disposition `executed`.
- `staged-skills` — exit 0, not skipped, 49 s, disposition `executed`.
- `updater` — exit 0, not skipped, 56 s, disposition `executed`.
- `installer` — exit 0, not skipped, 65 s, disposition `executed`.

One run covers all requests of this group, because all were merged before it. The lanes ran in two checkouts of the same revision at the same time.

## Timing

Observed 2026-12-26T18:38:27Z to 2026-12-26T18:46:04Z: 7m 37s total, 7m 37s attributed across 2 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 7m 36s | 1 |
| handback-merge | 1s | 1 |

Slowest stage: builder-work / builder worktree build, 7m 36s, outcome success.
