---
title: "Decision Timeline"
type: timeline-log
status: reference
sources:
  - CHANGELOG.md
  - decisions/records/
related:
  - page: adr-001-modular-action-prompts-and-companion-references
    rel: evidence-for
  - page: adr-002-load-reusable-spec-templates-during-work
    rel: evidence-for
  - page: adr-003-always-load-karpathy-guardrails
    rel: evidence-for
  - page: adr-004-canonicalize-pending-reqs-under-do-work-queue
    rel: evidence-for
  - page: adr-005-pipeline-is-stateful-and-resumable
    rel: evidence-for
  - page: adr-006-pipeline-processes-follow-up-work-in-bounded-reviewed-cycles
    rel: evidence-for
  - page: adr-007-close-the-pipeline-with-present-and-a-technical-debrief
    rel: evidence-for
  - page: adr-008-render-pipeline-debriefs-in-three-cross-linked-audience-specific-formats
    rel: evidence-for
  - page: adr-009-build-knowledge-base-as-a-compiled-interlinked-wiki
    rel: evidence-for
  - page: adr-010-use-typed-relationships-retrieval-memory-and-agent-crew-in-bkb
    rel: evidence-for
  - page: adr-011-interview-framework-with-prescriptive-templates
    rel: evidence-for
  - page: adr-013-harden-the-vendored-skill-distribution-model
    rel: evidence-for
  - page: adr-014-considered-declined-autonomous-loop-until-done
    rel: evidence-for
created: 2026-04-15
updated: 2026-08-20
confidence: high
---

# Decision Timeline

Append-only timeline. Historical entries use the original decision dates from `CHANGELOG.md`; the final entry records the ADR-log bootstrap on 2026-04-15.

## [2026-04-05] Knowledge-base foundation

- Accepted [[adr-009-build-knowledge-base-as-a-compiled-interlinked-wiki]] from `0.43.0` through `0.43.5`: BKB is a compiled wiki with a master index, topic indexes, stable processed-source paths, and append-only logs.

## [2026-04-06] Knowledge-base connective tissue

- Accepted [[adr-010-use-typed-relationships-retrieval-memory-and-agent-crew-in-bkb]] from `0.45.0`, `0.46.0`, and `0.47.0`: typed relationships, retrieval memory, and the BKB crew model are part of the operating design.

## [2026-04-07] Skill modularization pattern

- Accepted [[adr-001-modular-action-prompts-and-companion-references]] from `0.49.0` and later follow-up entries: keep runnable action prompts lean and move bulky stable material into companion references.

## [2026-04-08] Pipeline becomes a first-class orchestrator

- Accepted [[adr-005-pipeline-is-stateful-and-resumable]] from `0.51.5`: the pipeline owns resumable macro-state in `do-work/pipeline.json` and dispatches existing actions.

## [2026-04-10] Queue and workflow coordination harden

- Accepted [[adr-004-canonicalize-pending-reqs-under-do-work-queue]] from `0.60.3`: pending REQs live in `do-work/queue/`.
- Accepted [[adr-006-pipeline-processes-follow-up-work-in-bounded-reviewed-cycles]] from `0.56.0` through `0.56.2`: post-pipeline queue continuation happens in bounded run-review loops.
- Accepted [[adr-002-load-reusable-spec-templates-during-work]] from `0.59.0`: `specs/` templates are a reusable scaffold for recurring task types.

## [2026-04-12] Always-on quality guardrails

- Accepted [[adr-003-always-load-karpathy-guardrails]] from `0.62.0` and `0.62.1`: Karpathy-style behavior rules are always loaded during implementation and audited during review.

## [2026-04-13] Pipeline deliverables become durable, multi-surface artifacts

- Accepted [[adr-007-close-the-pipeline-with-present-and-a-technical-debrief]] from `0.63.0` and `0.63.1`: the pipeline ends with present-work and a persisted debrief.
- Accepted [[adr-008-render-pipeline-debriefs-in-three-cross-linked-audience-specific-formats]] from `0.63.2`, `0.64.0`, and `0.64.1`: one dataset, three renderings, and cross-links for both stakeholder and developer audiences.

## [2026-04-15] ADR log bootstrap

- Created `decisions/` with [[_master_index]], four topic indexes, ten retroactive ADRs, this timeline, and [[_progress]].
- Scope rule for this pass: capture only load-bearing decisions that remain in force as of the current repo state; defer superseded or short-lived experiments to a future expansion pass.

## [2026-04-16] Interview framework lands

- Accepted [[adr-011-interview-framework-with-prescriptive-templates]] from `0.67.0`: added `interview` action with prescriptive templates under `interviews/`, first template `work-operating-model`, stateful/resumable sessions, and BKB integration via `ingest`.

## [2026-06-01] work.md re-split into orchestrator + companion

- Reaffirmed [[adr-001-modular-action-prompts-and-companion-references]] from `0.84.0` (REQ-001): `work.md` regrew past the token budget and was split again into a ten-step orchestrator plus a new `actions/work-reference.md` companion (schema, Schema Read Contract, step/exit templates, failure classification, commit procedures). Supersedes the earlier note that `work-reference.md` had been permanently re-inlined — the split/inline decision remains fluid.

## [2026-06-15] Vendored-skill distribution hardened

- Accepted [[adr-013-harden-the-vendored-skill-distribution-model]] from `0.91.0`: anchored the bundled hook sample paths to `$CLAUDE_PROJECT_DIR/.claude/skills/do-work/`, made `version update` non-clobbering (committed-customization detection, non-git snapshot, post-update audit), and `export-ignore`d maintainer-internal files (`decisions/`, dev dotfiles, `_dev/`) from the install tarball. Closes a hook-path regression that downstream consumers had been re-patching by hand across multiple releases.

## [2026-06-29] Autonomous loop-until-done re-add considered and declined

- Declined [[adr-014-considered-declined-autonomous-loop-until-done]]: re-adding the `ultracode-fable` / loop-until-done workflow (deleted in `ecbe59f`, guarded by `_dev/tests/contract-regressions.sh`) was re-proposed and re-verified read-only. Every model-agnostic capability already survives as canon (`crew-members/background-agents.md`, `crew-members/karpathy.md`, `actions/work.md` Step 10, `SKILL.md` dispatch, the explicit-staging guards, `crew-members/testing.md`, `actions/review-work.md`); only the model-specific Fable/Opus/Sonnet/Haiku tier table was lost, intentionally, as out of scope for a model-agnostic skill. No gap cleared `crew-members/maintenance.md`'s replay bar. Recorded to stop the recurring re-investigation; aligns with 0.98.0 "The Delete Key".

## [2026-06-30] Maintenance crew gets a real load path

- Accepted [[adr-015-load-maintenance-crew-via-req-marker]]: closed REQ-014's deferred D-01 loader gap (and an external P2 review finding) by adding a `maintenance: true` REQ marker that loads `crew-members/maintenance.md` in `actions/work.md` Step 6. Capture sets the marker for removal/narrowing findings on the skill's own instructions (e.g. `do-work quick-wins` removals of redundant rules / over-broad config); it loads *alongside* karpathy, never instead of it. Marker-only by design — no description heuristic, which would misfire on ordinary implementation REQs and load the opposite posture from karpathy's surgical-changes rule. Also tightened `actions/quick-wins.md` so app-source dead-code removal stays karpathy-scoped rather than being mislabeled a maintenance pass.

## [2026-07-01] queue-kanban board vendored into the skill

- Accepted [[adr-016-vendor-queue-kanban-into-the-skill]]: moved the standalone `queue-kanban` Go tool (imported from `g1w-game-find-the-difference` @ 1.1.0) into `tools/queue-kanban/` as shipped source, so `do-work update` carries the board into every consumer from one upstream instead of the per-repo `INSTALL.md` copy dance that had already spawned divergent copies. Added a `do-work board` action (serve / static / summary; read-only viewer; the one action needing the Go toolchain, precondition-checked and graceful when absent). Folded the tool's independent semver changelog into the skill's version (its history preserved in the ADR appendix). Hardened `actions/version.md`'s update path to treat `tools/` as a shipped path and to exclude the gitignored binary from the fresh-upstream diff. Co-location also puts the board's parser in the same repo as the `actions/work-reference.md` Schema Read Contract it must track. Extends ADR-013's whole-tree tarball distribution.

## [2026-08-04] session ownership re-grained to claim-anywhere, one releaser

- Accepted [[adr-018-regrain-session-ownership-to-claim-anywhere-one-releaser]]: replaced the 0.161.0 exclusive-session contract (`one queue owner per checkout`, cross-session ownership out of bounds — recorded only in `do-work/archive/UR-012/REQ-069-…`, never as an ADR) with `one releaser per queue`. Any checkout may capture, claim and build; exactly one runs the release tail (merge, version bump, `CHANGELOG.md`, archive moves, UR closure). Governing philosophy, the user's at every fork: no prevention machinery anywhere, conflicts and duplicates fixed at merge, discovery cheap via existing probes. The reserve *verb* and `reserved` *status* stay dead and their ratchet unweakened — the cooperative signal returns as one advisory `assigned_to` field with no `assigned_at` and no staleness clock. Crash recovery gained a **static writer label** (`<hostname>:<checkout-path>`) so a foreign claim arriving by `git pull` is reported instead of stripped, which closes the deterministic 2026-07-01 poisoning; the liveness ban is amended, not breached — refresh intervals, staleness checks and liveness probes stay banned by name. `do-work run --fan-out [N]` reverses "nothing computes the set": the loop computes and dispatches a bounded ready set with no confirmation gate, while the serial floor path, serial integration, and `write_set`'s display-only status are all unchanged. Both halves were proven by acceptance run rather than argued — the poisoning reproduced and closed (REQ-095), and 4.109 seconds of measured builder overlap, the first in this skill (REQ-100). Known-unsound edge filed rather than fixed in flight: the label-less recovery bullet (REQ-104) — since closed by that REQ, which dropped the heuristic outright, making a label-less entry always report-only.

## [2026-08-08] Stateful pipeline retired after modular cutover

- Superseded [[adr-005-pipeline-is-stateful-and-resumable]], [[adr-006-pipeline-processes-follow-up-work-in-bounded-reviewed-cycles]], [[adr-007-close-the-pipeline-with-present-and-a-technical-debrief]], and [[adr-008-render-pipeline-debriefs-in-three-cross-linked-audience-specific-formats]]. REQ-145 removed their runtime action, state file, Stop guard, and completion-report surface; the approved successor is a copyable capture → verify → `do-work run` → `do-work-toolbox present-work` prompt, with testing and review retained inside `do-work run`.

## [2026-08-20] Fold-first minting stops the runaway REQ treadmill

- Accepted [[adr-020-fold-findings-into-pending-reqs-before-minting]]: any flow about to mint a REQ from a finding first scans the whole queue — cross-UR, `pending`/`pending-answers` only — for an existing REQ sharing the root cause and folds the finding in as an `## Instances` line; a new file is the stated exception. The canonical contract is `actions/capture-reference.md` → Fold-First Rule, cited by all four minting flows. Answered the 2026-08-20 queue analysis (49% of lifetime REQs spawned by other REQs). Same change engaged the UR-060 brake: capture's impact guard made symmetric and the template's pre-filled verdict commented out (REQ-294), and `--skip-impact-negligible` skips now reported in targeted mode (REQ-297). Schema Read Contract default unchanged — absence still reads as `impact-user-visible`, never the stop signal. Reconciled with UR-063's independently captured design: the standing prose-reconciliation sweep (REQ-307, `standing: true`, never closes) became the prose-only boundary's guaranteed destination and REQ-306 completed with the merging change; folds escalate rather than bury (a higher-impact instance promotes its sweep, critical pierces `pending-answers` to `pending`).

## [2026-08-20] Prose-only findings leave the pipeline for a plain file

- Accepted [[adr-021-keep-prose-only-findings-out-of-the-pipeline]], refining [[adr-020-fold-findings-into-pending-reqs-before-minting]]'s destination 3. Prose-only findings now append to `do-work/prose-backlog.md`, a checklist file nothing in the pipeline reads; draining it is an ordinary REQ. Retires `standing: true` and every carve-out it needed — the never-closing status, the never-auto-select rule in `actions/work.md` Step 1 and `tools/select-simple-reqs.sh`, the terminal-resolved-set and UR-closure exclusions, `cleanup`'s membership skip, Step 8's substep skipping, Step 9's staging substitution, the composed exit summary's standing-sweep section, and the board's `standing` parsing plus its archived-UR live-member carve-out. The decisive cost was provenance: `commit:` is terminal-only and a standing sweep never terminates, so a drain wrote its hash to a body `## Drains` line by hand — the one write in the pipeline bypassing `tools/checks/record-commit-hash.sh`, whose own header names a body `commit:` line as the confusion it exists to prevent. Three branches inside one day each had to teach a new reader that this REQ is special, which is what turned "hold it until it bites again" into a decision. `sweep: true`/`sweep_key:` are untouched. REQ-307 archived `completed` with its two instances migrated and re-verified.

## [2026-09-02] Local REQ failures stop being queue-wide stops

- Accepted [[adr-022-one-broken-pipe-does-not-stop-the-factory]], extending [[adr-018-regrain-session-ownership-to-claim-anywhere-one-releaser]]: whenever a failure is local to one REQ, set it aside with a typed finding and keep draining unrelated runnable work. Shared-target dirt remains the stopping boundary because every claim writes through it; `do-work run-with-recovery` is the deliberate sole-authority verb that resolves that boundary without weakening plain `run` or `claim`.

## [2026-10-09] Fan-out prose moved to a companion reference

- Reaffirmed [[adr-001-modular-action-prompts-and-companion-references]] a third time (REQ-653): `actions/work.md` and `actions/work-reference.md` regrew across 0.305.74-0.305.85, from 12,711 to 13,864 and from 22,162 to 22,815 words, mostly delegated-integration, mid-run-message, landed-hand-back and wave-end prose for the orchestrating model. A consumer review called it dense and wordy in files that are already huge (UR-143, F6). The maintainer chose to compress in place and create `actions/fan-out-reference.md` as a structured companion with an explicit no-size-limit: clarity wins over brevity inside the companion, while every moved passage is still rewritten delete-before-add. It holds Worktree Dispatch Mode (isolation ladder, hand-back merge sequence, cleanup, Fan-Out Dispatch, the coordinator shape and run-directory table), landed hand-back and dispatch timing, mid-run message routing, and the wave-end restatement sweep. Sizes after: `work.md` 12,706 words, `work-reference.md` 17,046, the companion 5,732. No rule's condition changed.

## [2026-11-15] No external review canvas for ai-report bundles

- Accepted [[adr-023-adopt-no-external-review-canvas]]: ai-report bundles are reviewed as browser pages with feedback in chat, not on Tinka or another external canvas. Two proposals on 2026-11-14 tested Tinka; REQ-721 shipped a canvas offer as 0.316.0, 0.316.1 fixed its canvas id, and 0.317.0 removed it the same day. A page about 5,000 pixels tall becomes an unreadable strip tile with folded sections closed (38 to 46% of the text), Tinka answers on 127.0.0.1 only, and an isolated live tile works one page at a time, as a browser tab already does. The direction taken instead is a zoomable relation map inside the report. Reopen only if Tinka shows several isolated live pages side by side, or do-work gets a project of many screen-design rounds.

## [2026-12-26] Parallel memory engine not adopted

- Closed [[adr-017-run-a-parallel-memory-engine-experiment-with-usage-ledgers]] as declined. The trial never started, so there was no usage data to judge. The memory engine and its hooks are removed; the knowledge-base usage audit stays as `bkb-usage-audit`.

## [2026-12-26] One copy of each crew rule file

- Accepted [[adr-024-keep-one-copy-of-each-crew-rule-file]]: the copies in the toolbox and knowledge packages are gone, and their actions cite the core file. This replaces decision D-14 of REQ-724, which kept a copy in each package. `approach-directives.md`, `caveman.md` and `interviewer.md` are removed because no run loaded them.
