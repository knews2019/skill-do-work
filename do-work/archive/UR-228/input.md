---
id: UR-228
title: 'Handle older archive records intelligently in installed repositories'
created_at: 2026-12-07T10:20:23Z
requests: [REQ-834, REQ-835, REQ-836]
word_count: 187
---
# Handle older archive records intelligently in installed repositories

## Summary

Make the installed cleanup and retirement workflow handle older archives with supported historical inference, safe mechanical repairs and standalone retirement, while keeping coverage, approval and Git recovery.

## Extracted Requests

- REQ-834 (Derive archive metadata and repair misplaced members)
- REQ-835 (Addendum: retire standalone requests with existing safeguards)
- REQ-836 (Verify archive maintenance in installed consumer repositories)

## Batch Constraints

- Extend the existing cleanup and retirement workflow using existing records and Git. Do not introduce a migration framework or database.
- Use code for clear mechanical operations and agent judgment for historical interpretation. Preserve existing valid information and original request content.
- A reasonable, supported inference is enough; do not require exact historical values. Explain inferred values and their supporting evidence.
- Ask the user only when conflicting evidence or uncertainty would materially change ownership, completion status or retirement eligibility. This does not remove retirement's separate approval requirement.
- Installation must not modify project archives. Keep retirement's requirements-coverage checks, preview, approval and recovery through Git.
- Work across repositories where the skill is installed; do not depend on this maintainer repository's IDs, archive contents or local history.
- The consumer verification item depends on both implementation items; the two implementation items have no imposed order.
- Capture only. This invocation does not authorize implementation or retirement.

## Full Verbatim Input
> ```
> Make archive cleanup and retirement handle older records intelligently across repositories where the skill is installed.
> 
> Allow the agent to derive missing metadata from request contents, related records and Git history. Do not require an exact historical value when a reasonable, supported inference is enough. For example, a commit that completes the work can support an inferred completion date. Explain what was inferred and what evidence supports it. Preserve existing valid information, and ask the user only when conflicting evidence or uncertainty would materially change ownership, completion status or retirement eligibility.
> 
> Use code for clear mechanical operations and agent judgment for historical interpretation. Handle misplaced members, older request formats and standalone requests without inventing parent requests. Identify linked evidence that needs preserving before removal.
> 
> Keep the solution small: extend the existing cleanup and retirement workflow, use existing records and Git, and avoid a new migration framework or database. Installation must not modify project archives.
> 
> Show proposed repairs and remaining holds clearly. Keep retirement’s requirements-coverage checks, preview, approval and recovery through Git. Test the behavior in representative consumer repositories, including cases where evidence is sufficient, conflicting or unavailable.
> ```
