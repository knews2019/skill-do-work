---
id: REQ-839
title: 'Make browser copy fixtures independent of project archives'
status: completed
route: B
created_at: 2026-12-07T12:39:03Z
user_request: UR-228
domain: testing
prime_files: [_dev/primes/prime-kanban-board.md, skills/do-work-board/tools/queue-kanban/prime-do-kanban.md]
tdd: 'true'
maintenance: 'false'
impact: impact-critical
effort_estimate: effort-substantive
repository_gate_repair: 'true'
sweep: 'true'
sweep_key: browser-copy-roundtrip-depends-on-retirable-archives
depends_on: []
related: [REQ-836]
claimed_at: 2026-12-07T12:39:38Z
estimate:
  p50_active_minutes: 30
  confidence: medium
  calculated_at: 2026-12-07T12:40:49Z
  basis:
  - Route B
  - 4-file write set
  - 3 new files
  - 3 acceptance criteria
  - cross-route regression gates
  - full-suite verification
write_set: ["skills/do-work-board/tools/queue-kanban/citations_test.go", "skills/do-work-board/tools/queue-kanban/testdata/citation-parity/REQ-041.txt", "skills/do-work-board/tools/queue-kanban/testdata/citation-parity/REQ-042.txt", "skills/do-work-board/tools/queue-kanban/testdata/citation-parity/REQ-085.txt", "_dev/tests/staged-skills-contract.sh"]
exploration_at: 2026-12-07T12:40:49Z
dispatch_at: 2026-12-07T12:41:49Z
builder_handback_at: 2026-12-07T12:47:25Z
integration_at: 2026-12-07T12:47:26Z
review_at: 2026-12-07T12:50:10Z
kb_status: pending
remediation_at: 2026-12-07T13:03:55Z
re_review_at: 2026-12-07T13:07:00Z
commit: 352a30a4a5570da2c08b82e4ab18bf98fbef6bb3
heavy_verified_at: 2026-12-07T13:13:58Z
heavy_verified_revision: 352a30a4a5570da2c08b82e4ab18bf98fbef6bb3
completed_at: 2026-12-07T13:13:59Z
release_at: 2026-12-07T13:13:59Z
---

# Make browser copy fixtures independent of project archives

## What

Repair the repository-gate failure recorded below so dependency-gated requests can resume.

## Instances

- [ ] repository gate: sha256:77c97cffc2e4932c0aaa25564f46b165fa647f3aa45c3dd596cc4c4f896ed921 affecting REQ-836 (found by REQ-836 / UR-228)

## Repository Gate Repair Intake

- **Parent:** REQ-836
- **Gate command (argv JSON):** ["env","PATH=/Library/Developer/CommandLineTools/usr/bin:/Users/t2/.local/bin:/Users/t2/.bun/bin:/opt/homebrew/lib/node_modules/@openai/codex/node_modules/@openai/codex-darwin-arm64/vendor/aarch64-apple-darwin/codex-path:/Users/t2/.antigravity-ide/antigravity-ide/bin:/Users/t2/.bun/bin:/Users/t2/.antigravity/antigravity/bin:/usr/local/bin:/System/Cryptexes/App/usr/bin:/usr/bin:/bin:/usr/sbin:/sbin:/var/run/com.apple.security.cryptexd/codex.system/bootstrap/usr/local/bin:/var/run/com.apple.security.cryptexd/codex.system/bootstrap/usr/bin:/var/run/com.apple.security.cryptexd/codex.system/bootstrap/usr/appleinternal/bin:/pkg/env/global/bin:/opt/homebrew/bin:/Users/t2/.local/bin:/Users/t2/.bun/bin:/Users/t2/.codex/tmp/arg0-macos/codex-arg07WS24B:/opt/homebrew/lib/node_modules/@openai/codex/node_modules/@openai/codex-darwin-arm64/vendor/aarch64-apple-darwin/codex-path:/Users/t2/.antigravity-ide/antigravity-ide/bin:/Users/t2/.antigravity/antigravity/bin","GOFLAGS=-p=2","GIT_CONFIG_NOSYSTEM=1","GIT_CONFIG_GLOBAL=/dev/null","QUEUE_KANBAN_BROWSER=/Applications/Google Chrome.app/Contents/MacOS/Google Chrome","bash","_dev/tests/maintainer-verify.sh","--heavy-lane","queue-kanban-browser"]
- **Direct exit status:** 1
- **Diagnostic fingerprint:** sha256:77c97cffc2e4932c0aaa25564f46b165fa647f3aa45c3dd596cc4c4f896ed921
- **Repair dependency:** REQ-839
- **Diagnostic evidence:** "TestBrowserBehaviorRestatingHeadingsSurviveCopySaveRebuild: captured archive round-trip fixtures are missing"
- **Diagnostic evidence:** "Exact current browser gate repeated exit1; saved pre-implementation base84e9a12f exit1 with same failure."
- **Implementation base:** 84e9a12ffaf20a2d75bb923f302dfd86ca0e745e
- **Implementation merge:** 1c7f2818690694acbf2d56067930b82d501a5226

## Triage

**Route: B** — Fixture repair following adjacent tests. Freeze captured inputs and construct a disposable board; preserve all existing assertions. No product questions.

## Plan

**Planning not required** - Route B: Exploration-guided implementation

## Exploration

Freeze complete original REQ041/042/085 records from bbe6893e10bfa9cf653ea0055b47abf64318d018^ into existing testdata/citation-parity/*.txt (4307/6351/36033 bytes). Build a disposable board using adjacent writeVerifyFixture pattern, with three minimal target records carrying their captured titles. Remove suite-checkout skip because fixtures become self-contained; keep browser lookup first and every existing heading/Copy/save/frontmatter/rebuild assertion.

Read source paths under archive/UR-007 for041/042 and archive/UR-016 for085 in Git only; never restore project archives. .txt prevents historical links entering documentation checks. Existing fixed-calibration-inputs lesson reinforces owned historical test inputs. Required-lessons index consult: board partial satellites each exceed2000-token budget; no captured mandatory entries. Builder still reads relevant touch-conditional satellites.

*Generated by Explore agent; no edits during exploration.*

## Scope

**Files I will touch:**
- `skills/do-work-board/tools/queue-kanban/citations_test.go`
- `skills/do-work-board/tools/queue-kanban/testdata/citation-parity/REQ-041.txt`
- `skills/do-work-board/tools/queue-kanban/testdata/citation-parity/REQ-042.txt`
- `skills/do-work-board/tools/queue-kanban/testdata/citation-parity/REQ-085.txt`

- `_dev/tests/staged-skills-contract.sh` (integration remediation: distinguish Go testdata from live command instructions).

**Files I will NOT touch:** production code, project archives, or the original browser test assertions.

**Acceptance criteria:**
- [ ] Existing named browser regression passes without live historical archive dependencies and retains all assertions.
- [ ] Full three captured source records preserved byte-for-byte, target titles faithful, no runtime Git lookup.
- [ ] Same test RED before/GREEN after; full browser lane, board tests, formatting and references pass in maintainer and installed layout.

## Required Lessons — Dropped for Budget

- `_dev/primes/lessons-kanban-board.md` —10,000 tokens, partial; board testing/fixtures.
- `skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md` —10,000 tokens, partial; fixed-calibration-inputs and test self-containment.

## Red-Green Proof

RED: TestBrowserBehaviorRestatingHeadingsSurviveCopySaveRebuild fails with captured archive round-trip fixtures are missing on the integrated tree, exact browser-gate retry and isolated pre-implementation base. GREEN: the same existing test passes from owned fixtures, with all original Copy/save/rebuild assertions unchanged and no dependence on consumer archive contents.

## Pre-Flight

Canonical focused baseline launched and retried once; both runs failed the existing named browser Copy/save/rebuild test with captured archive round-trip fixtures are missing. Full browser gate initial/retry and isolated base likewise exit1 on exactly this diagnostic, matching intake fingerprint. Repository-gate-repair exception authorizes implementation against this expected red baseline; no false green record supplied. No other failures excluded. Estimated30active minutes, medium confidence, four-file fixture repair with existing browser and full-suite verification.

## Implementation Summary

Integration remediation additionally changes `_dev/tests/staged-skills-contract.sh` (12 insertions, 2 deletions): excludes historical Go testdata and pins live .txt / similarly named directory coverage. Exact staged retry RED, corrected full staged lane GREEN in 38.11s; original fixture bytes remain unchanged.

Replaced the browser Copy/save/rebuild test's live archive dependency with a disposable board built from three complete frozen records and minimal target-title records. Removed suite-only skip; browser lookup remains first and all original assertions remain byte-identical.

- `_dev/tests/staged-skills-contract.sh` (modified): excludes historical Go testdata and retains live-text coverage.
- `skills/do-work-board/tools/queue-kanban/citations_test.go` (modified).
- `skills/do-work-board/tools/queue-kanban/testdata/citation-parity/REQ-041.txt` (new,4307 bytes).
- `skills/do-work-board/tools/queue-kanban/testdata/citation-parity/REQ-042.txt` (new,6351 bytes).
- `skills/do-work-board/tools/queue-kanban/testdata/citation-parity/REQ-085.txt` (new,36033 bytes).

Fixture bytes and target titles match specified pre-retirement Git history. Builder reviewed all four files; formatting, vet, reference and diff checks pass. Named existing test RED1.48s before/GREEN2.61s after, strict browser39/39 in48.49s, ordinary board19.88s and six consumer-layout tests1.70s. No production/archive changes.

## Decisions

- **D1:** Freeze full historical records as .txt to preserve the original regression while excluding obsolete citations from documentation checks.
- **D2:** Keep only target titles in small auxiliary records because those are the exact target fields the test consumes.
- **D3:** Reuse existing fixture helpers and remove the obsolete suite-only skip; no runtime Git lookup or new harness.

## AI Execution State (P-A-U Loop)

- [x] **[PLAN]:** Freeze original test inputs and reuse disposable-board helpers.
- [x] **[APPLY]:** Changed exactly four scoped files; preserved all existing assertions.
- [x] **[UNIFY]:** Verified fixture bytes/titles, reviewed all four files, gofmt/vet/reference/diff checks passed; no executable debug artifacts.

## Remediation

Confirmed integration defect: the live-command collector scans Go testdata as current instructions. The final heavy lane and exact retry both failed on preserved historical `do-work validate-feedback` text in REQ-085.txt. Keep the required original fixture bytes and fix the collector to exclude Go testdata directories. Add positive controls proving ordinary .txt instructions and similarly named directories are still scanned, plus historical nested testdata controls. Scope expands by the existing maintainer contract file only. This is part of the browser fixture repair, not a new feature.

## Qualification

All five scoped paths are implemented. Original browser assertions and full historical bytes remain unchanged. Two static token findings are preserved historical quoted prose in REQ-042.txt, not executable debug artifacts. The scope scanner is satisfied after listing the fifth file explicitly. Remediation RED/GREEN and independent mutation checks establish the collector boundary.

## Testing

**Tests run:** Existing named browser regression RED1.48s before/GREEN2.61s after; builder strict browser39/39 in48.49s; ordinary board19.88s; six consumer-layout tests1.70s; vet/format/references/diff. Independent maintainer1.19s and exported consumer1.03s, no skips. Parent exact browser gate passed49s,39 tests. Full maintainer gate passed184s,448 board and1,163 CLI tests, slowest CLI file16.51s. Canonical scope, focused and green gates satisfied.
**Red-green validation:** Same captured named regression failed missingfixtures before the repair and passes with complete frozen original inputs. All original assertions remain byte-identical; .txt data exactly matches Git history. No production behavior changed.
**Heavy verification plan:** BoardJavaScript, browser and staged-skills selected; held for final drain with resumed consumer verification.

**Post-remediation:** Complete staged lane RED twice before correction, GREEN in 38.11s afterward. Fresh full maintainer gate passed in 216.68s. Independent collector probe passed; removal of exclusion and overbroad .txt filtering each failed the controls as intended. No original fixture bytes or browser assertions changed. Heavy plan refreshed for five files; all six lanes selected.

## Review

**Overall: 100%**

Requirements100%; Code quality100%; Test adequacy100%; Scope100%; RiskLow.
**Important findings:** None.
**Minor findings:** None.
**Acceptance:** Pass for implementation and focused merged integration in maintainer and exported consumer layout with actual Chrome, no skips. Independent named regression1.19s and consumer1.03s; all three cases exercised with no browser errors. Full fixture bytes and target titles match history; original assertions unchanged.
**Restatement sweep:** Setup/comment now define owned inputs and obsolete suite-only skip is removed. Historical debug-related text is fixture data, not executable output.
**Suggested testing:** Parent full gate and selected heavy lanes. Deployment/live acceptance not applicable to this test-only repair.
**Follow-ups created:** None.

Reviewed independently by review_browser_fixture_final, range3db3c13d..aa501b35.

**Post-remediation independent review:** Approve, 100%, acceptance Pass, risk Low, no findings or follow-ups. Collector/matcher probe 0.97s; no-exclusion mutation failed 0.07s; overbroad .txt exclusion caught 0.06s. All historical bytes and original browser assertions preserved. Bash syntax, diff and restatement sweep passed. Fifth scoped scanner file included in implementation summary. Reviewer: review_staged_fixture_remediation.

## Lessons Learned

Existing fixed-input lesson applied: a regression pinned to historical records must own its fixtures. Retirement may remove live records without invalidating the behavior the regression protects. Full source bytes and original assertions were preserved. The final package check exposed a second dependency: source scanners must distinguish historical testdata from live instructions. The collector now excludes directory segments named testdata, with positive controls for ordinary .txt and similarly named directories. This applies the existing condition-based scope principle without a filename allowlist.

## Orientation

[MAP UNCHANGED] Browser Copy/save/rebuild regression now uses existing fixture helpers and frozen .txt inputs, so it also runs in consumer layouts. Production rendering and archive behavior unchanged.

## Heavy Verification Plan

```json
{
  "manifest_path": "_dev/tests/heavy-lanes.json",
  "base_revision": "3db3c13d21951e4e621e1b20d3e685eb0dc9302c",
  "target_revision": "352a30a4a5570da2c08b82e4ab18bf98fbef6bb3",
  "forced_all": false,
  "uncertain": false,
  "changed_paths": [
    "_dev/tests/staged-skills-contract.sh",
    "do-work/CHECKPOINT.md",
    "do-work/queue/REQ-836-verify-archive-maintenance-in-installed-consumer-repositories.md",
    "do-work/working/REQ-836-verify-archive-maintenance-in-installed-consumer-repositories.md",
    "skills/do-work-board/tools/queue-kanban/citations_test.go",
    "skills/do-work-board/tools/queue-kanban/testdata/citation-parity/REQ-041.txt",
    "skills/do-work-board/tools/queue-kanban/testdata/citation-parity/REQ-042.txt",
    "skills/do-work-board/tools/queue-kanban/testdata/citation-parity/REQ-085.txt"
  ],
  "uncovered_paths": [],
  "selected_lanes": [
    {
      "lane_id": "queue-kanban-javascript",
      "command_argv": [
        "env",
        "GIT_CONFIG_NOSYSTEM=1",
        "GIT_CONFIG_GLOBAL=/dev/null",
        "bash",
        "_dev/tests/maintainer-verify.sh",
        "--heavy-lane",
        "queue-kanban-javascript"
      ],
      "reasons": [
        "_dev/tests/staged-skills-contract.sh matched subtree _dev/tests",
        "skills/do-work-board/tools/queue-kanban/citations_test.go matched subtree skills/do-work-board/tools/queue-kanban",
        "skills/do-work-board/tools/queue-kanban/testdata/citation-parity/REQ-041.txt matched subtree skills/do-work-board/tools/queue-kanban",
        "skills/do-work-board/tools/queue-kanban/testdata/citation-parity/REQ-042.txt matched subtree skills/do-work-board/tools/queue-kanban",
        "skills/do-work-board/tools/queue-kanban/testdata/citation-parity/REQ-085.txt matched subtree skills/do-work-board/tools/queue-kanban"
      ]
    },
    {
      "lane_id": "queue-kanban-browser",
      "command_argv": [
        "env",
        "GIT_CONFIG_NOSYSTEM=1",
        "GIT_CONFIG_GLOBAL=/dev/null",
        "bash",
        "_dev/tests/maintainer-verify.sh",
        "--heavy-lane",
        "queue-kanban-browser"
      ],
      "reasons": [
        "_dev/tests/staged-skills-contract.sh matched subtree _dev/tests",
        "skills/do-work-board/tools/queue-kanban/citations_test.go matched subtree skills/do-work-board/tools/queue-kanban",
        "skills/do-work-board/tools/queue-kanban/testdata/citation-parity/REQ-041.txt matched subtree skills/do-work-board/tools/queue-kanban",
        "skills/do-work-board/tools/queue-kanban/testdata/citation-parity/REQ-042.txt matched subtree skills/do-work-board/tools/queue-kanban",
        "skills/do-work-board/tools/queue-kanban/testdata/citation-parity/REQ-085.txt matched subtree skills/do-work-board/tools/queue-kanban"
      ]
    },
    {
      "lane_id": "do-work-cli-integrations",
      "command_argv": [
        "env",
        "GIT_CONFIG_NOSYSTEM=1",
        "GIT_CONFIG_GLOBAL=/dev/null",
        "bash",
        "_dev/tests/maintainer-verify.sh",
        "--heavy-lane",
        "do-work-cli-integrations"
      ],
      "reasons": [
        "_dev/tests/staged-skills-contract.sh matched subtree _dev/tests"
      ]
    },
    {
      "lane_id": "staged-skills",
      "command_argv": [
        "env",
        "GIT_CONFIG_NOSYSTEM=1",
        "GIT_CONFIG_GLOBAL=/dev/null",
        "bash",
        "_dev/tests/maintainer-verify.sh",
        "--heavy-lane",
        "staged-skills"
      ],
      "reasons": [
        "_dev/tests/staged-skills-contract.sh matched subtree _dev/tests",
        "skills/do-work-board/tools/queue-kanban/citations_test.go matched subtree skills",
        "skills/do-work-board/tools/queue-kanban/testdata/citation-parity/REQ-041.txt matched subtree skills",
        "skills/do-work-board/tools/queue-kanban/testdata/citation-parity/REQ-042.txt matched subtree skills",
        "skills/do-work-board/tools/queue-kanban/testdata/citation-parity/REQ-085.txt matched subtree skills"
      ]
    },
    {
      "lane_id": "updater",
      "command_argv": [
        "env",
        "GIT_CONFIG_NOSYSTEM=1",
        "GIT_CONFIG_GLOBAL=/dev/null",
        "bash",
        "_dev/tests/maintainer-verify.sh",
        "--heavy-lane",
        "updater"
      ],
      "reasons": [
        "_dev/tests/staged-skills-contract.sh matched subtree _dev/tests"
      ]
    },
    {
      "lane_id": "installer",
      "command_argv": [
        "env",
        "GIT_CONFIG_NOSYSTEM=1",
        "GIT_CONFIG_GLOBAL=/dev/null",
        "bash",
        "_dev/tests/maintainer-verify.sh",
        "--heavy-lane",
        "installer"
      ],
      "reasons": [
        "_dev/tests/staged-skills-contract.sh matched subtree _dev/tests"
      ]
    }
  ]
}
```

## Heavy Verification Result

Target: 352a30a4a5570da2c08b82e4ab18bf98fbef6bb3. Execution revision: 352a30a4a5570da2c08b82e4ab18bf98fbef6bb3. Every selected lane passed without skips.

- queue-kanban-javascript: exit 0; skipped false; 7s; executed (fingerprint_uncertain).
- queue-kanban-browser: exit 0; skipped false; 51s; executed (fingerprint_uncertain).
- do-work-cli-integrations: exit 0; skipped false; 173s; executed (fingerprint_uncertain).
- staged-skills: exit 0; skipped false; 29s; executed (fingerprint_uncertain).
- updater: exit 0; skipped false; 70s; executed (fingerprint_uncertain).
- installer: exit 0; skipped false; 42s; executed (fingerprint_uncertain).

## Timing

Observed 2026-12-07T12:41:49Z to 2026-12-07T12:50:42Z: 8m 53s total, 9m 29s attributed across 3 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 5m 37s | 1 |
| verification-gate | 3m 52s | 2 |

Slowest stage: builder-work / isolated-builder, 5m 37s, outcome success.
Slowest command: verification-gate / final-project-gate, 3m 04s, exit 0, env (7 argv tokens).
