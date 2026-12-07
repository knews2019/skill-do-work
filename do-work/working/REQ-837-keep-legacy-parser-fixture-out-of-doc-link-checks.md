---
id: REQ-837
title: 'Keep the legacy parser fixture out of documentation link checks'
status: claimed
route: C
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
---

# Keep the legacy parser fixture out of documentation link checks

## What

Repair the repository-gate failure recorded below so dependency-gated requests can resume.

## Instances

- [ ] repository gate: sha256:b872a124119ced264f811a8139b30ef04570386597de6908aab2605559110c8e affecting REQ-834 (found by REQ-834 / UR-228)

## Repository Gate Repair Intake

- **Parent:** REQ-834
- **Gate command (argv JSON):** ["env","PATH=/Library/Developer/CommandLineTools/usr/bin:/Users/t2/.local/bin:/Users/t2/.bun/bin:/opt/homebrew/lib/node_modules/@openai/codex/node_modules/@openai/codex-darwin-arm64/vendor/aarch64-apple-darwin/codex-path:/Users/t2/.antigravity-ide/antigravity-ide/bin:/Users/t2/.bun/bin:/Users/t2/.antigravity/antigravity/bin:/usr/local/bin:/System/Cryptexes/App/usr/bin:/usr/bin:/bin:/usr/sbin:/sbin:/var/run/com.apple.security.cryptexd/codex.system/bootstrap/usr/local/bin:/var/run/com.apple.security.cryptexd/codex.system/bootstrap/usr/bin:/var/run/com.apple.security.cryptexd/codex.system/bootstrap/usr/appleinternal/bin:/pkg/env/global/bin:/opt/homebrew/bin:/Users/t2/.local/bin:/Users/t2/.bun/bin:/Users/t2/.codex/tmp/arg0-macos/codex-arg07WS24B:/opt/homebrew/lib/node_modules/@openai/codex/node_modules/@openai/codex-darwin-arm64/vendor/aarch64-apple-darwin/codex-path:/Users/t2/.antigravity-ide/antigravity-ide/bin:/Users/t2/.antigravity/antigravity/bin","GOFLAGS=-p=2","GIT_CONFIG_NOSYSTEM=1","GIT_CONFIG_GLOBAL=/dev/null","bash","_dev/tests/maintainer-verify.sh"]
- **Direct exit status:** 1
- **Diagnostic fingerprint:** sha256:b872a124119ced264f811a8139b30ef04570386597de6908aab2605559110c8e
- **Repair dependency:** REQ-837
- **Diagnostic evidence:** "FAIL: skills/do-work/tools/do-work-cli/internal/repositorymodel/testdata/legacy-archive-input.md:16: same-package citation does not resolve in source and installed topology: prompts/"
- **Diagnostic evidence:** "FAIL: skills/do-work/tools/do-work-cli/internal/repositorymodel/testdata/legacy-archive-input.md:29: same-package citation does not resolve in source and installed topology: prompts/"
