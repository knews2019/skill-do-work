---
id: UR-215
title: 'Prose reduction from the 2026-12-04 run-5 retrospective'
created_at: 2026-12-04T18:07:51Z
requests: [REQ-801, REQ-802, REQ-803]
word_count: 47
---
## Summary

Three reductions from the 2026-12-04 run-5 retrospective, one REQ each. The maintainer expects net deletion across the request.

| Item | REQ | Outcome |
| --- | --- | --- |
| A1 | REQ-801 | Coordinated runs build the finalization manifest with `finalize --auto-manifest`; `make-manifests.py` is deleted |
| A2 | REQ-802 | Route A REQ records keep only What, the GREEN check and Decisions as authored prose |
| A3 | REQ-803 | A restated rule found in review is deleted to a pointer, never reworded |

## Batch Constraints

- Net deletion across the request: each REQ removes more lines than it adds, or says why not.
- No ordering between the three: the input states none, and no item needs another's output. REQ-801 and REQ-802 may both edit `_dev/coordinated-runs/INTEGRATOR-GUIDE.md`; integration handles that overlap.

## Full Verbatim Input
> ```
> do-work capture-request: prose reduction from the 2026-12-04 run-5 retrospective: (A1) coordinated runs use finalize --auto-manifest and delete make-manifests.py (and prep-payloads.py if covered), (A2) Route A REQs keep only What, GREEN check and Decisions, (A3) a restated rule found in review is deleted to a pointer, never reworded
> ```
