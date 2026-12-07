---
id: REQ-838
title: 'Keep task records with credential-related titles eligible for finalization'
status: claimed
builder_handback_at: 2026-12-07T13:42:42Z
dispatch_at: 2026-12-07T13:33:12Z
route: A
created_at: 2026-12-07T12:31:45Z
user_request: UR-229
domain: backend
prime_files: [_dev/primes/prime-shell-commands.md, _dev/primes/prime-releases.md]
tdd: true
maintenance: false
impact: impact-user-visible
effort_estimate: effort-substantive
estimate:
  p50_active_minutes: 20
  confidence: medium
  calculated_at: 2026-12-07T13:35:07Z
  basis:
    - Route A
    - 4-file write set
    - 9 acceptance criteria
    - cross-route regression gates
claimed_at: 2026-12-07T13:32:13Z
---
# Keep Task Records Eligible for Finalization

## What
Correct the filename check that treats a request record about credentials or secrets as a secret file. A strictly formed task record in the designated do-work record folders must remain eligible for normal classification and finalization without changing its filename. Preserve protection for real secret files and files derived from them.

## Why
The supplied consumer report describes a finished task that could not be committed because its record title contained credential. Leaving that excluded record modified also excluded new archive files for the next task. The reported two-hour stoppage was removed by manually renaming the first record; the implementation should remove the need for that workaround.

## Finding Provenance

- Finding: F1 / C1, accepted with the narrowing below.
- Input kind: file.
- Source: do-work/inbox/2026-12-07_do-work-upstream-suggestion-finalizer-refuses-request-record-by-name.md
- Original severity: not specified.
- Evidence: skills/do-work/tools/do-work-cli/internal/corehelpers/inventory.go:117-133, :160-177; skills/do-work/actions/capture.md:75; skills/do-work/docs/prescribed-shell-primitives.md:57, :67. secretPath is unchanged since bf739a0073f11ced4fd14b920484ca46c76eafb6, with no pending fix at triage.
- Surface-cost: N/A, direct bug fix correcting a false filename classification.
- Remedy: recognise strictly formed task records within the designated record roots before secret-name matching; preserve origin-based protection and verify ordinary finalization using the unchanged record name.
- Fold-first result: no pending or pending-answers queue candidate in any UR shares this root cause; the queue was empty at capture.

Verbatim claim:

> ```
> 1. **Inventory, secret-shaped matching** (`tools/do-work-cli/internal/corehelpers/inventory.go:168-177`,
>    `secretPath`): a pipeline record is never secret-shaped by name. Exempt `REQ-*.md` and `UR-*/input.md`
>    under `do-work/queue`, `do-work/working`, `do-work/archive` and `do-work/user-requests`.
> ```

## Detailed Requirements

- Recognise records with basename REQ-<digits>-<nonempty-slug>.md beneath do-work/queue/, do-work/working/, do-work/archive/ and do-work/user-requests/, including nested archived UR folders. Match the root and record shape strictly; unrelated paths and lookalike names gain no exemption.
- Such records are never secret-shaped by name merely because their slug contains credential or secret. A modified record classifies M, and moving it into the archive does not create an excluded XD origin solely from those words.
- Keep origin checks intact: copying or renaming an actual secret-shaped source into a record-shaped destination must not remove its existing protection.
- Do not add special handling for UR-<digits>/input.md: input.md already matches none of the secret-shaped basename patterns.
- Keep existing record filenames and titles. Older or manually authored valid records receive the same correction without renaming or migration.
- Update skills/do-work/docs/prescribed-shell-primitives.md, including the manual fallback, so the code and documented classification agree. Include the phrase "never secret-shaped by name" for the record-name exception, qualified by the strict path/shape and unchanged origin/ambiguity protections.
- Keep the maintainer pattern/documentation check valid. Its extraction from strings calls inside secretPath must not mistake record recognition for a new secret pattern; use the smallest necessary adjustment. Prefer runnable behavior checks over another duplicated pattern list.
- Prove finalization completes with the credential-named record and archives it under the same name. With an unrelated valid credential-named task record still modified after being set aside, prove the second task can finish while that first record stays untouched and unstaged.
- Real secret files such as credentials.json, .env, private.pem and an added do-work/archive/UR-<digits>/secret.env remain excluded, including inside record folders. They remain unread, unstaged and uncommitted by the protected flow, and still cause ambiguous additions to be excluded.

## Constraints

The exemption concerns filenames, not proof that record contents contain no secrets. Do not add content scanning, broaden the exception to every file under do-work/, alter the secret pattern list for ordinary files, introduce a slug-sanitising instruction, weaken the ambiguity rule, change recovery ownership, or change coordinator policy. The wider real-secret set-aside problem remains unresolved and is outside this request.

## Red-Green Proof

**RED prompt/case:** Add runnable tests to the existing Go harness using a synthetic modified do-work/working/REQ-123-rotate-the-api-credential.md and a secret-named equivalent. Assert ordinary M classification, then rename a record into a nested archive UR directory and assert no secret-origin exclusion. Exercise finalization with the unchanged record name, and a second task with the first valid record left modified.

**Why RED now:** secretPath matches credential or secret anywhere in the basename; the record becomes X, its rename can create XD, and additions become X whenever that excluded row remains. commitSafety then refuses the declared archive files.

**GREEN when:** Focused inventory tests in skills/do-work/tools/do-work-cli/internal/corehelpers/inventory_test.go and completion-path tests in skills/do-work/tools/do-work-cli/internal/finalization/*_test.go pass for those cases. Negative tests preserve exclusion for ordinary secret files, invalid/lookalike paths and genuine secret origins; real excluded files still block ambiguous additions. The documented manual procedure agrees with the code and the existing pattern/documentation audit passes.

**Validation:** Inferred during capture from the supplied acceptance checks, narrowed by triage. No implementation tests were run during capture.

## Builder Guidance

Use the smallest matcher correction shared by destination and origin classification. Inspect the pattern extractor in _dev/tests/audit-lockins.sh:662 before choosing helper placement. Implementation shape remains the builder's choice. Keep tests focused on the observed false refusal and the protections the exemption could accidentally bypass.

## Required Lessons — Dropped for Budget

- skills/do-work/tools/do-work-cli/lessons-do-work-cli.md — 10,000 tokens; matches condition-based classifiers, filename authority and final-boundary behavior. The index marks it partial, so targeted family entries are not eligible; exceeds the 2,000-token budget.
- _dev/primes/lessons-shell-commands.md — 10,000 tokens; relevant to the prescribed manual procedure and pattern-audit parity. Partial coverage prevents targeted selection; exceeds the 2,000-token budget.

- _dev/primes/lessons-action-files.md — 10,000 tokens; matches duplicated classification rules in downstream actions. Partial coverage prevents targeted index selection.

## Full Context

See do-work/user-requests/UR-229/input.md for the complete unchanged feedback and all three verdicts, including why the wider recovery proposal is not queued.

## Decisions

- D-01: Apply an anchored, case-sensitive REQ path and basename check in the shared secret-name matcher. Both destination and origin classification use it, and the maintainer audit can keep extracting the existing secret globs unchanged.
- D-02: Retain secret-shaped hidden files in the inventory so an untracked `.env` in a record folder carries the same protection as a visible secret-shaped file. Keep dropping ordinary untracked editor and OS metadata.
- D-03: The focused probe requires executed passes for `TestInventoryRequestRecordNames`, `TestFinalizationArchivesCredentialNamedRequest`, `TestRecoveryFinalizesNextRequestAfterCredentialRecordSetAside`, and `TestFinalizationPreservesExcludedSecretBesideArchiveAddition`. Inject a request-local lifecycle refusal to exercise a real set-aside independently of the filename bug.

- D-04: Remove the duplicated hidden-file rule from the commit and inspect actions. Their existing links lead to the canonical procedure. The two prose-only edits increase the original four-file estimate to a six-file delivery.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** (Agent: Read listed prime_files and agent rules. Write brief technical approach here. Do not write code yet.)
- [x] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [x] **[UNIFY]:** (Agent: Run git diff --stat and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: Finding F1 from do-work/inbox/2026-12-07_do-work-upstream-suggestion-finalizer-refuses-request-record-by-name.md, validated and captured by the user's do-work validate-feedback --capture invocation.*
