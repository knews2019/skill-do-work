# Integrate the board calibration repair

Work in the main checkout. Follow _dev/coordinated-runs/INTEGRATOR-GUIDE.md for REQ-829 from its landed hand-back through canonical finalization. Run work-2026-12-06-123947. The Sol builder used the T3 branch t3/fix-retirement-calibration, dispatched at 2026-12-06T12:43:49Z. Resolve the live worktree with git worktree list. Read the working REQ, UR-223 input and the REQ-829 hand-back for files, commits, decisions and qualification. Scratch /tmp/work-2026-12-06-123947/integrate-829.

This is the repair for the pre-existing board calibration failure at 461befda. Both baseline invocations exited 1. REQ-821 waits on this repair, and its own build is preserved on t3/implement-req-821. Other siblings remain active. This request does not close UR-223. Apply the release prime for actual file types. Verify the repaired repository gate and its complete output at the merge. For selected heavy lanes follow the typed planner. Use the board lessons satellite if needed.

Use available CPU capacity to judge load. Only one integration gate at a time. No push. Review the historical evidence and confirm both numerical coverage and portability across future archive retirements. Obtain a fresh independent review if the action calls for one, with a tightly scoped brief. Do not start a second integrator or run the queue.
