# REQ-838 integration handback

REQ-838, credential-named record finalization, is **held at Step 7.7**. The claimed record has `review_at`, `commit:`, and the exact Heavy Verification Plan. Main-checkout write ownership returns to the coordinator. REQ-840 is next for integration.

- First parent and range base `19f1b2136f88744e6b6265968c4a19863938f845`
- Merge, current main HEAD and range target `90096f19df3b7ff1cef3b9118bbb87d0e5069097`
- Builder `t3/credential-task-finalization`, retained at `/Users/t2/.t3/worktrees/skill-do-work2/t3-cc4a840c-2eb9ddedb176f99b`
- RED `12c0f39ea1751b413c2822101e5ddf217662cebf`, GREEN and merge second parent `3e3b6d41870d69cba5b0d83333a295509a8178a0`

Qualification passed. Go discovers the test file flagged by the static wiring check. One detached run of `bash _dev/tests/maintainer-verify.sh` exited 0 in **225 s** (1,167 CLI tests, 447 board tests). Start load was 11.27 with 120 GiB free and no competing gate. `advance` matched the persisted gate at the exact merge and passed the four-case focused probe in 3 s. Gate, probe and plan evidence is in `/tmp/work-2026-12-07-133239/integrate-REQ-838/`. Timing events 0003–0005 record merge 20 s, gate observation 247 s including receipt delay, and review plus disposition 729 s. The coordinator's earlier builder timing was retained.

Gemini 4 Neon high approved at 97% with implementation and integration acceptance. Review F1 confirmed that older finalization code can leave declared secret data in the Git object store after refusal. The queue had no fold target, so auto-queued **REQ-841** for that separate critical defect. It is an open UR-229 member. F2 is a report-only history note. Carry both restatement topics from REQ-838's Review into the wave-end sweep.

At queue exhaustion, resume Step 7.7 and drain the union at the resulting HEAD. REQ-838 selected `do-work-cli-integrations`, `staged-skills`, `updater`, and `installer`. The classifier exposes the later `finalize` phase, and the heavy result is pending. After the drain, Steps 8–9 own timing fold, lessons, the checked `work-pipeline-baseline.patch` in scratch, and the patch release. The working REQ, pending REQ-841 and run evidence await their owning commits. The index is empty and the gate lock cleared.
