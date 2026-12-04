# Review: REQ-796 (board finish-gap & 8h claim threshold)

**Approve** — delivers UR-212 (board finish-gap suggestion) C1-C3; 1 minor finding. Route B | 166aaa2e

### Checks
- **(a) Finish-gap rule — PASS (minor F1):** verify.go:841-879 skips empty Claimed (:843), clock=max(oldest usable claimed_at :848-856, newest completed in RecentlyDone :857-861, cancelled excluded model.go:1072), <=1 unfixable finding (:873-878), UR wording.
- **(b) Tests T1..T4 — PASS:** verify_test.go:396-469 pin T1 (13:50, 6 claims, 2 >8h, cancelled REQ-959 30m), T2 (0 claims), T3 (morning), T4 (healthy). Targeted (1.6s) + `go test ./...` (131.5s) pass.
- **(c) 8h threshold & comments — PASS:** verify.go:81=8h; comment (:75-80) drops Crash Recovery mirror, keeps "NOT a liveness test". Pointers (:1040,:1256) true. 3 tests re-aged (verify_test.go:320,2223; generate_test.go:3081).
- **(d) No liveness/recovery authority — PASS:** Report-only (Fixable:false); ExitCode() (verify.go:156) unchanged; open_work.go:205 derives 480; run_status.go:56,73,149,357 follows C7; status-guide.md:30 updated.
- **(e) Entry-path sweep — PASS:** verify CLI (main.go:363, verify.go:1693, forensics.md:74), generate (generate.go:512,688), serve (serve.go:174, uncached), board-cards.js:718,772-833 (empty subject -> trailing group, "claims without recent finish", no subject span), open-work (open_work.go:205), C7 (run_status.go:149). boardRenderedVerifyCategories (generate.go:678) keeps it without duplication.
- **(f) Anti-bloat — PASS:** 4/4 files; 0 unlisted prod symbols/flags/classes/JSON keys/tests; 1 test const + 3 helpers (verify_test.go:357-389).
- **(g) Restatement sweep — PASS:** git grep skills/, docs/, _dev/primes/: 0 stale prose (status-guide.md:30 fixed, status.md:52 neutral).

### Findings
- **F1 (Minor, verify.go:846-864):** All-unusable claimed_at stamps leave clockStart zero and fall back to RecentlyDone: a 5m claim missing claimed_at + yesterday 17:00 completion fires a false 14h0m gap — impact-user-visible → report only

### Suggested Testing
- Live acceptance (unassessed): check VERIFY strip in `queue-kanban serve` at >=2h gap.

## Review

**Overall: 97%** | 2026-12-04T15:11:02Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 92% |
| Test Adequacy | 96% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
None

**Minor findings:** F1 (verify.go:846-864): all-unusable claimed_at stamps fall back to RecentlyDone — impact-user-visible → report only
**Acceptance:** Pass — Implementation & Integration verified (`go test ./...`, T1-T4); Deployment/Live unassessed
**Restatement sweep:** redefined staleClaimThreshold (3h->8h, comment); 0 stale non-exempt prose
**Suggested testing:** 1 items
**Follow-ups created:** None (1 findings report only)

*Reviewed by review-work action*
