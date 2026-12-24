# REQ-876 standalone 1× fallback

Status: in-progress

The run is scoped to the standalone fallback on a separate Kokoro wrapper. The continuation is `do-work-cli --format json advance REQ-876 --run-member REQ-876`. The focused baseline exited 0 at `50b7ad009`. The repository gate is `bash _dev/tests/maintainer-verify.sh`.

| Request | Route | Builder | Operative name | Hand-back | Dispatched (UTC) | Status |
| --- | --- | --- | --- | --- | --- | --- |
| REQ-876 | B | Codex in a managed worktree | t3/standalone-narration-fallback | REQ-876-handback.md | 2026-12-24T13:00:38Z | working |

## Acceptance checks before integration

- The CLI at `50b7ad009` rejected a standalone 1.5× request through a separate forwarding wrapper with exit 2. The wrapper never ran. With no speed, that wrapper delivered a 1× Heart recording of the same three sentences. The transcript matched byte for byte. AudioToolbox decoded 243,072 mono frames at 48 kHz.
- With only Puck selected, the 1.1× request failed before checking for the fallback. The report skipped audio as expected, and invalid input never started a wrapper.
- With the same input, the shared tool produced 1.5× standalone audio and 2× report audio. Both decoded in full. The same report with the forwarding wrapper stayed unchanged and returned `AI-REPORT-NARRATION-SKIPPED` without invoking the wrapper.
