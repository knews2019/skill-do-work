# REQ-841 builder brief

ROOT: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2
RUN: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-07-133239
REQ: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/working/REQ-841-keep-protected-paths-out-of-finalization-preparation.md
UR: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/user-requests/UR-229/input.md
Review evidence: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-07-133239/REQ-838-review.md (F1).
Run: work-2026-12-07-133239
Route A: concrete reproduced bug, named preparation/safety entry points and acceptance; direct implementation. Estimate recorded, no preflight.

Use your T3-provisioned worktree and branch; discover pwd/branch, never create a checkout. It includes merged838 at90096f19. Implement only841. Read work.md implementation guidance, general/coding-guardrails/shared-principles/communication-style/testing/security crew, backend if present, request primes, CLI prime/lessons. Apply Finding-Closure Ratchet to F1.

CRITICAL WRITE BOUNDARY: another integrator is writing ROOT. Unlike PLAN-AND-BUILD guide, you MUST NOT modify any ROOT request or metadata, probes, index, HEAD, baseline or other project files. Only exceptions: append /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-07-133239/REQ-841-progress.log and write /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-07-133239/REQ-841-handback.md on completion. Author proposed request sections, decisions, P-A-U, GREEN probe text in handback and/or private scratch /tmp/work-2026-12-07-133239/build-REQ-841. Coordinator/integrator copies them after main writer returns. All code/tests commits in supplied worktree. No do-work paths or release files in builder worktree. No push, no subagents.

Required small correction: protected manifest paths refused BEFORE reading preimages/constructing temporary commit objects, including ambiguity-promoted planned lifecycle additions; retain valid request exception, origin checks, rollback and legitimate journal resumes. Use synthetic sentinel fixture contents only; do not examine real excluded inbox/files. RED tests-only commit observed failure, thenGREEN. Verify no object containing synthetic bytes afterrefusal, realindex/HEAD unchanged; ordinary validfinalization andresume regression. Preserve full requirement scope, no new framework or duplicated patternlist.

Focused suites with per-file30s budget and go vet; no fullproject gate. Known testenvironment PATH prefix /Library/Developer/CommandLineTools/usr/bin, GOFLAGS=-p=2, GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null. Longcommands must have progress before/after, collect completion before handback. Commit subjects [REQ-841]; trailer Co-authored-by: Codex <noreply@openai.com>.

Handback headings: Commits (actual branch/path/base/tip); Files exactmanifest; Scope changes; Red-green evidence; Verification; P-A-U; Decisions; Discovered Tasks; Integration seams; Proposed CHANGELOG entry; Proposed lesson; Lessons read; proposed GREEN probe. Member838 held forheavy;840 boardintegration concurrent;841 finalization code shares subsystem with838 but startsaftermerged838, no expected codeconflict. Reportactual results, never hide skips.
