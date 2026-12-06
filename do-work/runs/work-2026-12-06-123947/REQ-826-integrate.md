# Integrate the staged-addition protection

Use main as sole integrator of REQ-826, parent UR-224, run work-2026-12-06-123947. Read _dev/coordinated-runs/INTEGRATOR-GUIDE.md and the run's manifest, working REQ, UR input and builder hand-back. Sol builder branch t3/preserve-staged-missing-files, tip 546e3a14, based on 3bc1facd. Identify the prepared worktree via git worktree list. Use /tmp/work-2026-12-06-123947/826/ as the original builder evidence and a separate integrate-826 scratch directory.

Verify dry-run and mutation both use the same validated literal path, preserve the staged addition's bytes on refusal, and keep both supported deletion cases. Preserve previously integrated sibling behavior. No release or changelog edits by the builder. Follow the project release rules for the finalization transaction. This is the first of three UR-224 items. Per-REQ red/green scope, actual direct merge gate, heavy lanes, review and archive as usual. Do not start another integrator or push.
