---
id: REQ-829
title: 'Repair historical duration calibration after archive retirement'
status: claimed
route: C
created_at: 2026-12-06T12:43:21Z
user_request: UR-223
domain: backend
tdd: 'true'
maintenance: 'false'
impact: impact-critical
effort_estimate: effort-substantive
repository_gate_repair: 'true'
sweep: 'true'
sweep_key: board-duration-calibration-after-retirement
depends_on: []
related: [REQ-821]
dispatch_at: 2026-12-06T12:43:49Z
claimed_at: 2026-12-06T12:43:28Z
---

# Repair historical duration calibration after archive retirement

## What

Repair the repository-gate failure recorded below so dependency-gated requests can resume.

## Instances

- [ ] repository gate: sha256:54a612b5a62f8ecc0acb5d80d2ccb27f18be4a73db09658044054089f81c5b2e affecting REQ-821 (found by REQ-821 / UR-223)

## Repository Gate Repair Intake

- **Parent:** REQ-821
- **Gate command (argv JSON):** ["bash","_dev/tests/maintainer-verify.sh"]
- **Direct exit status:** 1
- **Diagnostic fingerprint:** sha256:54a612b5a62f8ecc0acb5d80d2ccb27f18be4a73db09658044054089f81c5b2e
- **Repair dependency:** REQ-829
- **Diagnostic evidence:** "TestLiveArchiveDurationsMatchTheCalibratedFigures: 2026-08-15 should carry 25 completed REQs, got 22"
- **Diagnostic evidence:** "2026-08-15 should report a median of 19.6 min, got 19.8750"
