---
id: REQ-837
title: 'Keep the legacy parser fixture out of documentation link checks'
status: completed
route: A
created_at: 2026-12-07T11:02:14Z
user_request: UR-228
domain: backend
tdd: 'true'
maintenance: 'false'
impact: impact-critical
effort_estimate: effort-substantive
repository_gate_repair: 'true'
sweep: 'true'
sweep_key: legacy-fixture-treated-as-current-documentation
depends_on: []
related: [REQ-834]
claimed_at: 2026-12-07T11:02:24Z
estimate:
  p50_active_minutes: 5
  confidence: high
  calculated_at: 2026-12-07T11:02:52Z
  basis:
    - trivial short-circuit
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
dispatch_at: 2026-12-07T11:03:36Z
builder_handback_at: 2026-12-07T11:08:25Z
integration_at: 2026-12-07T11:08:25Z
review_at: 2026-12-07T11:08:25Z
commit: 70a74dbf0b4a0bbbac9d2b6ce8f80109c880399b
heavy_verified_at: 2026-12-07T12:39:15Z
heavy_verified_revision: 6ce8194ab8dbf89b0a6248a2febb4a22de976ebe
completed_at: 2026-12-07T12:39:38Z
release_at: 2026-12-07T12:39:38Z
---

# Keep the legacy parser fixture out of documentation link checks

## What

Repair the repository-gate failure recorded below so dependency-gated requests can resume.

## Instances

- [x] repository gate: sha256:b872a124119ced264f811a8139b30ef04570386597de6908aab2605559110c8e affecting REQ-834 (found by REQ-834 / UR-228)

## Repository Gate Repair Intake

- **Parent:** REQ-834
- **Gate command (argv JSON):** ["env","PATH=/Library/Developer/CommandLineTools/usr/bin:/Users/t2/.local/bin:/Users/t2/.bun/bin:/opt/homebrew/lib/node_modules/@openai/codex/node_modules/@openai/codex-darwin-arm64/vendor/aarch64-apple-darwin/codex-path:/Users/t2/.antigravity-ide/antigravity-ide/bin:/Users/t2/.bun/bin:/Users/t2/.antigravity/antigravity/bin:/usr/local/bin:/System/Cryptexes/App/usr/bin:/usr/bin:/bin:/usr/sbin:/sbin:/var/run/com.apple.security.cryptexd/codex.system/bootstrap/usr/local/bin:/var/run/com.apple.security.cryptexd/codex.system/bootstrap/usr/bin:/var/run/com.apple.security.cryptexd/codex.system/bootstrap/usr/appleinternal/bin:/pkg/env/global/bin:/opt/homebrew/bin:/Users/t2/.local/bin:/Users/t2/.bun/bin:/Users/t2/.codex/tmp/arg0-macos/codex-arg07WS24B:/opt/homebrew/lib/node_modules/@openai/codex/node_modules/@openai/codex-darwin-arm64/vendor/aarch64-apple-darwin/codex-path:/Users/t2/.antigravity-ide/antigravity-ide/bin:/Users/t2/.antigravity/antigravity/bin","GOFLAGS=-p=2","GIT_CONFIG_NOSYSTEM=1","GIT_CONFIG_GLOBAL=/dev/null","bash","_dev/tests/maintainer-verify.sh"]
- **Direct exit status:** 1
- **Diagnostic fingerprint:** sha256:b872a124119ced264f811a8139b30ef04570386597de6908aab2605559110c8e
- **Repair dependency:** REQ-837
- **Diagnostic evidence:** "FAIL: skills/do-work/tools/do-work-cli/internal/repositorymodel/testdata/legacy-archive-input.md:16: same-package citation does not resolve in source and installed topology: prompts/"
- **Diagnostic evidence:** "FAIL: skills/do-work/tools/do-work-cli/internal/repositorymodel/testdata/legacy-archive-input.md:29: same-package citation does not resolve in source and installed topology: prompts/"

## Red-Green Proof

RED: existing shipped-package-reference-contract.sh fails on two prompts/ citations in the frozen legacy .md fixture before any implementation changes (canonical baseline and retry both exit 1). GREEN: the same existing contract passes with the fixture preserved byte-for-byte as .txt and both Go tests reading its new name.

## AI Execution State (P-A-U Loop)

- [x] **[PLAN]:** Rename only the historical fixture extension and update its two consumers.
- [x] **[APPLY]:** Preserved all 5,608 bytes and updated both test references.
- [x] **[UNIFY]:** Reviewed all three changed paths; Git R100 confirms the rename; focused tests and documentation contract pass.

## Implementation Summary

Renamed the frozen parser fixture from legacy-archive-input.md to legacy-archive-input.txt, keeping its historical content out of the documentation scanner. Updated repositorymodel/repository_model_test.go and heavyverification/heavy_maintainer_tree_test.go to read the new path. No runtime behavior changed. Integrated commit 9668c8e8b39669670a74042078fa97da3dffc367 through merge 70a74dbf0b4a0bbbac9d2b6ce8f80109c880399b.

- `skills/do-work/tools/do-work-cli/internal/heavyverification/heavy_maintainer_tree_test.go`: fixture filename and consumer reference repair.
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model_test.go`: fixture filename and consumer reference repair.
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/testdata/legacy-archive-input.txt`: fixture filename and consumer reference repair.

## Qualification

Typed merged-range qualification succeeded with no findings. The diff changes only the fixture name and two consumers; all fixture bytes are preserved, and all P-A-U phases were completed.

## Testing

**Tests run:** Existing shipped-package-reference-contract.sh; two focused Go parser/coverage tests; exact canonical maintainer gate from intake.
**Result:** All pass. Full gate: 448 board tests and 1,146 CLI tests; 192 seconds total; slowest CLI test file 18.03 seconds. Focused test gate and green revision record both satisfied.
**Repository gate retry:** Original baseline exited 1; immediate retry exited 1 with the same two prompts/ citation failures. Post-repair gate passed.
**Red-green validation:** Existing documentation contract failed before the fixture rename and passed afterward, exactly matching captured proof. The two existing Go tests remain meaningful and pass with unchanged fixture contents.
**Existing tests updated:** repository_model_test.go and heavy_maintainer_tree_test.go now reference .txt; no expected behavior or assertion was weakened.
**Heavy verification plan:** CLI integrations, staged-skills, updater and installer selected; held for the run's final drain.

## Heavy Verification Plan

Range: 995f072e98f71056e75cbfe92f1978c63600c455..70a74dbf0b4a0bbbac9d2b6ce8f80109c880399b

- do-work-cli-integrations: ["env", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "bash", "_dev/tests/maintainer-verify.sh", "--heavy-lane", "do-work-cli-integrations"] — skills/do-work/tools/do-work-cli/internal/heavyverification/heavy_maintainer_tree_test.go matched subtree skills/do-work/tools/do-work-cli; skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model_test.go matched subtree skills/do-work/tools/do-work-cli; skills/do-work/tools/do-work-cli/internal/repositorymodel/testdata/legacy-archive-input.md matched subtree skills/do-work/tools/do-work-cli; skills/do-work/tools/do-work-cli/internal/repositorymodel/testdata/legacy-archive-input.txt matched subtree skills/do-work/tools/do-work-cli
- staged-skills: ["env", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "bash", "_dev/tests/maintainer-verify.sh", "--heavy-lane", "staged-skills"] — skills/do-work/tools/do-work-cli/internal/heavyverification/heavy_maintainer_tree_test.go matched subtree skills; skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model_test.go matched subtree skills; skills/do-work/tools/do-work-cli/internal/repositorymodel/testdata/legacy-archive-input.md matched subtree skills; skills/do-work/tools/do-work-cli/internal/repositorymodel/testdata/legacy-archive-input.txt matched subtree skills
- updater: ["env", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "bash", "_dev/tests/maintainer-verify.sh", "--heavy-lane", "updater"] — skills/do-work/tools/do-work-cli/internal/heavyverification/heavy_maintainer_tree_test.go matched subtree skills/do-work/tools/do-work-cli; skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model_test.go matched subtree skills/do-work/tools/do-work-cli; skills/do-work/tools/do-work-cli/internal/repositorymodel/testdata/legacy-archive-input.md matched subtree skills/do-work/tools/do-work-cli; skills/do-work/tools/do-work-cli/internal/repositorymodel/testdata/legacy-archive-input.txt matched subtree skills/do-work/tools/do-work-cli
- installer: ["env", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "bash", "_dev/tests/maintainer-verify.sh", "--heavy-lane", "installer"] — skills/do-work/tools/do-work-cli/internal/heavyverification/heavy_maintainer_tree_test.go matched subtree skills/do-work/tools/do-work-cli; skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model_test.go matched subtree skills/do-work/tools/do-work-cli; skills/do-work/tools/do-work-cli/internal/repositorymodel/testdata/legacy-archive-input.md matched subtree skills/do-work/tools/do-work-cli; skills/do-work/tools/do-work-cli/internal/repositorymodel/testdata/legacy-archive-input.txt matched subtree skills/do-work/tools/do-work-cli

## Decisions

- **D1:** Rename the frozen historical fixture to .txt rather than weakening the documentation checker; preserve every byte and update its two consumers.
- **D2:** This changes files shipped in the CLI module, so include a patch release even though runtime behavior is unchanged.

## Heavy Verification Result

Target: 70a74dbf0b4a0bbbac9d2b6ce8f80109c880399b
Execution: 6ce8194ab8dbf89b0a6248a2febb4a22de976ebe

- do-work-cli-integrations: executed, exit0, not skipped, 170s.
- staged-skills: executed, exit0, not skipped, 32s.
- updater: executed, exit0, not skipped, 71s.
- installer: executed, exit0, not skipped, 53s.

## Timing

Observed 2026-12-07T11:03:36Z to 2026-12-07T11:08:25Z: 4m 49s total, 4m 49s attributed across 1 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 4m 49s | 1 |

Slowest stage: builder-work / fixture-repair, 4m 49s, outcome success.
