---
id: REQ-832
title: 'Restore the maintainer fast Go test time budget'
status: claimed
route: C
created_at: 2026-12-06T21:17:04Z
user_request: UR-226
domain: backend
tdd: 'true'
maintenance: 'false'
impact: impact-critical
effort_estimate: effort-substantive
repository_gate_repair: 'true'
sweep: 'true'
sweep_key: maintainer-fast-go-test-file-time-budget
depends_on: []
related: [REQ-831]
claimed_at: 2026-12-06T21:17:22Z
---

# Restore the maintainer fast Go test time budget

## What

Repair the repository-gate failure recorded below so dependency-gated requests can resume.

## Instances

- [ ] repository gate: sha256:6d7fb3828e8fcc27a2aea3d5e7da400bf492f875725199adc02ea514e1d3cd1f affecting REQ-831 (found by REQ-831 / UR-226)

## Repository Gate Repair Intake

- **Parent:** REQ-831
- **Gate command (argv JSON):** ["env","GIT_CONFIG_NOSYSTEM=1","GIT_CONFIG_GLOBAL=/dev/null","bash","_dev/tests/maintainer-verify.sh"]
- **Direct exit status:** 1
- **Diagnostic fingerprint:** sha256:6d7fb3828e8fcc27a2aea3d5e7da400bf492f875725199adc02ea514e1d3cd1f
- **Repair dependency:** REQ-832
- **Diagnostic evidence:** "Revision 7ac0db4ec24f8ff38c37f84c3ec537642edc5229"
- **Diagnostic evidence:** "FAIL: internal/toolboxcommands/report_second_opinion_test.go accumulated 44.96s; each test file must finish under 30s"
- **Diagnostic evidence:** "FAIL: internal/finalization/finalization_recovery_test.go accumulated 34.66s; each test file must finish under 30s"
- **Diagnostic evidence:** "FAIL: internal/publication/defer_gate_test.go accumulated 34.30s; each test file must finish under 30s"
