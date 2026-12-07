---
id: REQ-836
title: 'Verify archive maintenance in installed consumer repositories'
status: completed
route: B
created_at: 2026-12-07T10:20:23Z
user_request: UR-228
domain: testing
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-shell-commands.md]
impact: impact-user-visible
effort_estimate: effort-substantive
tdd: false
maintenance: false
related: [REQ-834, REQ-835]
batch: intelligent-archive-maintenance
depends_on: [REQ-834, REQ-835, REQ-839]
required_lessons: [skills/do-work/tools/lessons-do-work-update.md]
claimed_at: 2026-12-07T12:14:24Z
estimate:
  p50_active_minutes: 40
  confidence: medium
  calculated_at: 2026-12-07T12:15:18Z
  basis:
  - Route B
  - 4-file write set
  - 3 new files
  - 2 subsystems involved
  - 7 acceptance criteria
  - cross-route regression gates
  - full-suite verification
write_set: ["_dev/tests/install-suite-behavior.sh", "_dev/tests/archive-consumer-behavior.py", "_dev/tests/archive-consumer-walkthrough.md"]
exploration_at: 2026-12-07T12:16:35Z
dispatch_at: 2026-12-07T12:18:25Z
builder_handback_at: 2026-12-07T12:28:31Z
integration_at: 2026-12-07T12:28:53Z
review_at: 2026-12-07T12:31:14Z
kb_status: pending
gate_deferred: 'true'
deferred_implementation_base: 84e9a12ffaf20a2d75bb923f302dfd86ca0e745e
deferred_implementation_merge: 1c7f2818690694acbf2d56067930b82d501a5226
status_changed_at: 2026-12-07T12:51:17Z
re_review_at: 2026-12-07T12:54:57Z
commit: 1c7f2818690694acbf2d56067930b82d501a5226
heavy_verified_at: 2026-12-07T13:13:58Z
heavy_verified_revision: 352a30a4a5570da2c08b82e4ab18bf98fbef6bb3
completed_at: 2026-12-07T13:14:25Z
---
# Verify archive maintenance in installed consumer repositories

## What

Verify the completed repair and retirement workflow through an installed copy of the skill in representative consumer repositories. Exercise evidence-based judgment and mechanical safeguards together, including installation leaving project archives unchanged.

## Detailed Requirements

- Use representative consumer repositories and an installed skill layout instead of depending on this maintainer repository's real archive or IDs.
- Cover sufficient evidence from request contents, related records and Git, including a work-completing commit that supports an inferred completion date without an exact recorded historical timestamp.
- Cover conflicting evidence that materially changes ownership, completion status or retirement eligibility and unavailable evidence that cannot support a material decision. Verify the workflow shows holds and asks only where that uncertainty matters.
- Cover older request formats, misplaced members, genuine standalone requests and linked evidence that must be preserved. Confirm existing valid information and original request text survive repairs.
- Verify installation leaves existing project archives unchanged. Verify previews do not apply repairs or retirements, proposed repairs and remaining holds are visible, and retirement still requires requirements coverage and explicit approval.
- Verify successful retirement preserves ID tracking and recovery through the existing Git lookup/show path and Git revert.
- Use the existing test harness for mechanical behavior and repeatable agent walkthroughs for historical interpretation; do not claim a text assertion proves the agent's judgment. Keep the fixtures and checks focused on these requested outcomes.

## Constraints

- Extend the existing cleanup and retirement workflow using existing records and Git. Do not introduce a migration framework or database.
- Use code for clear mechanical operations and agent judgment for historical interpretation. Preserve existing valid information and original request content.
- A reasonable, supported inference is enough; do not require exact historical values. Explain inferred values and their supporting evidence.
- Ask the user only when conflicting evidence or uncertainty would materially change ownership, completion status or retirement eligibility. This does not remove retirement's separate approval requirement.
- Installation must not modify project archives. Keep retirement's requirements-coverage checks, preview, approval and recovery through Git.
- Work across repositories where the skill is installed; do not depend on this maintainer repository's IDs, archive contents or local history.

## Dependencies

Depends on REQ-834 (Derive archive metadata and repair misplaced members), REQ-835 (Addendum: retire standalone requests with existing safeguards) to verify the completed workflow.

## Builder Guidance

Choose the smallest change to existing commands and instructions that satisfies these outcomes. Leave implementation details to exploration. The local metadata repair in commit `2d7d6891` provides an example of documented inference and a dedicated legacy test fixture. It is not the installed workflow and must not become a required inference algorithm or maintainer-corpus dependency.

## Red-Green Proof

**RED prompt/case:** Exercise the representative consumer scenarios against the prior workflow: standalone requests are not selected, a misplaced member remains in legacy storage, and the guided inference cases lack the requested behavior.

**Why RED now:** Existing tests and this repository's one-off metadata repair do not demonstrate the full installed workflow across sufficient, conflicting and unavailable evidence.

**GREEN when:** The representative installed-consumer checks and recorded judgment walkthroughs establish every requested outcome, including unchanged archives after installation, supported inference without unnecessary questions, material-conflict holds, clear preview, approval and recoverable retirement. Report any remaining gap rather than treating local corpus success as consumer proof.

**Validation:** Inferred during capture; the user explicitly requested representative consumer tests with sufficient, conflicting and unavailable evidence.

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 10,000 tokens, `slugged: partial`; matches consumer fixtures, semantic recovery and shipped test self-containment. Exceeds the 2,000-token budget; targeted selection is unavailable for partial satellites.
- `_dev/primes/lessons-shell-commands.md` — 10,000 tokens, `slugged: partial`; matches installer and verification probes proving execution rather than prose. Exceeds the 2,000-token budget; targeted selection is unavailable for partial satellites.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** Extend the installer harness with a focused installed-consumer probe and actual evidence walkthrough; use three scoped maintainer-only files, no new dependencies or production edits.
- [x] **[APPLY]:** Implemented the three declared files; no production or lifecycle changes.
- [x] **[UNIFY]:** Reviewed installer wiring, complete Python helper and walkthrough; syntax, ShellCheck, Python parsing and diff checks passed; no debug artifacts.

## Full Context

See `do-work/user-requests/UR-228/input.md` for the complete verbatim request and shared constraints.

*Source: Explicit user capture of intelligent archive cleanup and retirement across installed repositories.*

## Triage

**Route: B** — Installed-consumer verification extends established harnesses and exercises implemented behavior; exploration determines exact fixtures and wiring. No unresolved product questions; synthetic conflicting history must remain held.

## Plan

**Planning not required** - Route B: Exploration-guided implementation

## Exploration

Extend the existing installer harness with one standard-library Python integration probe and one repeatable agent walkthrough. Reuse its locally staged archive; install into disposable Git repositories and invoke each installed launcher directly (never a source/test binary override). Snapshot archive bytes, archive index/status and HEAD specifically; installation legitimately adds managed files.

Use cleanup --dry-run/--commit --metadata-repairs with exact digest/evidence proposals. Retirement previews expose typed findings; covered standalone and parent-group candidates share safeguards. Inspect held JSON even when process status is1. Verify show with text format returns pre-retirement bytes, retired max-ID continuity and Git revert restoration. Preserve sibling evidence and transfer required inside-group evidence before approval.

Walkthrough must independently inspect installed instructions, original records, related inputs and completing-commit diff/date. Sufficient date-only evidence can justify inference; material conflict/unavailable evidence stays held; optional missing history does not require a question. Automated assertions do not prove historical judgment or approval.

All _dev/tests inputs are already fingerprinted by all six heavy lanes, so no manifest edit is needed. No product questions remain. Required lessons consulted and index refreshed: retain updater satellite; CLI and shell partial satellites remain over budget as recorded.

*Generated by Explore agent; no edits or tests during exploration.*

## Scope

**Files I will touch:**
- `_dev/tests/install-suite-behavior.sh` (modify)
- `_dev/tests/archive-consumer-behavior.py` (new)
- `_dev/tests/archive-consumer-walkthrough.md` (new)

**Files I will NOT touch:** production implementation, installers, real project archives and release metadata.

**Acceptance criteria (restated from REQ):**
- [ ] Actual installed suite in representative disposable repositories, using existing harness.
- [ ] Supported body/related-record/Git completing-commit inference, including date-only completion.
- [ ] Material conflicts and unavailable evidence held with precise questions; no optional-history questions.
- [ ] Legacy/misplaced/standalone records and linked evidence; valid metadata and original text preserved.
- [ ] Installation and previews leave archives unchanged; clear repair/hold output, coverage and explicit approval retained.
- [ ] Successful retirement retains ID tracking, exact-file boundaries, show recovery and Git revert restoration.
- [ ] Repeatable actual agent interpretation distinguished from mechanical assertions; no new framework.

## Pre-Flight

Canonical preflight and exact green gate satisfied at094fa89db26d024acdbe1643cca3c8b475285e00. Maintainer verification197s:447 board and1,163 CLI tests, slowest CLI file17.58s. Existing installer shell syntax passes. This focused baseline proves harness syntax only; installed behavior and walkthrough will be exercised by the builder and final heavy drain. No failed test baseline exclusions. Owned working records/run scratch and unrelated inbox preserved.

## Implementation Summary

Installed-consumer probe exercises supported local installation, unchanged archive bytes/index/HEAD, installed runtime provenance, evidence-bound repair and move, held conflicts/missing evidence, linked evidence preservation, standalone/parent retirement, show, ID continuity and exact Git revert recovery. Retained fixture mode supports independent interpretation; walkthrough records actual evidence and separates agent decisions from assertions.

- `_dev/tests/install-suite-behavior.sh` (modified): calls consumer probe with existing local archive.
- `_dev/tests/archive-consumer-behavior.py` (new): standard-library installed integration and retained fixture preparation.
- `_dev/tests/archive-consumer-walkthrough.md` (new): observed historical judgments, repeatability and honest limits.

Builder installer gate42.15s, final focused probe7.60s; syntax/ShellCheck/Python parse and diff checks pass. No production edits or new dependencies. Prior-workflow binary comparison not run; this test-only request validates the integrated features whose RED/GREEN belongs to REQ834/835.

## Decisions

- **D1:** Reuse the installer archive and standard-library helper, keeping interpretation in a separate actual walkthrough.
- **D2:** Use synthetic approval only for disposable fixtures; no claim that CLI enforces approval.
- **D3:** Verify the allocator reservation then remove only its exact fixture path before clean-tree verification.

## Remediation

Final browser lane failed TestBrowserBehaviorRestatingHeadingsSurviveCopySaveRebuild because captured archive fixtures are missing. Exact direct retry exited1 in50s; isolated saved base84e9a12f also exited1 in55s with the same named failure. No new archive feature caused it. Defer for a dedicated fixture repair, preserving the integrated implementation range. Other five heavy lanes passed.

## Repository Gate Deferral

- **Gate command (argv JSON):** ["env","PATH=/Library/Developer/CommandLineTools/usr/bin:/Users/t2/.local/bin:/Users/t2/.bun/bin:/opt/homebrew/lib/node_modules/@openai/codex/node_modules/@openai/codex-darwin-arm64/vendor/aarch64-apple-darwin/codex-path:/Users/t2/.antigravity-ide/antigravity-ide/bin:/Users/t2/.bun/bin:/Users/t2/.antigravity/antigravity/bin:/usr/local/bin:/System/Cryptexes/App/usr/bin:/usr/bin:/bin:/usr/sbin:/sbin:/var/run/com.apple.security.cryptexd/codex.system/bootstrap/usr/local/bin:/var/run/com.apple.security.cryptexd/codex.system/bootstrap/usr/bin:/var/run/com.apple.security.cryptexd/codex.system/bootstrap/usr/appleinternal/bin:/pkg/env/global/bin:/opt/homebrew/bin:/Users/t2/.local/bin:/Users/t2/.bun/bin:/Users/t2/.codex/tmp/arg0-macos/codex-arg07WS24B:/opt/homebrew/lib/node_modules/@openai/codex/node_modules/@openai/codex-darwin-arm64/vendor/aarch64-apple-darwin/codex-path:/Users/t2/.antigravity-ide/antigravity-ide/bin:/Users/t2/.antigravity/antigravity/bin","GOFLAGS=-p=2","GIT_CONFIG_NOSYSTEM=1","GIT_CONFIG_GLOBAL=/dev/null","QUEUE_KANBAN_BROWSER=/Applications/Google Chrome.app/Contents/MacOS/Google Chrome","bash","_dev/tests/maintainer-verify.sh","--heavy-lane","queue-kanban-browser"]
- **Direct exit status:** 1
- **Diagnostic fingerprint:** sha256:77c97cffc2e4932c0aaa25564f46b165fa647f3aa45c3dd596cc4c4f896ed921
- **Repair dependency:** REQ-839
- **Diagnostic evidence:** "TestBrowserBehaviorRestatingHeadingsSurviveCopySaveRebuild: captured archive round-trip fixtures are missing"
- **Diagnostic evidence:** "Exact current browser gate repeated exit1; saved pre-implementation base84e9a12f exit1 with same failure."
- **Implementation base:** 84e9a12ffaf20a2d75bb923f302dfd86ca0e745e
- **Implementation merge:** 1c7f2818690694acbf2d56067930b82d501a5226

## Saved-Range Resume Proof

Saved base 84e9a12ffaf20a2d75bb923f302dfd86ca0e745e precedes merge 1c7f2818690694acbf2d56067930b82d501a5226, which remains ancestor ofHEAD. Exact three protected paths have no post-merge commits or staged/unstaged/untracked/deleted/type-changed state and are readable regularfiles. No renames in saved diff. Reuse integrated implementation; refresh downstream evidence after source-ready repair.
Proof repeated after canonical re-claim at152fcb06: same paths, no post-merge commits or dirt. Reusing implementation; all downstream verdicts refreshed after fixture repair.

## Qualification

Saved-range reuse proved by ancestry, exact protected-path set, no post-merge path history and no staged/unstaged/untracked drift. Qualification scope satisfied. Executable probe print output is intentional test reporting, and walkthrough is the required judgment artifact, so static output/unwired warnings remain justified false positives. Actual consumer runtime and all acceptance evidence will be rechecked before finalization.

## Testing

**Tests run:** Fresh post-resume canonical maintainer gate173s,448 board and1,163 CLI tests, slowest CLI file13.37s. Canonical focused syntax/parse and green-gate satisfied. Fresh independent installed preparation5.59s and replay3.38s; ShellCheck, syntax, Python parse and saved-range diff passed. Original builder installer harness42.15s and focused installed7.60s remain supporting evidence.
**Result:** Pass. Actual installed launcher/module, archive preservation, supported inference, material-conflict/unavailable holds, linked evidence, coverage/exact deletion, show, ID continuity and revert verified anew.
**Captured proof adaptation:** Test-only integration validates implemented behavior rather than replaying a prior-workflow binary; feature RED/GREEN belongs to REQ834/835. No original tests weakened. Synthetic approval verifies ordering, not real human approval. Network/no-Go fallback and real project retirement not exercised.
**Heavy verification plan:** All six existing lanes selected; final drain follows. The unrelated browser fixture dependency was repaired inREQ839 with original assertions intact.

## Review

**Overall: 100%**

Fresh independent review after gate-deferral resume; saved range84e9a12f..1c7f2818 unchanged at152fcb06.
Requirements100%; Code quality100%; Test adequacy100%; Scope100%; RiskLow.
**Important findings:** None.
**Minor findings:** None.
**Acceptance:** Pass for implementation, focused integration and local installed-consumer deployment/acceptance. Fresh preparation5.59s; independently inspected installed instructions/bodies/related inputs/Git before replay3.38s. All seven requirements verified, including supported date-only inference, unresolved holds, evidence handling, preservation, coverage, preview, exact retirement boundaries, show, ID continuity and revert. Syntax, ShellCheck, Python parse and saved-range diff passed.
**Approval boundary:** Synthetic fixture decline/yes proves ordering only; installed action separately requires user approval.
**Restatement sweep:** Nothing redefined.
**Suggested testing:** Final six-lane drain. Network/no-Go and real-project maintenance not exercised; prior-workflow binary adaptation remains documented.
**Follow-ups created:** None.

Reviewed independently by review_resumed_consumers; no edits or subagents.

## Lessons Learned

Actual historical interpretation must inspect bodies, related records and completing diffs; an import commit alone cannot date unrelated work. Keep mechanical assertions and synthetic approval distinct from agent judgment. The unrelated browser regression now owns its fixtures so archive retirement cannot remove its test inputs.

## Orientation

[MAP UNCHANGED] Existing installer harness includes installed archive-consumer behavior and a repeatable interpretation walkthrough. No new runtime API, store or dependency.

## Heavy Verification Plan

```json
{
  "manifest_path": "_dev/tests/heavy-lanes.json",
  "base_revision": "84e9a12ffaf20a2d75bb923f302dfd86ca0e745e",
  "target_revision": "1c7f2818690694acbf2d56067930b82d501a5226",
  "forced_all": false,
  "uncertain": false,
  "changed_paths": [
    "_dev/tests/archive-consumer-behavior.py",
    "_dev/tests/archive-consumer-walkthrough.md",
    "_dev/tests/install-suite-behavior.sh"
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
        "_dev/tests/archive-consumer-behavior.py matched subtree _dev/tests",
        "_dev/tests/archive-consumer-walkthrough.md matched subtree _dev/tests",
        "_dev/tests/install-suite-behavior.sh matched subtree _dev/tests"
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
        "_dev/tests/archive-consumer-behavior.py matched subtree _dev/tests",
        "_dev/tests/archive-consumer-walkthrough.md matched subtree _dev/tests",
        "_dev/tests/install-suite-behavior.sh matched subtree _dev/tests"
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
        "_dev/tests/archive-consumer-behavior.py matched subtree _dev/tests",
        "_dev/tests/archive-consumer-walkthrough.md matched subtree _dev/tests",
        "_dev/tests/install-suite-behavior.sh matched subtree _dev/tests"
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
        "_dev/tests/archive-consumer-behavior.py matched subtree _dev/tests",
        "_dev/tests/archive-consumer-walkthrough.md matched subtree _dev/tests",
        "_dev/tests/install-suite-behavior.sh matched subtree _dev/tests"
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
        "_dev/tests/archive-consumer-behavior.py matched subtree _dev/tests",
        "_dev/tests/archive-consumer-walkthrough.md matched subtree _dev/tests",
        "_dev/tests/install-suite-behavior.sh matched subtree _dev/tests"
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
        "_dev/tests/archive-consumer-behavior.py matched subtree _dev/tests",
        "_dev/tests/archive-consumer-walkthrough.md matched subtree _dev/tests",
        "_dev/tests/install-suite-behavior.sh matched subtree _dev/tests"
      ]
    }
  ]
}
```

## Heavy Verification Result

Target: 1c7f2818690694acbf2d56067930b82d501a5226. Execution revision: 352a30a4a5570da2c08b82e4ab18bf98fbef6bb3. Every selected lane passed without skips.

- queue-kanban-javascript: exit 0; skipped false; 7s; executed (fingerprint_uncertain).
- queue-kanban-browser: exit 0; skipped false; 51s; executed (fingerprint_uncertain).
- do-work-cli-integrations: exit 0; skipped false; 173s; executed (fingerprint_uncertain).
- staged-skills: exit 0; skipped false; 29s; executed (fingerprint_uncertain).
- updater: exit 0; skipped false; 70s; executed (fingerprint_uncertain).
- installer: exit 0; skipped false; 42s; executed (fingerprint_uncertain).

## Timing

Observed 2026-12-07T12:14:36Z to 2026-12-07T12:54:29Z: 39m 53s total, 20m 02s attributed across 4 events, 19m 51s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 10m 28s | 1 |
| verification-gate | 6m 17s | 2 |
| exploration-preflight | 3m 17s | 1 |

Slowest stage: builder-work / isolated-builder, 10m 28s, outcome success.
Slowest command: verification-gate / final-project-gate, 3m 24s, exit 0, env (7 argv tokens).
