---
id: REQ-839
title: 'Make browser copy fixtures independent of project archives'
status: claimed
route: C
created_at: 2026-12-07T12:39:03Z
user_request: UR-228
domain: backend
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
