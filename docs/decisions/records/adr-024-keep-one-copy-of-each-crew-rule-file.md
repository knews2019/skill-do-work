---
title: "ADR-024: Keep One Copy of Each Crew Rule File"
type: architecture-decision-record
status: accepted
topic_cluster: skill-architecture
decided: 2026-12-25
sources:
  - do-work/archive/UR-175/REQ-724-move-global-standing-rules-into-skill.md (D-14)
  - do-work/user-requests/UR-254/input.md (finding C5)
related:
  - page: adr-013-harden-the-vendored-skill-distribution-model
    rel: complements
created: 2026-12-26
updated: 2026-12-26
confidence: high
---

# ADR-024: Keep One Copy of Each Crew Rule File

Topic cluster: [[_index_skill-architecture]] ([topic index](../topics/_index_skill-architecture.md))

## Context

Decision D-14 of REQ-724 (moving the standing rules into the skill) kept a copy of the crew rule files in the toolbox and knowledge packages, and changed every copy by hand for each new rule. The reason was that each package ships its own copy.

The audit of 2026-12-25 found 24 copies. 15 of them differed from the core file, and the "Earned defense" rule was missing from the toolbox copy. The installer always installs all four packages together at one version, so the core file is always present.

## Decision

**Every crew rule file lives only in `skills/do-work/crew-members/`.** Actions in the other packages cite it as `../../do-work/crew-members/<name>.md`. This replaces D-14 of REQ-724.

The same change removes `approach-directives.md`, `caveman.md` and `interviewer.md`, because no run loaded them.

## Consequences

A rule changes in one place and reaches every action. A citation with a wrong path is a broken guard, so `_dev/tests/shipped-package-reference-contract.sh` must stay green. That test does not see a wildcard, so actions name each crew file they load.

An old request that still carries a `caveman:` line stays readable. The line has no effect.
