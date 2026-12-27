# Run Manifest — UR-261

Owner: ur261-43b65567 | 2026-12-26T23:41:18Z
Status: consumed

The run selected only the six requests in UR-261. C1 was declined. The unrelated Tinka request stayed in the queue.

## Completed requests

### [REQ-922](../../archive/UR-261/REQ-922-recover-continues-after-a-killed-commit.md)

Dispatched 2026-12-26T23:41:18Z. Closed 2026-12-27T00:15:21Z with `cleanup_complete`.

- `t3/recover-a-close-interrupted-in-a-git` at `e33c99c5edd510a6acf28227f3f7fe6790a64ae9` merged as `add9551c66efd150e0600d743c9424685b4ad1de`.
- `worktree-agent-REQ-922-rejected-retry` at `aa57829fbc4ffb419df109b3b3a3071294e33b7e` merged as `99b4819cec6c1949c744c610c8eddd9a306ed3a7`.
- `worktree-agent-REQ-922-verify-rollback` at `bb3892f6b6c48cbe8bd4847592b05fafe56ceb0c` merged as `d2c2726ffe514cb81d9c41695238c548c1019d76`.
- `worktree-agent-REQ-922-private-checkpoint` at `7788ac27da91a78b58b39655574acb026b7b4a9f` merged as `8706bd79899a811e4539f141e4169c94f786cf1c`.
- Finalization committed as `367da5c765c25a18c2b8d1f5ef5d1a952292abba`.

### [REQ-923](../../archive/UR-261/REQ-923-crash-recovery-leaves-a-busy-run-alone.md)

Dispatched 2026-12-26T23:42:21Z. Closed 2026-12-27T00:15:31Z with `cleanup_complete`.

- `t3/leave-other-sessions-active-runs-alone` at `0696e297b57bb0d157951bef8a531fde19bd2cf9` merged as `2283bbffbf538a9f4773a6833351c8505eb2ae28`.
- `worktree-agent-REQ-923-tidy-read-only` at `9dd4389407353a62c53091e19cfd0c3dd4b62146` merged as `2cc3250157622aa2e32aefd8f3a3748b781dffef`.
- `worktree-agent-REQ-923-tidy-read-only` at `0aa1bd7561990d368f3e69a31eca994c8ad3da90` merged as `bf609eda1a105380336bd3724910fad624ad60fe`.
- Finalization committed as `3a0def561b69736f92c85520649792e9e9e17f65`.

### [REQ-924](../../archive/UR-261/REQ-924-voice-installer-repairs-and-clear-speech-errors.md)

Dispatched 2026-12-26T23:42:36Z. Closed 2026-12-27T00:15:34Z with `cleanup_complete`.

- `t3/repair-kokoro-updates-and-speech-errors` at `23638c2b974d83c59634c8d847c9209ebe11463d` merged as `694eb60d9311db65e6095347bebe75759d8650bd`.
- `worktree-agent-REQ-924-older-installer` at `bb0f98ac855430087d843b6f2680ed48cb84ae46` merged as `fb616a86dc7cd3bc6373e680066e1b13f477cb53`.
- Finalization committed as `c4e3db169830328e11a2fbf9fe26dafb4f5a80df`.

### [REQ-925](../../archive/UR-261/REQ-925-board-warning-keeps-a-lone-slash.md)

Dispatched 2026-12-26T23:43:08Z. Closed 2026-12-27T00:15:37Z with `cleanup_complete`.

- `worktree-agent-REQ-925-board-warning` at `8553d734f2f8978c3bdb734567fb3a68b27b714e` merged as `09e1d39659bff6a2e8619f1521a0279865c604ff`.
- Finalization committed as `baa856f1cd1050d3786f20676690b0cfe0e0abbf`.

### [REQ-926](../../archive/UR-261/REQ-926-plain-words-check-accepts-described-numbers.md)

Dispatched 2026-12-26T23:44:28Z. Closed 2026-12-27T00:15:39Z with `cleanup_complete`.

- `worktree-agent-REQ-926-described-numbers` at `2986fbff13aa217f168f06219ffa47ce2b48106d` merged as `dc7ab6688548d163f9b915f039c205588f9d79f1`.
- Finalization committed as `c335a40f351cfb04de4c8d0b0afa5779e217e60b`.

### [REQ-927](../../archive/UR-261/REQ-927-failed-lane-ends-the-heavy-run-without-success.md)

Dispatched 2026-12-26T23:46:13Z. Closed 2026-12-27T00:15:41Z with `cleanup_complete`.

- `worktree-agent-REQ-927-heavy-run-result` at `8a73883cd6fb66493adf0d46f278b1aff5ec1cf2` merged as `f2853cd0b84c017394c3a0bb0a7d4740dbecf5f1`.
- Finalization committed as `6d7c91510705597152b6f625f549b233f08084fe`.

## Verification

The full maintainer suite passed at `8706bd79899a811e4539f141e4169c94f786cf1c`. An initial browser skip returned a nonzero exit. The final run used the installed Chrome executable.

- `queue-kanban-javascript` passed in 7 seconds (executed).
- `queue-kanban-browser` passed in 59 seconds (executed).
- `do-work-cli-integrations` passed in 109 seconds (executed).
- `staged-skills` passed in 35 seconds (executed).
- `updater` passed in 25 seconds (executed).
- `installer` passed in 40 seconds (executed).

The archived requests contain the decisions, review results and test evidence. The run did not publish a remote release or modify a live speech installation.
