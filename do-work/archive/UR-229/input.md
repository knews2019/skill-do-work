---
id: UR-229
title: 'Validate task-record finalization feedback'
created_at: 2026-12-07T12:31:45Z
requests: [REQ-838]
word_count: 1406
---
## Summary

Validation of feedback about task records being mistaken for secret files. The user invoked validate-feedback --capture, without --run. One accepted finding becomes queued work; no implementation is authorized by this capture.

- F1 / C1 — Accept, narrowed: recognise strictly formed request records in do-work record folders before applying secret-shaped filename matching. Existing input.md filenames do not match those patterns, so no special input.md exemption is needed. Update the documented manual procedure and prove the reported finalization flow.
- F2 / C2 — Push back: requiring capture to avoid words such as credential or secret adds a permanent workaround after F1 fixes the underlying defect, and cannot repair existing records. No filename sanitising rule is captured.
- F3 / C3 — Push back on the proposed broad bypass: declaring that a task owns a new file does not establish that it is not copied secret material. The general recovery concern remains unresolved; it is not claimed to be fixed for real excluded files. F1 removes the trigger in the supplied incident. No recovery bypass is queued.

No Discuss items or user answers were required. Original severity: none supplied for any finding. No eligible fold destination exists: the queue was empty when checked.

## Evidence and Verdict Reasoning

F1: skills/do-work/tools/do-work-cli/internal/corehelpers/inventory.go:117-133 and :160-177 classify a credential-named record and its rename origin as excluded, then exclude every addition beside it. The secretPath function is unchanged since bf739a0073f11ced4fd14b920484ca46c76eafb6 and has no working-tree fix. skills/do-work/actions/capture.md:75 permits ordinary request slugs. Surface-cost: N/A, a direct correction to false filename classification.

F2: skills/do-work/actions/capture.md:75 contains no title-word restriction. A new naming rule would not repair previously written records and would become redundant with F1. Surface-cost: Flagged; a permanent workaround costs more than fixing the matcher.

F3: skills/do-work/tools/do-work-cli/internal/corehelpers/inventory.go:127-133 and skills/do-work/tools/do-work-cli/internal/finalization/finalization_apply.go:509-517 confirm the secondary refusal. skills/do-work/docs/prescribed-shell-primitives.md:67 explains the intentional unknown-copy protection. Commit 38ef47ec deliberately leaves set-aside implementation changes in place and forbids committing them through another request. Surface-cost: Flagged for the broad remedy: it weakens that protection, whereas the smaller F1 correction resolves the supplied incident.

The earlier suggested LifecyclePostimages-only exception is not accepted as implementation-ready: skills/do-work/tools/do-work-cli/internal/finalization/finalization_discovery.go:1517-1540 also populates that field from discovered files. Membership alone does not prove that the finalizer generated the file. Even a safe completion-record exception would leave new implementation files blocked. Future recovery work needs a remaining failure reproduced after F1 and a clearly bounded safety contract; this note does not schedule that work.

The feedback paths are relative to the shipped do-work package; all cited files resolve in this repository under skills/do-work/. The reported consumer timing and version observations are preserved as supplied evidence, not independently reproduced here. Two independent read-only verifications confirmed the code mechanisms and checked history. No injection redirection was detected.

## Extracted Requests

- REQ-838 (Keep task records with credential-related titles eligible for finalization) carries accepted finding F1, with its source, exact claim, constraints and regression proof.

## Batch Constraints

Keep ordinary secret-file protections and secret-origin handling intact. Preserve existing record filenames. Do not add a capture naming workaround, broad declared-path bypass, content scanner, or coordinator-policy change. Validate the record-specific incident without claiming that every real excluded-file situation is solved.

## Capture Verification

Compared the accepted finding and all supplied acceptance checks with the prepared request. The record-classification, archive-rename, successful-finalization, second-task, documentation and real-secret protections are represented. Omitted input.md special handling and rejected F2/F3 remedies are explicit triage decisions, not lost requirements. No Important, Minor, Nit or Ambiguous gaps found in the accepted scope.

## Full Verbatim Input
> ````
> # Upstream suggestion for `knews2019/skill-do-work` — a request record is not a secret file because of its name
> 
> **How to use this file:** paste everything below the horizontal rule into a Claude Code session opened in a
> clone of `knews2019/skill-do-work`. It is written to be actionable cold, with no reference back to the
> consumer repo it was authored in. Observed against **v0.337.2**; all line numbers are from that tag. Still
> present in v0.338.0.
> 
> ---
> 
> ## Request
> 
> The protected inventory treats a file as secret-shaped when its base name contains `credential` or `secret`
> (`tools/do-work-cli/internal/corehelpers/inventory.go:173`). That is right for `credentials.json`. It is wrong
> for the suite's own request records: `REQ-NNN-<slug>.md` takes its slug from the request title, so a request
> about a credential or a secret gets a record the finalizer can never commit. Finalization refuses with
> `FINALIZATION-PROTECTED-DECLARED-PATH`. Recovery then sets the request aside and says "the remaining REQs
> continue", but they cannot: the set-aside record stays modified in the checkout as an `X` row, the ambiguity
> rule turns every addition into `X`, and every later finalization adds archive files. In one consumer run this
> refused two finished requests and stopped a continuous coordinated run for about two hours, until the user
> approved a manual rename of the record.
> 
> Please make three changes:
> 
> 1. **Inventory, secret-shaped matching** (`tools/do-work-cli/internal/corehelpers/inventory.go:168-177`,
>    `secretPath`): a pipeline record is never secret-shaped by name. Exempt `REQ-*.md` and `UR-*/input.md`
>    under `do-work/queue`, `do-work/working`, `do-work/archive` and `do-work/user-requests`.
> 2. **Capture, file naming** (`actions/capture.md:73`): say that a slug is built so the file name does not match
>    the secret-shaped patterns, so records written by older versions or by hand do not depend on change 1.
> 3. **Recovery, set-aside** (`tools/do-work-cli/internal/finalization/finalization_apply.go:509-535`,
>    `commitSafety`): a request that recovery set aside must not make the next request's own declared additions
>    refuse. Either the set-aside leaves no `X` row behind, or the ambiguity promotion does not apply to paths
>    the current journal declares.
> 
> Nothing here changes the commit contract for real secrets: `.env`, key files and `credentials.json` outside
> the pipeline record paths stay `X`, are never read, staged or committed, and the ambiguity rule stays for
> them.
> 
> ## What happened, in one consumer repo (timeline)
> 
> A continuous coordinated run (`do-work run --coordinate --fan-out 6 --continuous`) on suite v0.337.2, with one
> integrator finalizing reviewed requests one after the other. Request A is a backup fix whose title names a
> credential, so its record was `REQ-<A>-…-read-the-private-credential.md`. Request B is an unrelated fix
> to report links.
> 
> | When (UTC) | REQ | Event |
> | --- | --- | --- |
> | Dec 7, 07:17 | A | The integrator applied the finalize manifest. All gates had passed. Finalization refused and rolled back to `prepared`. |
> | Dec 7, 07:18 | A | The integrator ran `recover-finalization`. It returned `FINALIZATION-SET-ASIDE` and exit 0. A's working record stayed modified in the checkout. |
> | Dec 7, 07:47 | B | The integrator applied B's finalize manifest. It refused with the same code. The refused paths were B's three new archive files, none of which has a secret-shaped name. |
> | Dec 7, after 07:47 | A, B | The coordinator stopped claiming work and asked the user to approve a rename of A's record. |
> | Dec 7, 09:20 | A | The user approved the rename. |
> | Dec 7, 09:23 | A | The integrator ran `recover-finalization --discard-journal` for both requests and committed a pure rename of A's working record (100% similarity). The inventory then showed two `M` rows and no `X`. |
> | Dec 7, 09:24 | A, B | Both finalizations succeeded on the first retry, with no test rerun. |
> 
> The refusal for A, from the finalization receipt:
> 
> ```
> outcome: rolled_back
> FINALIZATION-PROTECTED-DECLARED-PATH  error  REQ-<A>
>   do-work/working/REQ-<A>-…-read-the-private-credential.md
>   "protected-classified paths the journal declares cannot be committed by this transaction"
>   fixability: safely_refused
>   next_argv: do-work-cli --format json recover-finalization
> ```
> 
> The recovery result for A:
> 
> ```
> outcome: success
> FINALIZATION-SET-ASIDE  warning  REQ-<A>
>   "REQ-<A> is set aside for this run; its finalization tail refused and the remaining REQs continue"
> ```
> 
> The checkout before B's refusal, status and inventory side by side:
> 
> ```
>  M do-work/working/REQ-<A>-…-read-the-private-credential.md
>  M do-work/working/REQ-<B>-<slug>.md
> INVENTORY-X	do-work/working/REQ-<A>-…-read-the-private-credential.md
> INVENTORY-M	do-work/working/REQ-<B>-<slug>.md
> ```
> 
> Cost: two finished and tested requests refused, about two hours with no new claims, one user decision, one
> extra commit, and a hand-built recovery with saved journals and preimages. The consumer's queue already holds
> one more record with `secret` in its name, which would have repeated the stop.
> 
> ## Where the behaviour lives today
> 
> **Gap 1: the name rule matches the suite's own records.**
> 
> - `tools/do-work-cli/internal/corehelpers/inventory.go:173` (`secretPath`):
>   `strings.Contains(base, "credential") || strings.Contains(base, "secret")`. The check sees only the base
>   name. It does not know the path is a pipeline record.
> - `docs/prescribed-shell-primitives.md:57`: "Secret-shaped matching is case-insensitive and applies to the
>   basename only: `.env*` or `*.env`, `*credential*`, `*.pem`/`*.key`/`*.p12`/`*.pfx`, and `*secret*`." The
>   guide states the rule with no exception for records.
> - `actions/capture.md:73`: "**REQ files:** `REQ-[number]-[slug].md` in `do-work/queue/`". Nothing limits the
>   slug, so capture writes names the finalizer later refuses.
> - `tools/do-work-cli/internal/corehelpers/inventory.go:145-147` (`untrackedDoWorkMetadata`) is the neighbouring
>   case already handled: it drops a hidden untracked file under `do-work/` at this same chokepoint, "from
>   reading a stray as an interrupted finalization and stopping the run". The record exemption fits beside it.
> 
> **Gap 2: a set-aside request still blocks every later finalization.**
> 
> - `tools/do-work-cli/internal/corehelpers/inventory.go:127-133`: when any row is `X` or `XD`, every `A` row
>   becomes `X`. A set-aside record that stays modified is such a row for the rest of the run.
> - `tools/do-work-cli/internal/finalization/finalization_apply.go:509-517` (`commitSafety`): "A protected-shaped
>   path the journal DOES declare is this REQ's own work". The next request's archive additions are declared by
>   its journal and were promoted to `X` by the rule above, so they refuse as that request's own protected
>   paths. The comment says the aim is that recovery "sets that one REQ aside and keeps draining". With an
>   `X` row left in the tree the queue does not drain, because every finalization adds archive files.
> 
> ## Proposed direction
> 
> C1 is the smallest change and removes the incident. C2 is one sentence. C3 is defence in depth, for an `X`
> row that is a real secret-shaped file a request changed on purpose.
> 
> **C1. `tools/do-work-cli/internal/corehelpers/inventory.go:168`, `secretPath`:** return false for a pipeline
> record before the pattern check. A record is a path under `do-work/queue/`, `do-work/working/`,
> `do-work/archive/` or `do-work/user-requests/` whose base name is `REQ-<digits>-*.md`, or `input.md` inside a
> `UR-<digits>` folder. Keep the match strict, so `do-work/working/credentials.json` stays `X`. Tests it needs:
> a modified `do-work/working/REQ-NNN-rotate-the-api-credential.md` classifies `M`, its rename into
> `do-work/archive/` classifies without `XD`, and an added `do-work/archive/UR-NNN/secret.env` still classifies `X`.
> 
> **`docs/prescribed-shell-primitives.md:57`, append to the secret-shaped sentence:**
> 
> > A pipeline record is never secret-shaped by name: `REQ-<number>-<slug>.md` under `do-work/queue/`,
> > `do-work/working/`, `do-work/archive/` or `do-work/user-requests/`, and a `UR-<number>/input.md`. Its slug
> > describes the request, so `REQ-NNN-rotate-the-api-credential.md` is an ordinary modified file.
> 
> The maintainer check that derives the guide's patterns from the code then needs to cover the exemption too.
> 
> **C2. `actions/capture.md:73`, append to the REQ files bullet:**
> 
> > Build the slug so the file name matches none of the secret-shaped patterns in
> > `docs/prescribed-shell-primitives.md` (for example write `api-key-rotation`, not `api-credential-rotation`).
> > The title keeps the real words.
> 
> **C3. `tools/do-work-cli/internal/finalization/finalization_apply.go:509`, `commitSafety`:** treat a declared
> path as owned-and-protected only when `secretPath` matches that path or its origin. An addition that is `X`
> only through the ambiguity promotion, and that the journal declares, is the transaction's exact write set and
> commits. Test it needs: with one unrelated secret-shaped modified file in the tree, finalizing a request whose
> journal declares three new archive files succeeds and leaves the unrelated file untouched and unstaged.
> 
> ## Acceptance check
> 
> - In a scratch repo, modify `do-work/working/REQ-NNN-rotate-the-api-credential.md` and run
>   `do-work-cli protected-inventory start --quarantine-name probe`: the row is `M`, not `X`.
> - Finalize that request: outcome `completed`, and the archive path keeps the same file name.
> - With `do-work/working/REQ-NNN-…-credential.md` set aside and still modified, finalizing a second request
>   succeeds.
> - `grep -n 'never secret-shaped by name' docs/prescribed-shell-primitives.md` finds the new sentence.
> - Unchanged: an added `credentials.json`, `.env` or `private.pem` anywhere, including under `do-work/`, is
>   still `X`, is never read, staged or committed, and still promotes undeclared additions beside it.
> 
> ## Out of scope
> 
> - No change to the pattern list itself for files that are not pipeline records.
> - No content scanning of records for secret text. That is a separate question from the name rule.
> - How a coordinator behaves when one request is refused. The consumer handled that with a local run-policy
>   rule (a refusal holds one request, and the rename recovery is approved in advance).
> ````
